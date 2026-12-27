// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A hand in a pocket comes off, misses or is felt, by who they are; the money
// goes from one to the other, and is missed later and not at once.
func TestPickingPockets(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	view := Observation{ObserverID: player}
	tries := func(fingers, notices int) map[string]int {
		n := map[string]int{}
		withTraits(b, victim, func(e *SpatialEntity) { e.Perception, e.Money = notices, 1000 })
		for range 300 {
			b.now++
			e := b.Entities[player]
			e.Fingers, e.PickedDay = fingers, 0
			b.Entities[player] = e
			effect, failure := b.planPickPocket(view, e, victim)
			if failure != nil {
				t.Fatal(failure)
			}
			if (effect.payload.Body == pickDone) != (effect.payload.Value > 0) {
				t.Fatal(effect.payload)
			}
			n[effect.payload.Body]++
		}
		return n
	}
	deft, clumsy := tries(10, 1), tries(1, 10)
	t.Log("deft", deft, "clumsy", clumsy)
	if deft[pickDone] <= clumsy[pickDone] || clumsy[pickFelt] <= deft[pickFelt] || clumsy[pickDone] == 0 || deft[pickFelt] == 0 {
		t.Fatal("deft", deft, "clumsy", clumsy)
	}
	b.now = 0
	withTraits(b, player, func(e *SpatialEntity) { e.PickedDay = 0 })
	had := b.Entities[player].Money
	r := submit(ActionPickPocket, ActionArgs{Target: victim})
	if r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	if took := c.town.Entities[player].Money - had; took != 1000-c.town.Entities[victim].Money || took != c.town.Entities[victim].Missed {
		t.Fatal("money went astray", took, c.town.Entities[victim].Money, c.town.Entities[victim].Missed)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if r := submit(ActionPickPocket, ActionArgs{Target: victim}); r.Status == "accepted" {
		t.Fatal("twice in a day")
	}
}

// The player's own pocket: nothing said when it's done well, then the loss
// found a while after, once.
func TestThePlayersPocketIsPicked(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, thief := brawlTown(t)
	withTraits(c.town, player, func(e *SpatialEntity) { e.Money = 1000 })
	event := Event{Kind: "pocket_picked", ActorID: thief, Scope: Scope{"town", "main"}, Tick: c.clock.Tick(),
		Payload: EventPayload{Target: player, Value: 100, Body: pickDone, Destination: c.town.Entities[player].Placement.Cell}}
	c.town.picked(event)
	if line := c.town.pickedTold(player, true, event); line != "" {
		t.Fatal("told at once", line)
	}
	if e := c.town.Entities[player]; e.Money != 900 || e.Missed != 100 {
		t.Fatal(e.Money, e.Missed)
	}
	found := 0
	for minute := range 100 {
		if r := submit(ActionWait, ActionArgs{}); strings.Contains(r.Message, "lighter than it was") {
			if found++; minute < 10 {
				t.Fatal("found at once")
			}
		}
	}
	if found != 1 {
		t.Fatal("found", found, "times")
	}
	event.Payload.Body, event.Payload.Value = pickFelt, 0
	if line := c.town.pickedTold(player, true, event); !strings.Contains(line, "hand in your pocket") {
		t.Fatal(line)
	}
}

// A few people in a big town are at it, by their nature, and they try it on
// strangers near them and not on friends.
func TestTownsfolkPickPockets(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	var thieves []string
	mark := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		switch {
		case b.Entities[id].Crook == crookPockets:
			thieves = append(thieves, id)
			if b.isOfficer(id) || b.isChild(id) {
				t.Fatal("a thief", id)
			}
		case mark == "" && !b.isChild(id) && !b.isOfficer(id):
			mark = id
		}
	}
	if len(thieves) < 2 || len(thieves) > 4 {
		t.Fatal("thieves", len(thieves), "of", b.townsfolkCount())
	}
	id := thieves[0]
	tried := func(fond int) (n int) {
		for day := int64(2); day < 12; day++ {
			for minute := range int64(240) {
				b.now = tickAt(day, 11*60) + minute
				for _, p := range [][2]string{{id, mark}, {mark, id}} {
					withTraits(b, p[0], func(e *SpatialEntity) {
						e.Placement, e.Asleep, e.Hurt, e.Money = Placement{Cell: b.homeOf(id).Outside}, false, 0, 1000
						e.Affection = map[string]int{p[1]: fond}
					})
				}
				if effect, ok := b.pocketTurn(id, b.Entities[id], func(p Proposal) spatialEffect {
					p.Scope = Scope{"town", "main"}
					effect, _ := b.resolveSpatial(id, p)
					return effect
				}); ok {
					b.Entities[id] = effect.entity
					n++
				}
			}
		}
		return n
	}
	stranger, friend := tried(1), tried(9)
	t.Log("thieves", len(thieves), "tries in ten days: stranger", stranger, "friend", friend)
	if stranger == 0 || stranger > 10 || friend != 0 {
		t.Fatal("stranger", stranger, "friend", friend)
	}
}
