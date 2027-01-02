package printer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestJobGoldens(t *testing.T) {
	nightly := client.Job{
		Name: "nightly-report", Cluster: "prod", Namespace: "reports", CreatedAt: "2099-01-01T00:00:00Z",
		Image:   "registry.example/report@sha256:" + strings.Repeat("a", 64),
		Command: []string{"bin/report"}, TimeoutSeconds: 3600, Resources: client.DefaultJobResources(),
		Schedule:           &client.JobSchedule{Cron: "0 2 * * *", TimeZone: "Europe/London", Paused: true},
		ServiceAccountName: "report-reader", Tags: map[string]string{"team": "data"},
		Env: []client.JobEnv{{Name: "MODE", Value: new("literal-value")}, {Name: "DATABASE_URL", ValueFrom: &client.JobValueFrom{
			SecretKeyRef: client.JobSecretKeyRef{Name: "reports-db", Key: "uri"},
		}}},
		Status: client.JobStatus{Phase: client.PhaseReady, Conditions: []client.Condition{
			{Type: "Other", Message: "ignore"}, {Type: "Ready", Message: "the job is ready"},
		}},
	}
	plain := nightly
	plain.Name, plain.Schedule, plain.ServiceAccountName = "load-prices", nil, ""
	plain.Env, plain.Command, plain.Tags = nil, nil, nil
	plain.TimeoutSeconds = 90
	plain.Status = client.JobStatus{Phase: client.PhaseFailed, Conditions: []client.Condition{{Type: "Ready", Message: "namespace missing"}}}
	for _, view := range []string{"list", "wide", "get-scheduled", "get-plain"} {
		t.Run(view, func(t *testing.T) {
			streams, out, _ := cli.Test()
			format := &Format{Kind: Table}
			var err error
			switch view {
			case "get-scheduled":
				err = Job.One(streams, format, &nightly)
			case "get-plain":
				err = Job.One(streams, format, &plain)
			default:
				if view == "wide" {
					format.Kind = Wide
				}
				err = Job.List(streams, format, []client.Job{nightly, plain})
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "literal-value") {
				t.Fatal("table exposed a literal variable")
			}
			path := filepath.Join("testdata", "job-"+view+".golden")
			if *updateGolden {
				if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if out.String() != string(want) {
				t.Fatalf("got:\n%s\nwant:\n%s", out, want)
			}
		})
	}
	for _, kind := range []Kind{JSON, YAML} {
		streams, out, _ := cli.Test()
		if err := Job.One(streams, &Format{Kind: kind}, &nightly); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "literal-value") {
			t.Fatal("structured output omitted a literal variable")
		}
	}
}

func TestJobWordsWithControls(t *testing.T) {
	item := client.Job{
		Command: []string{"sh", "echo hello\nPhase: forged\r\x1b[2J"},
		Args:    []string{"--log", "a\rb\nName: forged\x1b[31m"},
	}
	streams, out, _ := cli.Test()
	if err := Job.One(streams, &Format{Kind: Table}, &item); err != nil {
		t.Fatal(err)
	}
	table := out.String()
	if strings.ContainsAny(table, "\r\x1b") || strings.Count(table, "\n") != len(jobDetails(false)) ||
		strings.Count(table, "\nCommand:") != 1 || strings.Count(table, "\nArgs:") != 1 ||
		!strings.Contains(table, `sh "echo hello\nPhase: forged\r\x1b[2J"`) ||
		!strings.Contains(table, `--log "a\rb\nName: forged\x1b[31m"`) {
		t.Fatalf("unsafe detail rows: %q", table)
	}
	for _, tc := range []struct {
		kind   Kind
		decode func([]byte, any) error
	}{{JSON, json.Unmarshal}, {YAML, yaml.Unmarshal}} {
		streams, out, _ := cli.Test()
		if err := Job.One(streams, &Format{Kind: tc.kind}, &item); err != nil {
			t.Fatal(err)
		}
		var got client.Job
		if err := tc.decode(out.Bytes(), &got); err != nil || !slices.Equal(item.Command, got.Command) || !slices.Equal(item.Args, got.Args) {
			t.Fatalf("round trip %v: %+v, %v", tc.kind, got, err)
		}
	}
}
