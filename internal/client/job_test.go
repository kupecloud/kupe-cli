package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestJobResource(t *testing.T) {
	const base = "/api/v1/tenants/acme/jobs"
	const response = `{"name":"report","uid":"abc","generation":2,"resourceVersion":"42","createdAt":"2027-01-01T00:00:00Z","cluster":"prod","namespace":"reports","image":"example.org/report@sha256:abc","command":["run"],"args":[],"env":[{"name":"MODE","value":""},{"name":"DB","valueFrom":{"secretKeyRef":{"name":"db","key":"uri"}}}],"serviceAccountName":"reader","resources":{"requests":{"cpu":"50m","memory":"64Mi"},"limits":{"cpu":"1","memory":"512Mi"}},"timeoutSeconds":3600,"retries":0,"allowRunInput":false,"schedule":{"cron":"0 2 * * *","timeZone":"UTC","paused":false},"status":{"phase":"Ready","observedGeneration":2,"cronJob":"job-report","conditions":[{"type":"Ready","status":"True","reason":"Applied","message":"ready","lastTransitionTime":"2027-01-01T00:01:00Z","observedGeneration":2}]},"tags":{"team":"data"},"platformTags":{"app":"shop"}}`
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v2"`)
		switch r.Method {
		case http.MethodGet:
			if r.URL.Path == base {
				expectEscaped(t, r, "GET", base, "tag=team%3Ddata")
				fmt.Fprintf(w, `{"items":[%s]}`, response)
				return
			}
			expectEscaped(t, r, "GET", base+"/report", "")
		case http.MethodPost:
			expectEscaped(t, r, "POST", base, "")
			if got := rawBody(t, r); got != `{"name":"report","cluster":"prod","namespace":"reports","image":"image"}` {
				t.Errorf("create body: %s", got)
			}
			w.WriteHeader(http.StatusCreated)
		case http.MethodPatch:
			expectEscaped(t, r, "PATCH", base+"/report", "")
			if got := rawBody(t, r); got != `{"args":[],"serviceAccountName":null,"schedule":null}` || r.Header.Get("If-Match") != `"v2"` {
				t.Errorf("patch body: %s, ETag: %s", got, r.Header.Get("If-Match"))
			}
		case http.MethodDelete:
			expectEscaped(t, r, "DELETE", base+"/report", "")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		fmt.Fprint(w, response)
	})
	ctx := context.Background()
	jobs := c.Jobs()
	items, err := jobs.List(ctx, "team=data")
	if err != nil || len(items) != 1 {
		t.Fatalf("list: %v %v", items, err)
	}
	item, etag, err := jobs.Get(ctx, "report")
	if err != nil || etag != `"v2"` {
		t.Fatalf("get: %v %v", etag, err)
	}
	data, err := json.Marshal(item)
	if err != nil || string(data) != response {
		t.Fatalf("response round trip: %s %v", data, err)
	}
	_, _, err = jobs.Create(ctx, CreateJobRequest{Name: "report", Cluster: "prod", Namespace: "reports", Image: "image"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = jobs.Update(ctx, "report", etag, PatchJobRequest{Args: &[]string{}, ServiceAccountName: json.RawMessage("null"), Schedule: json.RawMessage("null")})
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Delete(ctx, "report"); err != nil {
		t.Fatal(err)
	}
}
