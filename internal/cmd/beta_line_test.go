package cmd

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

// betaLine is the exact line docs-public platform/kupe-cli.mdx shows under
// `kupe version`. Change the two together.
const betaLine = "Kupe is in beta. See https://kupe.cloud/beta"

func TestVersionPrintsBetaLine(t *testing.T) {
	t.Setenv("KUPE_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	io, out, _ := cli.Test()
	root := newRootCmd(io, &cli.GlobalFlags{})
	root.SetArgs([]string{"version"})
	if err := root.ExecuteContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 2 || lines[1] != betaLine {
		t.Fatalf("version output = %q, want a version line then %q", out.String(), betaLine)
	}
}

func TestRootHelpPrintsBetaLine(t *testing.T) {
	io, _, _ := cli.Test()
	root := newRootCmd(io, &cli.GlobalFlags{})
	if !strings.Contains(root.Long, "\n"+betaLine+"\n") {
		t.Fatalf("root help does not carry %q:\n%s", betaLine, root.Long)
	}
	if strings.Contains(root.Long, "no SLA") {
		t.Fatalf("root help still says no SLA:\n%s", root.Long)
	}
}
