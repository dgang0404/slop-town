// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// On easy every command carries a note, the longest matching start wins, and
// harder levels show the bare command.
func TestEasyCommandNotes(t *testing.T) {
	for command, want := range map[string]string{
		"look":                         "look // get a description of what you see",
		"talk to the table":            "talk to the table // say something to everyone sitting there",
		"talk to the guest":            "talk to the guest // choose something to say",
		"go out to the street":         "go out to the street // walk out, opening doors on the way",
		"go out":                       "go out // step outside",
		"write to the baker: Hello.":   "write to the baker: Hello. // post this letter",
		"journal leads":                "journal leads // see which witnesses you could ask",
		"give my number to the porter": "give my number to the porter // let them phone you",
	} {
		if got := noted(command, simulation.Easy, "prep bench"); got != want {
			t.Fatal(got)
		}
		if got := noted(command, simulation.Hard, "prep bench"); got != command {
			t.Fatal(got)
		}
	}
	// Every command the menus can show on easy has a note.
	for _, option := range []simulation.ActionOption{
		{Action: simulation.ActionMove, Args: simulation.ActionArgs{Direction: "north"}},
		{Action: simulation.ActionWait}, {Action: simulation.ActionRest}, {Action: simulation.ActionListen},
		{Action: simulation.ActionEnter}, {Action: simulation.ActionGoHome}, {Action: simulation.ActionGoOut}, {Action: simulation.ActionSleep},
		{Action: simulation.ActionAskTable}, {Action: simulation.ActionEmerge}, {Action: simulation.ActionReadLetter},
		{Action: simulation.ActionGoInto, Args: simulation.ActionArgs{Target: "workplace"}},
		{Action: simulation.ActionPut, Args: simulation.ActionArgs{Target: "spoon", Container: "crate"}},
		{Action: simulation.ActionGive, Args: simulation.ActionArgs{Target: "spoon", Container: "guest"}},
		{Action: simulation.ActionDiscreetTake, Args: simulation.ActionArgs{Target: "spoon"}},
		{Action: simulation.ActionSpeak, Args: simulation.ActionArgs{Target: "guest", Speech: simulation.AskPhoneNumber}},
		{Action: simulation.ActionIntroduce, Args: simulation.ActionArgs{Target: "guest"}},
		{Action: simulation.ActionKnock, Args: simulation.ActionArgs{Target: "door"}},
		{Action: simulation.ActionHide, Args: simulation.ActionArgs{Target: "crate"}},
		{Action: simulation.ActionApproach, Args: simulation.ActionArgs{Target: "guest"}},
		{Action: simulation.ActionUse, Args: simulation.ActionArgs{Target: "mirror"}},
		{Action: simulation.ActionTravel, Args: simulation.ActionArgs{Target: "workplace"}},
		{Action: simulation.ActionCall, Args: simulation.ActionArgs{Target: "baker"}},
		{Action: simulation.ActionOpen, Args: simulation.ActionArgs{Target: "door"}},
		{Action: simulation.ActionClose, Args: simulation.ActionArgs{Target: "door"}},
		{Action: simulation.ActionTake, Args: simulation.ActionArgs{Target: "spoon"}},
		{Action: simulation.ActionDrop, Args: simulation.ActionArgs{Target: "spoon"}},
		{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: "door"}},
		{Action: simulation.ActionWater, Args: simulation.ActionArgs{Target: "mint"}},
		{Action: simulation.ActionHarvest, Args: simulation.ActionArgs{Target: "mint"}},
	} {
		if command := actionCommand(option); !strings.Contains(noted(command, simulation.Easy, "prep bench"), noteMark) {
			t.Fatal("no note for", command)
		}
	}
}
