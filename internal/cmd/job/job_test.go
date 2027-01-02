package job

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
	"github.com/kupecloud/kupe-cli/internal/config"
)

const digest = "registry.example/report@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func factoryWith(t *testing.T, api client.Interface) *cli.Factory {
	t.Helper()
	io, _, _ := cli.Test()
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg := &config.Config{APIVersion: config.APIVersion, Kind: config.Kind, CurrentContext: "acme",
		Contexts: []config.Context{{Name: "acme", APIURL: "https://test", Tenant: "acme", TokenRef: "plaintext"}}}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	f := cli.NewFactory(io, &cli.GlobalFlags{ConfigPath: path})
	f.Client = func() (client.Interface, error) { return api, nil }
	return f
}

func run(f *cli.Factory, args ...string) (string, string, error) {
	cmd := NewCmd(f)
	cmd.SetArgs(args)
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err := cmd.Execute()
	return f.IOStreams.Out.(interface{ String() string }).String(),
		f.IOStreams.ErrOut.(interface{ String() string }).String(), err
}

func hint(err error) string {
	var e *cli.Error
	if errors.As(err, &e) {
		return e.Hint
	}
	return ""
}

func checkBody(t *testing.T, req any, want string) {
	t.Helper()
	raw, err := json.Marshal(req)
	if err != nil || string(raw) != want {
		t.Fatalf("body = %s, err = %v\nwant %s", raw, err, want)
	}
}

func seeded() *clienttest.Fake {
	fake := clienttest.New()
	fake.JobsByName["report"] = &client.Job{
		Name: "report", Generation: 2, Resources: client.DefaultJobResources(),
		Env:                []client.JobEnv{{Name: "MODE", Value: new("old")}, {Name: "KEEP", Value: new("keep")}},
		Schedule:           &client.JobSchedule{Cron: "0 2 * * *", TimeZone: "Europe/London"},
		ServiceAccountName: "reader", Command: []string{"run"}, Args: []string{"old"},
	}
	return fake
}

func TestCreateAndUpdateBodies(t *testing.T) {
	flags := []string{"--image", digest, "--command", "bin/report", "--command", "a,b", "--arg", "--fast", "--arg", "two",
		"--set-env", "MODE=old", "--set-env", "MODE=full", "--set-env", "EMPTY=", "--secret-env", "DB=reports-db:uri", "--service-account", "reader",
		"--cpu", "100m", "--memory", "128Mi", "--cpu-limit", "2", "--memory-limit", "1Gi", "--timeout", "90s", "--retries", "3",
		"--allow-run-input", "--schedule", "0 2 * * *", "--time-zone", "Europe/London", "--paused", "--wait=false"}
	const env = `{"name":"MODE","value":"full"}`
	const tail = `,{"name":"EMPTY","value":""},{"name":"DB","valueFrom":{"secretKeyRef":{"name":"reports-db","key":"uri"}}}],"serviceAccountName":"reader","resources":{"requests":{"cpu":"100m","memory":"128Mi"},"limits":{"cpu":"2","memory":"1Gi"}},"timeoutSeconds":90,"retries":3,"allowRunInput":true,"schedule":{"cron":"0 2 * * *","timeZone":"Europe/London","paused":true}`
	const settings = `"image":"` + digest + `","command":["bin/report","a,b"],"args":["--fast","two"],"env":[` + env
	fake := clienttest.New()
	args := append([]string{"create", "report", "--cluster", "prod", "--namespace", "reports", "--tag", "team=data"}, flags...)
	out, stderr, err := run(factoryWith(t, fake), args...)
	if err != nil || out != "job/report created\n" || stderr != "" || len(fake.JobCreates) != 1 || len(fake.ResolvedImages) != 0 {
		t.Fatalf("create: %q %q %v calls=%v", out, stderr, err, fake.Calls)
	}
	checkBody(t, fake.JobCreates[0], `{"name":"report","cluster":"prod","namespace":"reports",`+settings+tail+`,"tags":{"team":"data"}}`)
	fake = seeded()
	out, stderr, err = run(factoryWith(t, fake), append([]string{"update", "report"}, flags...)...)
	if err != nil || out != "job/report updated\n" || stderr != "" || len(fake.JobPatches) != 1 {
		t.Fatalf("update: %q %q %v", out, stderr, err)
	}
	checkBody(t, fake.JobPatches[0], `{`+settings+`,{"name":"KEEP","value":"keep"}`+tail+`}`)
}

func TestCreateTagAndDefaults(t *testing.T) {
	fake := clienttest.New()
	fake.ImageResolution = &client.ImageResolution{Reference: digest}
	out, stderr, err := run(factoryWith(t, fake), "create", "report", "--cluster", "prod", "--namespace", "reports", "--image", "registry.example/report:1.4", "--schedule", "0 2 * * *", "--wait=false", "-o", "json")
	if err != nil || stderr != "image "+digest+"\n" || !json.Valid([]byte(out)) || len(fake.JobCreates) != 1 || !slices.Equal(fake.ResolvedImages, []string{"registry.example/report:1.4"}) {
		t.Fatalf("create: %q %q %v calls=%v", out, stderr, err, fake.Calls)
	}
	checkBody(t, fake.JobCreates[0], `{"name":"report","cluster":"prod","namespace":"reports","image":"`+digest+`","schedule":{"cron":"0 2 * * *"}}`)
}

