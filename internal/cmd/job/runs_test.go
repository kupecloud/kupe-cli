package job

import (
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

func TestRuns_InvalidPaths(t *testing.T) {
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(403)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	api := client.New(srv.URL, "acme", "test", "test")
	for _, name := range []string{"", ".", "..", "a--b", "a/b", "A", "-a", "a-", strings.Repeat("a", 41)} {
		for _, args := range [][]string{{"run", "--", name}, {"runs", "--", name}, {"cancel", "--", name, runID}} {
			if _, _, err := run(factoryWith(t, api), args...); cli.ExitCode(err) != 2 {
				t.Errorf("%q: %v", args, err)
			}
		}
	}
	for _, id := range []string{"", ".", "..", "a/b", "run-123", "run-ABCDEF0123456789"} {
		for _, verb := range []string{"runs", "cancel"} {
			if _, _, err := run(factoryWith(t, api), verb, "nightly-report", id); cli.ExitCode(err) != 2 {
				t.Errorf("%s %q: %v", verb, id, err)
			}
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("requests = %d", calls.Load())
	}
}

func TestRuns_RefuseRedirects(t *testing.T) {
	var forbidden atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST " + runPath:
			fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Pending"}}`, runID)
		case "GET " + runPath, "GET " + runPath + "/" + runID:
			http.Redirect(w, r, strings.TrimSuffix(runPath, "/runs"), http.StatusFound)
		default:
			forbidden.Add(1)
			w.WriteHeader(403)
		}
	}))
	defer srv.Close()
	api := client.New(srv.URL, "acme", "test", "test")
	for _, args := range [][]string{{"runs", "nightly-report"}, {"runs", "nightly-report", runID}, {"run", "nightly-report", "--wait"}} {
		if _, _, err := run(factoryWith(t, api), args...); client.StatusCode(err) != 302 {
			t.Errorf("%v: %v", args, err)
		}
	}
	if forbidden.Load() != 0 {
		t.Fatalf("redirected requests = %d", forbidden.Load())
	}
}

func TestRuns_Empty(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		out, stderr, err := run(factoryWith(t, clienttest.New()), "runs", "nightly-report", "-o", format)
		if err != nil || stderr != "Shows runs started through Kupe. Scheduled runs are on the job's page in the console.\n" ||
			(format == "table" && out != "") || (format == "json" && out != "[]\n") {
			t.Fatalf("%s: %q %q %v", format, out, stderr, err)
		}
	}
}

func TestRuns_Details(t *testing.T) {
	fake := clienttest.New()
	item := testRun("Succeeded")
	item.Input = "full\n"
	item.Status.Result = "42 rows"
	fake.JobRuns = []client.JobRun{*item}
	out, _, err := run(factoryWith(t, fake), "runs", "nightly-report", runID)
	if err != nil || !strings.Contains(out, `"full\n"`) || !strings.Contains(out, "42 rows") {
		t.Fatalf("detail = %q, err = %v", out, err)
	}
	_, _, err = run(factoryWith(t, fake), "runs", "other", runID)
	if cli.ExitCode(err) != 4 || err.Error() != `job run "run-0a1b2c3d4e5f6071" not found` {
		t.Fatalf("missing = %v", err)
	}
}
