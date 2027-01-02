// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// An empty home goes downhill while the one next to it doesn't, the player can
// take it on, and what the council left mends it. Townsfolk mend their own.
func TestAnEmptyHome(t *testing.T) {
	t.Parallel()
	c, b, lived := buildingTown(t, 42)
	// Two who are together and live apart move in with each other.
	i := -1
	for _, id := range b.sortedActors() {
		with := b.Entities[id].Partner
		if with == "" || with == player || id == player || id == lived.Owner || with == lived.Owner || !b.canShareHome(id, with) || b.castHome(b.homeOf(id)) || b.castHome(b.homeOf(with)) {
			continue
		}
		floors := []string{b.homeOf(id).FloorID, b.homeOf(with).FloorID}
		b.moveTogether(id, with)
		i = slices.IndexFunc(b.Homes, func(h Home) bool { return h.Vacant && slices.Contains(floors, h.FloorID) })
		break
	}
	if i < 0 {
		t.Fatal("no couple living apart")
	}
	h := &b.Homes[i]
	h.Left = 1 // And the council has it.
	for day := int64(2); day < 40; day++ {
		b.now = tickAt(day, 0)
		b.neglectRounds(day)
	}
	t.Log(b.buildingLook(h.Door), b.worstParts(h.Door))
	if len(b.worstParts(h.Door)) == 0 || len(b.worstParts(lived.Door)) != 0 {
		t.Fatal("nothing went at the empty one, or something did at", lived.Number)
	}
	if door, _ := b.brokenForYard(); door == h.Door {
		t.Fatal("the yard's off to the empty one")
	}
	b.now = c.clock.Tick()
	withTraits(b, player, func(e *SpatialEntity) { e.Placement, e.Coordination = Placement{Cell: h.Outside}, maxStat })
	if !b.canMoveIn(player) {
		t.Fatal("can't move in")
	}
	effect, no := b.planMoveIn(player, b.Entities[player])
	if no != nil {
		t.Fatal(no)
	}
	t.Log(effect.message)
	was := b.homeOf(player).FloorID
	b.Entities[player] = effect.entity
	b.moveIn(player, effect.payload.HolderID)
	if now := b.homeOf(player); now.FloorID != b.Homes[i].FloorID || now.FloorID == was || !now.livesIn(player) {
		t.Fatal("the player lives at", b.homeOf(player).FloorID)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	h = &b.Homes[i]
	parts := b.canMendParts(player)
	if len(parts) != len(b.worstParts(h.Door)) {
		t.Fatal("can mend", parts, "of", b.worstParts(h.Door))
	}
	tries := 0
	for day := int64(2); len(b.worstParts(h.Door)) > 0; day++ {
		if day > 60 {
			t.Fatal("never mended", b.worstParts(h.Door), b.canMendParts(player), tries, b.mendStuff(player, h.Door, "sheet of glass"))
		}
		b.now = tickAt(day, 600)
		for _, part := range b.canMendParts(player) {
			tries++
			effect, no := b.planMendPart(player, b.Entities[player], part)
			if no != nil {
				t.Fatal(no)
			}
			e := effect.entity
			e.BusyWith, e.BusyUntil = "", 0
			b.buildingChanged(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
			b.Entities[player] = e
		}
	}

	// A householder does the same on a day of their own.
	// The first occupied house can belong to a sole worker with no days off.
	i = slices.IndexFunc(b.Homes, func(h Home) bool {
		return h.Owner != "" && !h.Vacant && !h.livesIn(player) && !b.isChild(h.Owner) && !b.worksShifts(h.Owner) && h.Door != "" && b.partOf(h.Door, "door").Condition == conditionWhole
	})
	if i < 0 {
		t.Fatal("no householder free to mend a door")
	}
	lived = b.Homes[i]
	owner := lived.Owner
	b.keepPart(lived.Door, "door", BrokenPart{Condition: conditionBroken})
	b.leaveStuff(&lived)
	mended := false
	for day := int64(2); day < 40 && !mended; day++ {
		b.now = tickAt(day, 600)
		withTraits(b, owner, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.Careful = Placement{Cell: lived.Entry}, false, maxStat
		})
		effect, ok := b.ownMendTurn(owner, b.Entities[owner], b.now, func(p Proposal) spatialEffect {
			effect, no := b.planMendPart(owner, b.Entities[owner], p.Args.Body)
			if no != nil {
				t.Fatal(no)
			}
			return effect
		})
		if ok {
			mended = effect.payload.Value == conditionWhole
			t.Log("day", day, effect.payload.Value)
		}
	}
	if !mended {
		t.Fatal("nobody mended their own door")
	}
}
