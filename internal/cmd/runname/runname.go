// Package runname wires the commands for claiming and managing kupe.run names.
package runname

import (
	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

// NewCmd returns the run-name command group.
func NewCmd(f *cli.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "run-name",
		Aliases: []string{"run-names", "rn"},
		Short:   "Claim and manage kupe.run names",
	}
	cmd.AddCommand(newCheckCmd(f), newCreateCmd(f), newListCmd(f), newGetCmd(f), newUpdateCmd(f), newDeleteCmd(f))
	return cmd
}

func renderOne(f *cli.Factory, format *printer.Format, name *client.RunName) error {
	return printer.RenderOne(f.IOStreams.Out, format, name, printer.RunNameDetailColumns(), func(item *client.RunName) string { return item.Name })
}
