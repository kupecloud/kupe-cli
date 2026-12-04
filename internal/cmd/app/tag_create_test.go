package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestEnvironmentCreateMergesFlagTagsOverFile(t *testing.T) {
	for _, fileOnly := range []bool{false, true} {
		fake := clienttest.New()
		path := filepath.Join(t.TempDir(), "environment.yaml")
		content := "cluster: europe\nruntime:\n  image: " + digest + "\n  port: 8080\ntags:\n  team: file\n  retained: value\n"
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"env", "create", "shop", "prod", "-f", path, "--wait=false"}
		want := map[string]string{"team": "file", "retained": "value"}
		if !fileOnly {
			args = append(args, "--tag", "team=flag", "--tag", "empty=")
			want["team"], want["empty"] = "flag", ""
		}
		_, _, err := run(factoryWith(fake), args...)
		if err != nil {
			t.Fatal(err)
		}
		if len(fake.AppEnvironmentCreates) != 1 || !reflect.DeepEqual(fake.AppEnvironmentCreates[0].Tags, want) {
			t.Fatalf("requests=%v", fake.AppEnvironmentCreates)
		}
	}
}

func TestEnvironmentUpdateNeverSendsTags(t *testing.T) {
	fake := clienttest.New()
	fake.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"production": seededEnv()}
	path := filepath.Join(t.TempDir(), "environment.yaml")
	if err := os.WriteFile(path, []byte("tags:\n  ignored: value\nruntime:\n  port: 9090\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, err := run(factoryWith(fake), "env", "update", "shop", "production", "-f", path, "--wait=false")
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.AppEnvironmentPatches) != 1 || fake.AppEnvironmentPatches[0].Tags != nil {
		t.Fatalf("patches=%v", fake.AppEnvironmentPatches)
	}
	if newEnvWriteCmd(factoryWith(fake), true).Flags().Lookup("tag") != nil {
		t.Fatal("env update exposes --tag")
	}
}
