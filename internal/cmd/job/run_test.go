package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

const runID = "run-0a1b2c3d4e5f6071"
const runPath = "/api/v1/tenants/acme/jobs/nightly-report/runs"

func testRun(state string) *client.JobRun {
	return &client.JobRun{ID: runID, Job: "nightly-report", Status: client.JobRunStatus{State: state}}
}

func TestRun_Input(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte("full\n"), 0600); err != nil {
		t.Fatal(err)
	}
	limit := strings.Repeat("é", 2048)
	for _, tc := range []struct {
		name        string
		flags       []string
		stdin, want string
		exit        int
	}{
		{"absent", nil, "", "", 0},
		{"empty", []string{"--input", ""}, "", "", 0},
		{"file", []string{"--input-file", path}, "", "full\n", 0},
		{"stdin", []string{"--input-file", "-"}, "full", "full", 0},
		{"limit", []string{"--input", limit}, "", limit, 0},
		{"limit-file", []string{"--input-file", "-"}, limit, limit, 0},
		{"over", []string{"--input", limit + "x"}, "", "", 2},
		{"over-file", []string{"--input-file", "-"}, limit + "x", "", 2},
		{"invalid", []string{"--input", "\xff"}, "", "", 2},
		{"invalid-file", []string{"--input-file", "-"}, "\xff", "", 2},
		{"both", []string{"--input", "", "--input-file", path}, "", "", 2},
		{"format", []string{"-o", "bad"}, "", "", 2},
		{"nul", []string{"--input-file", "-"}, "a\x00b", "", 2},
		{"key", []string{"--idempotency-key", "bad key"}, "", "", 2},
		{"timeout", []string{"--wait-timeout", "-1s"}, "", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.StartJobRunResult = testRun("Pending")
			f := factoryWith(t, fake)
			f.IOStreams.In = strings.NewReader(tc.stdin)
			out, stderr, err := run(f, append([]string{"run", "nightly-report"}, tc.flags...)...)
			if cli.ExitCode(err) != tc.exit {
				t.Fatalf("exit = %d, err = %v", cli.ExitCode(err), err)
			}
			if tc.exit != 0 {
				if len(fake.Calls) != 0 {
					t.Fatalf("calls = %v", fake.Calls)
				}
				return
			}
			if out != runID+"\n" || stderr != "" || len(fake.JobRunStarts) != 1 || fake.JobRunStarts[0].Input != tc.want {
				t.Fatalf("out = %q stderr = %q starts = %v", out, stderr, fake.JobRunStarts)
			}
		})
	}
}

func TestRun_Accepted(t *testing.T) {
	fake := clienttest.New()
	fake.StartJobRunResult = testRun("Failed")
	out, stderr, err := run(factoryWith(t, fake), "run", "nightly-report", "--idempotency-key", "deploy-481", "-o", "json")
	var got client.JobRun
	if err != nil || stderr != "" || json.Unmarshal([]byte(out), &got) != nil || got != *fake.StartJobRunResult ||
		len(fake.Calls) != 1 || len(fake.JobRunKeys) != 1 || fake.JobRunKeys[0] != "deploy-481" {
		t.Fatalf("out = %q, stderr = %q, err = %v, calls = %v, keys = %v", out, stderr, err, fake.Calls, fake.JobRunKeys)
	}
}

func TestRun_Wait(t *testing.T) {
	for _, tc := range []struct {
		state, format, message string
		exit                   int
	}{
		{"Succeeded", "json", "", 0},
		{"Succeeded", "table", "", 0},
		{"Failed", "table", "run " + runID + " failed", 1},
		{"Cancelled", "json", "run " + runID + " was cancelled", 1},
	} {
		t.Run(tc.state+tc.format, func(t *testing.T) {
			fake := clienttest.New()
			fake.StartJobRunResult = testRun("Pending")
			final := testRun(tc.state)
			final.Status.Result = "42 rows"
			fake.GetJobRunSeq = []*client.JobRun{final}
			args := []string{"run", "nightly-report", "--wait"}
			if tc.format != "table" {
				args = append(args, "-o", tc.format)
			}
			out, stderr, err := run(factoryWith(t, fake), args...)
			if cli.ExitCode(err) != tc.exit || (err != nil && err.Error() != tc.message) {
				t.Fatalf("exit = %d, err = %v", cli.ExitCode(err), err)
			}
			if !strings.Contains(stderr, "run "+runID+" started") || !strings.Contains(stderr, "run "+runID+" finished") {
				t.Fatalf("progress = %q", stderr)
			}
			if tc.format == "json" {
				var got client.JobRun
				if json.Unmarshal([]byte(out), &got) != nil || got != *final {
					t.Fatalf("json = %q", out)
				}
			} else if out != "Run:      "+runID+"\nState:    "+tc.state+"\nResult:   42 rows\n" {
				t.Fatalf("table = %q", out)
			}
		})
	}
}

