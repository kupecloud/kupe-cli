package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
	"github.com/kupecloud/kupe-cli/internal/config"
)

var updateAppGoldens = flag.Bool("update", false, "Update app command goldens")

func factoryWith(fake *clienttest.Fake) *cli.Factory {
	io, _, _ := cli.Test()
	f := cli.NewFactory(io, &cli.GlobalFlags{})
	f.Config = func() (*config.Config, error) { return &config.Config{}, nil }
	f.Client = func() (client.Interface, error) { return fake, nil }
	return f
}
func run(f *cli.Factory, args ...string) (string, string, error) {
	cmd := NewCmd(f)
	cmd.SetContext(context.Background())
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	cmd.SetOut(f.IOStreams.Out)
	cmd.SetErr(f.IOStreams.ErrOut)
	err := cmd.Execute()
	return f.IOStreams.Out.(interface{ String() string }).String(), f.IOStreams.ErrOut.(interface{ String() string }).String(), err
}

func TestAppCRUDAndTypedDelete(t *testing.T) {
	fake := clienttest.New()
	f := factoryWith(fake)
	_, _, err := run(f, "create", "shop", "--no-deletion-protection", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.AppCreates) != 1 || fake.AppsByName["shop"].DeletionProtection {
		t.Fatal("create protection")
	}
	f = factoryWith(fake)
	_, _, err = run(f, "delete", "shop")
	if cli.ExitCode(err) != 2 {
		t.Fatalf("no TTY: %v", err)
	}
	if len(fake.AppDeleteConfirms) != 0 {
		t.Fatal("delete before confirmation")
	}
	f = factoryWith(fake)
	f.IOStreams.PromptsEnabled = true
	f.IOStreams.In = strings.NewReader("wrong\n")
	_, _, err = run(f, "delete", "shop")
	if cli.ExitCode(err) != 2 {
		t.Fatalf("wrong confirmation: %v", err)
	}
	f = factoryWith(fake)
	_, _, err = run(f, "delete", "shop", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.AppDeleteConfirms) != 1 || fake.AppDeleteConfirms[0] != "shop" {
		t.Fatalf("confirm=%v", fake.AppDeleteConfirms)
	}
}

func TestAppsUnavailableOnEveryCommand(t *testing.T) {
	for _, args := range [][]string{{"list"}, {"get", "shop"}, {"create", "shop"}, {"update", "shop", "--deletion-protection=false"}, {"delete", "shop", "--yes"}, {"env", "list", "shop"}, {"env", "get", "shop", "production"}, {"env", "create", "shop", "production", "--cluster", "europe", "--image", digest, "--port", "8080", "--wait=false"}, {"env", "update", "shop", "production", "--set-env", "A=new"}, {"env", "delete", "shop", "production", "--yes"}} {
		t.Run(strings.Join(args, "/"), func(t *testing.T) {
			for _, message := range []string{"apps are not available on this platform", "apps are temporarily unavailable for this tenant", "", " \t "} {
				fake := clienttest.New()
				e := &client.APIError{StatusCode: 404, Code: "apps_unavailable", Message: message}
				fake.ListAppsErr = e
				fake.GetAppErr = e
				fake.CreateAppErr = e
				fake.DeleteAppErr = e
				fake.ListAppEnvironmentsErr = e
				fake.GetAppEnvironmentErr = e
				fake.CreateAppEnvironmentErr = e
				fake.DeleteAppEnvironmentErr = e
				_, _, err := run(factoryWith(fake), args...)
				want := message
				if strings.TrimSpace(message) == "" {
					want = "apps are not available on this platform"
				}
				if cli.ExitCode(err) != 7 || err.Error() != want {
					t.Fatalf("err=%v exit=%d", err, cli.ExitCode(err))
				}
			}
		})
	}
}

