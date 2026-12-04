package registry

import (
	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

func newConnectionTagCmd(f *cli.Factory) *cobra.Command {
	service := cmdutil.Service[client.RegistryBinding, client.CreateRegistryBindingRequest, client.PatchRegistryBindingRequest]{
		Noun: connectionNoun,
		API: func(api client.Interface) client.ResourceAPI[client.RegistryBinding, client.CreateRegistryBindingRequest, client.PatchRegistryBindingRequest] {
			return api.RegistryBindings(client.RegistryName)
		},
		Tags:    func(item *client.RegistryBinding) map[string]string { return item.Tags },
		Printer: printer.RegistryBinding.Resource, Translate: translateErr,
	}
	tagger := service.Tagger(func(tags *map[string]string) *client.PatchRegistryBindingRequest {
		return &client.PatchRegistryBindingRequest{Tags: tags}
	})
	tagger.Use = "CLUSTER"
	tagger.Render = printer.RegistryBinding.One
	return cmdutil.TagCmd(f, tagger)
}
