// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// columns is how wide the terminal is, or 0 when it can't be told.
func columns(f *os.File) int {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(f.Fd()), &info) != nil {
		return 0
	}
	return int(info.Window.Right-info.Window.Left) + 1
}

// terminalRows is how tall the terminal is, or 0 when it can't be told.
func terminalRows(f *os.File) int {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(f.Fd()), &info) != nil {
		return 0
	}
	return int(info.Window.Bottom-info.Window.Top) + 1
}
