// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestWashingCommands(t *testing.T) {
	for line, want := range map[string]struct {
		action simulation.ActionKind
		body   string
	}{
		"wash":                  {simulation.ActionWash, ""},
		"wash my hands":         {simulation.ActionWash, ""},
		"take a shower":         {simulation.ActionBathe, ""},
		"have a bath":           {simulation.ActionBathe, ""},
		"look at myself":        {simulation.ActionMirror, ""},
		"tidy my hair":          {simulation.ActionMirror, "tidy"},
		"look in the mirror":    {simulation.ActionUse, ""},
		"look in pocket mirror": {simulation.ActionUse, ""},
		"wash the pots":         {simulation.ActionWork, "wash the pots"},
	} {
		action, args, err := parseTownAction(strings.Fields(line))
		if err != nil || action != want.action || args.Body != want.body {
			t.Error(line, action, args, err)
		}
	}
}
