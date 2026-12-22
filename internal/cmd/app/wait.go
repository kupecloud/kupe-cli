package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
	"github.com/kupecloud/kupe-cli/internal/ux"
)

type releaseTarget struct {
	uid                  string
	generation, revision int64
	name, previous       string
	runtime              *client.AppRuntime
	secrets              []client.AppSecret
	notice               func(int64)
}

func newWaitCmd(f *cli.Factory) *cobra.Command {
	var timeout time.Duration
	var forPhase, output string
	cmd := &cobra.Command{Use: "wait APP [ENV]", Short: "Wait for the requested app release", Long: `Watch the release currently requested by the environment. Waiting never changes it.
When the app has one environment, ENV may be omitted. A failed release exits 1,
including after successful recovery. A superseded release exits 1; a timeout
exits 8 and prints the command to resume.`, Args: cobra.RangeArgs(1, 2), RunE: func(cmd *cobra.Command, args []string) error {
		if !strings.EqualFold(forPhase, "Succeeded") {
			return cli.MisuseError("--for must be Succeeded")
		}
		if timeout <= 0 {
			return cli.MisuseError("--timeout must be positive")
		}
		format, err := printer.Resolve(f, output)
		if err != nil {
			return err
		}
		api, err := f.Client()
		if err != nil {
			return err
		}
		app, env, err := selectEnvironment(cmd.Context(), api, args)
		if err != nil {
			return err
		}
		item, err := waitForRelease(cmd.Context(), f.IOStreams, api, app, env, releaseTarget{}, timeout)
		if err != nil {
			return err
		}
		return printer.AppEnvironment.One(f.IOStreams, format, item)
	}}
	cmd.Flags().StringVar(&forPhase, "for", "Succeeded", "Release outcome to wait for (Succeeded)")
	cmd.Flags().DurationVar(&timeout, "timeout", 15*time.Minute, "Give up waiting after this long")
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}

