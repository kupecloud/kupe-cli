package runname

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

func newDeleteCmd(f *cli.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:     "delete NAME",
		Aliases: []string{"release"},
		Short:   "Release a kupe.run name",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			prompt := fmt.Sprintf("Release %s.kupe.run? Nobody else can claim it for 30 days.", name)
			if err := cli.ConfirmAction(f.IOStreams, yes, "release", prompt); err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			if err := api.DeleteRunName(cmd.Context(), name); err != nil {
				return translateErr(err)
			}
			_, err = fmt.Fprintf(f.IOStreams.Out, "run-name/%s release requested\n", name)
			return err
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation")
	return cmd
}
