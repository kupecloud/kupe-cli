package ux

import "os"

// consoleRefusesVT is set when a Windows console cannot act on ANSI escape
// codes. Output then stays plain and waits print lines instead of a spinner.
var consoleRefusesVT bool

// EnableConsole makes the Windows console act on ANSI escape codes, which the
// Charm libraries leave to the program. Call it once at start-up, before any
// output, and call restore before exit. Elsewhere it does nothing.
func EnableConsole() (restore func()) {
	return enableConsole(enableVT, os.Stdout, os.Stderr)
}

func enableConsole(enable func(*os.File) (func(), bool), files ...*os.File) (restore func()) {
	restores := make([]func(), 0, len(files))
	consoleRefusesVT = false
	for _, f := range files {
		r, ok := enable(f)
		restores = append(restores, r)
		if !ok {
			consoleRefusesVT = true
		}
	}
	return func() {
		// Backwards: stdout and stderr are often the same console, and the
		// first one holds the mode from before.
		for i := len(restores) - 1; i >= 0; i-- {
			restores[i]()
		}
	}
}