// WaitForConverged remains the shared poll/cancellation/transient policy. Its
// lifecycle phases are mapped from this pinned release's outcome, never the
// environment's active release or recovery result.
func waitForRelease(ctx context.Context, io *cli.IOStreams, api client.Interface, app, env string, target releaseTarget, timeout time.Duration) (*client.AppEnvironment, error) {
	var outcome error
	// held is the sentence the platform gives for holding the pinned release
	// (InsufficientClusterCapacity, DatabaseNotReady, ...). Each new sentence
	// is printed once, and the latest one explains a timeout.
	held, shown := "", ""
	get := func(ctx context.Context) (*client.AppEnvironment, string, error) {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		current, _, err := api.AppEnvironments(app).Get(ctx, env)
		if err != nil {
			return nil, "", err
		}
		if target.uid == "" {
			target.uid = current.UID
		}
		if current.UID == "" || current.UID != target.uid {
			outcome = cli.New(cli.ExitGeneral, "environment was replaced while waiting; inspect its releases and start a new wait")
			return current, client.PhaseDegraded, nil
		}
		if current.Status != nil && current.Status.Phase == client.PhaseTerminating {
			return current, client.PhaseTerminating, nil
		}
		if target.generation == 0 && target.name == "" {
			target.name = requestedRelease(current)
		}
		if current.Status == nil || current.Status.ObservedGeneration < target.generation {
			return current, client.PhasePending, nil
		}
		items, err := api.ListAppReleases(ctx, app, env)
		if err != nil {
			return current, "", err
		}
		// The releases endpoint scopes to the environment it looks up. A delete
		// and recreate between our first GET and that lookup must not complete
		// an old wait using the new incarnation's identically named release.
		after, _, err := api.AppEnvironments(app).Get(ctx, env)
		if err != nil {
			return current, "", err
		}
		if after.UID != target.uid {
			outcome = cli.New(cli.ExitGeneral, "environment was replaced while waiting; inspect its releases and start a new wait")
			return after, client.PhaseDegraded, nil
		}
		var requested, pinned *client.AppRelease
		for i := range items {
			if items[i].Name == requestedRelease(after) {
				requested = &items[i]
			}
			if items[i].Name == target.name && target.name != "" {
				pinned = &items[i]
			}
		}
		if target.name == "" && after.Generation > target.generation && target.generation > 0 {
			message := "the environment changed before its release could be identified; check its current state before deploying again"
			if requested != nil && requested.Name != target.previous {
				message += "; current requested release is " + requested.Name
			}
			outcome = cli.New(cli.ExitUnavailable, message)
			return current, client.PhaseDegraded, nil
		}
		if target.name == "" && requested != nil && requested.Name != target.previous && matchesRelease(requested, target) {
			target.name, pinned = requested.Name, requested
		}
		if target.name == "" {
			return current, client.PhasePending, nil
		}
		if pinned != nil && !matchesRelease(pinned, target) {
			outcome = cli.New(cli.ExitGeneral, "release no longer matches the requested deployment; inspect the environment before waiting again")
			return current, client.PhaseDegraded, nil
		}
		if pinned != nil && target.notice != nil {
			target.notice(pinned.Number)
			target.notice = nil
		}
		phase := ""
		if pinned != nil {
			phase = pinned.Status.Phase
		}
		held = heldReason(pinned)
		if held != "" && held != shown {
			fmt.Fprintf(io.ErrOut, "release %d is waiting: %s\n", pinned.Number, held)
			shown = held
		}
		if phase == "" && current.Status.Deployment != nil && current.Status.Deployment.Release.GetName() == target.name {
			phase = current.Status.Deployment.Phase
		}
		switch phase {
		case "Succeeded":
			return current, client.PhaseRunning, nil
		case "Failed":
			message := "release " + target.name + " failed"
			hint := "kupe app releases " + app + " " + env
			if pinned != nil {
				if cause := strings.TrimSpace(pinned.Status.Message); cause != "" {
					message += ": " + cause
				}
				hint += fmt.Sprintf(" --number %d", pinned.Number)
			}
			recovery := ""
			if pinned != nil && pinned.Status.Recovery != nil {
				recovery = pinned.Status.Recovery.Phase
			}
			if recovery == "" && requestedRelease(current) == target.name && current.Status.Recovery != nil {
				recovery = current.Status.Recovery.Phase
			}
			if recovery == "Succeeded" {
				message += "; the previous release is serving again"
			} else if recovery != "" {
				message += "; recovery: " + recovery
			}
			outcome = cli.Wrap(cli.ExitGeneral, "", &releaseFailedError{message: message, terminal: &cmdutil.TerminalPhaseError{Noun: "release", Name: target.name, Phase: "Failed"}}).WithHint(hint)
			return current, client.PhaseDegraded, nil
		case "Superseded":
			message := "release " + target.name + " was superseded"
			if pinned != nil && requested != nil && requested.Number > pinned.Number {
				message += "; current requested release is " + requested.Name
			} else {
				message += "; the newer release name is not available in retained history"
			}
			outcome = cli.New(cli.ExitGeneral, message)
			return current, client.PhaseDegraded, nil
		}
		return current, client.PhasePending, nil
	}
	converge := cmdutil.Converge[*client.AppEnvironment]{ObservedGeneration: func(e *client.AppEnvironment) int64 {
		if e == nil || e.Status == nil {
			return 0
		}
		return e.Status.ObservedGeneration
	}}
	item, err := cmdutil.WaitForConverged(ctx, io, "release", app+"/"+env, get, converge, 0, timeout)
	resume := "kupe app wait " + app + " " + env
	if outcome != nil {
		return item, outcome
	}
	if errors.Is(err, ux.ErrWaitTimeout) {
		name := target.name
		if name == "" {
			name = "not yet observed"
		}
		message := "timed out waiting for release " + name
		if held != "" {
			message += "; it is waiting: " + held
		}
		return item, cli.TimeoutError(message).WithHint("resume wait: " + resume)
	}
	if errors.Is(err, context.Canceled) {
		return item, cli.New(cli.ExitInterrupted, "stopped waiting; the deployment may still be in progress").WithHint("resume wait: " + resume)
	}
	var terminal *cmdutil.TerminalPhaseError
	if errors.As(err, &terminal) {
		return item, cli.New(cli.ExitGeneral, "environment is being deleted; release wait stopped")
	}
	if err != nil {
		return item, releaseRequestError(err, app, env, false)
	}
	return item, nil
}

