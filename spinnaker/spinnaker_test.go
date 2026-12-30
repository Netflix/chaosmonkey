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

package spinnaker

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Netflix/chaosmonkey/v2/deploy"
)

func TestGetInstanceIDsFallsBackToServerGroups(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/applications/spinnaker/clusters/eks-spinnaker/spinnaker/kubernetes/spinnaker/serverGroups/target/CURRENT":
			http.NotFound(w, r)
		case "/applications/spinnaker/clusters/eks-spinnaker/spinnaker/serverGroups":
			if got, want := r.URL.Query().Get("onlyEnabled"), "true"; got != want {
				t.Errorf("got onlyEnabled=%q, want %q", got, want)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`[
				{"name":"spinnaker-disabled","region":"spinnaker","disabled":true,"instances":[{"name":"disabled-pod"}]},
				{"name":"spinnaker-v001","region":"spinnaker","disabled":false,"instances":[{"name":"pod-1"},{"name":"pod-2"}]}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	s, err := New(server.URL, "", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}

	asg, instances, err := s.GetInstanceIDs(
		"spinnaker",
		deploy.AccountName("eks-spinnaker"),
		"kubernetes",
		deploy.RegionName("spinnaker"),
		deploy.ClusterName("spinnaker"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(asg), "spinnaker-v001"; got != want {
		t.Errorf("got ASG %q, want %q", got, want)
	}
	if got, want := len(instances), 2; got != want {
		t.Fatalf("got %d instances, want %d", got, want)
	}
	if got, want := string(instances[0]), "pod-1"; got != want {
		t.Errorf("got first instance %q, want %q", got, want)
	}
}

func TestGetInstanceIDsKeepsActiveServerGroupEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"foo-v001","instances":[{"name":"i-123"}]}`))
	}))
	defer server.Close()

	s, err := New(server.URL, "", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}

	asg, instances, err := s.GetInstanceIDs(
		"foo",
		deploy.AccountName("test"),
		"aws",
		deploy.RegionName("us-west-2"),
		deploy.ClusterName("foo"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(asg), "foo-v001"; got != want {
		t.Errorf("got ASG %q, want %q", got, want)
	}
	if len(instances) != 1 {
		t.Fatalf("got %d instances, want 1", len(instances))
	}
	if got, want := string(instances[0]), "i-123"; got != want {
		t.Errorf("got instance %q, want %q", got, want)
	}
}
