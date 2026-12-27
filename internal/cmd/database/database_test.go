package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
	"github.com/kupecloud/kupe-cli/internal/config"
)

func factoryWith(t *testing.T, fake *clienttest.Fake) *cli.Factory {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	cfg := &config.Config{
		APIVersion:     config.APIVersion,
		Kind:           config.Kind,
		CurrentContext: "acme",
		Contexts: []config.Context{
			{Name: "acme", APIURL: "https://test", Tenant: "acme", TokenRef: "plaintext"},
		},
	}
	if err := cfg.Save(cfgPath); err != nil {
		t.Fatal(err)
	}
	io, _, _ := cli.Test()
	f := cli.NewFactory(io, &cli.GlobalFlags{ConfigPath: cfgPath})
	f.Client = func() (client.Interface, error) { return fake, nil }
	return f
}

// run executes cmd and returns its error with captured stdout and stderr.
func run(f *cli.Factory, cmd *cobra.Command, args ...string) (stdout, stderr string, err error) {
	cmd.SetContext(context.Background())
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	err = cmd.Execute()
	return f.IOStreams.Out.(interface{ String() string }).String(),
		f.IOStreams.ErrOut.(interface{ String() string }).String(), err
}

// interactive turns prompts on and feeds answer to stdin.
func interactive(f *cli.Factory, answer string) {
	f.IOStreams.PromptsEnabled = true
	f.IOStreams.In = strings.NewReader(answer)
}

func running(name string) *client.Database {
	return &client.Database{
		Name: name, Engine: "postgres", Version: "18", DeletionProtection: true,
		Resources: &client.DatabaseResources{CPU: "500m", Memory: "1Gi", Storage: "10Gi"},
		Status: &client.DatabaseStatus{Phase: client.PhaseRunning, CurrentVersion: "18.0", InstancesReady: 1, InstancesDesired: 1,
			Conditions: []client.Condition{{Type: "Ready", Status: "True", Reason: "DatabaseHealthy"}}},
	}
}

// detailValue is the value of the "name:" line of a detail view.
func detailValue(out, name string) (string, bool) {
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(line, name+":"); ok {
			return strings.TrimSpace(rest), true
		}
	}
	return "", false
}

// backedUp gives db backup settings and the status its backups report.
func backedUp(db *client.Database) *client.Database {
	days := int32(14)
	db.Backup = &client.DatabaseBackup{Retention: &days, Schedule: client.DatabaseBackupScheduleDailyThenWeekly}
	db.Status.LastBackupAt = "2026-10-16T02:14:07Z"
	db.Status.RecoveryWindow = &client.RecoveryWindow{Earliest: "2026-10-02T02:14:07Z", Latest: "2026-10-16T10:41:33Z"}
	db.Status.BackupSizeBytes = 3435973837
	return db
}

// applying is name at generation, applied by the operator (observed) and
// rolling onto its instances when ready is false.
func applying(name string, generation, observed int64, ready bool) *client.Database {
	db := running(name)
	db.Generation = generation
	db.Status.ObservedGeneration = observed
	if !ready {
		db.Status.Conditions = []client.Condition{{Type: "Ready", Status: "False", Reason: "DatabaseNotHealthy",
			Message: "applying changes: Upgrading cluster (1 instances ready)"}}
	}
	return db
}

func hint(err error) string {
	var e *cli.Error
	if errors.As(err, &e) {
		return e.Hint
	}
	return ""
}

func assertExit(t *testing.T, err error, want int) {
	t.Helper()
	if code := cli.ExitCode(err); code != want {
		t.Fatalf("exit = %d; want %d (err: %v)", code, want, err)
	}
}

func assertNoCall(t *testing.T, fake *clienttest.Fake, prefix string) {
	t.Helper()
	for _, c := range fake.Calls {
		if strings.HasPrefix(c, prefix) {
			t.Fatalf("unexpected call %q in %v", c, fake.Calls)
		}
	}
}

// countCalls counts the fake's recorded calls equal to call.
func countCalls(fake *clienttest.Fake, call string) int {
	n := 0
	for _, c := range fake.Calls {
		if c == call {
			n++
		}
	}
	return n
}

func TestList_RendersTableColumnsAndFormats(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
		not  []string
	}{
		{"table shows the default columns", nil, []string{"NAME", "ENGINE", "VERSION", "RUNNING", "PHASE", "HA", "AGE", "orders-db", "18.0", "Running", "off"}, []string{"STORAGE"}},
		{"wide adds resources and protection", []string{"-o", "wide"}, []string{"STORAGE", "INSTANCES", "PROTECTED", "10Gi", "1/1", "on"}, nil},
		{"wide adds the backup retention", []string{"-o", "wide"}, []string{"BACKUPS", "14 days"}, nil},
		{"the table leaves backups to wide", nil, nil, []string{"BACKUPS", "14 days"}},
		{"name prints one name per line", []string{"-o", "name"}, []string{"orders-db\n"}, []string{"NAME"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = backedUp(running("orders-db"))
			f := factoryWith(t, fake)
			out, _, err := run(f, newListCmd(f), tt.args...)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, n := range tt.not {
				if strings.Contains(out, n) {
					t.Errorf("unexpected %q in:\n%s", n, out)
				}
			}
		})
	}
}

// TestList_WideBackupsColumn pins the BACKUPS cell: the retention, or
// "defaults" while the database keeps the platform defaults (backup: null).
func TestList_WideBackupsColumn(t *testing.T) {
	days := int32(14)
	tests := []struct {
		name   string
		backup *client.DatabaseBackup
		want   string
	}{
		{"a set retention shows in days", &client.DatabaseBackup{Retention: &days, Schedule: client.DatabaseBackupScheduleDaily}, "14 days"},
		{"a database that never set backups shows defaults", nil, "defaults"},
		{"a schedule without a retention leaves the cell empty", &client.DatabaseBackup{Schedule: client.DatabaseBackupScheduleDaily}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			db := running("orders-db")
			db.Backup = tt.backup
			fake.DatabasesByName["orders-db"] = db
			f := factoryWith(t, fake)
			out, _, err := run(f, newListCmd(f), "-o", "wide")
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
			if len(lines) != 2 {
				t.Fatalf("want a header and one row in:\n%s", out)
			}
			col := strings.Index(lines[0], "BACKUPS")
			if col < 0 {
				t.Fatalf("no BACKUPS column in:\n%s", out)
			}
			end := strings.Index(lines[0], "TAGS")
			if end <= col {
				t.Fatalf("no TAGS column after BACKUPS in:\n%s", out)
			}
			got := ""
			if len(lines[1]) > col {
				got = strings.TrimSpace(lines[1][col:end])
			}
			if got != tt.want {
				t.Errorf("BACKUPS = %q; want %q in:\n%s", got, tt.want, out)
			}
		})
	}
}

func TestList_PhaseFilter(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	degraded := running("billing-db")
	degraded.Status.Phase = client.PhaseDegraded
	fake.DatabasesByName["billing-db"] = degraded
	f := factoryWith(t, fake)
	out, _, err := run(f, newListCmd(f), "--phase", "degraded", "-o", "name")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out != "billing-db\n" {
		t.Fatalf("stdout = %q; want only the degraded database", out)
	}

	f = factoryWith(t, fake)
	_, _, err = run(f, newListCmd(f), "--phase", "deleted")
	assertExit(t, err, cli.ExitMisuse)
	if !strings.Contains(hint(err), "valid phases") {
		t.Fatalf("hint = %q; want the valid phases", hint(err))
	}
}

// The operator's VersionEndOfSupport messages while major upgrades are off.
const (
	eosApproachingMove = "PostgreSQL 17 reaches end of support on 8 November 2029 and gets no fixes from then, security fixes included. Move your data to a database on a newer version before then; this one keeps running either way"
	eosReachedMove     = "PostgreSQL 17 reached end of support on 8 November 2029 and gets no more fixes, security fixes included. Move your data to a database on a newer version; this one keeps running as it is"
)

