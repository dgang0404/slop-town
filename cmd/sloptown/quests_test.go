// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// give ITEM to NAME hands something over, give my number to NAME still offers
// a number, and use or look in uses something carried.
func TestQuestCommandsParse(t *testing.T) {
	for line, want := range map[string]struct {
		action simulation.ActionKind
		args   simulation.ActionArgs
	}{
		"give the wooden spoon to the guest": {simulation.ActionGive, simulation.ActionArgs{Target: "wooden spoon", Container: "guest"}},
		"hand sprig to baker":                {simulation.ActionGive, simulation.ActionArgs{Target: "sprig", Container: "baker"}},
		"give my number to the clerk":        {simulation.ActionSpeak, simulation.ActionArgs{Target: "clerk", Speech: simulation.OfferPhoneNumber}},
		"use the pocket mirror":              {simulation.ActionUse, simulation.ActionArgs{Target: "pocket mirror"}},
		"look in mirror":                     {simulation.ActionUse, simulation.ActionArgs{Target: "mirror"}},
		"read the recipe book":               {simulation.ActionRead, simulation.ActionArgs{Target: "recipe book"}},
		"read letter":                        {simulation.ActionReadLetter, simulation.ActionArgs{}},
	} {
		action, args, err := parsePlayAction(line, line)
		if err != nil || action != want.action || args != want.args {
			t.Fatal(line, action, args, err)
		}
	}
	if _, _, err := parsePlayAction("give spoon", "give spoon"); err == nil || err.Error() != "Use give ITEM to NAME, or give my number to NAME." {
		t.Fatal(err)
	}
}

func TestTasksList(t *testing.T) {
	var out bytes.Buffer
	writeTasks(&out, nil, nil)
	writeTasks(&out, []string{"Bring the guest a wooden spoon for their pocket mirror."}, nil)
	if got := out.String(); got != "Nobody has asked you for anything.\nWhat people have asked you for\n  Bring the guest a wooden spoon for their pocket mirror.\n" {
		t.Fatal(got)
	}
}