func TestRun_LostContact(t *testing.T) {
	fake := clienttest.New()
	f := factoryWith(t, fake)
	fake.StartJobRunResult = testRun("Pending")
	fake.GetJobRunErr = &client.APIError{StatusCode: 502, RequestID: "req-123", Message: "upstream details"}
	synctest.Test(t, func(t *testing.T) {
		out, _, err := run(f, "run", "nightly-report", "--wait")
		if out != "" || cli.ExitCode(err) != 7 || !errors.Is(err, fake.GetJobRunErr) ||
			!strings.Contains(err.Error(), "lost contact with the Kupe API while waiting") ||
			!strings.Contains(err.Error(), "req-123") || strings.Contains(err.Error(), "upstream details") ||
			hint(err) != "kupe job runs nightly-report "+runID {
			t.Fatalf("out = %q, err = %v, hint = %q", out, err, hint(err))
		}
	})
}

func TestRun_StopWaiting(t *testing.T) {
	for _, interrupt := range []bool{false, true} {
		fake := clienttest.New()
		fake.StartJobRunResult = testRun("Pending")
		fake.GetJobRunSeq = []*client.JobRun{testRun("Running")}
		f := factoryWith(t, fake)
		cmd := NewCmd(f)
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		cmd.SetArgs([]string{"run", "nightly-report", "--wait", "--wait-timeout", "20ms"})
		if interrupt {
			fake.GetJobRunErr = context.Canceled
		}
		err := cmd.ExecuteContext(t.Context())
		wantExit, wantHint := 8, "kupe job runs nightly-report "+runID
		if interrupt {
			wantExit, wantHint = 130, "kupe job cancel nightly-report "+runID
		}
		if cli.ExitCode(err) != wantExit || hint(err) != wantHint || !strings.Contains(err.Error(), "still going") {
			t.Fatalf("exit = %d err = %v hint = %q", cli.ExitCode(err), err, hint(err))
		}
		if len(fake.Calls) != 2 || !strings.HasPrefix(fake.Calls[1], "GetJobRun:") {
			t.Fatalf("calls = %v", fake.Calls)
		}
	}
}

func TestRun_Refusals(t *testing.T) {
	for _, tc := range []struct {
		status                int
		code, msg, suggestion string
		exit                  int
	}{
		{400, "JOB_INPUT_NOT_ALLOWED", "this job does not accept input; turn on allowRunInput to use it", "kupe job update nightly-report --allow-run-input", 2},
		{401, "", "sign in", "", 3},
		{403, "", "admin access required", "", 3},
		{403, "api_key_scope_denied", "this API key is not allowed to use this endpoint", "", 3},
		{404, "", `job "nightly-report" not found`, "", 4},
		{404, "jobs_unavailable", "jobs are not available on this platform", "", 4},
		{409, "JOB_RUN_KEY_REUSED", "this Idempotency-Key was already used with a different input", "", 5},
		{409, "terminating", "job is being deleted", "", 5},
		{429, "JOB_RUN_LIMIT", `job "nightly-report" already has 3 unfinished runs; wait for one to finish or cancel it`, "kupe job runs nightly-report", 6},
	} {
		t.Run(tc.msg, func(t *testing.T) {
			fake := clienttest.New()
			fake.StartJobRunErr = &client.APIError{StatusCode: tc.status, Code: tc.code, Message: tc.msg}
			out, _, err := run(factoryWith(t, fake), "run", "nightly-report")
			if cli.ExitCode(err) != tc.exit || err.Error() != tc.msg || out != "" || (tc.suggestion != "" && hint(err) != tc.suggestion) {
				t.Fatalf("exit = %d err = %v hint = %q out = %q", cli.ExitCode(err), err, hint(err), out)
			}
		})
	}
}

