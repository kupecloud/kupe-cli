package job

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

type options struct {
	image, account, cron, zone                 string
	command, args, setEnv, secretEnv, unsetEnv []string
	cpu, memory, cpuLimit, memoryLimit         string
	timeout, waitTimeout                       time.Duration
	retries                                    int64
	allowInput, paused, wait                   bool
	noCommand, noArgs, noAccount, noSchedule   bool
	output                                     string
	env                                        []client.JobEnv
}

func (o *options) register(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.StringVar(&o.image, "image", "", "Image tag or digest. The image must run as a numbered non-root user. A digest is not checked for this.")
	flags.StringArrayVar(&o.command, "command", nil, "Command element, in order (repeatable)")
	flags.StringArrayVar(&o.args, "arg", nil, "Argument, in order (repeatable)")
	flags.StringArrayVar(&o.setEnv, "set-env", nil, "Set a variable as NAME=VALUE (repeatable)")
	flags.StringArrayVar(&o.secretEnv, "secret-env", nil, "Set a variable as VAR=SECRET:KEY from a Secret in the job's namespace (repeatable)")
	flags.StringVar(&o.account, "service-account", "", "ServiceAccount in the job's namespace that the job runs as, for access to the cluster. Create it and its permissions yourself. Without it the job has no cluster access. Anyone who can start the job, run-jobs API keys included, starts it with this access. The job can be Ready while the ServiceAccount is missing. Its runs then fail after 5 minutes. Check the ServiceAccount exists.")
	flags.StringVar(&o.cpu, "cpu", "", "CPU request")
	flags.StringVar(&o.memory, "memory", "", "Memory request")
	flags.StringVar(&o.cpuLimit, "cpu-limit", "", "CPU limit")
	flags.StringVar(&o.memoryLimit, "memory-limit", "", "Memory limit")
	flags.DurationVar(&o.timeout, "timeout", 0, "Time limit per run in whole seconds (1m to 24h)")
	flags.Int64Var(&o.retries, "retries", 0, "Retries after a failed attempt (0 to 3)")
	flags.BoolVar(&o.allowInput, "allow-run-input", false, "Allow a run to start with its own input")
	flags.StringVar(&o.cron, "schedule", "", "Cron expression for scheduled runs")
	flags.StringVar(&o.zone, "time-zone", "", "Time zone for --schedule")
	flags.BoolVar(&o.paused, "paused", false, "Pause scheduled runs")
	flags.BoolVar(&o.wait, "wait", true, "Wait for the job to be ready")
	flags.DurationVar(&o.waitTimeout, "wait-timeout", 10*time.Minute, "Give up waiting after this long")
	flags.StringVarP(&o.output, "output", "o", "", printer.OutputHelpGet)
}

func (o *options) validate(flags *pflag.FlagSet) error {
	for _, pair := range [][2]string{{"command", "no-command"}, {"arg", "no-args"}, {"service-account", "no-service-account"}, {"schedule", "no-schedule"}} {
		if flags.Changed(pair[0]) && flags.Changed(pair[1]) {
			return cli.MisuseError(fmt.Sprintf("--%s and --%s cannot be used together", pair[0], pair[1]))
		}
	}
	for _, key := range []string{"time-zone", "paused"} {
		if flags.Changed(key) && !flags.Changed("schedule") {
			return cli.MisuseError("--" + key + " needs --schedule")
		}
	}
	if flags.Changed("timeout") && (o.timeout < time.Minute || o.timeout > 24*time.Hour || o.timeout%time.Second != 0) {
		return cli.MisuseError("--timeout must be a whole number of seconds between 1m and 24h")
	}
	if o.retries < 0 || o.retries > 3 {
		return cli.MisuseError("--retries must be between 0 and 3")
	}
	if flags.Changed("image") && !validImage(o.image) {
		return cli.MisuseError("image must be a tag or digest reference of at most 512 characters")
	}
	return o.parseEnv()
}

func (o *options) resources(flags *pflag.FlagSet, current client.AppResources) *client.AppResources {
	if !flags.Changed("cpu") && !flags.Changed("memory") && !flags.Changed("cpu-limit") && !flags.Changed("memory-limit") {
		return nil
	}
	if flags.Changed("cpu") {
		current.Requests.CPU = o.cpu
	}
	if flags.Changed("memory") {
		current.Requests.Memory = o.memory
	}
	if flags.Changed("cpu-limit") {
		current.Limits.CPU = o.cpuLimit
	}
	if flags.Changed("memory-limit") {
		current.Limits.Memory = o.memoryLimit
	}
	return &current
}

