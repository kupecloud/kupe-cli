package job

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newCancelCmd(f *cli.Factory) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "cancel NAME RUN",
		Short: "Cancel a job run",
		Long:  "Only runs started through Kupe can be cancelled here. To stop a scheduled run, open it in the cluster in the console and delete it.",
		Args:  cobra.MatchAll(cobra.ExactArgs(2), validateRunArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			item, err := api.CancelJobRun(cmd.Context(), args[0], args[1])
			if err != nil {
				return runRequestError(err, args[0])
			}
			if format.Kind != printer.Table {
				return printer.JobRun.One(f.IOStreams, format, item)
			}
			status := "is being cancelled"
			if item.Status.State == "Cancelled" {
				status = "is already cancelled"
			}
			fmt.Fprintf(f.IOStreams.Out, "run %s %s\n", item.ID, status)
			return nil
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}
