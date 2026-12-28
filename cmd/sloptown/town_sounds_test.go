// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/sound"
)

// Everything the town can be heard to do has a noise and words to say it.
func TestTownSoundsHaveWords(t *testing.T) {
	for _, kind := range []string{"rain", "wind", "birds", "dawn", "crickets", "steps-stone", "steps-soft", "steps-snow", "steps-puddles", "voices-few", "voices-many", "hammering", "water", "dog"} {
		if k := sound.Named(kind); k == nil || k.Words == "" || (kind != "dog") != k.Loops {
			t.Error(kind, k)
		}
	}
}
