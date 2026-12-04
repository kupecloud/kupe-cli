package cmdutil

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

// ParseTagFlags parses tag assignments without normalising keys or values.
// The API passes validation to the admission webhook.
func ParseTagFlags(flags []string) (map[string]string, error) {
	tags := make(map[string]string, len(flags))
	for _, flag := range flags {
		key, value, ok := strings.Cut(flag, "=")
		if !ok {
			return nil, cli.MisuseError("use --tag key=value (value may be empty: key=)")
		}
		if key == "" {
			return nil, cli.MisuseError("tag key must not be empty")
		}
		if _, exists := tags[key]; exists {
			return nil, cli.MisuseError(fmt.Sprintf("tag key %q given twice", key))
		}
		tags[key] = value
	}
	return tags, nil
}

// AddTagFilterFlag registers repeatable predicates, preserving commas and '='.
func AddTagFilterFlag(cmd *cobra.Command, tags *[]string) {
	cmd.Flags().StringArrayVar(tags, "tag", nil, "Only list items with this tag: key or key=value; repeat to require all of them")
}

// AddTagFlag registers create assignments, preserving commas and '='. The
// optional noun makes the help specific to the resource being created.
func AddTagFlag(cmd *cobra.Command, tags *[]string, noun ...string) {
	resource := "resource"
	if len(noun) > 0 {
		resource = noun[0]
	}
	cmd.Flags().StringArrayVar(tags, "tag", nil, "Tag to set on the new "+resource+": key=value; repeat for more")
}

// Tagger adapts a resource's guarded update and printer to the shared tag verbs.
// Use contains only resource arguments (NAME, APP ENV, or empty for a singleton).
// Tags reads user tags only. A nil mutation is a no-op; an empty map clears tags.
type Tagger[T any] struct {
	Noun      string
	Use       string
	Tags      func(*T) map[string]string
	Update    func(context.Context, client.Interface, []string, func(*T) *map[string]string) (*T, error)
	Render    func(*cli.IOStreams, *printer.Format, *T) error
	Translate func(error, []string) error
}

// TagCmd builds the one set/remove/clear implementation for every taggable kind.
func TagCmd[T any](f *cli.Factory, tagger Tagger[T]) *cobra.Command {
	group := &cobra.Command{Use: "tag", Short: "Manage user tags on the " + tagger.Noun,
		Long: "Set, remove or clear user tags. Platform tags are read-only. Tag edits do not deploy or restart workloads. Concurrent edits are re-read and retried once."}
	count := len(strings.Fields(tagger.Use))
	for _, verb := range []string{"set", "remove", "clear"} {
		var flags []string
		var output string
		use := strings.TrimSpace(verb + " " + tagger.Use)
		args := cobra.ExactArgs(count)
		if verb == "remove" {
			use += " KEY [KEY…]"
			args = cobra.MinimumNArgs(count + 1)
		}
		cmd := &cobra.Command{Use: use, Short: strings.ToUpper(verb[:1]) + verb[1:] + " user tags", Args: args,
			RunE: func(cmd *cobra.Command, args []string) error {
				assignments, err := ParseTagFlags(flags)
				if err != nil {
					return err
				}
				if verb == "set" && len(assignments) == 0 {
					return cli.MisuseError("--tag is required (at least once)")
				}
				format, err := printer.Resolve(f, output)
				if err != nil {
					return err
				}
				api, err := f.Client()
				if err != nil {
					return err
				}
				var mutationErr error
				unchanged := false
				item, err := tagger.Update(cmd.Context(), api, args[:count], func(current *T) *map[string]string {
					mutationErr = nil
					unchanged = false
					before := tagger.Tags(current)
					after := make(map[string]string, len(before))
					if verb != "clear" {
						maps.Copy(after, before)
					}
					switch verb {
					case "set":
						maps.Copy(after, assignments)
					case "remove":
						for _, key := range args[count:] {
							if _, ok := before[key]; !ok {
								subject := tagger.Noun
								if count > 0 {
									subject += fmt.Sprintf(" %q", args[count-1])
								}
								mutationErr = cli.NotFoundError(fmt.Sprintf("%s has no tag %q", subject, key))
								return nil
							}
							delete(after, key)
						}
					}
					if maps.Equal(before, after) {
						unchanged = true
						return nil
					}
					return &after
				})
				if mutationErr != nil {
					return mutationErr
				}
				if err != nil {
					if tagger.Translate != nil {
						return tagger.Translate(err, args[:count])
					}
					return err
				}
				if unchanged {
					fmt.Fprintln(f.IOStreams.ErrOut, "Tags unchanged: nothing to update.")
				}
				return tagger.Render(f.IOStreams, format, item)
			}}
		if verb == "set" {
			cmd.Flags().StringArrayVar(&flags, "tag", nil, "Tag to set: key=value; repeat for more")
		}
		cmd.Flags().StringVarP(&output, "output", "o", "", printer.OutputHelpGet)
		group.AddCommand(cmd)
	}
	return group
}