// heldReason is the platform's sentence for a release it is holding back,
// or "" when the release is not held.
func heldReason(release *client.AppRelease) string {
	if release == nil || release.Status.Phase != client.PhasePending || release.Status.Reason == "" {
		return ""
	}
	return strings.TrimSpace(release.Status.Message)
}

func matchesRelease(release *client.AppRelease, target releaseTarget) bool {
	if target.revision > 0 && release.DeploymentRevision != target.revision {
		return false
	}
	if target.runtime == nil {
		return true
	}
	if !reflect.DeepEqual(effectiveReleaseRuntime(release.Runtime.AppRuntime), effectiveReleaseRuntime(*target.runtime)) {
		return false
	}
	paths := map[string]string{}
	for _, secret := range target.secrets {
		paths[secret.Name] = secret.Path
	}
	keys := map[string][]string{}
	for _, v := range target.runtime.Env {
		if v.ValueFrom != nil {
			ref := v.ValueFrom.SecretKeyRef
			if !slices.Contains(keys[ref.Secret], ref.Key) {
				keys[ref.Secret] = append(keys[ref.Secret], ref.Key)
			}
		}
	}
	if len(keys) != len(release.Runtime.Secrets) {
		return false
	}
	for _, secret := range release.Runtime.Secrets {
		want, exists := keys[secret.Name]
		if !exists || paths[secret.Name] != secret.Path {
			return false
		}
		want, got := slices.Clone(want), slices.Clone(secret.Keys)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(want, got) {
			return false
		}
	}
	return true
}

// Compare the defaulted workload, including semantic quantities. The operator
// canonicalises quantities and default readiness before recording the runtime.
func effectiveReleaseRuntime(runtime client.AppRuntime) client.AppRuntime {
	if len(runtime.Command) == 0 {
		runtime.Command = nil
	}
	if len(runtime.Args) == 0 {
		runtime.Args = nil
	}
	if len(runtime.Env) == 0 {
		runtime.Env = nil
	}
	if runtime.Replicas == nil {
		n := int32(1)
		runtime.Replicas = &n
	}
	// Under autoscaling the operator records replicas as minPods and a zero
	// CPU target as its default, so the stored replicas never decide a match
	// (kupe-control-operator CanonicalRuntime).
	if runtime.Autoscaling != nil {
		autoscaling := *runtime.Autoscaling
		if autoscaling.CPUPercent == 0 {
			autoscaling.CPUPercent = client.DefaultAppCPUPercent
		}
		runtime.Autoscaling = &autoscaling
		minPods := autoscaling.MinPods
		runtime.Replicas = &minPods
	}
	checks := client.AppHealthChecks{}
	if runtime.HealthChecks != nil {
		checks = *runtime.HealthChecks
	}
	if checks.Readiness == nil {
		checks.Readiness = &client.AppProbe{TCP: &struct{}{}}
	}
	runtime.HealthChecks = &checks
	if runtime.Resources != nil {
		resources := *runtime.Resources
		for _, quantity := range []*string{&resources.Requests.CPU, &resources.Requests.Memory, &resources.Limits.CPU, &resources.Limits.Memory} {
			if parsed, err := resource.ParseQuantity(*quantity); err == nil {
				*quantity = parsed.String()
			}
		}
		runtime.Resources = &resources
	}
	return runtime
}

// releaseFailedError prints only its sentence, so a failed release is not
// reported twice, and keeps the TerminalPhaseError for errors.As.
type releaseFailedError struct {
	message  string
	terminal *cmdutil.TerminalPhaseError
}

func (e *releaseFailedError) Error() string { return e.message }
func (e *releaseFailedError) Unwrap() error { return e.terminal }
