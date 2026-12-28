// Package ux owns the CLI's rich-output primitives: palette, spinner,
// progress driver for long-running polls. All exported entry points respect
// the IOStreams ColorEnabled / SpinnersEnabled flags, falling back to plain
// stderr output when the environment (CI, NO_COLOR, pipe) doesn't support
// ANSI.
package ux

import (
	"os"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Palette defines the CLI-wide colour scheme. Keep it small — three semantic
// colours plus dim — so every phase/status style maps onto the same base.
type Palette struct {
	Success lipgloss.Style
	Warn    lipgloss.Style
	Error   lipgloss.Style
	Dim     lipgloss.Style
}

// DefaultPalette: ANSI bright green / yellow / red + ANSI faint for dim.
// A style's own Render always writes ANSI codes, so render through paint,
// which leaves them out when the terminal has no colour. Callers also check
// IOStreams.ColorEnabled.
var DefaultPalette = Palette{
	Success: lipgloss.NewStyle().Foreground(lipgloss.BrightGreen),
	Warn:    lipgloss.NewStyle().Foreground(lipgloss.BrightYellow),
	Error:   lipgloss.NewStyle().Foreground(lipgloss.BrightRed),
	Dim:     lipgloss.NewStyle().Faint(true),
}

// stdoutHasColor reports whether output shows colour, from stdout and the
// environment of this process.
var stdoutHasColor = sync.OnceValue(func() bool {
	return hasColor(os.Getenv, consoleRefusesVT, func() bool {
		return colorprofile.Detect(os.Stdout, os.Environ()) > colorprofile.ASCII
	})
})

// hasColor holds the rules that colorprofile does not have: any value of
// NO_COLOR counts, CI and CLICOLOR=0 mean plain unless CLICOLOR_FORCE is set,
// and so does a Windows console that refuses escape codes, unless ANSICON or
// ConEmu handles them. detect says what stdout itself supports.
func hasColor(getenv func(string) string, consoleRefuses bool, detect func() bool) bool {
	if getenv("NO_COLOR") != "" {
		return false
	}
	if force := getenv("CLICOLOR_FORCE"); force != "" && force != "0" {
		return true
	}
	if getenv("CI") != "" || getenv("CLICOLOR") == "0" {
		return false
	}
	if consoleRefuses && getenv("ANSICON") == "" && getenv("ConEmuANSI") != "ON" {
		return false
	}
	return detect()
}

// paint renders s in the style, or returns it plain when stdout has no colour.
func paint(style lipgloss.Style, s string) string {
	if !stdoutHasColor() {
		return s
	}
	return style.Render(s)
}

// PhaseStyle returns the palette entry that maps to a resource phase
// (clusters and databases share Running..Terminating; database bindings
// use Pending/Ready/Failed). Unknown phases fall through to Dim so future
// server-side phases don't break rendering.
func PhaseStyle(phase string) lipgloss.Style {
	switch phase {
	case "Running", "Ready", "Completed":
		return DefaultPalette.Success
	case "Provisioning", "Pending", "Upgrading":
		return DefaultPalette.Warn
	case "Degraded", "Terminating", "Failed", "Deleting":
		return DefaultPalette.Error
	}
	return DefaultPalette.Dim
}

// ColorPhase returns phase either styled or plain, chosen by the caller's
// ColorEnabled flag. Exported so the cluster table printer stays cheap and
// doesn't need to know about lipgloss directly.
func ColorPhase(phase string, colorEnabled bool) string {
	if !colorEnabled {
		return phase
	}
	return paint(PhaseStyle(phase), phase)
}
