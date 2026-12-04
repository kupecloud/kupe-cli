package database

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newBindingTagCmd(f *cli.Factory) *cobra.Command {
	return cmdutil.TagCmd(f, cmdutil.Tagger[client.DatabaseBinding]{
		Noun: bindingNoun, Use: "DATABASE NAME",
		Tags:      func(item *client.DatabaseBinding) map[string]string { return item.Tags },
		Render:    printer.DatabaseBinding.One,
		Translate: func(err error, args []string) error { return translateErr(err, args[0]) },
		Update: func(ctx context.Context, api client.Interface, args []string, mutate func(*client.DatabaseBinding) *map[string]string) (*client.DatabaseBinding, error) {
			return api.UpdateDatabaseBindingRMW(ctx, args[0], args[1], func(current *client.DatabaseBinding) *client.PatchDatabaseBindingRequest {
				tags := mutate(current)
				if tags == nil {
					return nil
				}
				return &client.PatchDatabaseBindingRequest{Tags: tags}
			})
		},
	})
}
