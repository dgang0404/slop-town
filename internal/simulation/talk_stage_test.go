// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Staging a talk puts the player beside someone awake and out of their
// home, and sets how the two feel both ways; a pair stand together with
// the player by (talk-printouts.md).
func TestStagingATalk(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitUntilTick(t, c, 360) // Late morning: up and about.
	b := c.town
	me := b.playerID()
	staged, err := c.StageTalk(TalkStage{Liking: 8, Trust: 5, Mood: -2, Row: true})
	if err != nil {
		t.Fatal(err)
	}
	them := b.Entities[staged.With]
	if them.Asleep || staged.Where == PlaceHome || near(b.Entities[me].Placement.Cell, them.Placement.Cell) != 1 {
		t.Fatal("staged with", staged, them.Asleep)
	}
	if them.Affection[me] != 8 || b.Entities[me].Affection[staged.With] != 8 || them.Trust[me] != 5 || them.Mood != -2 {
		t.Fatal("feelings", them.Affection[me], b.Entities[me].Affection[staged.With], them.Trust[me], them.Mood)
	}
	if _, ok := them.Rows[me]; !ok {
		t.Fatal("no row")
	}
	pair, err := c.StageTalk(TalkStage{Liking: 7, Pair: true})
	if err != nil {
		t.Fatal(err)
	}
	if pair.Second == "" || b.Entities[pair.With].Affection[pair.Second] != 7 || near(b.Entities[pair.With].Placement.Cell, b.Entities[pair.Second].Placement.Cell) != 1 {
		t.Fatal("pair", pair)
	}
	// Strangers have never met: neither greets the other as someone known (dialogue.go), so never "good to see you".
	met, err := c.StageTalk(TalkStage{Where: PlaceStreet, Strangers: true})
	if err != nil {
		t.Fatal(err)
	}
	if b.knowsGreeting(met.With, me) || b.knowsGreeting(me, met.With) || b.likes(met.With, me) {
		t.Fatal("staged strangers know each other:", met.With)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// near is how many squares apart two squares on one floor are, along the
// grid, or -1 on different floors.
func near(a, z CellPosition) int {
	if a.FloorID != z.FloorID {
		return -1
	}
	return max(a.X-z.X, z.X-a.X) + max(a.Y-z.Y, z.Y-a.Y)
}
