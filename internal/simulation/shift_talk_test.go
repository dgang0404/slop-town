// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCheckInAnswerOnlyToCoworkers(t *testing.T) {
	t.Parallel()
	b := &Town{WorldID: "town", ContentVersion: latestContentVersion}
	if b.shiftTalkTo("town/player") {
		t.Fatal("a worker answered the player's overheard check-in as if a coworker asked")
	}

}

func TestTellsOnceIsVersioned(t *testing.T) {
	t.Parallel()
	if !(&Town{ContentVersion: latestContentVersion}).TellsOnce() {
		t.Fatal("a town doesn't tell a step's lines once")
	}
}
