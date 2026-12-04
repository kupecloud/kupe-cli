package app

import (
	"reflect"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestAppListTagFilters(t *testing.T) {
	for _, env := range []bool{false, true} {
		t.Run(map[bool]string{false: "app", true: "environment"}[env], func(t *testing.T) {
			fake := clienttest.New()
			fake.AppsByName["shop"] = &client.App{Name: "shop", Status: &client.AppStatus{Phase: client.PhaseRunning}}
			fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": seededEnv()}
			f := factoryWith(fake)
			args := []string{"list"}
			key, wantName := "ListApps", "shop\n"
			if env {
				args = []string{"env", "list", "shop"}
				key, wantName = "ListAppEnvironments", "production\n"
			}
			args = append(args, "--tag", "team=payments,api", "--tag", "env", "--tag", "x=a=b", "--tag", "empty=", "--phase", "running", "-o", "name")
			out, _, err := run(f, args...)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fake.ListTagFilters[key], [][]string{{"team=payments,api", "env", "x=a=b", "empty="}}) {
				t.Fatalf("filters = %v", fake.ListTagFilters)
			}
			if out != wantName {
				t.Fatalf("output = %q, want %q", out, wantName)
			}
		})
	}
}