func TestGet(t *testing.T) {
	t.Run("json carries the full resource", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = running("orders-db")
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db", "-o", "json")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		var got client.Database
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if got.Name != "orders-db" || got.Status.CurrentVersion != "18.0" || !got.DeletionProtection {
			t.Fatalf("decoded = %+v", got)
		}
	})
	t.Run("details show version, instances and protection", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = running("orders-db")
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		for _, w := range []string{"18 (running 18.0)", "Instances:", "1/1", "Deletion Protection:"} {
			if !strings.Contains(out, w) {
				t.Errorf("missing %q in:\n%s", w, out)
			}
		}
	})
	t.Run("details show the backup settings and status", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = backedUp(running("orders-db"))
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		for _, w := range []string{
			"Backups:              14 days, DailyThenWeekly\n",
			"Last Backup:          2026-10-16T02:14:07Z (",
			"Restore Window:       2026-10-02T02:14:07Z to 2026-10-16T10:41:33Z\n",
			"Backup Size:          3.2 GiB\n",
		} {
			if !strings.Contains(out, w) {
				t.Errorf("missing %q in:\n%s", w, out)
			}
		}
	})
	t.Run("a database that never set backups shows defaults and has none yet", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = running("orders-db") // backup: null
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if !strings.Contains(out, "Backups:              defaults\n") {
			t.Errorf("want the Backups row to read defaults in:\n%s", out)
		}
		for name, want := range map[string]string{"Backups": "defaults", "Last Backup": "never", "Restore Window": "", "Backup Size": ""} {
			if got, ok := detailValue(out, name); !ok || got != want {
				t.Errorf("%s = %q (found %v); want %q in:\n%s", name, got, ok, want, out)
			}
		}
	})
	t.Run("a schedule without a retention shows the schedule alone", func(t *testing.T) {
		fake := clienttest.New()
		db := running("orders-db")
		db.Backup = &client.DatabaseBackup{Schedule: client.DatabaseBackupScheduleDaily}
		fake.DatabasesByName["orders-db"] = db
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if !strings.Contains(out, "Backups:              Daily\n") {
			t.Errorf("want the schedule alone in:\n%s", out)
		}
	})
	t.Run("json carries the backup keys", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = backedUp(running("orders-db"))
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db", "-o", "json")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		for _, w := range []string{`"backup": {`, `"retention": 14`, `"schedule": "DailyThenWeekly"`, `"lastBackupAt": "2026-10-16T02:14:07Z"`,
			`"recoveryWindow": {`, `"earliest": "2026-10-02T02:14:07Z"`, `"backupSizeBytes": 3435973837`} {
			if !strings.Contains(out, w) {
				t.Errorf("missing %q in:\n%s", w, out)
			}
		}
	})
	t.Run("version support follows the condition", func(t *testing.T) {
		for _, tt := range []struct {
			name, date, status, reason, message string
			want                                string // "" means no Version Support row
		}{
			{"supported", "2030-11-14", "False", "Supported", "PostgreSQL 18 is supported until 14 November 2030", "supported until 2030-11-14"},
			{"approaching shows the operator's message", "2029-11-08", "True", "EndOfSupportApproaching", eosApproachingMove, eosApproachingMove},
			{"reached shows the operator's message", "2029-11-08", "True", "EndOfSupportReached", eosReachedMove, eosReachedMove},
			{"approaching with no message", "2029-11-08", "True", "EndOfSupportApproaching", "", "ends 2029-11-08"},
			{"reached with no message", "2029-11-08", "True", "EndOfSupportReached", "", "ended 2029-11-08"},
			{"no date has no row", "", "Unknown", "EndOfSupportUnknown", "", ""},
		} {
			t.Run(tt.name, func(t *testing.T) {
				fake := clienttest.New()
				db := running("orders-db")
				db.Status.VersionEndOfSupport = tt.date
				db.Status.Conditions = append(db.Status.Conditions,
					client.Condition{Type: client.ConditionVersionEndOfSupport, Status: tt.status, Reason: tt.reason, Message: tt.message})
				fake.DatabasesByName["orders-db"] = db
				f := factoryWith(t, fake)
				out, _, err := run(f, newGetCmd(f), "orders-db")
				if err != nil {
					t.Fatalf("get: %v", err)
				}
				got, ok := detailValue(out, "Version Support")
				if tt.want == "" {
					if ok {
						t.Fatalf("want no Version Support row, got %q in:\n%s", got, out)
					}
					return
				}
				if !ok || got != tt.want {
					t.Fatalf("Version Support = %q (found %v); want %q in:\n%s", got, ok, tt.want, out)
				}
			})
		}
	})
	t.Run("json carries versionEndOfSupport", func(t *testing.T) {
		fake := clienttest.New()
		db := running("orders-db")
		db.Status.VersionEndOfSupport = "2030-11-14"
		fake.DatabasesByName["orders-db"] = db
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), "orders-db", "-o", "json")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		var got struct {
			Status map[string]any `json:"status"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if got.Status["versionEndOfSupport"] != "2030-11-14" {
			t.Fatalf("status.versionEndOfSupport = %v; want 2030-11-14 in:\n%s", got.Status["versionEndOfSupport"], out)
		}
	})
	t.Run("missing database exits 4", func(t *testing.T) {
		f := factoryWith(t, clienttest.New())
		_, _, err := run(f, newGetCmd(f), "ghost")
		assertExit(t, err, cli.ExitNotFound)
	})
}

func TestCommands_DatabasesUnavailableSaysSo(t *testing.T) {
	fake := clienttest.New()
	fake.ListDatabasesErr = &client.APIError{StatusCode: 404, Code: client.DatabaseCodeUnavailable, Message: "databases are not enabled"}
	f := factoryWith(t, fake)
	_, _, err := run(f, newListCmd(f))
	assertExit(t, err, cli.ExitNotFound)
	var ce *cli.Error
	if !errors.As(err, &ce) {
		t.Fatalf("want a *cli.Error, got %T: %v", err, err)
	}
	if err.Error() != "databases are not enabled" {
		t.Fatalf("message = %q; want the API's message alone", err.Error())
	}
	if !strings.Contains(ce.Hint, "existing databases can still be listed, unprotected (--deletion-protection=false) and deleted, and their bindings deleted or narrowed (binding update --remove-namespace); manual backups can still be listed and deleted (kupe database backup delete)") {
		t.Fatalf("hint should name the clean-up that still works: %v", err)
	}
}

func TestCreate_Validation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"cpu is required", []string{"--memory", "1Gi", "--storage", "10Gi"}, "--cpu is required"},
		{"memory is required", []string{"--cpu", "1", "--storage", "10Gi"}, "--memory is required"},
		{"storage is required", []string{"--cpu", "1", "--memory", "1Gi"}, "--storage is required"},
		{"cpu has no unit", []string{"--cpu", "1Gi", "--memory", "1Gi", "--storage", "10Gi"}, "--cpu has an invalid format"},
		{"fractional millicores are refused", []string{"--cpu", "1.5m", "--memory", "1Gi", "--storage", "10Gi"}, "--cpu has an invalid format"},
		{"cpu longer than 20 characters", []string{"--cpu", strings.Repeat("1", 21), "--memory", "1Gi", "--storage", "10Gi"}, "--cpu is longer than 20 characters"},
		{"memory needs a unit", []string{"--cpu", "1", "--memory", "1024", "--storage", "10Gi"}, "--memory must include a unit"},
		{"storage needs a unit", []string{"--cpu", "1", "--memory", "1Gi", "--storage", "10"}, "--storage must include a unit"},
		{"schedule outside the two", []string{"--cpu", "1", "--memory", "1Gi", "--storage", "10Gi", "--backup-schedule", "Weekly"}, "invalid --backup-schedule Weekly"},
		{"schedule spelt as the API spells it", []string{"--cpu", "1", "--memory", "1Gi", "--storage", "10Gi", "--backup-schedule", "daily"}, "invalid --backup-schedule daily"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			f := factoryWith(t, fake)
			// --wait=false: a value that slips past validation must fail
			// the assertions below, not block on a phase the fake never sets.
			_, _, err := run(f, newCreateCmd(f), append([]string{"orders-db", "--wait=false"}, tt.args...)...)
			assertExit(t, err, cli.ExitMisuse)
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v; want %q", err, tt.want)
			}
			assertNoCall(t, fake, "CreateDatabase")
		})
	}
}

func TestCreate_SendsFlags(t *testing.T) {
	base := []string{"orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait=false"}
	days := int32(14)
	tests := []struct {
		name          string
		extra         []string
		wantVersion   string
		wantHA        bool
		wantProtected bool
		wantStderr    string
		wantBackup    *client.DatabaseBackup
	}{
		{"defaults keep protection on and leave the version and backups to the platform", nil, "", false, true, "", nil},
		{"explicit version and HA, with an HA billing note", []string{"--version", "17", "--ha"}, "17", true, true, "two instances", nil},
		{"--no-deletion-protection turns protection off", []string{"--no-deletion-protection"}, "", false, false, "", nil},
		{"both backup flags are sent", []string{"--backup-retention", "14", "--backup-schedule", "DailyThenWeekly"}, "", false, true, "",
			&client.DatabaseBackup{Retention: &days, Schedule: client.DatabaseBackupScheduleDailyThenWeekly}},
		{"a retention alone leaves the schedule to the platform", []string{"--backup-retention", "14"}, "", false, true, "",
			&client.DatabaseBackup{Retention: &days}},
		{"a schedule alone leaves the retention to the platform", []string{"--backup-schedule", "Daily"}, "", false, true, "",
			&client.DatabaseBackup{Schedule: client.DatabaseBackupScheduleDaily}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			f := factoryWith(t, fake)
			out, stderr, err := run(f, newCreateCmd(f), append(base, tt.extra...)...)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			db := fake.DatabasesByName["orders-db"]
			if db == nil {
				t.Fatal("database not created")
			}
			if db.Engine != "postgres" || db.Version != tt.wantVersion || db.HighAvailability != tt.wantHA ||
				db.DeletionProtection != tt.wantProtected || db.Resources.CPU != "500m" {
				t.Fatalf("created = %+v", db)
			}
			if !reflect.DeepEqual(db.Backup, tt.wantBackup) {
				t.Fatalf("backup = %+v; want %+v", db.Backup, tt.wantBackup)
			}
			if tt.wantStderr != "" && !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr missing %q:\n%s", tt.wantStderr, stderr)
			}
			if !strings.Contains(out, "orders-db") {
				t.Errorf("stdout should render the database:\n%s", out)
			}
		})
	}
}

func TestCreate_WaitsForRunning(t *testing.T) {
	fake := clienttest.New()
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		{Name: "orders-db", Status: &client.DatabaseStatus{Phase: client.PhaseProvisioning}},
		running("orders-db"),
	}
	f := factoryWith(t, fake)
	out, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait-timeout", "30s")
	if err != nil {
		t.Fatalf("create --wait: %v", err)
	}
	if !strings.Contains(out, "Running") {
		t.Fatalf("final render should be the Running database:\n%s", out)
	}
}

// TestCreate_DegradedExits1WithGetHint pins that a database reaching
// Degraded during the create wait is the database's failure (exit 1, naming
// the database and its phase, pointing at "kupe database get"), not lost
// contact with kupe-api (exit 7).
func TestCreate_DegradedExits1WithGetHint(t *testing.T) {
	fake := clienttest.New()
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		{Name: "orders-db", Status: &client.DatabaseStatus{Phase: client.PhaseProvisioning}},
		{Name: "orders-db", Status: &client.DatabaseStatus{Phase: client.PhaseDegraded}},
	}
	f := factoryWith(t, fake)
	_, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait-timeout", "5s")
	assertExit(t, err, cli.ExitGeneral)
	if msg := err.Error(); !strings.Contains(msg, `database "orders-db" entered Degraded state`) || strings.Contains(msg, "lost contact") {
		t.Errorf("message = %q; want the Degraded phase, not lost contact", msg)
	}
	if h := hint(err); !strings.Contains(h, "kupe database get orders-db") {
		t.Errorf("hint = %q; want the get command", h)
	}
}

func TestCreate_PausedCreationExits7(t *testing.T) {
	tests := []struct {
		name string
		err  *client.APIError
	}{
		{"creation_paused code", &client.APIError{StatusCode: 400, Code: client.CodeCreationPaused,
			Message: "Database creation is temporarily paused while we expand platform capacity. Please try again later."}},
		{"older server: API wording without a code", &client.APIError{StatusCode: 400,
			Message: "Database creation is temporarily paused while we expand platform capacity. Please try again later."}},
		{"older server: lower-case webhook wording", &client.APIError{StatusCode: 400,
			Message: "database creation is temporarily paused while we expand platform capacity, please try again later"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.CreateDatabaseErr = tt.err
			f := factoryWith(t, fake)
			_, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait=false")
			assertExit(t, err, cli.ExitUnavailable)
			if err.Error() != tt.err.Message {
				t.Fatalf("message = %q; want the API's message alone", err.Error())
			}
		})
	}
}

// TestCreate_NameTooLongExits2WithHint: the platform's refusal of a name
// longer than the tenant may use is a usage error with the next step.
func TestCreate_NameTooLongExits2WithHint(t *testing.T) {
	const message = `database name "orders-db" too long: at most 44 characters for this tenant`
	fake := clienttest.New()
	fake.CreateDatabaseErr = &client.APIError{StatusCode: 400, Code: "DATABASE_NAME_TOO_LONG", Field: "metadata.name", Message: message}
	f := factoryWith(t, fake)
	_, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait=false")
	assertExit(t, err, cli.ExitMisuse)
	if err.Error() != message {
		t.Fatalf("message = %q; want the API's message alone", err.Error())
	}
	if h := hint(err); !strings.Contains(h, "at most 44 characters") {
		t.Errorf("hint = %q; want the name limit", h)
	}
}

func TestCreate_ConflictExits5(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	f := factoryWith(t, fake)
	_, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "500m", "--memory", "1Gi", "--storage", "10Gi", "--wait=false")
	assertExit(t, err, cli.ExitConflict)
}

func TestUpdate_PatchesOnlyPassedFlags(t *testing.T) {
	days := func(n int32) *int32 { return &n }
	stored := func(db *client.Database) {
		db.Backup = &client.DatabaseBackup{Retention: days(14), Schedule: client.DatabaseBackupScheduleDailyThenWeekly}
	}
	tests := []struct {
		name   string
		before func(*client.Database)
		args   []string
		check  func(*client.Database) bool
	}{
		{"storage alone keeps cpu and memory", nil, []string{"--storage", "20Gi"}, func(db *client.Database) bool {
			return db.Resources.Storage == "20Gi" && db.Resources.CPU == "500m" && db.Resources.Memory == "1Gi" && !db.HighAvailability
		}},
		{"--ha turns high availability on", nil, []string{"--ha"}, func(db *client.Database) bool { return db.HighAvailability && db.DeletionProtection }},
		{"--deletion-protection=false turns protection off", nil, []string{"--deletion-protection=false"}, func(db *client.Database) bool {
			return !db.DeletionProtection && !db.HighAvailability
		}},
		{"a retention alone keeps the schedule", stored, []string{"--backup-retention", "21"}, func(db *client.Database) bool {
			return reflect.DeepEqual(db.Backup, &client.DatabaseBackup{Retention: days(21), Schedule: client.DatabaseBackupScheduleDailyThenWeekly}) &&
				db.DeletionProtection && db.Resources.Storage == "10Gi"
		}},
		{"a schedule alone keeps the retention", stored, []string{"--backup-schedule", "Daily"}, func(db *client.Database) bool {
			return reflect.DeepEqual(db.Backup, &client.DatabaseBackup{Retention: days(14), Schedule: client.DatabaseBackupScheduleDaily})
		}},
		{"backup flags on a database that never set them", nil, []string{"--backup-retention", "7", "--backup-schedule", "Daily"}, func(db *client.Database) bool {
			return reflect.DeepEqual(db.Backup, &client.DatabaseBackup{Retention: days(7), Schedule: client.DatabaseBackupScheduleDaily})
		}},
		{"other flags leave the backup settings alone", stored, []string{"--ha"}, func(db *client.Database) bool {
			return db.HighAvailability &&
				reflect.DeepEqual(db.Backup, &client.DatabaseBackup{Retention: days(14), Schedule: client.DatabaseBackupScheduleDailyThenWeekly})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			db := running("orders-db")
			if tt.before != nil {
				tt.before(db)
			}
			fake.DatabasesByName["orders-db"] = db
			f := factoryWith(t, fake)
			if _, _, err := run(f, newUpdateCmd(f), append([]string{"orders-db", "--wait=false"}, tt.args...)...); err != nil {
				t.Fatalf("update: %v", err)
			}
			if db := fake.DatabasesByName["orders-db"]; !tt.check(db) {
				t.Fatalf("after update: %+v resources %+v backup %+v", db, db.Resources, db.Backup)
			}
		})
	}
}

func TestUpdate_WaitsUntilTheChangeIsInEffect(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 2, true)
	// The read-modify-write GET, then the polls: applied but rolling, then
	// every instance on the new spec.
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		applying("orders-db", 2, 2, true),
		applying("orders-db", 3, 3, false),
		applying("orders-db", 3, 3, true),
	}
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--cpu", "1", "--wait-timeout", "20s"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 3 {
		t.Fatalf("GETs = %d; want the RMW read and two polls", polls)
	}
}

// The first poll after a PATCH is the realistic stale answer: Ready True
// from before the change, at the old observedGeneration. It must not end
// the wait.
func TestUpdate_AStaleReadyBeforeTheOperatorSeesTheChangeIsNotTheEnd(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 2, true)
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		applying("orders-db", 2, 2, true), // the read-modify-write GET
		applying("orders-db", 3, 2, true),
		applying("orders-db", 3, 3, true),
	}
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--cpu", "1", "--wait-timeout", "20s"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 3 {
		t.Fatalf("GETs = %d; want the RMW read, the stale poll and the applied one", polls)
	}
}

func TestUpdate_WaitFalseReturnsOnceAccepted(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 2, false)
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--cpu", "1", "--wait=false"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 1 {
		t.Fatalf("GETs = %d; want only the RMW read", polls)
	}
}

// TestUpdate_DeletionProtectionAloneIsNotWaitedOn pins that turning
// protection off on a database that will never be Ready (stuck
// provisioning) returns at once, so the delete that follows is not held.
func TestUpdate_DeletionProtectionAloneIsNotWaitedOn(t *testing.T) {
	fake := clienttest.New()
	stuck := applying("orders-db", 3, 2, false)
	stuck.Status.Phase = client.PhaseProvisioning
	fake.DatabasesByName["orders-db"] = stuck
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--deletion-protection=false", "--wait-timeout", "300ms"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 1 {
		t.Fatalf("GETs = %d; want only the RMW read", polls)
	}
	if fake.DatabasesByName["orders-db"].DeletionProtection {
		t.Fatal("deletion protection should be off")
	}
}

// TestUpdate_BackupChangeIsWaitedOn pins that a backup change alone is
// waited on like a resize: the operator applies it to the database's backup
// objects, so the command returns once the platform has applied it.
func TestUpdate_BackupChangeIsWaitedOn(t *testing.T) {
	for _, flag := range [][]string{{"--backup-retention", "14"}, {"--backup-schedule", "DailyThenWeekly"}} {
		t.Run(flag[0], func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 2, true)
			fake.GetDatabaseSeq["orders-db"] = []*client.Database{
				applying("orders-db", 2, 2, true), // the read-modify-write GET
				applying("orders-db", 3, 2, true), // not yet applied
				applying("orders-db", 3, 3, true),
			}
			f := factoryWith(t, fake)
			if _, _, err := run(f, newUpdateCmd(f), append([]string{"orders-db", "--wait-timeout", "20s"}, flag...)...); err != nil {
				t.Fatalf("update: %v", err)
			}
			if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 3 {
				t.Fatalf("GETs = %d; want the RMW read and two polls", polls)
			}
		})
	}
}

// TestUpdate_BackupChangeRefusedByThePlatform: with databases off a backup
// change is refused like any other change (404, PD-33's hint); with
// backups not offered it exits 7 with the API's message.
func TestUpdate_BackupChangeRefusedByThePlatform(t *testing.T) {
	tests := []struct {
		name     string
		err      *client.APIError
		wantExit int
		wantHint string
	}{
		{"databases off", &client.APIError{StatusCode: 404, Code: client.DatabaseCodeUnavailable,
			Message: "databases are not available on this platform"}, cli.ExitNotFound, "existing databases can still be listed"},
		{"backups not offered", &client.APIError{StatusCode: 400, Code: client.DatabaseCodeBackupsUnavailable,
			Field: "spec.backup", Message: "backups are not available on this platform"}, cli.ExitUnavailable,
			"manual backups can still be listed and deleted"},
		{"retention outside the range", &client.APIError{StatusCode: 400, Code: "DATABASE_BACKUP_RETENTION_OUT_OF_RANGE",
			Field: "spec.backup.retention", Message: "backup.retention must be between 7 and 35 days"}, cli.ExitMisuse, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.UpdateDatabaseErr = tt.err
			f := factoryWith(t, fake)
			_, _, err := run(f, newUpdateCmd(f), "orders-db", "--backup-retention", "36")
			assertExit(t, err, tt.wantExit)
			if err.Error() != tt.err.Message {
				t.Fatalf("message = %q; want the API's message alone", err.Error())
			}
			if h := hint(err); (tt.wantHint == "") != (h == "") || !strings.Contains(h, tt.wantHint) {
				t.Fatalf("hint = %q; want %q", h, tt.wantHint)
			}
		})
	}
}

func TestUpdate_WaitTimesOutWhileStillRolling(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 3, false)
	f := factoryWith(t, fake)
	_, _, err := run(f, newUpdateCmd(f), "orders-db", "--cpu", "1", "--wait-timeout", "300ms")
	assertExit(t, err, cli.ExitTimeout)
	if !strings.Contains(hint(err), "kupe database get orders-db") {
		t.Fatalf("hint = %q; want the get command", hint(err))
	}
}

func TestUpdate_Refusals(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no flags is misuse", []string{"orders-db"}, cli.ExitMisuse},
		{"malformed memory is misuse", []string{"orders-db", "--memory", "2"}, cli.ExitMisuse},
		{"missing database exits 4", []string{"ghost", "--ha"}, cli.ExitNotFound},
		{"a schedule outside the two is misuse", []string{"orders-db", "--backup-schedule", "Weekly"}, cli.ExitMisuse},
		{"a bad schedule beside a valid flag is misuse", []string{"orders-db", "--ha", "--backup-schedule", "dailythenweekly"}, cli.ExitMisuse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			f := factoryWith(t, fake)
			_, _, err := run(f, newUpdateCmd(f), tt.args...)
			assertExit(t, err, tt.want)
		})
	}
}

func TestUpdate_ShowsAPIFieldReasons(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	fake.UpdateDatabaseErr = &client.APIError{StatusCode: 400,
		Message: `invalid database "orders-db": spec.resources.storage: storage can only grow`}
	f := factoryWith(t, fake)
	_, _, err := run(f, newUpdateCmd(f), "orders-db", "--storage", "5Gi")
	assertExit(t, err, cli.ExitMisuse)
	if !strings.Contains(err.Error(), "spec.resources.storage: storage can only grow") {
		t.Fatalf("field reason should be shown: %v", err)
	}
}

func TestUpdate_StorageShrinkIsMisuseWithAHint(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	fake.UpdateDatabaseErr = &client.APIError{StatusCode: 400, Code: client.DatabaseCodeStorageShrinkUnsupported,
		Message: "storage can only grow: 5Gi is smaller than the current 10Gi"}
	f := factoryWith(t, fake)
	_, _, err := run(f, newUpdateCmd(f), "orders-db", "--storage", "5Gi")
	assertExit(t, err, cli.ExitMisuse)
	if err.Error() != "storage can only grow: 5Gi is smaller than the current 10Gi" {
		t.Fatalf("message = %q; want the API's message alone", err.Error())
	}
	if !strings.Contains(hint(err), "kupe db get orders-db") {
		t.Fatalf("hint = %q; want the get command", hint(err))
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		protected bool
		args      []string
		answer    string // non-empty → interactive with this stdin
		deleteErr error
		wantExit  int
		wantGone  bool
		wantHint  string
	}{
		{"--yes deletes an unprotected database", false, []string{"--yes", "--wait=false"}, "", nil, cli.ExitOK, true, ""},
		{"typing the name confirms", false, []string{"--wait=false"}, "orders-db\n", nil, cli.ExitOK, true, ""},
		{"typing yes is not enough", false, nil, "yes\n", nil, cli.ExitMisuse, false, ""},
		{"non-interactive without --yes is refused", false, nil, "", nil, cli.ExitMisuse, false, ""},
		{"deletion protection exits 5 with the update hint", true, []string{"--yes"}, "", nil, cli.ExitConflict, false,
			"kupe db update orders-db --deletion-protection=false"},
		{"a concurrent change exits 5 and suggests a retry", false, []string{"--yes"}, "",
			&client.APIError{StatusCode: 409, Message: "the object has been modified"}, cli.ExitConflict, false, "retry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			db := running("orders-db")
			db.DeletionProtection = tt.protected
			fake.DatabasesByName["orders-db"] = db
			fake.DeleteDatabaseErr = tt.deleteErr
			f := factoryWith(t, fake)
			if tt.answer != "" {
				interactive(f, tt.answer)
			}
			out, _, err := run(f, newDeleteCmd(f), append([]string{"orders-db"}, tt.args...)...)
			assertExit(t, err, tt.wantExit)
			if _, still := fake.DatabasesByName["orders-db"]; still == tt.wantGone {
				t.Fatalf("database present=%v; want gone=%v", still, tt.wantGone)
			}
			if tt.wantGone && out != "database/orders-db delete requested\n" {
				t.Fatalf("stdout = %q", out)
			}
			if tt.wantHint != "" && !strings.Contains(hint(err), tt.wantHint) {
				t.Fatalf("hint = %q; want containing %q", hint(err), tt.wantHint)
			}
		})
	}
}

func TestDelete_WaitsUntilGone(t *testing.T) {
	fake := clienttest.New()
	db := running("orders-db")
	db.DeletionProtection = false
	fake.DatabasesByName["orders-db"] = db
	terminating := running("orders-db")
	terminating.Status.Phase = client.PhaseTerminating
	// Terminating while its bindings are withdrawn, then gone.
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{terminating, nil}
	f := factoryWith(t, fake)
	out, _, err := run(f, newDeleteCmd(f), "orders-db", "--yes", "--wait-timeout", "20s")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if out != "" {
		t.Fatalf("stdout = %q; want nothing (the renderer reports the deletion)", out)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 2 {
		t.Fatalf("GETs = %d; want two polls", polls)
	}
}

func TestDelete_WaitTimeoutSaysItIsStillDeleting(t *testing.T) {
	fake := clienttest.New()
	db := running("orders-db")
	db.DeletionProtection = false
	fake.DatabasesByName["orders-db"] = db
	terminating := running("orders-db")
	terminating.Status.Phase = client.PhaseTerminating
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{terminating}
	f := factoryWith(t, fake)
	_, _, err := run(f, newDeleteCmd(f), "orders-db", "--yes", "--wait-timeout", "300ms")
	assertExit(t, err, cli.ExitTimeout)
	if !strings.Contains(hint(err), "kupe database wait orders-db --for=Deleted") {
		t.Fatalf("hint = %q; want the resume command", hint(err))
	}
}

func TestDelete_StatesRetentionVerbatimInHelpAndWarning(t *testing.T) {
	const notice = "Deleting a database removes it and its automatic backups immediately, and they cannot be restored. Manual backups stay until you delete them."
	fake := clienttest.New()
	db := running("orders-db")
	db.DeletionProtection = false
	fake.DatabasesByName["orders-db"] = db
	f := factoryWith(t, fake)
	interactive(f, "orders-db\n")
	cmd := newDeleteCmd(f)
	if !strings.Contains(cmd.Long, notice) {
		t.Errorf("help is missing the retention notice:\n%s", cmd.Long)
	}
	_, stderr, err := run(f, cmd, "orders-db")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if !strings.Contains(stderr, notice) {
		t.Errorf("warning is missing the retention notice:\n%s", stderr)
	}
	// The v1 wording promised a support-assisted recovery; nothing
	// replaces it (D-9).
	for _, gone := range []string{"support-assisted", "kept for 7 days", "self-service restore"} {
		if strings.Contains(cmd.Long, gone) || strings.Contains(stderr, gone) {
			t.Errorf("help or warning still says %q", gone)
		}
	}
}

func TestRotateCredentials(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		answer    string
		rotateErr error
		wantExit  int
		wantCall  string
	}{
		{"--yes rotates the readwrite role", []string{"--role", "readwrite", "--yes", "--wait=false"}, "", nil, cli.ExitOK, "RotateDatabaseCredentials:orders-db:readwrite"},
		{"--yes rotates the readonly role", []string{"--role", "readonly", "--yes", "--wait=false"}, "", nil, cli.ExitOK, "RotateDatabaseCredentials:orders-db:readonly"},
		{"typing yes confirms the owner role", []string{"--role", "owner", "--wait=false"}, "yes\n", nil, cli.ExitOK, "RotateDatabaseCredentials:orders-db:owner"},
		{"role is required", []string{"--yes"}, "", nil, cli.ExitMisuse, ""},
		{"unknown role is misuse", []string{"--role", "admin", "--yes"}, "", nil, cli.ExitMisuse, ""},
		{"app is not a role", []string{"--role", "app", "--yes"}, "", nil, cli.ExitMisuse, ""},
		{"non-interactive without --yes is refused", []string{"--role", "readwrite"}, "", nil, cli.ExitMisuse, ""},
		{"a database being deleted exits 5", []string{"--role", "readwrite", "--yes"}, "",
			&client.APIError{StatusCode: 409, Message: "database is being deleted"}, cli.ExitConflict, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.RotateCredentialsErr = tt.rotateErr
			f := factoryWith(t, fake)
			if tt.answer != "" {
				interactive(f, tt.answer)
			}
			out, stderr, err := run(f, newRotateCredentialsCmd(f), append([]string{"orders-db"}, tt.args...)...)
			assertExit(t, err, tt.wantExit)
			if tt.wantCall == "" {
				if tt.rotateErr == nil {
					assertNoCall(t, fake, "RotateDatabaseCredentials")
				}
				return
			}
			if fake.Calls[len(fake.Calls)-1] != tt.wantCall {
				t.Fatalf("calls = %v; want last %q", fake.Calls, tt.wantCall)
			}
			if !strings.Contains(stderr, "must restart") {
				t.Errorf("stderr should warn that applications must restart:\n%s", stderr)
			}
			if !strings.Contains(out, "rotation requested") {
				t.Errorf("stdout = %q", out)
			}
		})
	}
}

// rotationsOf is a database reporting exactly the roles in states.
func rotationsOf(states client.DatabaseRotations) *client.Database {
	db := running("orders-db")
	db.Status.Rotations = states
	return db
}

// rotations is a database reporting all three roles: readwrite and owner
// as given, readonly never rotated.
func rotations(readwrite, owner client.RotationStatus) *client.Database {
	db := running("orders-db")
	db.Status.Rotations = client.DatabaseRotations{
		client.DatabaseRoleOwner: owner, client.DatabaseRoleReadWrite: readwrite, client.DatabaseRoleReadOnly: {},
	}
	return db
}

func TestRotateCredentials_Wait(t *testing.T) {
	// The fake acknowledges every rotation with this token.
	const token = "2026-10-09T12:00:00Z"
	const earlier = "2026-10-01T08:00:00Z"
	settled := client.RotationStatus{RequestedAt: earlier, AppliedAt: earlier}
	pending := client.RotationStatus{RequestedAt: token, AppliedAt: earlier, Pending: true}
	applied := client.RotationStatus{RequestedAt: token, AppliedAt: token}
	terminating := rotations(pending, settled)
	terminating.Status.Phase = client.PhaseTerminating
	no, yes := false, true
	undelivered := client.RotationStatus{RequestedAt: token, AppliedAt: token, Delivered: &no}
	delivered := client.RotationStatus{RequestedAt: token, AppliedAt: token, Delivered: &yes}
	const newer = "2026-10-09T12:05:00Z"
	newerPending := client.RotationStatus{RequestedAt: newer, AppliedAt: token, Pending: true}
	newerDelivered := client.RotationStatus{RequestedAt: newer, AppliedAt: newer, Delivered: &yes}

	tests := []struct {
		name       string
		args       []string
		seq        []*client.Database
		wantExit   int
		wantStdout string // substring
		wantStderr string // substring
		wantHint   string // substring
	}{
		{"waits until the readwrite rotation is applied", []string{"--role", "readwrite"},
			[]*client.Database{rotations(pending, settled), rotations(applied, settled)},
			cli.ExitOK, "database/orders-db readwrite credentials rotated\n", "", ""},
		{"the owner role reads the owner rotation", []string{"--role", "owner"},
			[]*client.Database{rotations(applied, pending), rotations(applied, applied)},
			cli.ExitOK, "database/orders-db owner credentials rotated\n", "", ""},
		{"the readonly role reads the readonly rotation, not readwrite's", []string{"--role", "readonly"},
			[]*client.Database{
				rotationsOf(client.DatabaseRotations{"owner": settled, "readwrite": applied, "readonly": pending}),
				rotationsOf(client.DatabaseRotations{"owner": settled, "readwrite": applied, "readonly": delivered}),
			},
			cli.ExitOK, "database/orders-db readonly credentials rotated\n", "", ""},
		{"a pending readonly rotation keeps waiting while readwrite is applied", []string{"--role", "readonly", "--wait-timeout", "300ms"},
			[]*client.Database{rotationsOf(client.DatabaseRotations{"owner": settled, "readwrite": applied, "readonly": pending})},
			cli.ExitTimeout, "", "", "status.rotations.readonly"},
		{"-o json reports the token applied", []string{"--role", "readwrite", "-o", "json"},
			[]*client.Database{rotations(applied, settled)},
			cli.ExitOK, `"appliedAt": "` + token + `"`, "", ""},
		{"an older kupe-api without rotation status is not waited on", []string{"--role", "readwrite"},
			[]*client.Database{running("orders-db")},
			cli.ExitOK, "database/orders-db readwrite credentials rotation requested\n", "does not report readwrite rotation progress", ""},
		{"a rotation never applied times out, saying the old password still works", []string{"--role", "readwrite", "--wait-timeout", "300ms"},
			[]*client.Database{rotations(pending, settled)},
			cli.ExitTimeout, "", "", "status.rotations.readwrite"},
		{"a database being deleted ends the wait", []string{"--role", "readwrite"},
			[]*client.Database{terminating},
			cli.ExitGeneral, "", "", "kupe database get orders-db"},
		{"an applied rotation waits until every binding has the new password", []string{"--role", "readwrite"},
			[]*client.Database{rotations(undelivered, settled), rotations(delivered, settled)},
			cli.ExitOK, "database/orders-db readwrite credentials rotated\n", "", ""},
		{"a rotation applied but never delivered times out", []string{"--role", "readwrite", "--wait-timeout", "300ms"},
			[]*client.Database{rotations(undelivered, settled)},
			cli.ExitTimeout, "", "", "delivered is true"},
		{"a newer rotation is followed to the end", []string{"--role", "readwrite"},
			[]*client.Database{rotations(newerPending, settled), rotations(newerDelivered, settled)},
			cli.ExitOK, "database/orders-db readwrite credentials rotated\n", "A newer readwrite rotation (" + newer + ") replaced this one", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.GetDatabaseSeq["orders-db"] = tt.seq
			f := factoryWith(t, fake)
			out, stderr, err := run(f, newRotateCredentialsCmd(f), append([]string{"orders-db", "--yes", "--wait-timeout", "20s"}, tt.args...)...)
			assertExit(t, err, tt.wantExit)
			if !strings.Contains(out, tt.wantStdout) {
				t.Errorf("stdout = %q; want %q", out, tt.wantStdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr = %q; want %q", stderr, tt.wantStderr)
			}
			if strings.Contains(stderr, "rotation progress yet") && strings.Contains(stderr, "credentials rotated") {
				t.Errorf("a rotation that was not waited on must not be reported as rotated: %q", stderr)
			}
			if !strings.Contains(hint(err), tt.wantHint) {
				t.Errorf("hint = %q; want %q", hint(err), tt.wantHint)
			}
		})
	}
}

// A kupe-api that reports rotations but not the role asked for (one that
// predates it) is not waited on: the role's zero value is not a rotation in
// progress.
func TestRotateCredentials_WaitServerWithoutTheRole(t *testing.T) {
	for _, role := range []string{client.DatabaseRoleReadWrite, client.DatabaseRoleReadOnly} {
		t.Run(role, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.GetDatabaseSeq["orders-db"] = []*client.Database{
				rotationsOf(client.DatabaseRotations{"owner": {RequestedAt: "2026-10-01T08:00:00Z", AppliedAt: "2026-10-01T08:00:00Z"}}),
			}
			f := factoryWith(t, fake)
			out, stderr, err := run(f, newRotateCredentialsCmd(f), "orders-db", "--yes", "--role", role, "--wait-timeout", "20s")
			assertExit(t, err, cli.ExitOK)
			if out != "database/orders-db "+role+" credentials rotation requested\n" {
				t.Errorf("stdout = %q", out)
			}
			want := "kupe-api does not report " + role + " rotation progress yet, so the command cannot wait for it; the rotation was requested."
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q; want %q", stderr, want)
			}
			if n := countCalls(fake, "GetDatabase:orders-db"); n != 1 {
				t.Errorf("GetDatabase calls = %d; want 1 (no polling)", n)
			}
		})
	}
}

// TestValidateRole_TheThreeRoles pins the roles binding add and
// rotate-credentials accept, and that every other value, the old role name
// included, gets the same refusal before any request.
func TestValidateRole_TheThreeRoles(t *testing.T) {
	const wantHint = "use --role owner (schema changes), --role readwrite (read and write data) or --role readonly (read data)"
	for _, role := range []string{"owner", "readwrite", "readonly"} {
		if err := validateRole(role); err != nil {
			t.Errorf("validateRole(%q) = %v; want nil", role, err)
		}
	}
	for _, role := range []string{"app", "", "admin", "Readwrite", "read-only"} {
		wantErr := "invalid --role " + role
		if role == "" {
			wantErr = "--role is required"
		}
		commands := map[string]func(*cli.Factory) *cobra.Command{

			"rotate-credentials": newRotateCredentialsCmd,
		}
		for name, newCmd := range commands {
			t.Run(name+"/"+role, func(t *testing.T) {
				fake := clienttest.New()
				fake.DatabasesByName["orders-db"] = running("orders-db")
				f := factoryWith(t, fake)
				args := []string{"orders-db", "--role", role, "--yes"}
				if name == "binding add" {
					args = []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", role}
				}
				_, _, err := run(f, newCmd(f), args...)
				assertExit(t, err, cli.ExitMisuse)
				var e *cli.Error
				if !errors.As(err, &e) || e.Msg != wantErr || e.Hint != wantHint {
					t.Fatalf("err = %#v; want message %q and hint %q", err, wantErr, wantHint)
				}
				if len(fake.Calls) != 0 {
					t.Fatalf("calls = %v; want none", fake.Calls)
				}
			})
		}
	}
}

// A 503 on the first read (kupe-api restarting) is ridden out like any
// other transient failure during the wait, not reported as a failed rotation.
func TestRotateCredentials_WaitRidesOutATransientFirstRead(t *testing.T) {
	const token = "2026-10-09T12:00:00Z"
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	fake.GetDatabaseErrOnce = &client.APIError{StatusCode: 503, Message: "service unavailable"}
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{rotations(client.RotationStatus{RequestedAt: token, AppliedAt: token}, client.RotationStatus{})}
	f := factoryWith(t, fake)
	out, _, err := run(f, newRotateCredentialsCmd(f), "orders-db", "--yes", "--role", "readwrite", "--wait-timeout", "20s")
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if out != "database/orders-db readwrite credentials rotated\n" {
		t.Fatalf("stdout = %q", out)
	}
}

// No command resumes a rotation wait, so a failed wait never suggests one.
func TestRotateCredentials_WaitHintNeverSuggestsDatabaseWait(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		rotations(client.RotationStatus{RequestedAt: "2026-10-09T12:00:00Z", Pending: true}, client.RotationStatus{}), nil}
	f := factoryWith(t, fake)
	_, _, err := run(f, newRotateCredentialsCmd(f), "orders-db", "--yes", "--role", "readwrite", "--wait-timeout", "20s")
	assertExit(t, err, cli.ExitNotFound)
	if strings.Contains(hint(err), "kupe database wait") || !strings.Contains(hint(err), "status.rotations.readwrite") {
		t.Fatalf("err = %v hint = %q; want the rotation status, never kupe database wait", err, hint(err))
	}
}

func TestRotateCredentials_WaitFalseJSON(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	f := factoryWith(t, fake)
	out, _, err := run(f, newRotateCredentialsCmd(f), "orders-db", "--role", "readwrite", "--yes", "--wait=false", "-o", "json")
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
	if got["requestedAt"] != "2026-10-09T12:00:00Z" || got["pending"] != true || got["role"] != "readwrite" {
		t.Fatalf("rotation = %+v", got)
	}
	if _, ok := got["appliedAt"]; ok {
		t.Fatalf("appliedAt should be absent before a wait: %+v", got)
	}
	assertNoCall(t, fake, "GetDatabase")
}

func TestWait(t *testing.T) {
	tests := []struct {
		name    string
		seed    bool
		forFlag string
		wantOut string
	}{
		{"running database", true, "running", "database/orders-db running\n"},
		{"missing database counts as deleted", false, "deleted", "database/orders-db deleted\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			if tt.seed {
				fake.DatabasesByName["orders-db"] = running("orders-db")
			}
			f := factoryWith(t, fake)
			out, _, err := run(f, newWaitCmd(f), "orders-db", "--for", tt.forFlag, "--timeout", "5s")
			if err != nil {
				t.Fatalf("wait: %v", err)
			}
			if out != tt.wantOut {
				t.Fatalf("stdout = %q; want %q", out, tt.wantOut)
			}
		})
	}
}

func TestWait_ForDeletedWhenDatabasesUnavailableIsAnError(t *testing.T) {
	fake := clienttest.New()
	fake.GetDatabaseErr = &client.APIError{StatusCode: 404, Code: client.DatabaseCodeUnavailable, Message: "managed databases are not available on this platform"}
	f := factoryWith(t, fake)
	out, _, err := run(f, newWaitCmd(f), "orders-db", "--for", "deleted", "--timeout", "5s")
	assertExit(t, err, cli.ExitNotFound)
	if out != "" {
		t.Fatalf("must not report the database deleted: %q", out)
	}
	if !strings.Contains(hint(err), "this is a platform setting, not an outage") {
		t.Fatalf("hint = %q; want the wait's error translated", hint(err))
	}
}

func TestBindingAdd(t *testing.T) {
	elevenNamespaces := []string{"orders-db", "--cluster", "prod", "--role", "readwrite"}
	for i := range 11 {
		elevenNamespaces = append(elevenNamespaces, "--namespace", fmt.Sprintf("ns%d", i))
	}
	tests := []struct {
		name           string
		args           []string
		wantExit       int
		wantName       string
		wantSecret     string
		wantNamespaces []string
		wantErr        string // substring
	}{
		{"defaults the name from database, cluster and role", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", "readwrite"},
			cli.ExitOK, "orders-db-prod-readwrite", "", []string{"api"}, ""},
		{"the readonly role", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", "readonly"},
			cli.ExitOK, "orders-db-prod-readonly", "", []string{"api"}, ""},
		{"--namespace repeats, in the order given", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--namespace", "jobs", "--role", "readwrite"},
			cli.ExitOK, "orders-db-prod-readwrite", "", []string{"api", "jobs"}, ""},
		{"ten namespaces are allowed", append([]string{"orders-db", "--cluster", "prod", "--role", "readwrite"}, elevenNamespaces[7:]...),
			cli.ExitOK, "orders-db-prod-readwrite", "", []string{"ns1", "ns2", "ns3", "ns4", "ns5", "ns6", "ns7", "ns8", "ns9", "ns10"}, ""},
		{"eleven namespaces are refused", elevenNamespaces, cli.ExitMisuse, "", "", nil, "a binding can list at most 10 namespaces; 11 given"},
		{"explicit name and secret name", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", "owner", "--name", "migrate", "--secret-name", "pg-owner"},
			cli.ExitOK, "migrate", "pg-owner", []string{"api"}, ""},
		{"a default name over 63 characters asks for --name", []string{"orders-db", "--cluster", strings.Repeat("c", 50), "--namespace", "api", "--role", "readwrite"},
			cli.ExitMisuse, "", "", nil, "is longer than 63 characters"},
		// orders-db-<49 c>-app would be exactly 63 characters; the
		// readwrite name is longer, so it must ask for --name.
		{"a cluster name that fit with app is too long with readwrite", []string{"orders-db", "--cluster", strings.Repeat("c", 49), "--namespace", "api", "--role", "readwrite"},
			cli.ExitMisuse, "", "", nil, `default binding name "orders-db-` + strings.Repeat("c", 49) + `-readwrite" is longer than 63 characters`},
		{"the default name leaves the namespaces out and may be exactly 63 characters", []string{"orders-db", "--cluster", strings.Repeat("c", 43), "--namespace", strings.Repeat("n", 40), "--role", "readwrite"},
			cli.ExitOK, "orders-db-" + strings.Repeat("c", 43) + "-readwrite", "", []string{strings.Repeat("n", 40)}, ""},
		{"cluster is required", []string{"orders-db", "--namespace", "api", "--role", "readwrite"}, cli.ExitMisuse, "", "", nil, "--cluster and --namespace are required"},
		{"namespace is required", []string{"orders-db", "--cluster", "prod", "--role", "readwrite"}, cli.ExitMisuse, "", "", nil, "--cluster and --namespace are required"},
		{"declared role must be lowercase", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", "Admin"}, cli.ExitMisuse, "", "", nil, "invalid --role Admin"},
		{"declared role cannot contain hyphens", []string{"orders-db", "--cluster", "prod", "--namespace", "api", "--role", "app-user"}, cli.ExitMisuse, "", "", nil, "invalid --role"},
		{"missing database exits 4", []string{"ghost", "--cluster", "prod", "--namespace", "api", "--role", "readwrite"}, cli.ExitNotFound, "", "", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			f := factoryWith(t, fake)
			// --wait=false: these cases check the request; TestBindingAdd_Wait
			// covers the wait. The short timeout bounds the test if
			// --wait=false were ignored.
			_, _, err := run(f, newBindingAddCmd(f), append(tt.args, "--wait=false", "--wait-timeout", "50ms")...)
			assertExit(t, err, tt.wantExit)
			if tt.wantExit == cli.ExitMisuse {
				assertNoCall(t, fake, "CreateDatabaseBinding")
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("err = %v; want %q", err, tt.wantErr)
			}
			if tt.wantName == "" {
				return
			}
			b := fake.DatabaseBindings[tt.wantName]
			if b == nil {
				t.Fatalf("binding %q not created; have %v", tt.wantName, fake.DatabaseBindings)
			}
			if b.Database != "orders-db" || !slices.Equal(b.Namespaces, tt.wantNamespaces) || b.SecretName != tt.wantSecret {
				t.Fatalf("binding = %+v", b)
			}
		})
	}
}

// boundAs is the binding `binding add orders-db --cluster prod --namespace
// api --namespace jobs --role readwrite` creates, as the API reports it:
// phase at the top, and each namespace's status.
func boundAs(phase, message string, namespaces []client.DatabaseBindingNamespaceStatus, conditions ...client.Condition) *client.DatabaseBinding {
	return &client.DatabaseBinding{
		Name: "orders-db-prod-readwrite", Database: "orders-db", Cluster: "prod", Namespaces: []string{"api", "jobs"}, Role: "readwrite",
		Status: &client.DatabaseBindingStatus{
			Phase: phase, SecretName: "orders-db-readwrite", Message: message, Namespaces: namespaces, Conditions: conditions,
		},
	}
}

// nsStatus is one namespace's status in phase.
func nsStatus(name, phase, message string) client.DatabaseBindingNamespaceStatus {
	st := client.DatabaseBindingNamespaceStatus{Name: name, Phase: phase, Message: message}
	if phase == client.PhaseReady {
		st.Host = "orders-db." + name + ".svc.cluster.local"
	}
	return st
}

func TestBindingAdd_Wait(t *testing.T) {
	const conflictMessage = "the namespace already has a Service or Secret of the binding's name that the platform " +
		"did not create; remove it, or bind with another secretName"
	conflict := []client.Condition{
		{Type: "Ready", Status: "False", Reason: "SyncConflict", Message: conflictMessage},
		{Type: "Conflict", Status: "True", Reason: "SyncConflict", Message: conflictMessage},
	}
	bothReady := []client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", ""), nsStatus("jobs", "Ready", "")}
	check := "kupe database binding get orders-db orders-db-prod-readwrite"
	tests := []struct {
		name     string
		seq      []*client.DatabaseBinding
		args     []string
		wantExit int
		wantGets int
		wantOut  []string
		wantErr  []string
		wantHint []string
		noHint   string
	}{
		{
			name: "ready renders the bound binding with a row per namespace",
			seq:  []*client.DatabaseBinding{boundAs("Ready", "the database is available in every listed namespace", bothReady)},
			args: []string{"--wait-timeout", "5s"}, wantExit: cli.ExitOK, wantGets: 1,
			wantOut: []string{"Phase:", "Ready", "orders-db.api.svc.cluster.local", "orders-db.jobs.svc.cluster.local"},
		},
		{
			name: "a Ready before the platform reports the namespaces is not the end",
			seq: []*client.DatabaseBinding{
				boundAs("Ready", "", nil),
				boundAs("Ready", "", []client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", "")}),
				boundAs("Ready", "the database is available in every listed namespace", bothReady),
			},
			args: []string{"--wait-timeout", "20s"}, wantExit: cli.ExitOK, wantGets: 3, wantOut: []string{"orders-db.jobs.svc.cluster.local"},
		},
		{
			name: "a name conflict in one namespace fails at once and names that namespace",
			seq: []*client.DatabaseBinding{boundAs("Failed", conflictMessage,
				[]client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", ""), nsStatus("jobs", "Failed", conflictMessage)}, conflict...)},
			args: []string{"--wait-timeout", "5s"}, wantExit: cli.ExitConflict, wantGets: 1,
			wantErr: []string{`binding "orders-db-prod-readwrite" failed: ` + conflictMessage},
			wantHint: []string{
				`namespace jobs of cluster prod already has a Service "orders-db" or a Secret "orders-db-readwrite" that the platform did not create`,
				"rename or remove that object",
				"kupe database binding delete orders-db orders-db-prod-readwrite --yes",
				"--secret-name",
				"or stop binding into it:  kupe database binding update orders-db orders-db-prod-readwrite --remove-namespace jobs",
				check,
			},
			noHint: "namespace api of cluster prod",
		},
		{
			name: "a conflict in every namespace does not suggest removing them all",
			seq: []*client.DatabaseBinding{boundAs("Failed", conflictMessage,
				[]client.DatabaseBindingNamespaceStatus{nsStatus("api", "Failed", conflictMessage), nsStatus("jobs", "Failed", conflictMessage)}, conflict...)},
			args: []string{"--wait-timeout", "5s"}, wantExit: cli.ExitConflict, wantGets: 1,
			wantHint: []string{"namespace api of cluster prod", "namespace jobs of cluster prod", check},
			noHint:   "--remove-namespace",
		},
		{
			name:     "a failure without a conflict gives no conflict advice",
			seq:      []*client.DatabaseBinding{boundAs("Failed", "something else went wrong", nil)},
			args:     []string{"--wait-timeout", "5s"},
			wantExit: cli.ExitGeneral, wantGets: 1,
			wantErr:  []string{"something else went wrong"},
			wantHint: []string{check},
			noHint:   "rename or remove",
		},
		{
			name: "pending past the timeout shows why and how to check",
			seq: []*client.DatabaseBinding{boundAs("Pending", `the database is not yet available in namespace "jobs"; retrying`,
				[]client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", ""), nsStatus("jobs", "Pending", "cluster prod is not running")})},
			args: []string{"--wait-timeout", "50ms"}, wantExit: cli.ExitTimeout, wantGets: 1,
			wantErr:  []string{`binding "orders-db-prod-readwrite" is still Pending: the database is not yet available in namespace "jobs"; retrying`},
			wantHint: []string{"becomes Ready on its own", check},
		},
		{
			name: "--wait=false returns the accepted binding without polling",
			// The short timeout bounds the test if --wait=false were ignored.
			args: []string{"--wait=false", "--wait-timeout", "50ms"}, wantExit: cli.ExitOK, wantGets: 0, wantOut: []string{"Pending"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.GetDatabaseBindingSeq["orders-db-prod-readwrite"] = tt.seq
			f := factoryWith(t, fake)
			args := append([]string{"orders-db", "--cluster", "prod", "--namespace", "api", "--namespace", "jobs", "--role", "readwrite"}, tt.args...)
			out, _, err := run(f, newBindingAddCmd(f), args...)
			assertExit(t, err, tt.wantExit)
			gets := 0
			for _, c := range fake.Calls {
				if strings.HasPrefix(c, "GetDatabaseBinding:") {
					gets++
				}
			}
			if gets != tt.wantGets {
				t.Errorf("GetDatabaseBinding calls = %d; want %d", gets, tt.wantGets)
			}
			for _, want := range tt.wantOut {
				if !strings.Contains(out, want) {
					t.Errorf("stdout should contain %q:\n%s", want, out)
				}
			}
			for _, want := range tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error should contain %q: %v", want, err)
				}
			}
			for _, want := range tt.wantHint {
				if !strings.Contains(hint(err), want) {
					t.Errorf("hint should contain %q:\n%s", want, hint(err))
				}
			}
			if tt.noHint != "" && strings.Contains(hint(err), tt.noHint) {
				t.Errorf("hint should not contain %q:\n%s", tt.noHint, hint(err))
			}
		})
	}
}

// A defaulted name that is taken is most often the binding of the same role
// into the same cluster, so the refusal says how to add the namespaces to it.
func TestBindingAdd_DefaultNameTakenPointsAtUpdate(t *testing.T) {
	exists := &client.APIError{StatusCode: 409, Message: `database binding "orders-db-prod-readwrite" already exists`}
	for _, tt := range []struct {
		name     string
		extra    []string
		wantHint string
	}{
		{"default name", nil, "to add the namespaces to it:  kupe database binding update orders-db orders-db-prod-readwrite --add-namespace jobs --add-namespace web\n" +
			"or pass --name to add a second binding of the same role"},
		{"explicit name", []string{"--name", "orders-db-prod-readwrite"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.CreateDatabaseBindingErr = exists
			f := factoryWith(t, fake)
			args := append([]string{"orders-db", "--cluster", "prod", "--namespace", "jobs", "--namespace", "web", "--role", "readwrite", "--wait=false"}, tt.extra...)
			_, _, err := run(f, newBindingAddCmd(f), args...)
			assertExit(t, err, cli.ExitConflict)
			if !strings.Contains(err.Error(), `database binding "orders-db-prod-readwrite" already exists`) {
				t.Errorf("err = %v; want the API's message", err)
			}
			if hint(err) != tt.wantHint {
				t.Errorf("hint = %q; want %q", hint(err), tt.wantHint)
			}
		})
	}
}

// TestBindingUpdate pins the namespace edit: what list is sent, what is
// refused before a request, and that a change that changes nothing sends
// none.
func TestBindingUpdate(t *testing.T) {
	const call = "UpdateDatabaseBinding:orders-db/orders-db-prod-readwrite:"
	elevenAdds := []string{}
	for i := range 9 {
		elevenAdds = append(elevenAdds, "--add-namespace", fmt.Sprintf("ns%d", i))
	}
	tests := []struct {
		name       string
		args       []string
		patchErr   error
		wantExit   int
		wantCall   string // "" = no PATCH
		wantErr    string // substring
		wantHint   string // substring
		noHint     string
		wantStderr string // substring
	}{
		{"adds a namespace at the end", []string{"--add-namespace", "web"}, nil, cli.ExitOK, call + "api,jobs,web", "", "", "", ""},
		{"removes a namespace", []string{"--remove-namespace", "api"}, nil, cli.ExitOK, call + "jobs", "", "", "", ""},
		{"adds and removes in one change", []string{"--add-namespace", "web", "--remove-namespace", "jobs", "--add-namespace", "reports"}, nil,
			cli.ExitOK, call + "api,web,reports", "", "", "", ""},
		{"a namespace already listed and one not listed change nothing", []string{"--add-namespace", "api", "--remove-namespace", "old"}, nil,
			cli.ExitOK, "", "", "", "", `binding "orders-db-prod-readwrite" is unchanged: it lists api, jobs`},
		{"removing every namespace is refused", []string{"--remove-namespace", "api", "--remove-namespace", "jobs"}, nil,
			cli.ExitMisuse, "", `binding "orders-db-prod-readwrite" must keep at least one namespace`,
			"to remove the binding:  kupe database binding delete orders-db orders-db-prod-readwrite", "", ""},
		{"more than ten namespaces are refused", elevenAdds, nil,
			cli.ExitMisuse, "", "a binding can list at most 10 namespaces; this change would list 11", "second binding", "", ""},
		{"a flag is required", nil, nil, cli.ExitMisuse, "", "pass --add-namespace, --remove-namespace or --dedicated", "", "", ""},
		{"a namespace cannot be added and removed", []string{"--add-namespace", "web", "--remove-namespace", "web"}, nil,
			cli.ExitMisuse, "", "namespace web is both added and removed", "", "", ""},
		{"a binding being deleted exits 5 without the database wait hint", []string{"--add-namespace", "web"},
			&client.APIError{StatusCode: 409, Code: client.CodeTerminating, Message: `database binding "orders-db-prod-readwrite" is being deleted`},
			cli.ExitConflict, call + "api,jobs,web", `database binding "orders-db-prod-readwrite" is being deleted`, "", "kupe database wait", ""},
		{"an admission refusal shows the API's message", []string{"--add-namespace", "web"},
			&client.APIError{StatusCode: 400, Message: `database "orders-db" would have 21 bound namespaces, the most one database can have is 20`},
			cli.ExitMisuse, call + "api,jobs,web", "the most one database can have is 20", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.DatabaseBindings["orders-db-prod-readwrite"] = boundAs("Ready", "", []client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", ""), nsStatus("jobs", "Ready", "")})
			fake.UpdateDatabaseBindingErr = tt.patchErr
			f := factoryWith(t, fake)
			args := append([]string{"orders-db", "orders-db-prod-readwrite", "--wait=false"}, tt.args...)
			_, stderr, err := run(f, newBindingUpdateCmd(f), args...)
			assertExit(t, err, tt.wantExit)
			if tt.wantCall == "" {
				assertNoCall(t, fake, "UpdateDatabaseBinding")
			} else if countCalls(fake, tt.wantCall) != 1 {
				t.Errorf("calls = %v; want one %q", fake.Calls, tt.wantCall)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("err = %v; want %q", err, tt.wantErr)
			}
			if !strings.Contains(hint(err), tt.wantHint) {
				t.Errorf("hint = %q; want %q", hint(err), tt.wantHint)
			}
			if tt.noHint != "" && strings.Contains(hint(err), tt.noHint) {
				t.Errorf("hint = %q; must not contain %q", hint(err), tt.noHint)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr = %q; want %q", stderr, tt.wantStderr)
			}
		})
	}
	t.Run("a binding of another database exits 4", func(t *testing.T) {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = running("orders-db")
		fake.DatabaseBindings["users-db-prod-readwrite"] = &client.DatabaseBinding{Name: "users-db-prod-readwrite", Database: "users-db", Namespaces: []string{"api"}}
		f := factoryWith(t, fake)
		_, _, err := run(f, newBindingUpdateCmd(f), "orders-db", "users-db-prod-readwrite", "--add-namespace", "web")
		assertExit(t, err, cli.ExitNotFound)
		assertNoCall(t, fake, "UpdateDatabaseBinding")
	})
}

// TestBindingUpdate_Wait: the wait ends once every listed namespace is Ready
// and every removed one is withdrawn, never on the binding's phase alone.
func TestBindingUpdate_Wait(t *testing.T) {
	withdrawn := []client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", "")}
	withdrawing := []client.DatabaseBindingNamespaceStatus{nsStatus("api", "Ready", ""), nsStatus("jobs", "Ready", "")}
	afterRemove := func(namespaces []client.DatabaseBindingNamespaceStatus) *client.DatabaseBinding {
		b := boundAs("Ready", "the database is available in every listed namespace", namespaces)
		b.Namespaces = []string{"api"}
		return b
	}
	tests := []struct {
		name     string
		args     []string
		seq      []*client.DatabaseBinding
		wantExit int
		wantGets int
		wantOut  string
		wantErr  string
		wantHint string
	}{
		{"a removed namespace is waited on until it is withdrawn", []string{"--remove-namespace", "jobs", "--wait-timeout", "20s"},
			[]*client.DatabaseBinding{afterRemove(withdrawing), afterRemove(withdrawn)}, cli.ExitOK, 2, "orders-db.api.svc.cluster.local", "", ""},
		{"a withdrawal past the timeout says what is left", []string{"--remove-namespace", "jobs", "--wait-timeout", "50ms"},
			[]*client.DatabaseBinding{afterRemove(withdrawing)}, cli.ExitTimeout, 1, "",
			`binding "orders-db-prod-readwrite" is still Pending; still removing namespace "jobs"`, "the change was accepted and the platform keeps trying"},
		{"--wait=false returns without polling", []string{"--remove-namespace", "jobs", "--wait=false"}, nil, cli.ExitOK, 0, "Namespaces:          api", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.DatabaseBindings["orders-db-prod-readwrite"] = boundAs("Ready", "", withdrawing)
			fake.GetDatabaseBindingSeq["orders-db-prod-readwrite"] = tt.seq
			f := factoryWith(t, fake)
			out, _, err := run(f, newBindingUpdateCmd(f), append([]string{"orders-db", "orders-db-prod-readwrite"}, tt.args...)...)
			assertExit(t, err, tt.wantExit)
			gets := 0
			for _, c := range fake.Calls {
				if strings.HasPrefix(c, "GetDatabaseBinding:") {
					gets++
				}
			}
			if gets != tt.wantGets {
				t.Errorf("GetDatabaseBinding calls = %d; want %d", gets, tt.wantGets)
			}
			if !strings.Contains(out, tt.wantOut) {
				t.Errorf("stdout = %q; want %q", out, tt.wantOut)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Errorf("err = %v; want %q", err, tt.wantErr)
			}
			if !strings.Contains(hint(err), tt.wantHint) {
				t.Errorf("hint = %q; want %q", hint(err), tt.wantHint)
			}
		})
	}
}

// TestBindingPhase pins what a wait reads from a binding: Ready only once
// every listed namespace is Ready and nothing is still being withdrawn,
// Failed only for a listed namespace.
func TestBindingPhase(t *testing.T) {
	with := func(phase string, listed []string, reported ...client.DatabaseBindingNamespaceStatus) *client.DatabaseBinding {
		return &client.DatabaseBinding{Namespaces: listed, Status: &client.DatabaseBindingStatus{Phase: phase, Namespaces: reported}}
	}
	tests := []struct {
		name    string
		binding *client.DatabaseBinding
		want    string
	}{
		{"no status yet", &client.DatabaseBinding{Namespaces: []string{"api"}}, ""},
		{"every listed namespace Ready", with("Ready", []string{"api", "jobs"}, nsStatus("api", "Ready", ""), nsStatus("jobs", "Ready", "")), "Ready"},
		{"a listed namespace not reported yet", with("Ready", []string{"api", "jobs"}, nsStatus("api", "Ready", "")), "Pending"},
		{"no namespace reported yet", with("Ready", []string{"api"}), "Pending"},
		{"a removed namespace still being withdrawn", with("Ready", []string{"api"}, nsStatus("api", "Ready", ""), nsStatus("old", "Ready", "")), "Pending"},
		{"a listed namespace Failed", with("Failed", []string{"api", "jobs"}, nsStatus("api", "Ready", ""), nsStatus("jobs", "Failed", "conflict")), "Failed"},
		{"Failed only in a removed namespace", with("Failed", []string{"api"}, nsStatus("api", "Ready", ""), nsStatus("old", "Failed", "conflict")), "Pending"},
		{"Failed before namespaces are reported", with("Failed", []string{"api"}), "Failed"},
		{"Pending is Pending", with("Pending", []string{"api"}, nsStatus("api", "Pending", "")), "Pending"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bindingPhase(tt.binding); got != tt.want {
				t.Fatalf("bindingPhase = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestBindingListGetDelete(t *testing.T) {
	seed := func() *clienttest.Fake {
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = running("orders-db")
		fake.DatabasesByName["users-db"] = running("users-db")
		fake.DatabaseBindings["orders-db-prod-readwrite"] = &client.DatabaseBinding{
			Name: "orders-db-prod-readwrite", Database: "orders-db", Cluster: "prod", Namespaces: []string{"api", "jobs"}, Role: "readwrite",
			Status: &client.DatabaseBindingStatus{Phase: "Pending", SecretName: "orders-db-readwrite",
				Message: `the database is not yet available in namespace "jobs"; retrying`,
				Namespaces: []client.DatabaseBindingNamespaceStatus{
					nsStatus("api", "Ready", ""), nsStatus("jobs", "Pending", "cluster prod is not running"), nsStatus("reports", "Ready", ""),
				}},
		}
		fake.DatabaseBindings["users-db-prod-readwrite"] = &client.DatabaseBinding{Name: "users-db-prod-readwrite", Database: "users-db"}
		return fake
	}

	t.Run("list shows a row per namespace of that database's bindings", func(t *testing.T) {
		f := factoryWith(t, seed())
		out, _, err := run(f, newBindingListCmd(f), "orders-db", "-o", "wide")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 4 || strings.Contains(out, "users-db") {
			t.Fatalf("want a header and three rows:\n%s", out)
		}
		for i, want := range [][]string{
			{"NAME", "CLUSTER", "NAMESPACE", "ROLE", "SECRET", "PHASE", "AGE", "HOST", "MESSAGE"},
			{"orders-db-prod-readwrite", "prod", "api", "readwrite", "orders-db-readwrite", "Ready", "orders-db.api.svc.cluster.local"},
			{"orders-db-prod-readwrite", "prod", "jobs", "readwrite", "orders-db-readwrite", "Pending", "cluster prod is not running"},
			{"orders-db-prod-readwrite", "prod", "reports", "readwrite", "orders-db-readwrite", "Removing", "orders-db.reports.svc.cluster.local"},
		} {
			for _, cell := range want {
				if !strings.Contains(lines[i], cell) {
					t.Errorf("row %d should contain %q:\n%s", i, cell, lines[i])
				}
			}
		}
	})
	t.Run("list -o json keeps the API's bindings", func(t *testing.T) {
		f := factoryWith(t, seed())
		out, _, err := run(f, newBindingListCmd(f), "orders-db", "-o", "json")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var got []client.DatabaseBinding
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("stdout is not a JSON list: %v\n%s", err, out)
		}
		if len(got) != 1 || !slices.Equal(got[0].Namespaces, []string{"api", "jobs"}) || len(got[0].Status.Namespaces) != 3 {
			t.Fatalf("bindings = %+v", got)
		}
	})
	t.Run("get shows the binding and a row per namespace", func(t *testing.T) {
		f := factoryWith(t, seed())
		out, _, err := run(f, newBindingGetCmd(f), "orders-db", "orders-db-prod-readwrite")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		for _, want := range []string{
			"Namespaces:          api, jobs", "Secret:              orders-db-readwrite", "Phase:               Pending",
			"NAMESPACE  PHASE", "api        Ready", "orders-db.api.svc.cluster.local", "jobs       Pending", "reports    Removing",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("details should contain %q:\n%s", want, out)
			}
		}
	})
	t.Run("get of another database's binding exits 4", func(t *testing.T) {
		f := factoryWith(t, seed())
		_, _, err := run(f, newBindingGetCmd(f), "orders-db", "users-db-prod-readwrite")
		assertExit(t, err, cli.ExitNotFound)
	})
	t.Run("delete without --yes is refused non-interactively", func(t *testing.T) {
		fake := seed()
		f := factoryWith(t, fake)
		_, _, err := run(f, newBindingDeleteCmd(f), "orders-db", "orders-db-prod-readwrite")
		assertExit(t, err, cli.ExitMisuse)
		assertNoCall(t, fake, "DeleteDatabaseBinding")
	})
	t.Run("delete is requested and points at rotation", func(t *testing.T) {
		fake := seed()
		f := factoryWith(t, fake)
		out, stderr, err := run(f, newBindingDeleteCmd(f), "orders-db", "orders-db-prod-readwrite", "--yes")
		if err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, still := fake.DatabaseBindings["orders-db-prod-readwrite"]; still {
			t.Fatal("binding still present")
		}
		if out != "binding/orders-db-prod-readwrite delete requested\n" || !strings.Contains(stderr, "rotate-credentials orders-db") {
			t.Fatalf("stdout=%q stderr=%q", out, stderr)
		}
	})
}

func TestNewCmd_RegistersAliasAndSubcommands(t *testing.T) {
	f := factoryWith(t, clienttest.New())
	cmd := NewCmd(f)
	if len(cmd.Aliases) != 1 || cmd.Aliases[0] != "db" {
		t.Fatalf("aliases = %v; want [db]", cmd.Aliases)
	}
	for _, path := range [][]string{
		{"list"}, {"get"}, {"create"}, {"update"}, {"upgrade"}, {"delete"}, {"rotate-credentials"}, {"wait"},
		{"binding", "add"}, {"binding", "list"}, {"binding", "get"}, {"binding", "update"}, {"binding", "delete"},
		{"backup", "create"}, {"backup", "list"}, {"backup", "get"}, {"backup", "delete"},
	} {
		if found, _, err := cmd.Find(path); err != nil || found == cmd {
			t.Errorf("subcommand %v not registered", path)
		}
	}
}

// TestUpgrade_IsHidden pins that --help does not offer upgrade while the
// platform refuses every version change, and that no help text points to it.
// The upgrade command is offered: it is listed under database and update's
// help points to it. No other help may say the version cannot change at all.
func TestUpgrade_IsListed(t *testing.T) {
	f := factoryWith(t, clienttest.New())
	cmd := NewCmd(f)
	upgrade, _, err := cmd.Find([]string{"upgrade"})
	if err != nil || upgrade == cmd || upgrade.Name() != "upgrade" {
		t.Fatalf("upgrade should be registered (found %v, err %v)", upgrade.Name(), err)
	}
	if upgrade.Hidden {
		t.Fatal("upgrade must be listed in --help")
	}
	for _, text := range []string{upgrade.Short, upgrade.Long} {
		if strings.Contains(text, "not available yet") || strings.Contains(text, "hidden") {
			t.Errorf("upgrade help still says it is unavailable:\n%s", text)
		}
	}
	update, _, _ := cmd.Find([]string{"update"})
	if !strings.Contains(update.Long, "kupe database upgrade") || strings.Contains(update.Long, "cannot be changed yet") {
		t.Errorf("update help should point to upgrade:\n%s", update.Long)
	}
	for _, flag := range []string{"version", "cancel", "yes", "wait", "wait-timeout", "output"} {
		if upgrade.Flags().Lookup(flag) == nil {
			t.Errorf("upgrade has no --%s flag", flag)
		}
	}
	if got := upgrade.Flags().Lookup("wait-timeout").DefValue; got != "1h0m0s" {
		t.Errorf("--wait-timeout default = %s; want 1h0m0s", got)
	}
}

func TestCreate_RestoreFlagValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"both sources", []string{"--from-backup", "b1", "--from", "orders-db"}, "--from-backup and --from cannot be used together"},
		{"a point without a database", []string{"--point-in-time", "2026-10-30T09:00:00Z"}, "--point-in-time needs --from"},
		{"a point with a backup", []string{"--from-backup", "b1", "--point-in-time", "2026-10-30T09:00:00Z"}, "--point-in-time needs --from"},
		{"a point that is not RFC 3339", []string{"--from", "orders-db", "--point-in-time", "2026-10-30 09:00"}, "invalid --point-in-time 2026-10-30 09:00"},
		{"a point without a zone", []string{"--from", "orders-db", "--point-in-time", "2026-10-30T09:00:00"}, "invalid --point-in-time"},
		{"storage is still required without a source", nil, "--storage is required"},
		{"cpu is still required with a source", []string{"--from", "orders-db", "--cpu", ""}, "--cpu is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.Backups["b1"] = completedBackup("b1", "orders-db")
			f := factoryWith(t, fake)
			args := append([]string{"orders-copy", "--cpu", "500m", "--memory", "1Gi", "--wait=false"}, tt.args...)
			_, _, err := run(f, newCreateCmd(f), args...)
			assertExit(t, err, cli.ExitMisuse)
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v; want %q", err, tt.want)
			}
			if len(fake.Calls) != 0 {
				t.Fatalf("calls = %v; want no request", fake.Calls)
			}
		})
	}
}

