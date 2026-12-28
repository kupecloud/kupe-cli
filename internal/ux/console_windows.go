package ux

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableVT makes the console behind f act on ANSI escape codes. restore puts
// the previous mode back. ok is false only for a console that refuses, such as
// one older than Windows 10; f need not be a console.
func enableVT(f *os.File) (restore func(), ok bool) {
	restore = func() {}
	handle := windows.Handle(f.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return restore, true // a pipe or a file
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return restore, true
	}
	if err := windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
		return restore, false
	}
	return func() { _ = windows.SetConsoleMode(handle, mode) }, true
}
