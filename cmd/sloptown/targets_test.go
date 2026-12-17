// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"io"
)

// MultiReader reaches this boundary after the terminal has consumed the earlier lines.
type betweenCommands func()

func (f betweenCommands) Read([]byte) (int, error) { f(); return 0, io.EOF }