func TestUpdateOnlyNamedFields(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		body  string
	}{
		{[]string{"--retries", "0"}, `{"retries":0}`},
		{[]string{"--allow-run-input=false"}, `{"allowRunInput":false}`},
		{[]string{"--no-command"}, `{"command":[]}`},
		{[]string{"--no-args"}, `{"args":[]}`},
		{[]string{"--no-service-account"}, `{"serviceAccountName":null}`},
		{[]string{"--no-schedule"}, `{"schedule":null}`},
		{[]string{"--unset-env", "MODE", "--unset-env", "KEEP"}, `{"env":[]}`},
		{[]string{"--unset-env", "MODE"}, `{"env":[{"name":"KEEP","value":"keep"}]}`},
		{[]string{"--set-env", "MODE=small"}, `{"env":[{"name":"MODE","value":"small"},{"name":"KEEP","value":"keep"}]}`},
		{[]string{"--memory-limit", "1Gi"}, `{"resources":{"requests":{"cpu":"50m","memory":"64Mi"},"limits":{"cpu":"1","memory":"1Gi"}}}`},
		{[]string{"--schedule", "0 4 * * *"}, `{"schedule":{"cron":"0 4 * * *","timeZone":"Europe/London","paused":false}}`},
	} {
		t.Run(tc.flags[0], func(t *testing.T) {
			fake := seeded()
			out, _, err := run(factoryWith(t, fake), append([]string{"update", "report", "--wait=false", "-o", "yaml"}, tc.flags...)...)
			if err != nil || len(fake.JobPatches) != 1 || !strings.Contains(out, "name: report") || strings.Contains(out, "updated") {
				t.Fatalf("update: %q %v calls=%v", out, err, fake.Calls)
			}
			checkBody(t, fake.JobPatches[0], tc.body)
		})
	}
}

func TestImageErrors(t *testing.T) {
	for _, tc := range []struct {
		code         string
		status, exit int
		message      string
	}{
		{"image_not_found", 404, 4, "image not found or not accessible"},
		{"image_unavailable", 503, 7, "image registry is temporarily unavailable"},
		{"image_platform_unsupported", 400, 2, "image does not support linux/amd64"},
		{"registries_unavailable", 404, 7, "registry is not available on this platform"},
		{"", 500, 7, "The Kupe API is temporarily unavailable"},
	} {
		fake := seeded()
		refusal := &client.APIError{StatusCode: tc.status, Code: tc.code, RetryAfter: time.Second,
			RequestID: "image-123", Message: "hidden upstream response"}
		fake.ResolveAppImageErr = refusal
		_, _, err := run(factoryWith(t, fake), "update", "report", "--image", "registry.example/report:1.4")
		var cause *client.APIError
		want := tc.message + ": request failed (request-id: image-123)"
		if cli.ExitCode(err) != tc.exit || err.Error() != want || len(fake.JobPatches) != 0 ||
			!errors.As(err, &cause) || cause != refusal || client.ErrorCode(err) != tc.code {
			t.Errorf("code=%s err=%v", tc.code, err)
		}
		if tc.code == "image_unavailable" && hint(err) != "try again in 1s" {
			t.Errorf("hint=%q", hint(err))
		}
	}
}

func TestImagePolicyRefusal(t *testing.T) {
	fake := seeded()
	fake.ResolveAppImageErr = &client.APIError{StatusCode: 400, Code: "image_policy_denied", Message: "image must use an approved registry"}
	_, _, err := run(factoryWith(t, fake), "update", "report", "--image", "registry.example/report:1.4")
	if cli.ExitCode(err) != cli.ExitMisuse || err.Error() != fake.ResolveAppImageErr.Error() || len(fake.JobPatches) != 0 {
		t.Fatalf("err=%v patches=%v", err, fake.JobPatches)
	}
}

