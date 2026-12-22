package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
)

// autoscaledEnvironment stores replicas 1 with autoscaling 2 to 4 and no CPU
// target, as a tenant who never set replicas would have it.
func autoscaledEnvironment() *client.AppEnvironment {
	e := releaseEnvironment()
	e.Runtime.Autoscaling = &client.AppAutoscaling{MinPods: 2, MaxPods: 4}
	return e
}

// operatorRecorded is the release runtime as the operator records it for e:
// replicas normalised to minPods and the default CPU target filled in.
func operatorRecorded(name string, number, revision int64, e *client.AppEnvironment) client.AppRelease {
	r := recordedRelease(name, "Succeeded", number, revision, e)
	replicas := e.Runtime.Autoscaling.MinPods
	r.Runtime.Replicas = &replicas
	r.Runtime.Autoscaling = &client.AppAutoscaling{MinPods: 2, MaxPods: 4, CPUPercent: client.DefaultAppCPUPercent}
	return r
}

func TestReleaseRuntimeMatchNormalisesAutoscaledReplicasAndCPUTarget(t *testing.T) {
	e := autoscaledEnvironment()
	r := operatorRecorded("shop-production-2", 2, 1, e)
	target := releaseTarget{revision: 1, runtime: e.Runtime}
	if !matchesRelease(&r, target) {
		t.Fatal("autoscaled release recorded with replicas = minPods was not matched")
	}
	if *e.Runtime.Replicas != 1 || e.Runtime.Autoscaling.CPUPercent != 0 {
		t.Fatalf("normalising changed the caller's runtime: %+v", e.Runtime)
	}
	other := operatorRecorded("shop-production-2", 2, 1, e)
	other.Runtime.Autoscaling.MaxPods = 5
	if matchesRelease(&other, target) {
		t.Fatal("release with a different autoscaling range matched")
	}
	other = operatorRecorded("shop-production-2", 2, 1, e)
	other.Runtime.Autoscaling.CPUPercent = 50
	if matchesRelease(&other, target) {
		t.Fatal("release with a different CPU target matched the default")
	}
}

func TestDeployAndRetrySucceedOnAutoscaledEnvironment(t *testing.T) {
	for _, verb := range []string{"deploy", "retry"} {
		t.Run(verb, func(t *testing.T) {
			fake := releaseFake()
			before := autoscaledEnvironment()
			fake.AppEnvironmentsByApp["shop"]["production"] = before
			final := autoscaledEnvironment()
			final.Generation, final.Status.ObservedGeneration = 2, 2
			final.Status.RequestedRelease = &client.AppReleaseReference{Name: "shop-production-2"}
			args := []string{verb, "shop", "production", "--yes", "--wait-timeout", "20ms", "-o", "json"}
			if verb == "deploy" {
				final.Runtime.Image = nextDigest
				args = append(args, "--image", nextDigest)
			} else {
				final.DeploymentRevision = 2
			}
			fake.GetAppEnvironmentSeq["shop"]["production"] = []*client.AppEnvironment{before, final}
			fake.AppReleases = []client.AppRelease{operatorRecorded("shop-production-2", 2, final.DeploymentRevision, final)}
			out, _, err := run(factoryWith(fake), args...)
			if err != nil {
				t.Fatalf("exit=%d err=%v out=%s", cli.ExitCode(err), err, out)
			}
		})
	}
}

func TestWaitShowsWhyAReleaseIsHeldAndKeepsItInTheTimeout(t *testing.T) {
	const reason = "the app does not fit in what is left of its cluster; lower the app's requests or resize the cluster"
	fake := releaseFake()
	e := fake.AppEnvironmentsByApp["shop"]["production"]
	e.Status.RequestedRelease = &client.AppReleaseReference{Name: "shop-production-2"}
	held := recordedRelease("shop-production-2", "Pending", 2, 1, e)
	held.Status.Reason, held.Status.Message = "InsufficientClusterCapacity", reason
	fake.AppReleases = []client.AppRelease{held}
	_, stderr, err := run(factoryWith(fake), "wait", "shop", "production", "--timeout", "3s")
	if cli.ExitCode(err) != cli.ExitTimeout {
		t.Fatalf("exit=%d err=%v", cli.ExitCode(err), err)
	}
	if want := "timed out waiting for release shop-production-2; it is waiting: " + reason; err.Error() != want {
		t.Fatalf("err=%q, want %q", err, want)
	}
	line := "release 2 is waiting: " + reason + "\n"
	if strings.Count(stderr, line) != 1 {
		t.Fatalf("held sentence not printed exactly once:\n%s", stderr)
	}
}

func TestWaitIgnoresAPendingReleaseWithoutAReason(t *testing.T) {
	fake := releaseFake()
	e := fake.AppEnvironmentsByApp["shop"]["production"]
	e.Status.RequestedRelease = &client.AppReleaseReference{Name: "shop-production-2"}
	pending := recordedRelease("shop-production-2", "Pending", 2, 1, e)
	pending.Status.Message = "a sentence without a reason"
	fake.AppReleases = []client.AppRelease{pending}
	_, stderr, err := run(factoryWith(fake), "wait", "shop", "production", "--timeout", "3s")
	if err == nil || err.Error() != "timed out waiting for release shop-production-2" || strings.Contains(stderr, "is waiting") {
		t.Fatalf("err=%v stderr=%s", err, stderr)
	}
}

func TestWaitFailedReleaseCarriesCauseAndReleaseHint(t *testing.T) {
	fake := releaseFake()
	e := fake.AppEnvironmentsByApp["shop"]["production"]
	e.Status.RequestedRelease = &client.AppReleaseReference{Name: "shop-production-2"}
	failed := recordedRelease("shop-production-2", "Failed", 2, 1, e)
	failed.Status.Message = "pods did not become ready before the deadline"
	fake.AppReleases = []client.AppRelease{failed}
	_, _, err := run(onePollFactory(t, fake, 2), "wait", "shop", "production", "--timeout", "1m")
	if want := "release shop-production-2 failed: pods did not become ready before the deadline"; err == nil || err.Error() != want {
		t.Fatalf("err=%v, want %q", err, want)
	}
	var ce *cli.Error
	if !errors.As(err, &ce) || ce.Hint != "kupe app releases shop production --number 2" {
		t.Fatalf("hint=%+v", ce)
	}
}