func TestCreate_RestoreSendsTheSourceAndDefaultsStorage(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantSource  client.DatabaseSource
		wantStorage string
		wantVersion string
		wantRead    string // the call that read the source's storage, "" for none
	}{
		{"from a backup takes the backup's storage", []string{"--from-backup", "b1"},
			client.DatabaseSource{Backup: "b1"}, "20Gi", "", "GetBackup:b1"},
		{"from a database takes its storage", []string{"--from", "orders-db"},
			client.DatabaseSource{Database: "orders-db"}, "10Gi", "", "GetDatabase:orders-db"},
		{"from a database at a point", []string{"--from", "orders-db", "--point-in-time", "2026-10-30T09:00:00+01:00"},
			client.DatabaseSource{Database: "orders-db", PointInTime: "2026-10-30T09:00:00+01:00"}, "10Gi", "", "GetDatabase:orders-db"},
		{"an explicit storage is not looked up", []string{"--from-backup", "b1", "--storage", "40Gi"},
			client.DatabaseSource{Backup: "b1"}, "40Gi", "", ""},
		{"an explicit version is sent", []string{"--from", "orders-db", "--version", "18"},
			client.DatabaseSource{Database: "orders-db"}, "10Gi", "18", "GetDatabase:orders-db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			b := completedBackup("b1", "orders-db")
			b.Status.Source.Storage = "20Gi"
			fake.Backups["b1"] = b
			f := factoryWith(t, fake)
			args := append([]string{"orders-copy", "--cpu", "500m", "--memory", "1Gi", "--wait=false"}, tt.args...)
			_, stderr, err := run(f, newCreateCmd(f), args...)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			db := fake.DatabasesByName["orders-copy"]
			if db == nil {
				t.Fatal("database not created")
			}
			if db.Source == nil || *db.Source != tt.wantSource {
				t.Fatalf("source = %+v; want %+v", db.Source, tt.wantSource)
			}
			if db.Resources.Storage != tt.wantStorage || db.Version != tt.wantVersion {
				t.Fatalf("storage = %q, version = %q; want %q, %q", db.Resources.Storage, db.Version, tt.wantStorage, tt.wantVersion)
			}
			read := ""
			for _, c := range fake.Calls {
				if strings.HasPrefix(c, "GetBackup:") || strings.HasPrefix(c, "GetDatabase:") {
					read = c
				}
			}
			if read != tt.wantRead {
				t.Fatalf("source read = %q; want %q (calls %v)", read, tt.wantRead, fake.Calls)
			}
			if said := strings.Contains(stderr, "Using the source's storage, "+tt.wantStorage); said != (tt.wantRead != "") {
				t.Errorf("stderr = %q; want the defaulted storage named only when it was defaulted", stderr)
			}
		})
	}
}

