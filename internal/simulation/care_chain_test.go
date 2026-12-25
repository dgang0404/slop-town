// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Someone unwell near a friend is checked on once a day, likelier then to go
// to the hospital, and warmer to the friend (care_chain.go).
func TestCheckedOnByAFriend(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var ill, friend string
	for _, id := range b.sortedActors() {
		if id == b.playerID() || b.isChild(id) {
			continue
		}
		if ill == "" {
			ill = id
		} else if friend == "" {
			friend = id
		}
	}
	b.now = tickAt(3, 10*60)
	moveTo(b, friend, Placement{Cell: b.Entities[ill].Placement.Cell})
	withTraits(b, friend, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Affection = false, 0, map[string]int{ill: likedLevel + 2}
	})
	withTraits(b, ill, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Hurt = false, 0, 0 })
	if b.checkedOn(ill) != 0 {
		t.Fatal("checked on while well")
	}
	withTraits(b, ill, func(e *SpatialEntity) { e.Hurt = 2 })
	before := b.Entities[ill].Affection[friend]
	if b.checkedOn(ill) == 0 || b.Entities[ill].CheckedOnBy != friend {
		t.Fatal("a friend in reach didn't notice")
	}
	if b.Entities[ill].Affection[friend] < before {
		t.Fatal("cooler to the one who cared") // Warmer, or half a step on (warmingPace).
	}
	warmth := b.Entities[ill].Affection[friend]
	if b.checkedOn(ill) == 0 || b.Entities[ill].Affection[friend] != warmth {
		t.Fatal("checked on again the same day")
	}
	// Nobody who cares nearby: nothing.
	b.now = tickAt(4, 10*60)
	moveTo(b, friend, Placement{Cell: b.hall().Entry})
	if b.checkedOn(ill) != 0 {
		t.Fatal("checked on with nobody near")
	}
}
