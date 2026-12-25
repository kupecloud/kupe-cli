package runname

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func execute(t *testing.T, f *cli.Factory, args ...string) error {
	t.Helper()
	cmd := NewCmd(f)
	cmd.SilenceUsage = true
	cmd.SetOut(f.IOStreams.Out)
	cmd.SetErr(f.IOStreams.ErrOut)
	cmd.SetArgs(args)
	return cmd.ExecuteContext(t.Context())
}

func testFactory(api client.Interface) (*cli.Factory, *bytes.Buffer, *bytes.Buffer) {
	streams, stdout, stderr := cli.Test()
	return &cli.Factory{
		IOStreams: streams,
		Client:    func() (client.Interface, error) { return api, nil },
	}, stdout, stderr
}

type transportFunc func(*http.Request) *http.Response

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func testAPI(transport transportFunc) *client.Client {
	return client.New("https://synthetic.invalid", "acme", "token", "test",
		client.WithHTTPClient(&http.Client{Transport: transport}))
}

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestReleaseConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, input, stderr string
		tty, yes            bool
		exit                int
	}{
		{name: "non-interactive", exit: cli.ExitMisuse, stderr: "Error: refusing to release without --yes in non-interactive mode\n"},
		{name: "bypass", yes: true},
		{name: "typed", tty: true, input: "yes\n", stderr: "Release shop.kupe.run? Nobody else can claim it for 30 days. Type yes to confirm: "},
		{name: "declined", tty: true, input: "no\n", exit: cli.ExitMisuse, stderr: "Release shop.kupe.run? Nobody else can claim it for 30 days. Type yes to confirm: Error: confirmation did not match; aborting\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := clienttest.New()
			api.RunNames["shop"] = client.RunName{Name: "shop", Phase: "Bound"}
			f, stdout, stderr := testFactory(api)
			f.IOStreams.PromptsEnabled = tc.tty
			f.IOStreams.In = strings.NewReader(tc.input)
			args := []string{"release", "shop"}
			if tc.yes {
				args = append(args, "--yes")
			}
			err := execute(t, f, args...)
			if cli.ExitCode(err) != tc.exit || stderr.String() != tc.stderr {
				t.Fatalf("exit = %d, stderr = %q", cli.ExitCode(err), stderr)
			}
			if tc.exit == cli.ExitOK {
				if !slices.Equal(api.Calls, []string{"DeleteRunName:shop"}) || stdout.String() != "run-name/shop release requested\n" {
					t.Fatalf("calls = %v, stdout = %q", api.Calls, stdout)
				}
			} else if len(api.Calls) != 0 || stdout.Len() != 0 {
				t.Fatalf("refusal made calls %v and wrote %q", api.Calls, stdout)
			}
		})
	}
}

func TestCheckAvailability(t *testing.T) {
	for _, tc := range []struct {
		reason, message string
		available       bool
		exit            int
	}{
		{"", "shop.kupe.run is available", true, cli.ExitOK},
		{"cooling_down", "shop.kupe.run is available: you released it and can claim it again", true, cli.ExitOK},
		{"taken", "shop.kupe.run is not available: taken", false, cli.ExitConflict},
		{"reserved", "shop.kupe.run is not available: reserved", false, cli.ExitConflict},
		{"invalid", "shop.kupe.run is not available: not a valid name", false, cli.ExitConflict},
	} {
		for _, format := range []string{"text", "json"} {
			t.Run(tc.reason+"/"+format, func(t *testing.T) {
				const prefix = "/api/v1/tenants/acme/run-names/shop/availability"
				api := testAPI(func(r *http.Request) *http.Response {
					if r.Method != http.MethodGet || r.URL.Path != prefix {
						t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
					}
					return response(http.StatusOK, fmt.Sprintf(`{"name":"shop","available":%t,"reason":%q}`, tc.available, tc.reason))
				})
				f, stdout, stderr := testFactory(api)
				err := execute(t, f, "check", "shop", "-o", format)
				if cli.ExitCode(err) != tc.exit {
					t.Fatalf("exit = %d, err = %v", cli.ExitCode(err), err)
				}
				if tc.available {
					if stderr.Len() != 0 {
						t.Fatalf("stderr = %q", stderr)
					}
				} else if stderr.String() != "Error: "+tc.message+"\n" {
					t.Fatalf("stderr = %q, want check refusal", stderr)
				}
				if format == "json" {
					var got map[string]any
					if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if len(got) != 3 || got["name"] != "shop" || got["available"] != tc.available || got["reason"] != tc.reason {
						t.Fatalf("check JSON = %v", got)
					}
				} else {
					want := ""
					if tc.available {
						want = tc.message + "\n"
					}
					if stdout.String() != want {
						t.Fatalf("stdout = %q, want %q", stdout, want)
					}
				}
			})
		}
	}
}

