package runname

import (
	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newCreateCmd(f *cli.Factory) *cobra.Command {
	var cluster, output string
	cmd := &cobra.Command{
		Use:     "create NAME",
		Aliases: []string{"claim"},
		Short:   "Claim a kupe.run name on a cluster",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cluster == "" {
				return cli.MisuseError("--cluster must name a cluster")
			}
			format, err := printer.Resolve(f, output)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			name, err := api.CreateRunName(cmd.Context(), client.CreateRunNameRequest{Name: args[0], Cluster: cluster})
			if err != nil {
				return translateErr(err)
			}
			return renderOne(f, format, name)
		},
	}
	cmd.Flags().StringVar(&cluster, "cluster", "", "Cluster to claim the name on (required)")
	_ = cmd.MarkFlagRequired("cluster")
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}