func TestInvalidJobFlags(t *testing.T) {
	for _, args := range [][]string{
		{"update", "report", "--wait=false"}, {"update", "report", "--command", "run", "--no-command"},
		{"update", "report", "--arg", "x", "--no-args"}, {"update", "report", "--service-account", "reader", "--no-service-account"},
		{"update", "report", "--schedule", "0 2 * * *", "--no-schedule"}, {"update", "report", "--time-zone", "UTC"},
		{"create", "report", "--image", digest, "--cluster", "prod", "--namespace", "reports", "--paused"},
		{"update", "report", "--timeout", "59s"}, {"update", "report", "--timeout", "1m1ms"}, {"update", "report", "--timeout", "25h"},
		{"update", "report", "--retries", "-1"}, {"update", "report", "--retries", "4"}, {"update", "report", "--set-env", "BAD"},
		{"update", "report", "--secret-env", "X=secret"}, {"update", "report", "--set-env", "X=1", "--unset-env", "X"},
		{"wait", "report", "--for", "running"}, {"list", "--phase", "running"},
	} {
		fake := seeded()
		_, _, err := run(factoryWith(t, fake), args...)
		if cli.ExitCode(err) != cli.ExitMisuse || len(fake.Calls) != 0 {
			t.Errorf("%v: err=%v calls=%v", args, err, fake.Calls)
		}
		if args[0] == "list" && hint(err) != "valid phases: pending | ready | failed | terminating" {
			t.Errorf("hint=%q", hint(err))
		}
	}
}

func TestPauseResume(t *testing.T) {
	fake := seeded()
	for _, tc := range []struct{ verb, body, output string }{
		{"pause", `{"schedule":{"paused":true}}`, "job/report paused\n"},
		{"resume", `{"schedule":{"paused":false}}`, "job/report resumed\n"},
	} {
		out, stderr, err := run(factoryWith(t, fake), tc.verb, "report")
		if err != nil || out != tc.output || len(fake.JobPatches) != 1 {
			t.Fatalf("%s: %q %v %v", tc.verb, out, err, fake.Calls)
		}
		checkBody(t, fake.JobPatches[0], tc.body)
		if tc.verb == "resume" && stderr != "A run that was due in the last 5 minutes may start now. Older ones are not started.\n" {
			t.Fatalf("resume note: %s", stderr)
		}
		fake.JobPatches = nil
		out, _, err = run(factoryWith(t, fake), tc.verb, "report")
		if err != nil || !strings.Contains(out, "already") || len(fake.JobPatches) != 0 {
			t.Fatalf("repeat %s: %q %v", tc.verb, out, err)
		}
		plain := seeded()
		plain.JobsByName["report"].Schedule = nil
		_, _, err = run(factoryWith(t, plain), tc.verb, "report")
		if cli.ExitCode(err) != 2 || err.Error() != `job "report" has no schedule` || len(plain.JobPatches) != 0 {
			t.Fatalf("plain job: %v", err)
		}
	}
}

func TestPauseWhileJobsAreOff(t *testing.T) {
	fake := seeded()
	fake.CreateJobErr = &client.APIError{StatusCode: 404, Code: client.JobCodeUnavailable}
	out, _, err := run(factoryWith(t, fake), "pause", "report", "-o", "json")
	if err != nil || !json.Valid([]byte(out)) || !fake.JobsByName["report"].Schedule.Paused {
		t.Fatalf("pause: %q %v", out, err)
	}
	checkBody(t, fake.JobPatches[0], `{"schedule":{"paused":true}}`)
	out, _, err = run(factoryWith(t, fake), "resume", "report", "-o", "yaml")
	if err != nil || !strings.Contains(out, "paused: false") {
		t.Fatalf("resume: %q %v", out, err)
	}
}

func TestJobRefusals(t *testing.T) {
	for _, tc := range []struct {
		status                  int
		code, message, wantHint string
		exit                    int
	}{
		{404, client.JobCodeUnavailable, "jobs are not available on this platform", "existing jobs can still be listed, paused and deleted", 4},
		{409, "", `job "report" already exists`, "", 5},
		{400, client.CodePlanLimitReached, "job limit reached: 10", `delete a job ("kupe job delete <name>") or upgrade your plan`, 5},
		{400, "", "runs must be at least 5 minutes apart", "", 2},
	} {
		fake := clienttest.New()
		fake.CreateJobErr = &client.APIError{StatusCode: tc.status, Code: tc.code, Message: tc.message}
		out, _, err := run(factoryWith(t, fake), "create", "report", "--cluster", "prod", "--namespace", "reports", "--image", digest)
		if cli.ExitCode(err) != tc.exit || err.Error() != tc.message || !strings.Contains(hint(err), tc.wantHint) || out != "" {
			t.Errorf("err=%v hint=%q out=%q", err, hint(err), out)
		}
	}
	fake := clienttest.New()
	fake.ResolveAppImageErr = &client.APIError{StatusCode: 404, Code: "apps_unavailable", Message: "apps are not available on this platform"}
	_, _, err := run(factoryWith(t, fake), "create", "report", "--cluster", "prod", "--namespace", "reports", "--image", "registry.example/report:1.4")
	if cli.ExitCode(err) != 4 || client.ErrorCode(err) != client.JobCodeUnavailable || err.Error() != "jobs are not available on this platform" || len(fake.JobCreates) != 0 {
		t.Fatal(err)
	}
	_, _, err = run(factoryWith(t, fake), "get", "nope")
	if cli.ExitCode(err) != 4 || err.Error() != `job "nope" not found` {
		t.Fatal(err)
	}
}