func TestCreate_RestoreOfABackupWithoutStorageYet(t *testing.T) {
	fake := clienttest.New()
	fake.Backups["b1"] = &client.Backup{Name: "b1", Database: "orders-db", Status: &client.BackupStatus{Phase: client.PhasePending}}
	f := factoryWith(t, fake)
	_, _, err := run(f, newCreateCmd(f), "orders-copy", "--from-backup", "b1", "--cpu", "500m", "--memory", "1Gi", "--wait=false")
	assertExit(t, err, cli.ExitConflict)
	if h := hint(err); !strings.Contains(h, "kupe database backup get b1") || !strings.Contains(h, "--storage") {
		t.Errorf("hint = %q", h)
	}
	assertNoCall(t, fake, "CreateDatabase")
}

// TestCreate_RestoreOfAMissingSourceExits2 pins that a missing source
// exits 2 with the same hint whether the CLI found out by reading its
// storage or the API refused the restore (restore_source_not_found).
func TestCreate_RestoreOfAMissingSourceExits2(t *testing.T) {
	tests := []struct {
		flag, wantHint string
		storage        []string
		apiRefuses     bool
	}{
		{"--from-backup", "kupe database backup list", nil, false},
		{"--from", "kupe database list", nil, false},
		{"--from-backup", "kupe database backup list", []string{"--storage", "10Gi"}, true},
		{"--from", "kupe database list", []string{"--storage", "10Gi"}, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s storage given %v", tt.flag, tt.storage != nil), func(t *testing.T) {
			fake := clienttest.New()
			if tt.apiRefuses {
				fake.CreateDatabaseErr = &client.APIError{StatusCode: 400, Code: client.RestoreCodeSourceNotFound,
					Field: "spec.source", Message: "the restore source ghost does not exist"}
			}
			f := factoryWith(t, fake)
			args := append([]string{"orders-copy", tt.flag, "ghost", "--cpu", "500m", "--memory", "1Gi", "--wait=false"}, tt.storage...)
			_, _, err := run(f, newCreateCmd(f), args...)
			assertExit(t, err, cli.ExitMisuse)
			if h := hint(err); !strings.Contains(h, tt.wantHint) {
				t.Errorf("hint = %q; want %q", h, tt.wantHint)
			}
			if !tt.apiRefuses {
				assertNoCall(t, fake, "CreateDatabase")
			}
		})
	}
}

