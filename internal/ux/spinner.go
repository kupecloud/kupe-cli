package ux

import (
	"context"
	"errors"
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/kupecloud/kupe-cli/internal/cli"
)

// spinnerModel is a standalone Bubbletea program that owns one stderr line
// during a poll loop. The renderer ticks spinner.Tick + a pollMsg on an
// interval; pollMsg updates the model's phase and schedules the next poll.
// On a terminal state (done or err), the model stores the final phase/err
// and asks the runtime to quit, returning control to the command.
type spinnerModel struct {
	spinner       spinner.Model
	label         string
	phase         string
	phaseOverride string
	started       time.Time
	interval      time.Duration
	maxInt        time.Duration
	poll          PollFunc
	done          bool
	err           error
	ctx           context.Context //nolint:containedctx // lifetime matches the tea.Program, cancelled externally via WithContext
	cancelPoll    context.CancelFunc
}

type pollMsg pollResult

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.scheduleImmediate())
}

// scheduleImmediate returns a Cmd that polls once on the next event-loop
// iteration — used at startup so the first status appears fast, before the
// initial interval elapses.
func (m spinnerModel) scheduleImmediate() tea.Cmd {
	return func() tea.Msg {
		phase, done, err := m.poll(m.ctx)
		return pollMsg{Phase: phase, Done: done, Err: err}
	}
}

// schedulePoll returns a Cmd that sleeps for `d`, then polls. Separate from
// scheduleImmediate so backoff happens between polls, not before the first.
func (m spinnerModel) schedulePoll(d time.Duration) tea.Cmd {
	return func() tea.Msg {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-t.C:
		case <-m.ctx.Done():
			return pollMsg{Err: m.ctx.Err()}
		}
		phase, done, err := m.poll(m.ctx)
		return pollMsg{Phase: phase, Done: done, Err: err}
	}
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyPressMsg:
		// Bubbletea puts the TTY into raw mode, so the terminal driver
		// no longer translates ^C into SIGINT — the byte is delivered to
		// us as a key press. Without this branch the keystroke would be
		// silently swallowed and the wait loop would run forever, which
		// is exactly the "I can't ctrl-c out of provisioning" symptom
		// users report. ^\ (SIGQUIT) and ^D (EOF on raw stdin) get the
		// same treatment so the spinner is never a roach motel.
		switch msg.String() {
		case "ctrl+c", `ctrl+\`, "ctrl+d":
			if m.cancelPoll != nil {
				m.cancelPoll()
			}
			m.err = context.Canceled
			m.done = true
			return m, tea.Quit
		}
		return m, nil

	case pollMsg:
		if msg.Err != nil {
			m.err = msg.Err
			m.done = true
			return m, tea.Quit
		}
		if msg.Phase != "" {
			m.phase = msg.Phase
		}
		if msg.Done {
			m.done = true
			return m, tea.Quit
		}
		// Schedule next poll with backoff.
		m.interval = nextInterval(m.interval, m.maxInt)
		return m, m.schedulePoll(m.interval)
	}
	return m, nil
}

func (m spinnerModel) View() tea.View {
	if m.done {
		return tea.NewView("") // clear the line — final status is printed by runSpinner.
	}
	phase := m.phaseOverride
	if phase == "" {
		phase = m.phase
	}
	if phase == "" {
		phase = "waiting"
	}
	elapsed := humaniseElapsed(time.Since(m.started))
	return tea.NewView(fmt.Sprintf("%s %s %s  %s",
		paint(DefaultPalette.Dim, m.spinner.View()),
		paint(PhaseStyle(phase), phase),
		paint(DefaultPalette.Dim, "["+elapsed+"]"),
		paint(DefaultPalette.Dim, m.label),
	))
}

// classifySpinnerRunErr maps the error returned by tea.Program.Run onto the
// wait loop's error vocabulary. The deadline check MUST come before the
// ErrProgramKilled sentinel: when --wait-timeout fires, bubbletea's event
// loop is killed by the external context and Run returns ErrProgramKilled
// *wrapping* context.DeadlineExceeded — checking the kill sentinel first
// would misreport the timeout as a user interrupt (exit 130 with the Ctrl-C
// wording) instead of ErrWaitTimeout (exit 8).
func classifySpinnerRunErr(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrWaitTimeout
	}
	if errors.Is(err, tea.ErrProgramKilled) {
		return context.Canceled
	}
	return err
}

// runSpinner is the TTY-mode progress renderer: a live single-line spinner.
// Returns on the same terminal state rules as runPlain.
func runSpinner(ctx context.Context, io *cli.IOStreams, opts WaitForOpts) error {
	sp := spinner.New()
	sp.Spinner = spinner.Dot

	// Wrap the caller's ctx in a child we can cancel from the KeyCtrlC
	// branch in Update. The caller's ctx is the one signal.NotifyContext
	// in main wires up, but Bubbletea puts the TTY into raw mode so ^C
	// never reaches signal handlers — we have to translate the key press
	// into a cancellation ourselves. Cancelling here also aborts any
	// in-flight HTTP poll that's currently inside the poll func.
	pollCtx, cancelPoll := context.WithCancel(ctx)
	defer cancelPoll()

	m := spinnerModel{
		spinner:       sp,
		label:         opts.Label,
		phaseOverride: opts.PhaseOverride,
		started:       time.Now(),
		interval:      opts.Interval,
		maxInt:        opts.Max,
		poll:          opts.Poll,
		ctx:           pollCtx,
		cancelPoll:    cancelPoll,
	}

	// Render to stderr so data on stdout stays uncluttered. Use the
	// alternate-screen-off mode — we want to share the terminal with the
	// command that will print the result after us.
	//
	// The context already carries SIGINT and SIGTERM. Bubbletea's own handler
	// ends the program without an error, so a wait stopped by SIGTERM could
	// be reported as finished.
	//
	// Stdin is only read for the interrupt keys. Bubbletea cannot read
	// /dev/null or a file on Linux, so it gets no input unless that is a
	// terminal.
	in := io.In
	if !io.IsStdinTTY() {
		in = nil
	}
	p := tea.NewProgram(m, tea.WithOutput(io.ErrOut), tea.WithInput(in), tea.WithContext(pollCtx), tea.WithoutSignalHandler())
	finalModel, err := p.Run()
	if err != nil {
		return classifySpinnerRunErr(err)
	}

	final, _ := finalModel.(spinnerModel)
	if final.err != nil {
		if errors.Is(final.err, context.DeadlineExceeded) {
			return ErrWaitTimeout
		}
		return final.err
	}
	// Print a final status line so the user keeps a record on scrollback.
	fmt.Fprintf(io.ErrOut, "%s %s\n",
		paint(DefaultPalette.Success, "✓"),
		fmt.Sprintf("%s %s (%s)", opts.Label, opts.DoneVerb, humaniseElapsed(time.Since(final.started))),
	)
	return nil
}
