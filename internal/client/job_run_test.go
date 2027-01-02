package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestJobRunEmptyList(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"items":[]}`)
	})
	items, err := c.ListJobRuns(t.Context(), "report")
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("items = %#v, err = %v", items, err)
	}
}

func TestJobRunInvalidPath(t *testing.T) {
	c, _ := newTestClient(t, func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected request")
	})
	_, err := c.GetJobRun(t.Context(), "report", "..")
	var setup *RequestNotSentError
	if !errors.As(err, &setup) {
		t.Fatalf("err = %v", err)
	}
}

func TestJobRunRoutes(t *testing.T) {
	const base = "/api/v1/tenants/acme/jobs/report/runs"
	const id = "run-0a1b2c3d4e5f6071"
	const response = `{"id":"run-0a1b2c3d4e5f6071","job":"report","trigger":"api","createdBy":"ana@example.org","createdAt":"2026-12-30T10:00:00Z","input":"full\n","cancelRequested":false,"status":{"state":"Succeeded","reason":"","message":"","result":"42 rows","jobName":"job-report-0a1b2c3d4e","startTime":"2026-12-30T10:00:02Z","endTime":"2026-12-30T10:00:34Z","active":0,"ready":0,"observedAt":"2026-12-30T10:00:35Z"}}`
	var calls atomic.Int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			expectEscaped(t, r, "POST", base, "")
			if got := r.Header.Values("Idempotency-Key"); len(got) != 1 || got[0] != "deploy-481" {
				t.Errorf("key = %v", got)
			}
			if got := rawBody(t, r); got != `{"input":"full\n"}` {
				t.Errorf("body = %q", got)
			}
			w.WriteHeader(http.StatusCreated)
		} else {
			if r.Header.Values("Idempotency-Key") != nil {
				t.Error("unexpected key")
			}
			switch n {
			case 2:
				expectEscaped(t, r, "POST", base, "")
				if got := rawBody(t, r); got != "{}" {
					t.Errorf("body = %q", got)
				}
			case 3:
				expectEscaped(t, r, "GET", base, "")
				fmt.Fprintf(w, `{"items":[%s]}`, response)
				return
			case 4:
				expectEscaped(t, r, "GET", base+"/"+id, "")
			case 5:
				expectEscaped(t, r, "POST", base+"/"+id+"/cancel", "")
				w.WriteHeader(http.StatusAccepted)
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			}
		}
		fmt.Fprint(w, response)
	})
	ctx := t.Context()
	check := func(item *JobRun, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(item)
		if err != nil || string(data) != response {
			t.Fatalf("response = %s, err = %v", data, err)
		}
	}
	check(c.StartJobRun(ctx, "report", StartJobRunRequest{Input: "full\n"}, "deploy-481"))
	check(c.StartJobRun(ctx, "report", StartJobRunRequest{}, ""))
	list, err := c.ListJobRuns(ctx, "report")
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v, err = %v", list, err)
	}
	check(&list[0], nil)
	check(c.GetJobRun(ctx, "report", id))
	check(c.CancelJobRun(ctx, "report", id))
	if calls.Load() != 5 {
		t.Fatalf("requests = %d", calls.Load())
	}
}