// TestCreate_RestoreReadingTheBackupsStorage: --from-backup without
// --storage reads the backup first (GET /backups/{backup}).
//   - A kupe-api without the backup routes answers Go's non-JSON 404: the
//     platform cannot restore, exit 7.
//   - A kupe-api whose platform lacks the backup kind answers that read with
//     an uncoded JSON 404, as for any missing backup (kupe-api maps the
//     missing kind to backups_unavailable only on list and create): exit 2
//     with the API's message and the list hint, as a missing source.
func TestCreate_RestoreReadingTheBackupsStorage(t *testing.T) {
	t.Run("a kupe-api without the backup routes exits 7", func(t *testing.T) {
		fake := clienttest.New()
		fake.GetBackupErr = unknownRouteErr(t)
		f := factoryWith(t, fake)
		_, _, err := run(f, newCreateCmd(f), "orders-copy", "--from-backup", "b1", "--cpu", "500m", "--memory", "1Gi", "--wait=false")
		assertExit(t, err, cli.ExitUnavailable)
		if err.Error() != "this platform does not offer database restores yet" || hint(err) != "" {
			t.Fatalf("err = %q, hint %q", err.Error(), hint(err))
		}
		assertNoCall(t, fake, "CreateDatabase")
	})
	t.Run("an uncoded 404 is a missing source and exits 2", func(t *testing.T) {
		const message = `database backup "b1" not found`
		fake := clienttest.New()
		fake.GetBackupErr = &client.APIError{StatusCode: 404, Message: message}
		f := factoryWith(t, fake)
		_, _, err := run(f, newCreateCmd(f), "orders-copy", "--from-backup", "b1", "--cpu", "500m", "--memory", "1Gi", "--wait=false")
		assertExit(t, err, cli.ExitMisuse)
		if err.Error() != message {
			t.Fatalf("message = %q; want the API's message alone", err.Error())
		}
		if h := hint(err); !strings.Contains(h, "kupe database backup list") {
			t.Errorf("hint = %q; want the list command", h)
		}
		assertNoCall(t, fake, "CreateDatabase")
	})
}

