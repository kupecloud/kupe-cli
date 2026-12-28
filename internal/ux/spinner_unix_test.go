//go:build darwin || linux

package ux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

// TestSpinnerSignalHelper is the child of TestSpinnerSignalInterrupts: a wait
// that never finishes, with the signal handling of cmd/kupe.
func TestSpinnerSignalHelper(t *testing.T) {
	if os.Getenv("KUPE_SPINNER_SIGNAL_HELPER") != "1" {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	streams := &cli.IOStreams{In: os.Stdin, Out: os.Stdout, ErrOut: os.Stderr, SpinnersEnabled: true}
	err := WaitFor(ctx, streams, WaitForOpts{
		Label: "cluster prod", DoneVerb: "ready", Interval: 10 * time.Millisecond,
		Poll: func(context.Context) (string, bool, error) {
			// The first poll runs after Bubble Tea has set up its handlers.
			fmt.Fprintln(streams.Out, "polling")
			return "Provisioning", false, nil
		},
	})
	os.Exit(cli.ExitCode(err))
}

// Bubble Tea's own signal handler ends the program without an error, which
// raced with the context and made a stopped wait print "ready" and exit 0 in
// about half the runs. Repeat, so that race cannot come back unseen.
func TestSpinnerSignalInterrupts(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			for range 20 {
				interruptWait(t, executable, sig)
			}
		})
	}
}

func interruptWait(t *testing.T, executable string, sig syscall.Signal) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, executable, "-test.run=^TestSpinnerSignalHelper$") // #nosec G204 -- starts only this test executable
	child.Env = []string{"KUPE_SPINNER_SIGNAL_HELPER=1", "GORACE=atexit_sleep_ms=0", "TERM=xterm-256color"}
	stdin, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	child.Stderr = &out
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	var started [1]byte
	if _, err := stdout.Read(started[:]); err != nil {
		t.Fatalf("the wait did not start: %v", err)
	}
	if err := child.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, stdout); err != nil {
		t.Fatal(err)
	}
	err = child.Wait()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != cli.ExitInterrupted {
		t.Fatalf("exit = %v; want code %d, output %q", err, cli.ExitInterrupted, out.String())
	}
	if strings.Contains(out.String(), "ready") {
		t.Fatalf("a stopped wait reported success: %q", out.String())
	}
}
