// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestBareNames(t *testing.T) {
	r := bareNames([]simulation.MapTag{{Name: "Ada Reed"}, {Name: "clerk"}})
	for in, want := range map[string]string{
		"You see the Ada Reed here.":         "You see Ada Reed here.",
		"You see the {Ada Reed} here.":       "You see {Ada Reed} here.",
		"You see the clerk to the south.":    "You see the clerk to the south.",
		"You see the Reed door to the east.": "You see the Reed door to the east.",
	} {
		if got := r.Replace(in); got != want {
			t.Error(got)
		}
	}
}
