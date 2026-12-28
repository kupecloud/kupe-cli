package ux

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

func TestEnableConsoleRestoresInReverse(t *testing.T) {
	t.Cleanup(func() { consoleRefusesVT = false })
	var calls []string
	enable := func(f *os.File) (func(), bool) {
		calls = append(calls, "enable "+f.Name())
		return func() { calls = append(calls, "restore "+f.Name()) }, true
	}
	restore := enableConsole(enable, os.Stdout, os.Stderr)
	if consoleRefusesVT {
		t.Fatal("consoleRefusesVT is set although both consoles accept escape codes")
	}
	restore()
	want := []string{"enable " + os.Stdout.Name(), "enable " + os.Stderr.Name(), "restore " + os.Stderr.Name(), "restore " + os.Stdout.Name()}
	if !slices.Equal(calls, want) {
		t.Fatalf("calls = %v; want %v", calls, want)
	}
}

// A console that refuses escape codes gets the plain wait, not the spinner.
func TestConsoleThatRefusesGetsPlainWait(t *testing.T) {
	t.Cleanup(func() { consoleRefusesVT = false })
	enableConsole(func(f *os.File) (func(), bool) { return func() {}, f == os.Stdout }, os.Stdout, os.Stderr)
	if !consoleRefusesVT {
		t.Fatal("consoleRefusesVT is not set")
	}

	var errOut bytes.Buffer
	io := &cli.IOStreams{In: &bytes.Buffer{}, Out: &bytes.Buffer{}, ErrOut: &errOut, SpinnersEnabled: true}
	err := WaitFor(context.Background(), io, WaitForOpts{
		Label: "cluster prod", DoneVerb: "ready",
		Poll: func(context.Context) (string, bool, error) { return "Running", true, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if out := errOut.String(); out == "" || strings.Contains(out, "\x1b") {
		t.Fatalf("output = %q; want plain text", out)
	}
}
