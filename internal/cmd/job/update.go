package job

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newUpdateCmd(f *cli.Factory) *cobra.Command {
	var o options
	cmd := &cobra.Command{
		Use:   "update NAME",
		Short: "Change a job's settings",
		Long: `A change applies to future runs. Repeating --command or --arg replaces
the whole list. Changing the schedule keeps its time zone and paused state
unless you also set --time-zone or --paused.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			if err := o.validate(flags); err != nil {
				return err
			}
			if !o.hasChanges(flags) {
				return cli.MisuseError("nothing to update: pass at least one of --image, --command, --arg, --set-env, --schedule or another setting")
			}
			format, err := printer.Resolve(f, o.output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			if err := o.resolveImage(cmd.Context(), f.IOStreams, api); err != nil {
				return err
			}
			var patchErr error
			item, err := api.Jobs().UpdateRMW(cmd.Context(), args[0], func(current *client.Job) *client.PatchJobRequest {
				var patch *client.PatchJobRequest
				patch, patchErr = o.patch(flags, current)
				return patch
			})
			if patchErr != nil {
				return patchErr
			}
			if err != nil {
				return translateJobErr(err, args[0])
			}
			return o.finish(cmd.Context(), f.IOStreams, api, format, item, "updated")
		},
	}
	o.register(cmd)
	cmd.Flags().StringArrayVar(&o.unsetEnv, "unset-env", nil, "Remove a variable by name (repeatable)")
	cmd.Flags().BoolVar(&o.noCommand, "no-command", false, "Clear the command")
	cmd.Flags().BoolVar(&o.noArgs, "no-args", false, "Clear all arguments")
	cmd.Flags().BoolVar(&o.noAccount, "no-service-account", false, "Remove the ServiceAccount")
	cmd.Flags().BoolVar(&o.noSchedule, "no-schedule", false, "Remove the schedule")
	return cmd
}

func (o *options) hasChanges(flags *pflag.FlagSet) bool {
	if o.noCommand || o.noArgs || o.noAccount || o.noSchedule {
		return true
	}
	for _, name := range []string{
		"image", "command", "arg", "set-env", "secret-env", "unset-env", "service-account",
		"cpu", "memory", "cpu-limit", "memory-limit", "timeout", "retries", "allow-run-input",
		"schedule", "time-zone", "paused",
	} {
		if flags.Changed(name) {
			return true
		}
	}
	return false
}

func (o *options) patch(flags *pflag.FlagSet, current *client.Job) (*client.PatchJobRequest, error) {
	req := &client.PatchJobRequest{
		Resources: o.resources(flags, current.Resources),
	}
	if flags.Changed("image") {
		req.Image = &o.image
	}
	if flags.Changed("command") {
		req.Command = &o.command
	} else if o.noCommand {
		req.Command = &[]string{}
	}
	if flags.Changed("arg") {
		req.Args = &o.args
	} else if o.noArgs {
		req.Args = &[]string{}
	}
	if len(o.env) > 0 || len(o.unsetEnv) > 0 {
		env := o.mergeEnv(current.Env)
		req.Env = &env
	}
	if flags.Changed("service-account") {
		raw, err := json.Marshal(o.account)
		if err != nil {
			return nil, fmt.Errorf("encode service account: %w", err)
		}
		req.ServiceAccountName = raw
	} else if o.noAccount {
		req.ServiceAccountName = json.RawMessage("null")
	}
	if flags.Changed("timeout") {
		seconds := int64(o.timeout.Seconds())
		req.TimeoutSeconds = &seconds
	}
	if flags.Changed("retries") {
		req.Retries = &o.retries
	}
	if flags.Changed("allow-run-input") {
		req.AllowRunInput = &o.allowInput
	}
	if flags.Changed("schedule") {
		raw, err := json.Marshal(o.schedule(flags, current.Schedule))
		if err != nil {
			return nil, fmt.Errorf("encode schedule: %w", err)
		}
		req.Schedule = raw
	} else if o.noSchedule {
		req.Schedule = json.RawMessage("null")
	}
	return req, nil
}

func (o *options) schedule(flags *pflag.FlagSet, current *client.JobSchedule) any {
	if current == nil {
		return o.createSchedule(flags)
	}
	next := *current
	next.Cron = o.cron
	if flags.Changed("time-zone") {
		next.TimeZone = o.zone
	}
	if flags.Changed("paused") {
		next.Paused = o.paused
	}
	return next
}

// Rebuild the list from each fresh read, preserving the order of existing
// variables and the changes made by another writer before an ETag retry.
func (o *options) mergeEnv(current []client.JobEnv) []client.JobEnv {
	env := make([]client.JobEnv, 0, len(current)+len(o.env))
	for _, e := range current {
		if !slices.Contains(o.unsetEnv, e.Name) {
			env = append(env, e)
		}
	}
	for _, next := range o.env {
		replaceEnv(&env, next)
	}
	return env
}
