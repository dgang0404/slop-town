// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"testing"
)

// FancyIfAny stages someone the player could fancy where there is one, and
// anyone where there isn't, so a night out is always staged.
func TestFancyIfAnyFallsBackToAnyone(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, closePack(ActivityRules{}))
	waitUntilTick(t, c, 360) // Late morning: up and about.
	b := c.town
	p := b.Entities[b.playerID()]
	p.Partner = b.playerID() // Spoken for, by nobody here: nobody fits Fancy.
	b.Entities[b.playerID()] = p
	if _, err := b.stageTalk(TalkStage{Where: "any", Fancy: true}); !errors.Is(err, ErrNobodyToStage) {
		t.Fatalf("Fancy staged someone with the player spoken for: %v", err)
	}
	staged, err := b.stageTalk(TalkStage{Where: "any", Fancy: true, FancyIfAny: true})
	if err != nil || staged.With == "" {
		t.Fatalf("FancyIfAny staged nobody: %v", err)
	}
}
