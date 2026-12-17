// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// accuse reads who, where and with what, in a few ways of saying it.
func TestParseAccusation(t *testing.T) {
	for line, want := range map[string]simulation.ActionArgs{
		"accuse the porter on the street with the rolling pin": {Target: "porter", Place: simulation.PlaceStreet, Weapon: "rolling pin"},
		"accuse percy buttonsworth at home with a flat iron":   {Target: "percy buttonsworth", Place: simulation.PlaceHome, Weapon: "flat iron"},
		"accuse the clerk in their house with the trowel":      {Target: "clerk", Place: simulation.PlaceHome, Weapon: "trowel"},
	} {
		action, args, err := parseTownAction(strings.Fields(line))
		if err != nil || action != simulation.ActionAccuse || args != want {
			t.Fatal(line, action, args, err)
		}
	}
	for _, bad := range []string{"accuse", "accuse the porter", "accuse the porter in the garden with the pin", "accuse on the street with the pin", "accuse the porter on the street with"} {
		if _, _, err := parseTownAction(strings.Fields(bad)); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
}