func TestRun_UncertainStart(t *testing.T) {
	for _, status := range []int{0, 502, 503, 429} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var count atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count.Add(1)
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != "{}" {
					t.Errorf("body = %q, err = %v", body, err)
				}
				if r.Method != "POST" || r.URL.Path != runPath || r.Header.Get("Idempotency-Key") != "deploy-481" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if status == 0 {
					w.Header().Set("Content-Length", "100")
					fmt.Fprint(w, "{")
					return
				}
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(status)
				fmt.Fprint(w, `{"code":"JOB_RUN_LIMIT","message":"limit"}`)
			}))
			defer srv.Close()
			api := client.New(srv.URL, "acme", "test", "test")
			out, _, err := run(factoryWith(t, api), "run", "nightly-report", "--idempotency-key", "deploy-481")
			if status == 429 {
				if cli.ExitCode(err) != 6 || count.Load() != 2 || hint(err) != "kupe job runs nightly-report" {
					t.Fatalf("err = %v, hint = %q, calls = %d", err, hint(err), count.Load())
				}
				return
			}
			if out != "" || cli.ExitCode(err) != 7 || count.Load() != 1 || err.Error() != "the run may have started" ||
				hint(err) != "check kupe job runs nightly-report, or use --idempotency-key so that a retry is safe" {
				t.Fatalf("out = %q err = %v, hint = %q, calls = %d", out, err, hint(err), count.Load())
			}
		})
	}
}

func TestRun_LimiterReplay(t *testing.T) {
	for _, tc := range []struct {
		name, key     string
		partial, drop bool
		calls         int32
		exit          int
	}{
		{"partial", "", true, false, 1, 7},
		{"dropped retry", "deploy-481", false, true, 2, 7},
		{"accepted retry", "deploy-481", false, false, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != `{"input":"full"}` || r.Header.Get("Idempotency-Key") != tc.key {
					t.Errorf("request = %q, key = %q, err = %v", body, r.Header.Get("Idempotency-Key"), err)
				}
				switch calls.Add(1) {
				case 1:
					w.Header().Set("Retry-After", "1")
					if tc.partial {
						w.Header().Set("Content-Length", "200")
					}
					w.WriteHeader(429)
					fmt.Fprint(w, "{")
					return
				case 2:
					if tc.drop {
						conn, _, err := http.NewResponseController(w).Hijack()
						if err != nil {
							t.Error(err)
							return
						}
						_ = conn.Close()
						return
					}
				}
				fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Pending"}}`, runID)
			}))
			defer srv.Close()
			args := []string{"run", "nightly-report", "--input", "full"}
			if tc.key != "" {
				args = append(args, "--idempotency-key", tc.key)
			}
			out, _, err := run(factoryWith(t, client.New(srv.URL, "acme", "test", "test")), args...)
			if calls.Load() != tc.calls || cli.ExitCode(err) != tc.exit ||
				(tc.exit == 7 && (out != "" || err.Error() != "the run may have started")) ||
				(tc.exit == 0 && out != runID+"\n") {
				t.Fatalf("calls = %d, out = %q, err = %v", calls.Load(), out, err)
			}
		})
	}
}

