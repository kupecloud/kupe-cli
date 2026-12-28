//go:build !windows

package ux

import "os"

// enableVT does nothing: only the Windows console needs to be told to act on
// ANSI escape codes.
func enableVT(*os.File) (restore func(), ok bool) { return func() {}, true }
