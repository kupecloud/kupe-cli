package app

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
)

func newEnvTagCmd(f *cli.Factory) *cobra.Command {
	build := func(parent string) cmdutil.Tagger[client.AppEnvironment] {
		return envService(parent).Tagger(func(tags *map[string]string) *client.PatchAppEnvironmentRequest {
			return &client.PatchAppEnvironmentRequest{Tags: tags}
		})
	}
	tagger := build("")
	tagger.Noun, tagger.Use = "app environment", "APP ENV"
	tagger.Update = func(ctx context.Context, api client.Interface, args []string, mutate func(*client.AppEnvironment) *map[string]string) (*client.AppEnvironment, error) {
		return build(args[0]).Update(ctx, api, args[1:], mutate)
	}
	tagger.Translate = func(err error, args []string) error { return build(args[0]).Translate(err, args[1:]) }
	return cmdutil.TagCmd(f, tagger)
}
