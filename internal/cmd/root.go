// Package cmd wires the Cobra command tree for the kupe CLI. Every subcommand
// lives in its own subpackage; this package owns the root command, global-flag
// binding, and the Execute entrypoint called from main.
package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/kupecloud/kupe-cli/internal/build"
	"github.com/kupecloud/kupe-cli/internal/cli"
	apikeycmd "github.com/kupecloud/kupe-cli/internal/cmd/apikey"
	appcmd "github.com/kupecloud/kupe-cli/internal/cmd/app"
	authcmd "github.com/kupecloud/kupe-cli/internal/cmd/auth"
	clustercmd "github.com/kupecloud/kupe-cli/internal/cmd/cluster"
	configcmd "github.com/kupecloud/kupe-cli/internal/cmd/config"
	databasecmd "github.com/kupecloud/kupe-cli/internal/cmd/database"
	invoicecmd "github.com/kupecloud/kupe-cli/internal/cmd/invoice"
	jobcmd "github.com/kupecloud/kupe-cli/internal/cmd/job"
	membercmd "github.com/kupecloud/kupe-cli/internal/cmd/member"
	plancmd "github.com/kupecloud/kupe-cli/internal/cmd/plan"
	registrycmd "github.com/kupecloud/kupe-cli/internal/cmd/registry"
	runnamecmd "github.com/kupecloud/kupe-cli/internal/cmd/runname"
	secretcmd "github.com/kupecloud/kupe-cli/internal/cmd/secret"
	tenantcmd "github.com/kupecloud/kupe-cli/internal/cmd/tenant"
	usercmd "github.com/kupecloud/kupe-cli/internal/cmd/user"
	"github.com/kupecloud/kupe-cli/internal/config"
	"github.com/kupecloud/kupe-cli/internal/update"
)

// Execute runs the root command with the given context and returns the exit
// code. The caller (main) passes this to os.Exit.
func Execute(ctx context.Context) int {
	io := cli.System()
	flags := &cli.GlobalFlags{}
	return execute(ctx, io, flags, cli.NewFactory(io, flags), os.Args[1:])
}

// execute is Execute with its inputs injected, so tests can drive the whole
// path, error hints included, with a fake client. The one Factory serves the
// command and the hint, so the config is read once and the hint describes
// the config the command used.
func execute(ctx context.Context, io *cli.IOStreams, flags *cli.GlobalFlags, f *cli.Factory, args []string) int {
	root := newRootCmdWithFactory(io, flags, f)
	root.SetArgs(args)

	err := root.ExecuteContext(ctx)

	// Version notice, after the command has run (M-11). Deliberately last and
	// deliberately silent on failure — see internal/update. Gated on
	// SpinnersEnabled, which is already "stderr is a TTY, not CI, not --quiet,
	// no KUPE_NO_PROGRESS", so scripts and CI logs never see it.
	if notice := updateNotice(ctx, io); notice != "" {
		fmt.Fprintf(io.ErrOut, "\n%s\n", notice)
	}

	if err != nil {
		// Cobra has already surfaced the error message; add a hint block for
		// any *cli.Error that carries one, or for a tenant-access refusal.
		// Multi-line hints are split and each line is indented so the block
		// reads as a coherent group rather than wrapping into one wall of
		// text.
		printErrorHint(io, f, err)
	}
	return cli.ExitCode(err)
}

// updateNotice returns the "newer version available" message, or "" when the
// check is suppressed or has nothing to report. It resolves the cache path from
// the config location so one directory holds everything the CLI writes; an
// unresolvable path disables caching rather than the check.
func updateNotice(ctx context.Context, io *cli.IOStreams) string {
	if !io.SpinnersEnabled {
		return ""
	}
	if os.Getenv("KUPE_NO_UPDATE_CHECK") != "" {
		return ""
	}
	cachePath := ""
	if configPath, err := config.DefaultPath(); err == nil {
		cachePath = update.DefaultCachePath(configPath)
	}
	checker := &update.Checker{CachePath: cachePath}
	return checker.Notice(ctx, build.Version)
}

func newRootCmd(io *cli.IOStreams, flags *cli.GlobalFlags) *cobra.Command {
	return newRootCmdWithFactory(io, flags, cli.NewFactory(io, flags))
}

