package runname

import (
	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newUpdateCmd(f *cli.Factory) *cobra.Command {
	var cluster, output string
	var force bool
	cmd := &cobra.Command{
		Use:     "update NAME",
		Aliases: []string{"move"},
		Short:   "Move a run name to another cluster",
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
			name, err := api.UpdateRunName(cmd.Context(), args[0], client.PatchRunNameRequest{Cluster: cluster}, force)
			if err != nil {
				return translateErr(err)
			}
			return renderOne(f, format, name)
		},
	}
	cmd.Flags().StringVar(&cluster, "cluster", "", "Cluster to move the name to (required)")
	_ = cmd.MarkFlagRequired("cluster")
	cmd.Flags().BoolVar(&force, "force", false, "Send the update without an ETag precondition")
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}