func TestRefusals(t *testing.T) {
	for _, tc := range []struct {
		code         string
		status, exit int
	}{
		{"run_name_taken", 409, cli.ExitConflict},
		{"run_name_held", 409, cli.ExitConflict},
		{"run_name_in_use", 409, cli.ExitConflict},
		{"run_name_cluster_unavailable", 409, cli.ExitConflict},
		{"run_name_released", 409, cli.ExitConflict},
		{"run_name_release_limit", 409, cli.ExitConflict},
		{"tenant_suspended", 409, cli.ExitConflict},
		{"tenant_terminating", 409, cli.ExitConflict},
		{"payment_setup_required", 409, cli.ExitConflict},
		{"plan_limit_reached", 400, cli.ExitConflict},
		{"run_name_reserved", 422, cli.ExitConflict},
		{"run_name_invalid", 422, cli.ExitMisuse},
		{"run_name_busy", 503, cli.ExitUnavailable},
	} {
		t.Run(tc.code, func(t *testing.T) {
			const message = "Here is what you should do."
			want := "Error: " + message + "\n"
			body := fmt.Sprintf(`{"error":"legacy","code":%q,"message":%q}`, tc.code, message)
			args := []string{"create", "shop", "--cluster", "east", "-o", "json"}
			if tc.code == "run_name_in_use" {
				args = []string{"delete", "shop", "--yes"}
				body = strings.TrimSuffix(body, "}") + `,"usedBy":[{"kind":"HTTPRoute","namespace":"web","name":"shop"},{"kind":"Ingress","namespace":"store","name":"checkout"}]}`
				want += "  HTTPRoute web/shop\n  Ingress store/checkout\n"
			}
			api := testAPI(func(*http.Request) *http.Response {
				resp := response(tc.status, body)
				resp.Header.Set("X-Request-Id", "synthetic")
				return resp
			})
			f, stdout, stderr := testFactory(api)
			err := execute(t, f, args...)
			if cli.ExitCode(err) != tc.exit || stdout.Len() != 0 || stderr.String() != want {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %q", cli.ExitCode(err), stdout, stderr, want)
			}
			var apiErr *client.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
				t.Fatalf("refusal lost the API error: %v", err)
			}
		})
	}
}

func TestMoveETag(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mismatches int
		force      bool
		wantCalls  []string
		exit       int
	}{
		{name: "match", wantCalls: []string{"GET ", `PATCH "1"`}},
		{name: "retry", mismatches: 1, wantCalls: []string{"GET ", `PATCH "1"`, "GET ", `PATCH "2"`}},
		{name: "contention", mismatches: 2, wantCalls: []string{"GET ", `PATCH "1"`, "GET ", `PATCH "2"`}, exit: cli.ExitConflict},
		{name: "force", force: true, wantCalls: []string{"PATCH "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			var reads, patches int
			api := testAPI(func(r *http.Request) *http.Response {
				if r.URL.RequestURI() != "/api/v1/tenants/acme/run-names/shop" {
					t.Fatalf("unexpected path: %s", r.URL)
				}
				calls = append(calls, r.Method+" "+r.Header.Get("If-Match"))
				if len(calls) > len(tc.wantCalls) {
					t.Fatalf("too many calls: %v", calls)
				}
				switch r.Method {
				case http.MethodGet:
					reads++
					resp := response(http.StatusOK, `{"name":"shop","cluster":"east","phase":"Bound"}`)
					resp.Header.Set("ETag", fmt.Sprintf(`"%d"`, reads))
					return resp
				case http.MethodPatch:
					patches++
					var patch map[string]string
					if r.Body == nil {
						t.Fatal("patch has no body")
					}
					if err := json.NewDecoder(r.Body).Decode(&patch); err != nil || len(patch) != 1 || patch["cluster"] != "west" {
						t.Fatalf("patch = %v, err = %v", patch, err)
					}
					if patches <= tc.mismatches {
						return response(http.StatusPreconditionFailed, `{"message":"ETag mismatch"}`)
					}
					return response(http.StatusOK, `{"name":"shop","cluster":"west","phase":"Pending"}`)
				default:
					t.Fatalf("unexpected method: %s", r.Method)
					return nil
				}
			})
			f, stdout, stderr := testFactory(api)
			args := []string{"move", "shop", "--cluster", "west", "-o", "json"}
			if tc.force {
				args = append(args, "--force")
			}
			err := execute(t, f, args...)
			if cli.ExitCode(err) != tc.exit || !slices.Equal(calls, tc.wantCalls) {
				t.Fatalf("calls = %v, exit = %d, err = %v", calls, cli.ExitCode(err), err)
			}
			if tc.exit == cli.ExitConflict {
				if stdout.Len() != 0 || !strings.Contains(stderr.String(), "concurrent update contention") {
					t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
				}
			} else {
				var got client.RunName
				if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || got.Cluster != "west" || stderr.Len() != 0 {
					t.Fatalf("stdout = %q, stderr = %q, err = %v", stdout, stderr, err)
				}
			}
		})
	}
}

func TestClaimListAndGetJSON(t *testing.T) {
	api := clienttest.New()
	for _, args := range [][]string{
		{"claim", "shop", "--cluster", "east"},
		{"list"},
		{"get", "shop"},
	} {
		t.Run(args[0], func(t *testing.T) {
			f, stdout, stderr := testFactory(api)
			if err := execute(t, f, append(args, "-o", "json")...); err != nil || stderr.Len() != 0 {
				t.Fatalf("err = %v, stderr = %q", err, stderr)
			}
			var name client.RunName
			if args[0] == "list" {
				var names []client.RunName
				if err := json.Unmarshal(stdout.Bytes(), &names); err != nil || len(names) != 1 {
					t.Fatalf("stdout = %q, err = %v", stdout, err)
				}
				name = names[0]
			} else if err := json.Unmarshal(stdout.Bytes(), &name); err != nil {
				t.Fatal(err)
			}
			if name.Name != "shop" || name.Cluster != "east" || name.Hostname != "shop.kupe.run" || name.Phase != "Pending" {
				t.Fatalf("unexpected name: %+v", name)
			}
		})
	}
}
