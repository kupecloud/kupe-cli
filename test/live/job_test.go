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

func TestJobRuns(t *testing.T) {
	cluster := os.Getenv("KUPE_LIVE_JOB_CLUSTER")
	image := os.Getenv("KUPE_LIVE_JOB_IMAGE")
	if cluster == "" || image == "" {
		t.Skip("job runs need KUPE_LIVE_JOB_CLUSTER and KUPE_LIVE_JOB_IMAGE (a non-root image with /bin/sh)")
	}
	name := uniqueName("job")
	runCLIExpectOK(t, "job", "create", name, "--cluster", cluster, "--namespace", envOrDefault("KUPE_LIVE_JOB_NAMESPACE", "default"),
		"--image", image, "--allow-run-input", "--command", "/bin/sh", "--arg", "-c",
		"--arg", `if [ "$KUPE_RUN_INPUT" = slow ]; then sleep 600; else printf '%s' "$KUPE_RUN_INPUT" > /dev/termination-log; fi`, "--wait=false")
	t.Cleanup(func() {
		result := runCLI(t, "job", "delete", name, "--yes")
		if result.exitCode != 0 && result.exitCode != 4 {
			t.Errorf("job cleanup: %s", result.stderr)
		}
	})
	runCLIExpectOK(t, "job", "wait", name, "--timeout", "10m")
	var final, replay client.JobRun
	runCLIJSON(t, &final, "job", "run", name, "--input", "hello", "--idempotency-key", "first", "--wait", "--wait-timeout", "10m")
	if final.ID == "" || final.Status.State != "Succeeded" || final.Status.Result != "hello" {
		t.Fatalf("unexpected run: %+v", final)
	}
	runCLIJSON(t, &replay, "job", "run", name, "--input", "hello", "--idempotency-key", "first")
	if replay.ID != final.ID {
		t.Fatalf("replay returned %s, want %s", replay.ID, final.ID)
	}
	id := strings.TrimSpace(runCLIExpectOK(t, "job", "run", name, "--input", "slow"))
	var cancelled client.JobRun
	runCLIJSON(t, &cancelled, "job", "cancel", name, id)
	if cancelled.ID != id || !cancelled.CancelRequested {
		t.Fatalf("unexpected cancellation: %+v", cancelled)
	}
}
