package job

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newCreateCmd(f *cli.Factory) *cobra.Command {
	var o options
	var cluster, namespace string
	var tags []string
	cmd := &cobra.Command{
		Use:     "create NAME",
		Short:   "Create a job on a cluster",
		Args:    cobra.ExactArgs(1),
		Example: `  kupe job create nightly-report --cluster prod --namespace reports --image registry.example/report:1.4 --schedule "0 2 * * *"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := o.validate(cmd.Flags()); err != nil {
				return err
			}
			parsed, err := cmdutil.ParseTagFlags(tags)
			if err != nil {
				return err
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
			req := o.createRequest(cmd.Flags())
			req.Name, req.Cluster, req.Namespace, req.Tags = args[0], cluster, namespace, parsed
			item, _, err := api.Jobs().Create(cmd.Context(), req)
			if err != nil {
				return translateJobErr(err, req.Name)
			}
			return o.finish(cmd.Context(), f.IOStreams, api, format, item, "created")
		},
	}
	o.register(cmd)
	cmd.Flags().StringVar(&cluster, "cluster", "", "Cluster to run on")
	cmd.Flags().StringVar(&namespace, "namespace", "", "Namespace to run in")
	cmdutil.AddTagFlag(cmd, &tags, "job")
	for _, key := range []string{"cluster", "namespace", "image"} {
		_ = cmd.MarkFlagRequired(key)
	}
	return cmd
}

func (o *options) createRequest(flags *pflag.FlagSet) client.CreateJobRequest {
	req := client.CreateJobRequest{
		Image: o.image, Command: o.command, Args: o.args, Env: o.env,
		Resources: o.resources(flags, client.DefaultJobResources()),
	}
	if flags.Changed("service-account") {
		req.ServiceAccountName = &o.account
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
		req.Schedule = o.createSchedule(flags)
	}
	return req
}

func (o *options) createSchedule(flags *pflag.FlagSet) *client.CreateJobSchedule {
	schedule := &client.CreateJobSchedule{Cron: o.cron}
	if flags.Changed("time-zone") {
		schedule.TimeZone = &o.zone
	}
	if flags.Changed("paused") {
		schedule.Paused = &o.paused
	}
	return schedule
}

func (o *options) finish(ctx context.Context, io *cli.IOStreams, api client.Interface, format *printer.Format, item *client.Job, action string) error {
	if format.Kind == printer.Table {
		fmt.Fprintf(io.Out, "job/%s %s\n", item.Name, action)
	}
	if o.wait {
		name := item.Name
		last, err := service.WaitForConverged(ctx, io, api, name, item.Generation, o.waitTimeout)
		if err != nil {
			var terminal *cmdutil.TerminalPhaseError
			if errors.As(err, &terminal) && terminal.Phase == client.PhaseFailed && last != nil {
				if message := last.ReadyCondition().Message; message != "" {
					return cli.New(cli.ExitGeneral, message).WithHint("check status:  kupe job get " + name)
				}
			}
			verb := "create"
			if action == "updated" {
				verb = "update"
			}
			return service.MapWaitErr(err, name, verb)
		}
		item = last
	}
	if format.Kind != printer.Table {
		return printer.Job.One(io, format, item)
	}
	return nil
}
