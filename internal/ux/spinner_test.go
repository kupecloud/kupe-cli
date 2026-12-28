package ux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

// TestClassifySpinnerRunErr pins the classification order for errors coming
// out of tea.Program.Run. Regression for the --wait-timeout bug: bubbletea
// returns ErrProgramKilled *wrapping* the external context's error
// (charm.land/bubbletea/v2, tea.go), so the deadline must be classified
// before the kill sentinel or a timeout is misreported as a user interrupt.
func TestClassifySpinnerRunErr(t *testing.T) {
	otherErr := errors.New("renderer exploded")
	tests := []struct {
		name string
		in   error
		want error
	}{
		{
			// The exact shape bubbletea produces when tea.WithContext's
			// deadline fires: ErrProgramKilled wrapping DeadlineExceeded.
			name: "kill wrapping deadline is a timeout, not an interrupt",
			in:   fmt.Errorf("%w: %w", tea.ErrProgramKilled, context.DeadlineExceeded),
			want: ErrWaitTimeout,
		},
		{
			name: "kill wrapping cancellation stays an interrupt",
			in:   fmt.Errorf("%w: %w", tea.ErrProgramKilled, context.Canceled),
			want: context.Canceled,
		},
		{
			name: "bare kill stays an interrupt",
			in:   tea.ErrProgramKilled,
			want: context.Canceled,
		},
		{
			name: "unrelated errors pass through",
			in:   otherErr,
			want: otherErr,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifySpinnerRunErr(tt.in)
			if !errors.Is(got, tt.want) {
				t.Fatalf("classifySpinnerRunErr(%v) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}
}

// TestRunSpinnerDeadlineReturnsWaitTimeout drives the real Bubbletea spinner
// path with an expiring --wait-timeout deadline and asserts the timeout
// classification. Whichever way the internal race resolves (the runtime's
// context kill or schedulePoll observing ctx.Done), the caller must see
// ErrWaitTimeout — never context.Canceled, which commands map to exit 130
// with Ctrl-C wording.
func TestRunSpinnerDeadlineReturnsWaitTimeout(t *testing.T) {
	io, _, _ := cli.Test()
	io.SpinnersEnabled = true // force the TTY renderer despite buffer streams

	poll := func(_ context.Context) (string, bool, error) {
		return "Pending", false, nil
	}
	err := WaitFor(context.Background(), io, WaitForOpts{
		Label:    "cluster prod",
		Poll:     poll,
		Interval: 1 * time.Millisecond,
		Max:      1 * time.Millisecond,
		Timeout:  50 * time.Millisecond,
	})
	if !errors.Is(err, ErrWaitTimeout) {
		t.Fatalf("want ErrWaitTimeout, got %v", err)
	}
	if errors.Is(err, context.Canceled) {
		t.Fatalf("timeout misclassified as user interrupt: %v", err)
	}
}

// TestSpinnerModelInterruptKeysCancel asserts the raw-mode ^C, ^\ and ^D key
// presses still map to context.Canceled (→ exit 130), unchanged by the
// timeout fix.
func TestSpinnerModelInterruptKeysCancel(t *testing.T) {
	for _, code := range []rune{'c', '\\', 'd'} {
		key := tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl}
		t.Run(key.String(), func(t *testing.T) {
			cancelled := false
			m := spinnerModel{cancelPoll: func() { cancelled = true }}

			updated, _ := m.Update(key)
			got, ok := updated.(spinnerModel)
			if !ok {
				t.Fatalf("Update returned %T; want spinnerModel", updated)
			}
			if !errors.Is(got.err, context.Canceled) {
				t.Fatalf("err = %v; want context.Canceled", got.err)
			}
			if !cancelled {
				t.Fatal("cancelPoll was not invoked")
			}
			if code := cli.ExitCode(got.err); code != cli.ExitInterrupted {
				t.Fatalf("exit code = %d; want %d", code, cli.ExitInterrupted)
			}
		})
	}
}

// A wait must work without a terminal on stdin. On Linux, Bubble Tea cannot
// read from /dev/null or a regular file.
func TestRunSpinnerWithoutTerminalOnStdin(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for _, in := range []*os.File{null, file} {
		io, _, errOut := cli.Test()
		io.In, io.SpinnersEnabled = in, true
		err := WaitFor(context.Background(), io, WaitForOpts{
			Label: "cluster prod", DoneVerb: "ready",
			Poll: func(context.Context) (string, bool, error) { return "Running", true, nil },
		})
		if err != nil {
			t.Fatalf("%s: %v", in.Name(), err)
		}
		if !strings.Contains(errOut.String(), "cluster prod ready") {
			t.Fatalf("%s: output %q", in.Name(), errOut.String())
		}
	}
}
