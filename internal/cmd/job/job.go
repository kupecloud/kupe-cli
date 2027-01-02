// Package job manages jobs on a tenant's clusters.
package job

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

var service = cmdutil.Service[client.Job, client.CreateJobRequest, client.PatchJobRequest]{
	Noun:  "job",
	API:   client.Interface.Jobs,
	Phase: func(j *client.Job) string { return j.Status.Phase },
	Converge: cmdutil.Converge[*client.Job]{
		Target: client.PhaseReady,
		ObservedGeneration: func(j *client.Job) int64 {
			if j.Status.Phase == client.PhaseFailed {
				return j.ReadyCondition().ObservedGeneration
			}
			return j.Status.ObservedGeneration
		},
	},
	Printer:   printer.Job,
	Tags:      func(j *client.Job) map[string]string { return j.Tags },
	Translate: translateJobErr,
}

// NewCmd builds the job command tree.
func NewCmd(f *cli.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "Manage jobs on your clusters",
		Long: `A job runs one container on a cluster, with an optional schedule.
Read logs with kubectl or in the console.`,
	}
	list := service.ListCmd(f, cmdutil.Help{Short: "List jobs"})
	list.Args = cobra.NoArgs
	cmd.AddCommand(list,
		service.GetCmd(f, cmdutil.Help{
			Short: "Show a job and its status",
			Long:  "Show the job's settings and the message from its last apply. Tables show variable names and sources. JSON and YAML include literal values.",
		}),
		newCreateCmd(f), newUpdateCmd(f), newPauseCmd(f, true), newPauseCmd(f, false),
		service.DeleteCmd(f, cmdutil.Delete{
			Help:        cmdutil.Help{Short: "Delete a job"},
			WaitTimeout: 10 * time.Minute,
		}),
		newWaitCmd(f),
		newRunCmd(f), newRunsCmd(f), newCancelCmd(f),
		cmdutil.TagCmd(f, service.Tagger(func(tags *map[string]string) *client.PatchJobRequest {
			return &client.PatchJobRequest{Tags: tags}
		})),
	)
	return cmd
}

func newWaitCmd(f *cli.Factory) *cobra.Command {
	var phase string
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "wait NAME",
		Short: "Wait for a job to be ready or deleted",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := cmdutil.NormalizePhase(phase)
			if target != client.PhaseReady && target != cmdutil.PhaseDeleted {
				return cli.MisuseError(fmt.Sprintf("unsupported --for value %q", phase)).WithHint("valid phases: ready | deleted")
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			return service.RunWait(cmd.Context(), f.IOStreams, api, args[0], phase, timeout)
		},
	}
	cmd.Flags().StringVar(&phase, "for", "ready", "Wait for ready or deleted")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "Give up after this long")
	return cmd
}

func translateJobErr(err error, name string) error {
	if errors.Is(err, client.ErrRMWContention) {
		return cli.Wrap(cli.ExitConflict, fmt.Sprintf("job %q changed while it was being updated", name), err)
	}
	if client.ErrorCode(err) == "" && !client.IsUnknownRoute(err) {
		switch {
		case client.IsNotFound(err) && name != "":
			return cli.WrapAPI(cli.ExitNotFound, fmt.Sprintf("job %q not found", name), err)
		case client.IsConflict(err) && strings.Contains(err.Error(), "already exists"):
			return cli.WrapAPI(cli.ExitConflict, fmt.Sprintf("job %q already exists", name), err)
		}
	}
	return cmdutil.TranslateCommon("job", name, err)
}
