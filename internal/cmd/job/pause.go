package job

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newPauseCmd(f *cli.Factory, pause bool) *cobra.Command {
	verb, action := "resume", "resumed"
	schedule := json.RawMessage(`{"paused":false}`)
	if pause {
		verb, action = "pause", "paused"
		schedule = json.RawMessage(`{"paused":true}`)
	}
	var output string
	cmd := &cobra.Command{
		Use:   verb + " NAME",
		Short: verb + " scheduled runs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			changed := false
			item, err := api.Jobs().UpdateRMW(cmd.Context(), args[0], func(current *client.Job) *client.PatchJobRequest {
				changed = current.Schedule != nil && current.Schedule.Paused != pause
				if !changed {
					return nil
				}
				return &client.PatchJobRequest{Schedule: schedule}
			})
			if err != nil {
				return translateJobErr(err, args[0])
			}
			if item.Schedule == nil {
				return cli.MisuseError(fmt.Sprintf("job %q has no schedule", args[0]))
			}
			message := action
			if !changed {
				message = "already " + action
			} else if !pause {
				fmt.Fprintln(f.IOStreams.ErrOut, "A run that was due in the last 5 minutes may start now. Older ones are not started.")
			}
			return (&options{}).finish(cmd.Context(), f.IOStreams, api, format, item, message)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}
