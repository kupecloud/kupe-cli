package job

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestWaitForJobGeneration(t *testing.T) {
	fake := clienttest.New()
	fake.GetJobSeq["report"] = []*client.Job{
		{Name: "report", Status: client.JobStatus{Phase: client.PhasePending}},
		{Name: "report", Status: client.JobStatus{Phase: client.PhaseFailed, Conditions: []client.Condition{{Type: "Ready", ObservedGeneration: 0}}}},
		{Name: "report", Status: client.JobStatus{Phase: client.PhaseReady, ObservedGeneration: 1}},
	}
	out, stderr, err := run(factoryWith(t, fake), "create", "report", "--cluster", "prod", "--namespace", "reports", "--image", digest, "-o", "json")
	var item client.Job
	if err != nil || json.Unmarshal([]byte(out), &item) != nil || item.Status.Phase != client.PhaseReady || !strings.Contains(stderr, "Updating") || !strings.Contains(stderr, "job report ready") {
		t.Fatalf("stdout=%q stderr=%q err=%v", out, stderr, err)
	}
}

func TestFailedApplyAndTimeout(t *testing.T) {
	const message = `namespace "reports" does not exist in the cluster; create it and the job is applied`
	fake := seeded()
	fake.GetJobSeq["report"] = []*client.Job{fake.JobsByName["report"], {
		Name: "report", Status: client.JobStatus{Phase: client.PhaseFailed, ObservedGeneration: 2,
			Conditions: []client.Condition{{Type: "Ready", ObservedGeneration: 3, Message: message}}},
	}}
	out, _, err := run(factoryWith(t, fake), "update", "report", "--retries", "2", "--wait-timeout", "1s")
	if cli.ExitCode(err) != 1 || err.Error() != message || hint(err) != "check status:  kupe job get report" || out != "job/report updated\n" {
		t.Fatalf("err=%v hint=%s stdout=%q", err, hint(err), out)
	}
	fake = clienttest.New()
	out, _, err = run(factoryWith(t, fake), "create", "report", "--cluster", "prod", "--namespace", "reports", "--image", digest, "--wait-timeout", "10ms", "-o", "yaml")
	if cli.ExitCode(err) != 8 || err.Error() != "wait timeout exceeded" || !strings.Contains(hint(err), "kupe job get report") || !strings.Contains(hint(err), "kupe job wait report") || out != "" {
		t.Fatalf("err=%v hint=%s stdout=%q", err, hint(err), out)
	}
}

func TestJobListWaitAndDelete(t *testing.T) {
	fake := seeded()
	fake.JobsByName["report"].Status.Phase = client.PhaseReady
	fake.JobsByName["broken"] = &client.Job{Name: "broken", Status: client.JobStatus{Phase: client.PhaseFailed}}
	out, _, err := run(factoryWith(t, fake), "list", "--phase", "FAILED", "--tag", "team=data", "-o", "name")
	tags := fake.ListTagFilters["ListJobs"]
	if err != nil || out != "broken\n" || len(tags) != 1 || len(tags[0]) != 1 || tags[0][0] != "team=data" {
		t.Fatalf("list: %q %v %v", out, err, fake.Calls)
	}
	out, _, err = run(factoryWith(t, fake), "wait", "report")
	if err != nil || out != "job/report ready\n" {
		t.Fatalf("wait: %q %v", out, err)
	}
	if _, _, err = run(factoryWith(t, fake), "delete", "report"); err == nil || fake.JobsByName["report"] == nil {
		t.Fatalf("unconfirmed delete: %v", err)
	}
	if _, _, err = run(factoryWith(t, fake), "delete", "report", "--yes"); err != nil {
		t.Fatal(err)
	}
	out, _, err = run(factoryWith(t, fake), "wait", "report", "--for", "deleted")
	if err != nil || out != "job/report deleted\n" {
		t.Fatalf("wait: %q %v", out, err)
	}
}

// The second read carries a concurrent change. A stale PATCH would erase it.
func TestUpdateRetriesWithFreshVariables(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/tenants/acme/jobs/report" {
			t.Errorf("path=%s", r.URL.Path)
		}
		switch calls.Add(1) {
		case 1, 3:
			if r.Method != http.MethodGet {
				t.Errorf("method=%s", r.Method)
			}
			value := "old"
			if calls.Load() == 3 {
				value = "new"
			}
			w.Header().Set("ETag", value)
			fmt.Fprintf(w, `{"name":"report","env":[{"name":"KEEP","value":"%s"}]}`, value)
		case 2, 4:
			value := "old"
			if calls.Load() == 4 {
				value = "new"
			}
			var patch client.PatchJobRequest
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil || r.Method != http.MethodPatch || r.Header.Get("If-Match") != value {
				t.Errorf("patch=%v method=%s etag=%s", err, r.Method, r.Header.Get("If-Match"))
			}
			raw, err := json.Marshal(patch)
			if err != nil || string(raw) != `{"env":[{"name":"KEEP","value":"`+value+`"},{"name":"MODE","value":"small"}]}` {
				t.Errorf("body=%s err=%v", raw, err)
			}
			if value == "old" {
				w.WriteHeader(http.StatusPreconditionFailed)
				fmt.Fprint(w, `{"error":"changed"}`)
				return
			}
			fmt.Fprint(w, `{"name":"report"}`)
		default:
			t.Errorf("extra request")
		}
	}))
	defer srv.Close()
	api := client.New(srv.URL, "acme", "token", "test")
	_, _, err := run(factoryWith(t, api), "update", "report", "--set-env", "MODE=small", "--wait=false")
	if err != nil || calls.Load() != 4 {
		t.Fatalf("calls=%d err=%v", calls.Load(), err)
	}
}