func splitAssignment(value, flag string) (string, string, error) {
	name, value, ok := strings.Cut(value, "=")
	if !ok || name == "" {
		return "", "", cli.MisuseError(flag + " must use NAME=VALUE")
	}
	return name, value, nil
}

func (o *options) parseEnv() error {
	o.env = nil
	for _, entry := range o.setEnv {
		name, value, err := splitAssignment(entry, "--set-env")
		if err != nil {
			return err
		}
		replaceEnv(&o.env, client.JobEnv{Name: name, Value: &value})
	}
	for _, entry := range o.secretEnv {
		name, value, err := splitAssignment(entry, "--secret-env")
		if err != nil {
			return err
		}
		secret, key, ok := strings.Cut(value, ":")
		if !ok || secret == "" || key == "" {
			return cli.MisuseError("--secret-env must use VAR=SECRET:KEY")
		}
		replaceEnv(&o.env, client.JobEnv{Name: name, ValueFrom: &client.JobValueFrom{
			SecretKeyRef: client.JobSecretKeyRef{Name: secret, Key: key},
		}})
	}
	for _, e := range o.env {
		if slices.Contains(o.unsetEnv, e.Name) {
			return cli.MisuseError("cannot set and unset the same variable")
		}
	}
	return nil
}

func replaceEnv(entries *[]client.JobEnv, next client.JobEnv) {
	for i := range *entries {
		if (*entries)[i].Name == next.Name {
			(*entries)[i] = next
			return
		}
	}
	*entries = append(*entries, next)
}

func validImage(image string) bool {
	if image == "" || len(image) > 512 || strings.IndexFunc(image, unicode.IsSpace) >= 0 || strings.IndexFunc(image, unicode.IsControl) >= 0 {
		return false
	}
	return !strings.ContainsAny(image, "@\"'\\?#") || digestImage.MatchString(image)
}

var digestImage = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?((\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?|:[0-9]{1,5})/[a-z0-9]+(([._]|__|-+)[a-z0-9]+)*(/[a-z0-9]+(([._]|__|-+)[a-z0-9]+)*)*@sha256:[a-f0-9]{64}$`)

func (o *options) resolveImage(ctx context.Context, io *cli.IOStreams, api client.Interface) error {
	if o.image == "" || digestImage.MatchString(o.image) {
		return nil
	}
	item, err := api.ResolveAppImage(ctx, o.image)
	if err != nil {
		return imageError(err)
	}
	if item == nil || !digestImage.MatchString(item.Reference) {
		return cli.New(cli.ExitUnavailable, "image resolver returned an invalid digest reference")
	}
	o.image = item.Reference
	fmt.Fprintln(io.ErrOut, "image", o.image)
	return nil
}

func imageError(err error) error {
	var api *client.APIError
	if !errors.As(err, &api) {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		var setup *client.RequestNotSentError
		if errors.As(err, &setup) && setup.TokenResolution {
			return cli.AuthError("could not resolve credentials; request was not sent")
		}
		return cli.New(cli.ExitUnavailable, "could not reach the image resolver")
	}
	cause := cmdutil.SafeRequestCause(err)
	switch api.Code {
	case "apps_unavailable":
		refusal := *api
		refusal.Code = client.JobCodeUnavailable
		refusal.Message = "jobs are not available on this platform"
		return cmdutil.TranslateCommon("job", "", &refusal)
	case "registries_unavailable":
		return cli.Wrap(cli.ExitUnavailable, "registry is not available on this platform", cause)
	case "image_not_found":
		return cli.Wrap(cli.ExitNotFound, "image not found or not accessible", cause)
	case "image_unavailable":
		result := cli.Wrap(cli.ExitUnavailable, "image registry is temporarily unavailable", cause)
		if api.RetryAfter > 0 {
			return result.WithHint(fmt.Sprintf("try again in %s", api.RetryAfter))
		}
		return result
	case "image_platform_unsupported":
		return cli.Wrap(cli.ExitMisuse, "image does not support linux/amd64", cause)
	case "image_policy_denied":
		return cli.WrapAPI(cli.ExitMisuse, "image must use an approved registry and a non-root numeric USER (for example USER 101)", err)
	}
	if client.IsServerError(err) {
		return cli.Wrap(cli.ExitUnavailable, "The Kupe API is temporarily unavailable", cause)
	}
	return translateJobErr(err, "")
}