func TestRun_IncompleteResponses(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		status  int
		body    string
		partial bool
	}{
		{"truncated start", []string{"run", "nightly-report"}, 201, "private", true},
		{"truncated failure", []string{"run", "nightly-report"}, 502, "private", true},
		{"malformed start", []string{"run", "nightly-report"}, 201, `{"input":"private"`, false},
		{"missing id", []string{"run", "nightly-report"}, 201, `{}`, false},
		{"missing state", []string{"run", "nightly-report"}, 201, `{"id":"` + runID + `","job":"nightly-report"}`, false},
		{"wrong job", []string{"run", "nightly-report"}, 201, `{"id":"` + runID + `","job":"other","status":{"state":"Pending"}}`, false},
		{"empty cancel", []string{"cancel", "nightly-report", runID}, 202, "", false},
		{"partial cancel refusal", []string{"cancel", "nightly-report", runID}, 429, "private", true},
		{"null get", []string{"runs", "nightly-report", runID}, 200, "null", false},
		{"wrong id", []string{"runs", "nightly-report", runID}, 200, `{"id":"run-0000000000000000","job":"nightly-report","status":{"state":"Failed","result":"private"}}`, false},
		{"missing list", []string{"runs", "nightly-report"}, 200, `{}`, false},
		{"null list", []string{"runs", "nightly-report"}, 200, `{"items":null}`, false},
		{"invalid member", []string{"runs", "nightly-report"}, 200, `{"items":[null]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-probe")
				if tc.partial {
					w.Header().Set("Content-Length", "200")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()
			out, _, err := run(factoryWith(t, client.New(srv.URL, "acme", "test", "test")), tc.args...)
			var response *client.ResponseError
			if out != "" || cli.ExitCode(err) != 7 || strings.Count(err.Error(), "req-probe") != 1 ||
				!errors.As(err, &response) || response.RequestID != "req-probe" ||
				strings.Contains(err.Error(), "private") || client.IsAPIError(err) || (tc.partial && !errors.Is(err, io.ErrUnexpectedEOF)) {
				t.Fatalf("out = %q, err = %v", out, err)
			}
		})
	}
}

func TestRun_RefusedConnectionAndSetup(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	var calls atomic.Int32
	api := client.New(srv.URL, "acme", "test", "test", client.WithTrace(func(method, _ string, _ int, _ time.Duration, _ string) {
		if method == "POST" {
			calls.Add(1)
		}
	}))
	_, _, err := run(factoryWith(t, api), "run", "nightly-report")
	if cli.ExitCode(err) != 7 || calls.Load() != 1 || !strings.Contains(err.Error(), "may have started") {
		t.Fatalf("err = %v, calls = %d", err, calls.Load())
	}
	api = client.New(srv.URL, "acme", "", "test", client.WithTokenSource(func(context.Context) (string, error) {
		return "", errors.New("token unavailable")
	}))
	_, _, err = run(factoryWith(t, api), "run", "nightly-report")
	if cli.ExitCode(err) != 3 || !strings.Contains(err.Error(), "not sent") || strings.Contains(err.Error(), "may have started") || calls.Load() != 1 {
		t.Fatalf("setup: %v", err)
	}
}

func TestRun_ScopedRoutes(t *testing.T) {
	var polls atomic.Int32
	var forbidden atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST " + runPath:
			if r.Header.Get("Idempotency-Key") != "deploy-481" {
				t.Error("missing idempotency key")
			}
			var req client.StartJobRunRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Input != "full\n" {
				t.Errorf("input = %q, err = %v", req.Input, err)
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Pending"}}`, runID)
		case "GET " + runPath + "/" + runID:
			if n := polls.Add(1); n <= 3 {
				w.WriteHeader(http.StatusBadGateway)
				return
			} else if n == 4 {
				fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Running"}}`, runID)
				return
			}
			fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Succeeded"}}`, runID)
		case "GET " + runPath:
			fmt.Fprintf(w, `{"items":[{"id":%q,"job":"nightly-report","status":{"state":"Succeeded"}}]}`, runID)
		case "POST " + runPath + "/" + runID + "/cancel":
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, `{"id":%q,"job":"nightly-report","status":{"state":"Cancelled"}}`, runID)
		default:
			forbidden.Add(1)
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	api := client.New(srv.URL, "acme", "test", "test")
	for _, args := range [][]string{
		{"run", "nightly-report", "--wait", "--input-file", "-", "--idempotency-key", "deploy-481", "-o", "json"},
		{"runs", "nightly-report"},
		{"runs", "nightly-report", runID},
		{"cancel", "nightly-report", runID},
	} {
		f := factoryWith(t, api)
		f.IOStreams.In = strings.NewReader("full\n")
		out, stderr, err := run(f, args...)
		if err != nil || !strings.Contains(out, runID) {
			t.Fatalf("%v: %q %q %v", args, out, stderr, err)
		}
		if args[0] == "run" && (!json.Valid([]byte(out)) || !strings.Contains(stderr, "Running")) {
			t.Fatalf("out = %q, stderr = %q", out, stderr)
		}
	}
	if forbidden.Load() != 0 {
		t.Fatalf("forbidden requests = %d", forbidden.Load())
	}
}
