package runname

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newCheckCmd(f *cli.Factory) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "check NAME",
		Short: "Check whether a kupe.run name is available",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch output {
			case "", "text", "json":
			default:
				return cli.MisuseError(fmt.Sprintf("unsupported output format %q (expected one of: text, json)", output))
			}
			api, err := f.Client()
			if err != nil {
				return err
			}
			availability, err := api.CheckRunName(cmd.Context(), args[0])
			if err != nil {
				return translateErr(err)
			}
			if output == "json" {
				if err := printer.PrintJSON(f.IOStreams.Out, availability); err != nil {
					return err
				}
			}
			message := availabilityMessage(availability)
			if !availability.Available {
				return cli.ConflictError(message)
			}
			if output != "json" {
				_, err = fmt.Fprintln(f.IOStreams.Out, message)
			}
			return err
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpToggle)
	return cmd
}

func availabilityMessage(availability *client.RunNameAvailability) string {
	host := availability.Name + ".kupe.run"
	if availability.Available {
		if availability.Reason == "cooling_down" {
			return host + " is available: you released it and can claim it again"
		}
		return host + " is available"
	}
	message := host + " is not available"
	switch availability.Reason {
	case "taken", "reserved":
		return message + ": " + availability.Reason
	case "invalid":
		return message + ": not a valid name"
	case "cooling_down":
		return message + ": cooling down"
	default:
		return message
	}
}