func TestCreate_RestoreRefusals(t *testing.T) {
	tests := []struct {
		name     string
		flags    []string
		err      *client.APIError
		wantExit int
		wantHint string
	}{
		{"source not found", []string{"--from-backup", "b1"},
			&client.APIError{StatusCode: 400, Code: client.RestoreCodeSourceNotFound, Field: "spec.source", Message: `backup "b1" not found`},
			cli.ExitMisuse, "kupe database backup list"},
		{"database source not found", []string{"--from", "orders-db"},
			&client.APIError{StatusCode: 400, Code: client.RestoreCodeSourceNotFound, Field: "spec.source", Message: `database "orders-db" not found`},
			cli.ExitMisuse, "kupe database list"},
		{"backup not completed", []string{"--from-backup", "b1"},
			&client.APIError{StatusCode: 409, Code: client.RestoreCodeSourceNotReady, Message: `backup "b1" has not completed`},
			cli.ExitConflict, "kupe database backup get b1"},
		{"latest without a usable backup", []string{"--from", "orders-db"},
			&client.APIError{StatusCode: 409, Code: client.RestoreCodeSourceNotReady, Message: `database "orders-db" has no usable backup yet`},
			cli.ExitConflict, "restoring to the latest point needs a usable backup, which can take a few minutes after the first backup finishes; try again shortly\ncheck it:  kupe database get orders-db"},
		{"point in time without a restore window", []string{"--from", "orders-db", "--point-in-time", "2026-10-30T09:00:00Z"},
			&client.APIError{StatusCode: 409, Code: client.RestoreCodeSourceNotReady, Message: `database "orders-db" has no restore window yet`},
			cli.ExitConflict, "and this database has none right now. A window appears once something is committed more than about an hour after a usable full backup. Leave out --point-in-time to restore the latest point, which needs a usable backup"},
		{"point outside the window", []string{"--from", "orders-db", "--point-in-time", "2020-01-01T00:00:00Z"},
			&client.APIError{StatusCode: 400, Code: client.RestoreCodePointOutsideWindow, Field: "spec.source.pointInTime", Message: "pointInTime is outside the restore window"},
			cli.ExitMisuse, "Restore Window"},
		{"another major version", []string{"--from", "orders-db", "--version", "17"},
			&client.APIError{StatusCode: 400, Code: client.RestoreCodeVersionMismatch, Field: "spec.version", Message: "the source runs PostgreSQL 18"},
			cli.ExitMisuse, "leave out --version"},
		{"too little storage", []string{"--from", "orders-db", "--storage", "5Gi"},
			&client.APIError{StatusCode: 400, Code: client.RestoreCodeStorageTooSmall, Field: "spec.resources.storage", Message: "storage must be at least 10Gi"},
			cli.ExitMisuse, "leave out --storage"},
		{"backups switched off", []string{"--from", "orders-db"},
			&client.APIError{StatusCode: 400, Code: client.DatabaseCodeBackupsUnavailable, Field: "spec.source", Message: "backups are not available on this platform"},
			cli.ExitUnavailable, "manual backups can still be listed and deleted"},
		{"plan limit", []string{"--from", "orders-db"},
			&client.APIError{StatusCode: 400, Code: client.CodePlanLimitReached, Message: "maximum database limit reached: your plan allows 1 database(s)"},
			cli.ExitConflict, "Deleting a database also deletes its automatic backups. If you are restoring, read the restore guide before you delete anything."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.Backups["b1"] = completedBackup("b1", "orders-db")
			fake.CreateDatabaseErr = tt.err
			f := factoryWith(t, fake)
			args := append([]string{"orders-copy", "--cpu", "500m", "--memory", "1Gi", "--wait=false"}, tt.flags...)
			_, _, err := run(f, newCreateCmd(f), args...)
			assertExit(t, err, tt.wantExit)
			if err.Error() != tt.err.Message {
				t.Fatalf("message = %q; want the API's message alone", err.Error())
			}
			if h := hint(err); !strings.Contains(h, tt.wantHint) {
				t.Fatalf("hint = %q; want %q", h, tt.wantHint)
			}
		})
	}
}

