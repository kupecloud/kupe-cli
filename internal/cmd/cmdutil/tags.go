package cmdutil

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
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
