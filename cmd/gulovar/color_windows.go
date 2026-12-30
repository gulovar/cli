// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// Older Windows consoles may not interpret ANSI sequences.
func enableColor(f *os.File) func() {
	handle := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(handle, &mode) != nil {
		return nil
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return func() {}
	}
	if windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return nil
	}
	return func() { _ = windows.SetConsoleMode(handle, mode) }
}