func TestCreate_RestoreAgainstAKupeAPIWithoutRestores(t *testing.T) {
	tests := []struct {
		name string
		err  *client.APIError
	}{
		{"an older kupe-api refuses the field", &client.APIError{StatusCode: 400, Message: `invalid request body: json: unknown field "source"`}},
		// No list or delete promise: the platform has no manual backups.
		{"the platform cannot restore yet", &client.APIError{StatusCode: 404, Code: client.DatabaseCodeBackupsUnavailable,
			Message: "backups are not available on this platform"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			fake.CreateDatabaseErr = tt.err
			f := factoryWith(t, fake)
			_, _, err := run(f, newCreateCmd(f), "orders-copy", "--from", "orders-db", "--cpu", "500m", "--memory", "1Gi", "--wait=false")
			assertExit(t, err, cli.ExitUnavailable)
			if err.Error() != "this platform does not offer database restores yet" || hint(err) != "" {
				t.Fatalf("err = %q, hint %q", err.Error(), hint(err))
			}
		})
	}
}

func TestCreate_RestoreWaitsForRunning(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = running("orders-db")
	fake.GetDatabaseSeq["orders-copy"] = []*client.Database{
		{Name: "orders-copy", Status: &client.DatabaseStatus{Phase: client.PhaseProvisioning}},
		running("orders-copy"),
	}
	f := factoryWith(t, fake)
	out, _, err := run(f, newCreateCmd(f), "orders-copy", "--from", "orders-db", "--cpu", "500m", "--memory", "1Gi", "--wait-timeout", "30s")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if v, _ := detailValue(out, "Phase"); v != "Running" {
		t.Fatalf("final render should be the Running database:\n%s", out)
	}
}

func TestCreate_RestoreSaysWhenItGoesOverThePlanLimit(t *testing.T) {
	fromDB := []string{"--from", "orders-db"}
	fromBackup := []string{"--from-backup", "b1"}
	for name, tt := range map[string]struct {
		args    []string
		plan    string
		limit   int64
		deleted bool // the backup's database is gone
		want    bool
	}{
		"at the limit":                        {args: fromDB, plan: "starter", limit: 1, want: true},
		"below the limit":                     {args: fromDB, plan: "pro", limit: 5},
		"demo":                                {args: fromDB, plan: "demo", limit: 1},
		"a backup at the limit":               {args: fromBackup, plan: "starter", limit: 1, want: true},
		"a backup of a deleted database":      {args: fromBackup, plan: "starter", limit: 1, deleted: true},
		"a backup of a database, with a size": {args: append([]string{"--storage", "40Gi"}, fromBackup...), plan: "starter", limit: 1, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			fake := clienttest.New()
			fake.DatabasesByName["orders-db"] = running("orders-db")
			b := completedBackup("b1", "orders-db")
			b.Status.DatabaseDeleted = tt.deleted
			fake.Backups["b1"] = b
			fake.TenantResponse = &client.Tenant{Name: "acme", Plan: tt.plan}
			fake.Plans = map[string]*client.Plan{tt.plan: {Name: tt.plan, MaxDatabases: &tt.limit}}
			f := factoryWith(t, fake)
			args := append([]string{"orders-copy", "--cpu", "500m", "--memory", "1Gi", "--wait=false"}, tt.args...)
			_, stderr, err := run(f, newCreateCmd(f), args...)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if got := strings.Contains(stderr, restoreOverLimitNote); got != tt.want {
				t.Errorf("note shown = %v, want %v (stderr %q)", got, tt.want, stderr)
			}
			if tt.want && strings.Contains(stderr, "to give the new database more") {
				t.Errorf("stderr suggests a larger copy, which would be refused: %q", stderr)
			}
		})
	}
}

