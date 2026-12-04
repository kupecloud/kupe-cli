package secret

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newTagCmd(f *cli.Factory) *cobra.Command {
	return cmdutil.TagCmd(f, cmdutil.Tagger[client.Secret]{
		Noun: "secret", Use: "NAME",
		Tags: func(item *client.Secret) map[string]string { return item.Tags },
		Render: func(io *cli.IOStreams, format *printer.Format, item *client.Secret) error {
			return renderOne(io.Out, io.ColorEnabled, format, item)
		},
		Update: func(ctx context.Context, api client.Interface, args []string, mutate func(*client.Secret) *map[string]string) (*client.Secret, error) {
			return api.UpdateSecretRMW(ctx, args[0], func(current *client.Secret) *client.PatchSecretRequest {
				tags := mutate(current)
				if tags == nil {
					return nil
				}
				return &client.PatchSecretRequest{Tags: tags}
			})
		},
	})
}
