// Copyright 2016 Netflix, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package schedule_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Netflix/chaosmonkey/v2"
	"github.com/Netflix/chaosmonkey/v2/config"
	"github.com/Netflix/chaosmonkey/v2/config/param"
	"github.com/Netflix/chaosmonkey/v2/grp"
	"github.com/Netflix/chaosmonkey/v2/mock"
	"github.com/Netflix/chaosmonkey/v2/schedule"
)

func TestEntryCrontabRunsOnlyOnRequestedDate(t *testing.T) {
	entry := schedule.Entry{
		Time:  time.Date(2024, time.January, 5, 10, 0, 0, 0, time.UTC),
		Group: grp.New("foo", "prod", "", "", "foo-prod"),
	}
	fields := strings.Fields(entry.Crontab("/bin/true", "root"))
	if len(fields) < 5 {
		t.Fatalf("invalid cron entry: %q", fields)
	}

	parse := func(value string) int {
		n, err := strconv.Atoi(value)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	minute, hour := parse(fields[0]), parse(fields[1])
	month := parse(fields[3])
	domWildcard, dowWildcard := fields[2] == "*", fields[4] == "*"
	var dom, dow int
	if !domWildcard {
		dom = parse(fields[2])
	}
	if !dowWildcard {
		dow = parse(fields[4])
	}

	matches := func(candidate time.Time) bool {
		if candidate.Minute() != minute || candidate.Hour() != hour || int(candidate.Month()) != month {
			return false
		}
		domMatch := domWildcard || candidate.Day() == dom
		dowMatch := dowWildcard || int(candidate.Weekday()) == dow
		if !domWildcard && !dowWildcard {
			return domMatch || dowMatch
		}
		return domMatch && dowMatch
	}

	if !matches(entry.Time) {
		t.Fatalf("entry does not run on its requested date: %q", entry.Crontab("/bin/true", "root"))
	}
	later := entry.Time.Add(7 * 24 * time.Hour)
	if matches(later) {
		t.Fatalf("entry for %s also runs on unintended date %s: %q", entry.Time, later, entry.Crontab("/bin/true", "root"))
	}
}

func TestPopulate(t *testing.T) {
	// Setup
	s := schedule.New()
	// mock deployment returns 4 single-cluster apps, 3 in prod and one in test
	d := mock.Dep()

	// mockConfigGetter configures each app for App-level grouping
	getter := new(mockConfigGetter)

	cfg := config.Defaults()
	cfg.Set(param.ScheduleEnabled, true)

	// Code under test
	err := s.Populate(d, getter, cfg, nil)

	if err != nil {
		t.Fatalf("%v", err)
	}

	// Assertions
	expectedCount := 4

	dontCare := "dontcare"
	actualCount := countEntries(s.Crontab(dontCare, dontCare))

	if actualCount != expectedCount {
		t.Errorf("\nExpected:\n%d\nActual:\n%d", expectedCount, actualCount)
	}

}

// mockConfigGetter implements chaosmonkey.Getter
// returns configs for apps
type mockConfigGetter struct {
}

// Get implements chaosmonkey.Getter.Get
// Configures each app for app-level grouping
// configures mean time between work days to 1, which ensures
// a kill on each day
func (g mockConfigGetter) Get(app string) (*chaosmonkey.AppConfig, error) {
	cfg := chaosmonkey.NewAppConfig(nil)
	cfg.Grouping = chaosmonkey.App
	cfg.MeanTimeBetweenKillsInWorkDays = 1
	return &cfg, nil
}

// countEntries counts the number of entries in a cron file's contents
func countEntries(buf []byte) int {
	return bytes.Count(buf, []byte("\n"))
}
