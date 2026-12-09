// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCheckInAnswerOnlyToCoworkers(t *testing.T) {
	b := &Town{WorldID: "town", ContentVersion: shiftTalkVersion}
	if b.shiftTalkTo("town/player") {
		t.Fatal("a worker answered the player's overheard check-in as if a coworker asked")
	}
	b.ContentVersion = shiftTalkVersion - 1
	if !b.shiftTalkTo("town/player") {
		t.Fatal("older saves must keep their answers")
	}
}

func TestTellsOnceIsVersioned(t *testing.T) {
	if (&Town{ContentVersion: toldOnceVersion - 1}).TellsOnce() || !(&Town{ContentVersion: toldOnceVersion}).TellsOnce() {
		t.Fatal("telling a step's lines once must start at its version")
	}
}
