// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"time"

	"github.com/dgang0404/slop-town/internal/storage"
)

// How long a town took to make (owner, 27 December 2026): told once it's made,
// and again each time its save is loaded. It's the computer's time and not the
// town's, so it's kept beside the settings and never in the town, and left out
// of a transcript, which has to read the same twice.
const madeInKey = "made-in"

func madeInWords(took time.Duration) string {
	switch {
	case took < time.Second:
		return "less than a second"
	case took < time.Minute:
		return fmt.Sprintf("%.1f seconds", took.Seconds())
	}
	whole := int(took.Round(time.Second) / time.Second)
	minutes, seconds := whole/60, whole%60
	words := countWord(minutes, "minute")
	if seconds > 0 {
		words += " and " + countWord(seconds, "second")
	}
	return words
}

func countWord(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// keepMadeIn puts the time into a new game's save, once the save is there.
func keepMadeIn(path string, took time.Duration) {
	if path != "" && took > 0 {
		storage.SetViewSetting(path, madeInKey, took.String()) // Only a nicety: a save without it plays the same.
	}
}

// tellMadeIn says how long a loaded town took to make, if its save knows.
func tellMadeIn(out io.Writer, path string) {
	raw, err := storage.ViewSetting(path, madeInKey)
	if err != nil || raw == "" {
		return
	}
	if took, err := time.ParseDuration(raw); err == nil && took > 0 {
		fmt.Fprintf(out, "This town took %s to make.\n", madeInWords(took))
	}
}
