//go:build live

package live

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestRunNameLifecycle(t *testing.T) {
	cluster := os.Getenv("KUPE_LIVE_RUN_NAME_CLUSTER")
	if cluster == "" {
		t.Skip("set KUPE_LIVE_RUN_NAME_CLUSTER to a cluster that can serve run names")
	}
	name := uniqueName("cli-live")
	host := name + ".kupe.run"

	var availability client.RunNameAvailability
	runCLIJSON(t, &availability, "run-name", "check", name)
	if availability.Name != name || !availability.Available {
		t.Fatalf("new name availability = %+v", availability)
	}

	released := false
	t.Cleanup(func() {
		if released {
			return
		}
		r := runCLI(t, "run-name", "delete", name, "--yes")
		if r.exitCode != 0 && r.exitCode != 4 {
			t.Errorf("cleanup release exit = %d: %s", r.exitCode, r.stderr)
		}
	})

	var claim client.RunName
	runCLIJSON(t, &claim, "rn", "claim", name, "--cluster", cluster)
	if claim.Name != name || claim.Hostname != host || claim.Cluster != cluster {
		t.Fatalf("claim = %+v", claim)
	}

	var listed []client.RunName
	runCLIJSON(t, &listed, "run-names", "list")
	found := false
	for _, item := range listed {
		if item.Name == name && item.Hostname == host && item.Cluster == cluster {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("claim %q missing from list", name)
	}

	var got client.RunName
	runCLIJSON(t, &got, "run-name", "get", name)
	if got.Name != name || got.Hostname != host || got.Cluster != cluster {
		t.Fatalf("get = %+v", got)
	}

	r := runCLI(t, "run-name", "check", name, "-o", "json")
	assertNoTokenLeak(t, r.stdout+r.stderr)
	if r.exitCode != 5 || !strings.Contains(r.stderr, host+" is not available: taken") {
		t.Fatalf("check on held name exit = %d, stderr = %q", r.exitCode, r.stderr)
	}
	if err := json.Unmarshal([]byte(r.stdout), &availability); err != nil || availability.Name != name || availability.Available || availability.Reason != "taken" {
		t.Fatalf("check on held name availability = %+v, err = %v", availability, err)
	}
	runCLIJSON(t, &got, "run-name", "create", name, "--cluster", cluster)
	if got.Name != name || got.Cluster != cluster {
		t.Fatalf("repeat claim = %+v", got)
	}

	runCLIExpectOK(t, "run-name", "release", name, "--yes")
	released = true
	runCLIExpectOK(t, "run-name", "delete", name, "--yes")
}
