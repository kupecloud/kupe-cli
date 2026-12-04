package secret

import (
	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newListCmd(f *cli.Factory) *cobra.Command {
	var tags []string
	var output string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List secrets in the tenant",
		Example: `  kupe secret list
  kupe secret list -o wide
  kupe secret list -o json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			list, err := api.ListSecrets(cmd.Context(), tags...)
			if err != nil {
				return err
			}
			return renderList(f.IOStreams.Out, f.IOStreams.ColorEnabled, format, list)
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpList)
	cmdutil.AddTagFilterFlag(cmd, &tags)
	return cmd
}
