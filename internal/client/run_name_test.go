package client

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRunNameEndpoints(t *testing.T) {
	const base = "/api/v1/tenants/acme/run-names"
	const item = `{"name":"shop","hostname":"shop.kupe.run","cluster":"east","phase":"Released","usedBy":[{"kind":"HTTPRoute","namespace":"web","name":"shop"}],"releasedAt":"2026-12-24T12:00:00Z","createdAt":"2026-12-23T12:00:00Z"}`
	steps := []struct {
		method, path, body, response string
		status                       int
	}{
		{http.MethodGet, base + "/bad%2Fname/availability", "", `{"name":"bad/name","available":false,"reason":"invalid"}`, http.StatusOK},
		{http.MethodGet, base, "", `{"items":[` + item + `]}`, http.StatusOK},
		{http.MethodGet, base + "/shop", "", item, http.StatusOK},
		{http.MethodPost, base, `{"name":"shop","cluster":"east"}`, item, http.StatusCreated},
		{http.MethodPost, base, `{"name":"shop","cluster":"east"}`, item, http.StatusOK},
		{http.MethodDelete, base + "/shop", "", "", http.StatusAccepted},
		{http.MethodDelete, base + "/shop", "", "", http.StatusAccepted},
	}
	calls := 0
	api := New("https://synthetic.invalid", "acme", "token", "test", WithHTTPClient(&http.Client{
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			if calls >= len(steps) {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			}
			step := steps[calls]
			calls++
			if r.Method != step.method || r.URL.RequestURI() != step.path {
				t.Fatalf("request = %s %s, want %s %s", r.Method, r.URL.RequestURI(), step.method, step.path)
			}
			if step.body == "" {
				if r.Body != nil {
					t.Fatal("unexpected request body")
				}
			} else {
				var got, want map[string]string
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(step.body), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("body = %v, want %v", got, want)
				}
			}
			return &http.Response{
				StatusCode: step.status,
				Header:     http.Header{"Etag": {`"17"`}},
				Body:       io.NopCloser(strings.NewReader(step.response)),
			}, nil
		}),
	}))
	ctx := t.Context()
	availability, err := api.CheckRunName(ctx, "bad/name")
	if err != nil || *availability != (RunNameAvailability{Name: "bad/name", Reason: "invalid"}) {
		t.Fatalf("availability = %+v, err = %v", availability, err)
	}
	want := RunName{
		Name: "shop", Hostname: "shop.kupe.run", Cluster: "east", Phase: "Released",
		UsedBy:     []RunNameUse{{Kind: "HTTPRoute", Namespace: "web", Name: "shop"}},
		ReleasedAt: "2026-12-24T12:00:00Z", CreatedAt: "2026-12-23T12:00:00Z",
	}
	names, err := api.ListRunNames(ctx)
	if err != nil || !reflect.DeepEqual(names, []RunName{want}) {
		t.Fatalf("list = %+v, err = %v", names, err)
	}
	got, etag, err := api.GetRunName(ctx, "shop")
	if err != nil || etag != `"17"` || !reflect.DeepEqual(got, &want) {
		t.Fatalf("get = %+v, etag = %q, err = %v", got, etag, err)
	}
	for range 2 {
		claimed, err := api.CreateRunName(ctx, CreateRunNameRequest{Name: "shop", Cluster: "east"})
		if err != nil || !reflect.DeepEqual(claimed, &want) {
			t.Fatalf("create = %+v, err = %v", claimed, err)
		}
	}
	for range 2 {
		if err := api.DeleteRunName(ctx, "shop"); err != nil {
			t.Fatalf("delete: %v", err)
		}
	}
	if calls != len(steps) {
		t.Fatalf("made %d requests, want %d", calls, len(steps))
	}
}

func TestRunNameBusyPreservesRetryAfter(t *testing.T) {
	api := New("https://synthetic.invalid", "acme", "token", "test", WithHTTPClient(&http.Client{
		Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Header:     http.Header{"Retry-After": {"8"}},
				Body:       io.NopCloser(strings.NewReader(`{"code":"run_name_busy","message":"Wait and try again."}`)),
			}, nil
		}),
	}))
	_, err := api.CreateRunName(t.Context(), CreateRunNameRequest{Name: "shop", Cluster: "east"})
	if apiErr := asAPI(err); apiErr == nil || apiErr.RetryAfter != 8*time.Second || ErrorCode(err) != "run_name_busy" {
		t.Fatalf("busy response lost retry metadata: %+v", apiErr)
	}
}
