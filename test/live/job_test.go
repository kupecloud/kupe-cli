//go:build live

package live

import (
	"os"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestJobLifecycle(t *testing.T) {
	cluster := os.Getenv("KUPE_LIVE_JOB_CLUSTER")
	if cluster == "" {
		t.Skip("KUPE_LIVE_JOB_CLUSTER is unset; job lifecycle needs a designated existing cluster")
	}
	namespace := envOrDefault("KUPE_LIVE_JOB_NAMESPACE", "default")
	name := uniqueName("job")
	runCLIExpectOK(t, "job", "create", name, "--cluster", cluster, "--namespace", namespace, "--image", helloAppImage, "--wait=false")
	t.Cleanup(func() {
		result := runCLI(t, "job", "delete", name, "--yes")
		if result.exitCode != 0 && result.exitCode != 4 {
			t.Errorf("job cleanup: %s", result.stderr)
		}
	})
	runCLIExpectOK(t, "job", "wait", name, "--timeout", "10m")
	var item client.Job
	runCLIJSON(t, &item, "job", "get", name, "-o", "json")
	if item.Name != name || item.Cluster != cluster || item.Namespace != namespace || item.Schedule != nil || item.Status.Phase != client.PhaseReady {
		t.Fatalf("unexpected job: %+v", item)
	}
	refused := runCLI(t, "job", "pause", name)
	if refused.exitCode != 2 || !strings.Contains(refused.stderr, "has no schedule") {
		t.Fatalf("pause exit=%d stderr=%s", refused.exitCode, refused.stderr)
	}
	runCLIExpectOK(t, "job", "delete", name, "--yes")
	if got := runCLI(t, "job", "get", name); got.exitCode != 4 {
		t.Fatalf("get after delete exit=%d stderr=%s", got.exitCode, got.stderr)
	}
}