func TestDeleteWaitsForPlainNotFound(t *testing.T) {
	fake := clienttest.New()
	fake.AppsByName["shop"] = &client.App{Name: "shop"}
	fake.GetAppSeq["shop"] = []*client.App{{Name: "shop", Status: &client.AppStatus{Phase: client.PhaseTerminating}}, nil}
	_, _, err := run(factoryWith(fake), "delete", "shop", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	gets := 0
	for _, call := range fake.Calls {
		if call == "GetApp:shop" {
			gets++
		}
	}
	if gets < 2 {
		t.Fatalf("calls=%v", fake.Calls)
	}
}

func TestEnvironmentDeleteNeedsConfirmationAndDoesNotTreatDisabledAsGone(t *testing.T) {
	fake := clienttest.New()
	_, _, err := run(factoryWith(fake), "env", "delete", "shop", "production")
	if cli.ExitCode(err) != 2 || len(fake.AppEnvironmentDeleteConfirms) > 0 {
		t.Fatalf("err=%v", err)
	}
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": seededEnv()}
	fake.GetAppEnvironmentErr = &client.APIError{StatusCode: 404, Code: "apps_unavailable", Message: "apps are not available on this platform"}
	_, _, err = run(factoryWith(fake), "env", "delete", "shop", "production", "--yes")
	if cli.ExitCode(err) != 7 {
		t.Fatalf("disabled falsely counted gone: %v", err)
	}
}

func TestDeleteRefusalHints(t *testing.T) {
	for _, tc := range []struct{ code, hint string }{{"deletion_protected", "--deletion-protection=false"}, {"namespace_in_use", "database bindings"}} {
		t.Run(tc.code, func(t *testing.T) {
			fake := clienttest.New()
			fake.DeleteAppEnvironmentErr = &client.APIError{StatusCode: 409, Code: tc.code, Message: "operator refusal"}
			_, _, err := run(factoryWith(fake), "env", "delete", "shop", "production", "--yes")
			var ce *cli.Error
			if cli.ExitCode(err) != 5 || !errors.As(err, &ce) || !strings.Contains(ce.Hint, tc.hint) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func TestAppReadFormatsAndGoldens(t *testing.T) {
	fake := clienttest.New()
	fake.AppsByName["shop"] = &client.App{Name: "shop", DeletionProtection: true, Status: &client.AppStatus{Phase: "Degraded", Environments: []client.AppEnvironmentSummary{{Name: "production", Phase: "Degraded", Address: "https://shop.example.com"}}}}
	e := seededEnv()
	e.Status = &client.AppEnvironmentStatus{Phase: "Degraded", Address: "https://shop.example.com", Namespace: "app-shop-production", Deployment: &client.AppDeployment{Release: &client.AppReleaseReference{Name: "shop-production-2"}, Phase: "Failed", Reason: "HealthCheckFailed"}, RequestedRelease: &client.AppReleaseReference{Name: "shop-production-2"}, ActiveRelease: &client.AppReleaseReference{Name: "shop-production-1"}, LastSuccessfulRelease: &client.AppReleaseReference{Name: "shop-production-1"}, Recovery: &client.AppRecovery{Phase: "Recovered", Release: &client.AppReleaseReference{Name: "shop-production-1"}}}
	e.Domains = []string{"shop.example.com"}
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": e}
	for _, tc := range []struct {
		name string
		args []string
	}{{"app-get", []string{"get", "shop"}}, {"env-get", []string{"env", "get", "shop", "production"}}, {"app-list", []string{"list"}}, {"env-list", []string{"env", "list", "shop"}}} {
		t.Run(tc.name, func(t *testing.T) {
			for _, format := range []string{"json", "yaml", "table"} {
				f := factoryWith(fake)
				args := append(append([]string{}, tc.args...), "-o", format)
				out, _, err := run(f, args...)
				if err != nil {
					t.Fatal(err)
				}
				if format == "json" {
					var result any
					if err := json.Unmarshal([]byte(out), &result); err != nil {
						t.Fatal(err)
					}
				}
				if format == "table" {
					path := filepath.Join("testdata", tc.name+".golden")
					if *updateAppGoldens {
						if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(out), 0600); err != nil {
							t.Fatal(err)
						}
					}
					want, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if out != string(want) {
						t.Fatalf("got:\n%s\nwant:\n%s", out, want)
					}
				}
			}
		})
	}
}

func TestEnvironmentCommandsKeepInheritedGlobalFlags(t *testing.T) {
	fake := clienttest.New()
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": seededEnv()}
	f := factoryWith(fake)
	root := &cobra.Command{Use: "kupe"}
	root.PersistentFlags().String("tenant", "", "Tenant")
	root.AddCommand(NewCmd(f))
	root.SetArgs([]string{"--tenant", "acme", "app", "env", "get", "shop", "production", "-o", "json"})
	root.SetOut(f.IOStreams.Out)
	root.SetErr(f.IOStreams.ErrOut)
	if err := root.ExecuteContext(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// environmentAddedAfterReview adds an environment to the app straight after
// the review lists them, as a concurrent create would.
type environmentAddedAfterReview struct {
	*clienttest.Fake
}

func (c environmentAddedAfterReview) AppEnvironments(app string) client.AppEnvironmentAPI {
	return addingEnvironmentAPI{c.Fake.AppEnvironments(app), c.Fake, app}
}

type addingEnvironmentAPI struct {
	client.AppEnvironmentAPI
	fake *clienttest.Fake
	app  string
}

func (a addingEnvironmentAPI) List(ctx context.Context, filters ...string) ([]client.AppEnvironment, error) {
	items, err := a.AppEnvironmentAPI.List(ctx, filters...)
	added := seededEnv()
	added.Environment = "staging"
	a.fake.AppEnvironmentsByApp[a.app]["staging"] = added
	return items, err
}

func TestAppDeleteNamesAndSendsTheReviewedEnvironments(t *testing.T) {
	fake := clienttest.New()
	fake.AppsByName["shop"] = &client.App{Name: "shop"}
	production, preview := seededEnv(), seededEnv()
	preview.Environment = "preview"
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": production, "preview": preview}
	f := factoryWith(fake)
	f.IOStreams.PromptsEnabled = true
	f.IOStreams.In = strings.NewReader("shop\n")
	_, stderr, err := run(f, "delete", "shop", "--wait=false")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "Its 2 environments (preview, production) are deleted first, with their namespaces and everything in them.") {
		t.Fatalf("stderr=%s", stderr)
	}
	if len(fake.AppDeleteReviews) != 1 || !slices.Equal(fake.AppDeleteReviews[0], []string{"preview", "production"}) {
		t.Fatalf("reviews=%v", fake.AppDeleteReviews)
	}
}

func TestAppDeleteWarningCountsEnvironments(t *testing.T) {
	for _, tc := range []struct {
		environments []string
		want         string
	}{
		{nil, "The app has no environments. Clusters and Vault entries are kept."},
		{[]string{"production"}, "Its environment production is deleted first, with its namespace and everything in it. Each environment's own Vault entry"},
	} {
		if got := appDeleteWarning(tc.environments); !strings.HasPrefix(got, tc.want) {
			t.Fatalf("got %q, want prefix %q", got, tc.want)
		}
	}
}

func TestAppDeleteRefusesWhenEnvironmentsChangeAfterReview(t *testing.T) {
	fake := clienttest.New()
	fake.AppsByName["shop"] = &client.App{Name: "shop"}
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": seededEnv()}
	f := factoryWith(fake)
	f.Client = func() (client.Interface, error) { return environmentAddedAfterReview{fake}, nil }
	_, _, err := run(f, "delete", "shop", "--yes")
	var ce *cli.Error
	if cli.ExitCode(err) != cli.ExitConflict || err.Error() != "the app or its environments changed since the review; nothing was deleted" || !errors.As(err, &ce) || ce.Hint != "review them again: kupe app delete shop" {
		t.Fatalf("err=%v", err)
	}
	if len(fake.AppDeleteReviews) != 1 || !slices.Equal(fake.AppDeleteReviews[0], []string{"production"}) || fake.AppsByName["shop"] == nil {
		t.Fatalf("reviews=%v app=%v", fake.AppDeleteReviews, fake.AppsByName["shop"])
	}
}
