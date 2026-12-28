// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// familyHouse is a family's house whose door is the nearest to its own step, or -1.
func familyHouse(b *Town) int {
	was := b.Entities[player]
	defer func() { b.Entities[player] = was }()
	return slices.IndexFunc(b.Homes, func(h Home) bool {
		e := was
		e.Placement = Placement{Cell: h.Outside}
		b.Entities[player] = e
		return len(h.Members) > 2 && h.Over == "" && !b.castHome(&h) && b.buildingAt(player) == h.Door
	})
}

// A family's house comes down by hand: they get out, sleep at the shelter, are
// angry about it, and live there again once the council's put it back.
func TestTakingAHouseDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	i := familyHouse(b)
	if i < 0 || b.publicPlace(shelterKind) == nil {
		t.Fatal("no family, or no shelter")
	}
	h := b.Homes[i]
	family := slices.Clone(h.Members)
	withTraits(b, player, func(e *SpatialEntity) { e.Placement, e.Strength = Placement{Cell: h.Outside}, maxStat })
	for _, id := range family {
		withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: h.Entry}, false })
		b.Entities[id] = func() SpatialEntity { e := b.Entities[id]; e.Affection, e.AffectionFade = nil, nil; return e }()
	}
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	if b.buildingAt(player) != h.Door {
		t.Fatal("not at the door")
	}
	said := map[string]bool{}
	do := func(what string) *actionFailure {
		t.Helper()
		b.now++
		effect, no := b.planTakeDown(player, b.Entities[player], what)
		if no != nil {
			return no
		}
		e := effect.entity
		b.workedOnRuin(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
		e.BusyWith, e.BusyUntil, e.Hurt = "", 0, 0
		b.Entities[player] = e
		if !said[effect.message] {
			said[effect.message] = true
			t.Log(effect.message)
		}
		return nil
	}
	if do(ruinSalvage) == nil || do(ruinAgain) == nil {
		t.Fatal("rubble at a standing house")
	}
	for n := 0; !b.ruined(h.Door); n++ {
		if no := do(""); no != nil || n > 80 {
			t.Fatal(no, b.Ruins)
		}
		if n == 0 {
			t.Log(b.ruinLook(h.Door), b.Ruins[h.Door])
		}
	}
	if do("") == nil {
		t.Fatal("took down rubble")
	}
	for _, id := range family {
		e := b.Entities[id]
		if e.Placement.Cell != h.Outside || !b.shelterGuest(id) || !b.distrusts(id, player) {
			t.Fatal(id, "is", e.Placement.Cell, e.Trust[player], b.shelterGuest(id))
		}
		if _, no := b.goHome(id, e); no == nil || !strings.Contains(no.message, "rubble") {
			t.Fatal("went home to rubble", no)
		}
	}
	left := b.Ruins[h.Door].Left
	do(ruinSalvage)
	if b.Ruins[h.Door].Left != left-1 {
		t.Fatal("nothing was salvaged")
	}
	saved := 0
	for _, e := range b.Entities {
		if e.Gathered {
			saved++
		}
	}
	t.Log("saved", saved, b.ruinLook(h.Door))
	if saved == 0 {
		t.Fatal("nothing was saved")
	}
	if !restores(t, b, c) {
		t.Fatal("rubble doesn't save", b.Validate())
	}
	for day := int64(4); b.ruined(h.Door); day++ {
		if day > 12 {
			t.Fatal("never put back", b.Ruins)
		}
		b.now = tickAt(day, 11*60)
		b.ruinRounds(day)
		if b.Ruins[h.Door].Up > 0 {
			t.Log(day, b.ruinLook(h.Door), b.Ruins[h.Door])
			do(ruinAgain)
		}
	}
	if b.homeOf(family[0]).FloorID != h.FloorID || b.shelterGuest(family[0]) || len(b.Ruins) != 0 {
		t.Fatal("they don't live there again")
	}
	if _, no := b.goHome(family[0], b.Entities[family[0]]); no != nil {
		t.Fatal("can't go home", no)
	}
}

// A family whose house is down all find a bed at the shelter.
func TestANightWithAHouseDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	i := familyHouse(b)
	h := &b.Homes[i]
	family := slices.Clone(h.Members)
	b.keepRuin(h.Door, &Ruin{By: player, Need: 10, Goes: 10, Last: 1, Down: 1, Left: 10})
	b.comeDown(h, player)
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	slept := map[string]bool{}
	c.clock.tick = tickAt(1, 18*60) // The evening and the night: when a home is missed.
	b.now = c.clock.tick
	for minute := 0; minute < 7*60 && len(slept) < len(family); minute++ {
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
		if b := c.town; b.ruined(b.Homes[i].Door) {
			for _, id := range family {
				e := b.Entities[id]
				if h := b.homeAt(e.Placement.Cell); h != nil && h.FloorID == b.Homes[i].FloorID {
					t.Fatal(id, "walked into rubble at", b.ClockMinute(c.clock.Tick()))
				}
				if e.Asleep && b.atShelter(id) {
					slept[id] = true
				}
			}
		}
	}
	t.Log(len(slept), "of", len(family), "slept at the shelter", c.town.Ruins)
	if len(slept) != len(family) {
		for _, id := range family {
			e := c.town.Entities[id]
			t.Log(id, c.town.isChild(id), e.Asleep, e.Placement.Cell, e.BusyWith)
		}
		t.Fatal("some of them had nowhere to sleep")
	}
}
