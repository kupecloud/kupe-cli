package job

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

const runsHelp = "Shows runs started through Kupe. Scheduled runs are on the job's page in the console."

func newRunsCmd(f *cli.Factory) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "runs NAME [RUN]",
		Short: "List job runs or show one run",
		Long:  runsHelp,
		Args:  cobra.MatchAll(cobra.RangeArgs(1, 2), validateRunArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			job := args[0]
			if len(args) == 2 {
				item, err := api.GetJobRun(cmd.Context(), job, args[1])
				if err != nil {
					return runRequestError(err, job)
				}
				return printer.JobRun.One(f.IOStreams, format, item)
			}
			items, err := api.ListJobRuns(cmd.Context(), job)
			if err != nil {
				return runRequestError(err, job)
			}
			if len(items) == 0 {
				fmt.Fprintln(f.IOStreams.ErrOut, runsHelp)
				if format.Kind == printer.Table || format.Kind == printer.Wide {
					return nil
				}
				items = []client.JobRun{}
			}
			return printer.JobRun.List(f.IOStreams, format, items)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpList)
	return cmd
}