// pooled gives db a pooler, serving when ready.
func pooled(db *client.Database, ready bool) *client.Database {
	on := true
	db.Postgres = &client.DatabasePostgres{Pooler: &client.DatabasePooler{Enabled: &on, PoolMode: "transaction", Instances: 1}}
	status := "False"
	if ready {
		status = "True"
	}
	db.Status.Conditions = append(db.Status.Conditions, client.Condition{Type: "PoolerReady", Status: status})
	return db
}

func TestCreate_PoolerFlags(t *testing.T) {
	base := []string{"orders-db", "--cpu", "250m", "--memory", "512Mi", "--storage", "5Gi", "--wait=false", "-o", "json"}
	t.Run("--pooler with a mode sends only those keys under postgres.pooler", func(t *testing.T) {
		fake := clienttest.New()
		f := factoryWith(t, fake)
		_, stderr, err := run(f, newCreateCmd(f), append(base, "--pooler", "--pool-mode", "session")...)
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		raw, err := json.Marshal(fake.DatabaseCreates[0])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"postgres":{"pooler":{"enabled":true,"poolMode":"session"}}`) {
			t.Errorf("body = %s", raw)
		}
		if !strings.Contains(stderr, "connection pooler: readwrite, readonly and custom bindings connect through it, owner bindings connect directly.") {
			t.Errorf("stderr missing the pooler note:\n%s", stderr)
		}
	})
	t.Run("the transaction-mode sentence only when the mode is transaction or unset", func(t *testing.T) {
		for mode, want := range map[string]bool{"": true, "transaction": true, "session": false} {
			fake := clienttest.New()
			f := factoryWith(t, fake)
			args := append(append([]string{}, base...), "--pooler")
			if mode != "" {
				args = append(args, "--pool-mode", mode)
			}
			_, stderr, err := run(f, newCreateCmd(f), args...)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if got := strings.Contains(stderr, "Transaction mode does not keep session state"); got != want {
				t.Errorf("mode %q: sentence present = %v; want %v:\n%s", mode, got, want, stderr)
			}
		}
	})
	t.Run("without --pooler no postgres object is sent", func(t *testing.T) {
		fake := clienttest.New()
		f := factoryWith(t, fake)
		if _, stderr, err := run(f, newCreateCmd(f), base...); err != nil || strings.Contains(stderr, "pooler") {
			t.Fatalf("create: %v, stderr %q", err, stderr)
		}
		if fake.DatabaseCreates[0].Postgres != nil {
			t.Errorf("postgres = %+v; want nil", fake.DatabaseCreates[0].Postgres)
		}
	})
	t.Run("one postgres object holds the pooler and the roles", func(t *testing.T) {
		fake := clienttest.New()
		f := factoryWith(t, fake)
		if _, _, err := run(f, newCreateCmd(f), append(base, "--roles", "reporting", "--pooler", "--pooler-instances", "2")...); err != nil {
			t.Fatalf("create: %v", err)
		}
		pg := fake.DatabaseCreates[0].Postgres
		if pg == nil || pg.Roles == nil || len(*pg.Roles) != 1 || pg.Pooler == nil || pg.Pooler.Instances != 2 || !pg.Pooler.On() || pg.Pooler.PoolMode != "" {
			t.Errorf("postgres = %+v", pg)
		}
	})
	for name, args := range map[string][]string{
		"--pool-mode needs --pooler":        {"--pool-mode", "session"},
		"--pooler-instances needs --pooler": {"--pooler-instances", "2"},
		"--pooler=false with a mode":        {"--pooler=false", "--pool-mode", "session"},
		"an unknown mode":                   {"--pooler", "--pool-mode", "statement"},
		"three instances":                   {"--pooler", "--pooler-instances", "3"},
		"zero instances":                    {"--pooler", "--pooler-instances", "0"},
	} {
		t.Run(name+" is misuse", func(t *testing.T) {
			fake := clienttest.New()
			f := factoryWith(t, fake)
			_, _, err := run(f, newCreateCmd(f), append(base, args...)...)
			if cli.ExitCode(err) != cli.ExitMisuse {
				t.Fatalf("exit = %d (%v); want %d", cli.ExitCode(err), err, cli.ExitMisuse)
			}
			if len(fake.DatabaseCreates) != 0 {
				t.Error("nothing should be sent")
			}
		})
	}
}

func TestCreate_WaitsForPoolerReady(t *testing.T) {
	fake := clienttest.New()
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		running("orders-db"), // WaitForPhase: Running
		pooled(running("orders-db"), false),
		pooled(running("orders-db"), true),
	}
	f := factoryWith(t, fake)
	out, _, err := run(f, newCreateCmd(f), "orders-db", "--cpu", "250m", "--memory", "512Mi", "--storage", "5Gi", "--pooler", "--wait-timeout", "30s")
	if err != nil {
		t.Fatalf("create --pooler: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 3 {
		t.Fatalf("GETs = %d; want Running, then PoolerReady False, then True", polls)
	}
	if !strings.Contains(out, "on: transaction, 1 instance") {
		t.Errorf("final render should show the pooler:\n%s", out)
	}
}

func TestUpdate_PoolerFlags(t *testing.T) {
	update := func(t *testing.T, db *client.Database, args ...string) (*clienttest.Fake, string, error) {
		t.Helper()
		fake := clienttest.New()
		fake.DatabasesByName["orders-db"] = db
		f := factoryWith(t, fake)
		_, stderr, err := run(f, newUpdateCmd(f), append([]string{"orders-db", "--wait=false"}, args...)...)
		return fake, stderr, err
	}
	body := func(t *testing.T, fake *clienttest.Fake) string {
		t.Helper()
		if len(fake.DatabasePatches) != 1 {
			t.Fatalf("patches = %d; want 1", len(fake.DatabasePatches))
		}
		raw, err := json.Marshal(fake.DatabasePatches[0])
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	t.Run("only the passed keys, under postgres.pooler alone", func(t *testing.T) {
		db := running("orders-db")
		roles := []client.DeclaredRole{{Name: "reporting"}}
		db.Postgres = &client.DatabasePostgres{Roles: &roles}
		fake, stderr, err := update(t, db, "--pooler", "--pool-mode", "session")
		if err != nil {
			t.Fatal(err)
		}
		if got := body(t, fake); got != `{"postgres":{"pooler":{"enabled":true,"poolMode":"session"}}}` {
			t.Errorf("body = %s", got)
		}
		if !strings.Contains(stderr, `Readwrite, readonly and custom bindings of "orders-db" get a new host in each of their namespaces. Applications pick it up when they re-read the Secret or restart.`) {
			t.Errorf("stderr missing the host note:\n%s", stderr)
		}
	})
	t.Run("a mode alone is sent without enabled and prints no host note", func(t *testing.T) {
		fake, stderr, err := update(t, pooled(running("orders-db"), true), "--pool-mode", "session")
		if err != nil {
			t.Fatal(err)
		}
		if got := body(t, fake); got != `{"postgres":{"pooler":{"poolMode":"session"}}}` {
			t.Errorf("body = %s", got)
		}
		if strings.Contains(stderr, "new host") {
			t.Errorf("no host change, but stderr says:\n%s", stderr)
		}
		if p := fake.DatabasesByName["orders-db"].Postgres.Pooler; !p.On() || p.PoolMode != "session" || p.Instances != 1 {
			t.Errorf("stored pooler = %+v; want the merge", p)
		}
	})
	t.Run("--pooler on a pooler already on sends it but prints no host note", func(t *testing.T) {
		fake, stderr, err := update(t, pooled(running("orders-db"), true), "--pooler", "--pool-mode", "session")
		if err != nil {
			t.Fatal(err)
		}
		if got := body(t, fake); got != `{"postgres":{"pooler":{"enabled":true,"poolMode":"session"}}}` {
			t.Errorf("body = %s", got)
		}
		if strings.Contains(stderr, "new host") {
			t.Errorf("no host change, but stderr says:\n%s", stderr)
		}
	})
	t.Run("--pooler=false on a pooler already off prints no host note", func(t *testing.T) {
		_, stderr, err := update(t, running("orders-db"), "--pooler=false")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(stderr, "new host") {
			t.Errorf("no host change, but stderr says:\n%s", stderr)
		}
	})
	t.Run("--pooler=false on a pooler that is on prints the host note", func(t *testing.T) {
		_, stderr, err := update(t, pooled(running("orders-db"), true), "--pooler=false")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stderr, "new host") {
			t.Errorf("want the host note:\n%s", stderr)
		}
	})
	t.Run("--pooler=false sends enabled false", func(t *testing.T) {
		fake, _, err := update(t, pooled(running("orders-db"), true), "--pooler=false")
		if err != nil {
			t.Fatal(err)
		}
		if got := body(t, fake); got != `{"postgres":{"pooler":{"enabled":false}}}` {
			t.Errorf("body = %s", got)
		}
	})
	t.Run("--pooler=false with a mode is misuse", func(t *testing.T) {
		_, _, err := update(t, running("orders-db"), "--pooler=false", "--pool-mode", "session")
		if cli.ExitCode(err) != cli.ExitMisuse {
			t.Fatalf("exit = %d (%v)", cli.ExitCode(err), err)
		}
	})
	t.Run("the nothing-to-update message names the pooler flags", func(t *testing.T) {
		_, _, err := update(t, running("orders-db"))
		if cli.ExitCode(err) != cli.ExitMisuse || !strings.Contains(err.Error(), "--pooler, --pool-mode, --pooler-instances") {
			t.Fatalf("err = %v", err)
		}
	})
}

// A pooler-only update is waited on: the pooler comes up after the PATCH.
// With the old no-wait rule this returned after one read.
func TestUpdate_PoolerChangeIsWaitedOn(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = applying("orders-db", 3, 2, true)
	pooledAt := func(ready bool) *client.Database {
		return pooled(applying("orders-db", 3, 3, true), ready)
	}
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		applying("orders-db", 2, 2, true), // the read-modify-write GET
		pooledAt(false),
		pooledAt(true),
	}
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--pooler", "--wait-timeout", "20s"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 3 {
		t.Fatalf("GETs = %d; want the RMW read, the pooler starting and the pooler ready", polls)
	}
}

// Turning the pooler off must not wait for a PoolerReady that is gone.
func TestUpdate_TurningThePoolerOffDoesNotWaitForTheCondition(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = pooled(applying("orders-db", 3, 2, true), true)
	off := running("orders-db")
	off.Generation, off.Status.ObservedGeneration = 3, 3
	fake.GetDatabaseSeq["orders-db"] = []*client.Database{
		pooled(applying("orders-db", 2, 2, true), true), // the RMW GET
		off, // pooler off, no PoolerReady condition
	}
	f := factoryWith(t, fake)
	if _, _, err := run(f, newUpdateCmd(f), "orders-db", "--pooler=false", "--wait-timeout", "20s"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if polls := countCalls(fake, "GetDatabase:orders-db"); polls != 2 {
		t.Fatalf("GETs = %d; want the RMW read and one poll", polls)
	}
}

func TestGetAndList_ShowThePooler(t *testing.T) {
	two := pooled(running("big-db"), true)
	two.Postgres.Pooler.PoolMode, two.Postgres.Pooler.Instances = "session", 2
	fake := clienttest.New()
	fake.DatabasesByName["orders-db"] = pooled(running("orders-db"), true)
	fake.DatabasesByName["big-db"] = two
	fake.DatabasesByName["plain-db"] = running("plain-db")
	for name, want := range map[string]string{"orders-db": "on: transaction, 1 instance", "big-db": "on: session, 2 instances", "plain-db": "off"} {
		f := factoryWith(t, fake)
		out, _, err := run(f, newGetCmd(f), name)
		if err != nil {
			t.Fatalf("get %s: %v", name, err)
		}
		if got, ok := detailValue(out, "Pooler"); !ok || got != want {
			t.Errorf("%s Pooler = %q (found %v); want %q in:\n%s", name, got, ok, want, out)
		}
	}
	f := factoryWith(t, fake)
	out, _, err := run(f, newListCmd(f), "-o", "wide")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	col := strings.Index(lines[0], "POOLER")
	if col < 0 {
		t.Fatalf("no POOLER column in:\n%s", out)
	}
	got := map[string]string{}
	for _, line := range lines[1:] {
		got[strings.Fields(line)[0]] = strings.Fields(line[col:])[0]
	}
	if got["orders-db"] != "on" || got["big-db"] != "on" || got["plain-db"] != "off" {
		t.Errorf("POOLER cells = %v in:\n%s", got, out)
	}
	f = factoryWith(t, fake)
	if plain, _, err := run(f, newListCmd(f)); err != nil || strings.Contains(plain, "POOLER") {
		t.Errorf("POOLER is a wide column only: %v\n%s", err, plain)
	}
}