// newRootCmdWithFactory builds the command tree around an existing Factory,
// which must have been built from the same io and flags.
func newRootCmdWithFactory(io *cli.IOStreams, flags *cli.GlobalFlags, factory *cli.Factory) *cobra.Command {
	root := &cobra.Command{
		Use:   "kupe",
		Short: "Official CLI for Kupe Cloud",
		Long: `kupe is the command-line interface for Kupe Cloud.

Run "kupe auth login" to get started, then "kupe cluster create NAME"
to provision a cluster.

Kupe is in alpha: free to use, no SLA, and nothing is charged.
What that means: https://kupe.cloud/alpha

Full reference: https://docs.kupe.cloud/platform/kupe-cli/`,
		Version:       fmt.Sprintf("%s (commit %s, built %s)", build.Version, build.Commit, build.Date),
		SilenceUsage:  true,
		SilenceErrors: false,

		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			// Apply flag overrides to IOStreams. Construction-time defaults
			// already honour env vars (NO_COLOR, CI); flags trump both.
			if flags.NoColor {
				io.SetColorEnabled(false)
			}
			if flags.Quiet {
				io.SetSpinnersEnabled(false)
			}
			return nil
		},
	}

	flags.Bind(root)
	root.SetHelpTemplate(helpTemplate)
	root.SetUsageTemplate(strings.ReplaceAll(root.UsageTemplate(), "Flags.FlagUsages", "Flags | flagUsages"))
	root.SetFlagErrorFunc(flagParseError)

	root.AddCommand(newVersionCmd(io))
	root.AddCommand(newCompletionCmd())
	root.AddCommand(newManCmd(io))
	root.AddCommand(authcmd.NewCmd(factory))
	root.AddCommand(configcmd.NewCmd(factory))
	root.AddCommand(clustercmd.NewCmd(factory))
	root.AddCommand(apikeycmd.NewCmd(factory))
	root.AddCommand(secretcmd.NewCmd(factory))
	root.AddCommand(databasecmd.NewCmd(factory))
	root.AddCommand(jobcmd.NewCmd(factory))
	root.AddCommand(appcmd.NewCmd(factory))
	root.AddCommand(registrycmd.NewCmd(factory))
	root.AddCommand(runnamecmd.NewCmd(factory))
	root.AddCommand(membercmd.NewCmd(factory))
	root.AddCommand(tenantcmd.NewCmd(factory))
	root.AddCommand(invoicecmd.NewCmd(factory))
	root.AddCommand(plancmd.NewCmd(factory))
	root.AddCommand(usercmd.NewCmd(factory))
	markMisuse(root)

	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)
	return root
}

// flagParseError marks a flag that failed to parse (an unknown flag, a missing
// value, a malformed or out-of-range value) as misuse, exit 2, per the exit
// code table in docs/design.md. Cobra leaves these as plain errors (exit 1);
// it hands every subcommand's parse error to the nearest FlagErrorFunc, so
// setting it on the root covers the whole tree. The message stays pflag's own.
func flagParseError(_ *cobra.Command, err error) error {
	return cli.Wrap(cli.ExitMisuse, "", err)
}

// markMisuse marks the validation cobra runs itself, after parsing, as misuse
// too: a positional-argument error from a command's Args validator (wrong
// count, or a value outside its valid set) and a required flag or flag group
// left unsatisfied. Cobra returns these as plain errors (exit 1). It walks
// the tree once, so call it after every command is added. Messages stay
// cobra's own; an Args error that cli.ExitCode already maps to a code other
// than 1 (a *cli.Error, context.Canceled, an API error) keeps that code.
//
// Required flags and flag groups are checked in PreRunE because cobra runs
// PreRunE immediately before its own ValidateRequiredFlags and
// ValidateFlagGroups; checking one step earlier changes only the exit code.
// A command's own PreRunE (or PreRun) still runs first, as before.
func markMisuse(c *cobra.Command) {
	if args := c.Args; args != nil {
		c.Args = func(cmd *cobra.Command, a []string) error {
			err := args(cmd, a)
			if err == nil || cli.ExitCode(err) != cli.ExitGeneral {
				return err
			}
			return cli.Wrap(cli.ExitMisuse, "", err)
		}
	}
	preE, pre := c.PreRunE, c.PreRun
	c.PreRunE = func(cmd *cobra.Command, a []string) error {
		switch {
		case preE != nil:
			if err := preE(cmd, a); err != nil {
				return err
			}
		case pre != nil:
			pre(cmd, a)
		}
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return cli.Wrap(cli.ExitMisuse, "", err)
		}
		if err := cmd.ValidateFlagGroups(); err != nil {
			return cli.Wrap(cli.ExitMisuse, "", err)
		}
		return nil
	}
	for _, sub := range c.Commands() {
		markMisuse(sub)
	}
}

func init() {
	cobra.AddTemplateFunc("flagUsages", flagUsages)
}

// flagUsages renders flags for help. pflag 1.1 adds "[=true|false]" to every
// bool flag; hiding IsBoolFlag from it keeps the flag name alone.
func flagUsages(flags *pflag.FlagSet) string {
	type plainValue struct{ pflag.Value }
	shown := pflag.NewFlagSet("", pflag.ContinueOnError)
	shown.SortFlags = flags.SortFlags
	flags.VisitAll(func(f *pflag.Flag) {
		c := *f
		if c.Value.Type() == "bool" {
			c.Value = plainValue{f.Value}
		}
		shown.AddFlag(&c)
	})
	return shown.FlagUsages()
}

// helpTemplate trims Cobra's default to remove the noisy trailing "Use ..."
// suggestion line.
const helpTemplate = `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`
