// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// Every home and workplace with the room has a toilet on a square of its own,
// and there's a table wherever people sit down to eat or drink.
func TestToiletsAndTablesStandSomewhere(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownVillage, TownTown} {
		b := townWith(t, 3, size, 0, -1, nil).town
		at := map[CellPosition]string{}
		for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
			e := b.Entities[id]
			if e.Kind == Actor || e.Gone || e.Placement.HolderID != "" {
				continue
			}
			if strings.HasSuffix(id, "/toilet") || strings.HasSuffix(id, "/table") {
				if other := at[e.Placement.Cell]; other != "" {
					t.Fatal(id, "stands on", other)
				}
				if e.CloseDetail == "" || strings.ContainsAny(e.Name+e.CloseDetail, "{}") {
					t.Fatalf("%s: %q, %q", id, e.Name, e.CloseDetail)
				}
				at[e.Placement.Cell] = id
			}
		}
		for i := range b.Homes {
			h := &b.Homes[i]
			if _, ok := b.Entities[toiletID(h.FloorID)]; !ok {
				t.Error("no toilet in", h.FloorID)
			}
			if _, ok := b.Entities[tableID(h.FloorID)]; ok != (h.Kind == houseHome) {
				t.Error("a table in the wrong home:", h.FloorID, ok)
			}
		}
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if _, ok := b.Entities[toiletID(bz.FloorID)]; ok == b.isGraveyard(bz) {
				t.Error("toilet", ok, "in", bz.FloorID)
			}
			if _, ok := b.Entities[tableID(bz.FloorID)]; !ok && slices.Contains(tableKinds, bz.Kind) {
				t.Error("no table in", bz.FloorID)
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

// A game begun before them gets them when it's opened, the same ones.
func TestAnOldGameGetsItsToilets(t *testing.T) {
	t.Parallel()
	c := townWith(t, 3, TownVillage, 0, -1, nil)
	b := c.town
	had := map[string]SpatialEntity{}
	for id, e := range b.Entities {
		if strings.HasSuffix(id, "/toilet") || strings.HasSuffix(id, "/table") {
			had[id] = e
			delete(b.Entities, id)
		}
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	back, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range had {
		if got := back.Entities[id]; got.Name != e.Name || got.Placement != e.Placement || got.CloseDetail != e.CloseDetail {
			t.Errorf("%s: %+v, not %+v", id, got, e)
		}
	}
	again, err := back.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(again, b.WorldID, c.clock); err != nil {
		t.Fatal(err)
	}
}

// Going to the toilet is a walk over to it, for the player and for townsfolk.
func TestWalkingToTheToilet(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	home := b.homeOf(player)
	withTraits(b, player, func(e *SpatialEntity) {
		e.Placement, e.ToiletBy, e.ToiletWorse, e.Asleep = Placement{Cell: home.Entry}, 1, 500, false
	})
	room, ok := b.toiletRoom(home.Entry)
	if !ok || inReach(home.Entry, room) {
		t.Fatal("no walk to it", room, ok)
	}
	steps := 0
	for ; steps < 20; steps++ {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("toilet-", steps), ActionToilet, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if c.town.Entities[player].ToiletWent > 0 {
			break
		}
		if !r.ContinueWalk || !strings.Contains(r.Message, "You head for the") {
			t.Fatal("the walk stopped:", r.Message)
		}
	}
	e := c.town.Entities[player]
	if steps < 2 || e.ToiletWent == 0 || !inReach(e.Placement.Cell, room) {
		t.Fatal("never got there", steps, e.Placement)
	}

	who := c.town.TownsfolkID(2)
	h := c.town.homeOf(who)
	tick := c.clock.Tick()
	withTraits(c.town, who, func(e *SpatialEntity) {
		*e = SpatialEntity{Name: e.Name, Kind: Actor, Placement: Placement{Cell: h.Entry}, ToiletBy: 1, ToiletWorse: 2, Careful: 5}
	})
	room, _ = c.town.toiletRoom(h.Entry)
	for i := range int64(20) {
		was := c.town.Entities[who].Placement.Cell
		c.town.toiletRounds(tick + i)
		now := c.town.Entities[who]
		if manhattanDistance(was, now.Placement.Cell) > 1 && was.FloorID == now.Placement.Cell.FloorID {
			t.Fatal("they jumped", was, now.Placement.Cell)
		}
		if now.ToiletWent > 0 {
			if !inReach(now.Placement.Cell, room) {
				t.Fatal("they went from across the room")
			}
			return
		}
	}
	t.Fatal("they never went")
}

// Cards can be played at a pub's table, and sitting down says on what.
func TestSittingAtATable(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownLarge, 0, -1, nil).town
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		table, ok := b.Entities[tableID(bz.FloorID)]
		if !ok {
			continue
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = table.Placement })
		if at, place, ok := b.cardTable(player); !ok || at != table.Placement.Cell || place != tableID(bz.FloorID) {
			t.Fatal("no cards at the table", at, place, ok)
		}
		if got := b.sitMessage(player); !strings.Contains(got, table.Name) {
			t.Fatal(got)
		}
		home := b.homeOf(player)
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = b.Entities[home.FloorID+"/seat"].Placement })
		if got := b.sitMessage(player); !strings.Contains(got, b.Entities[home.FloorID+"/seat"].Name) {
			t.Fatal(got)
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: home.Outside} })
		if got := b.sitMessage(player); got == "You sit down to rest." || strings.Contains(got, "{") {
			t.Fatal(got)
		}
		return
	}
	t.Fatal("no table in town")
}

// The journal says it as the player would.
func TestTheJournalSaysWhatYouSatOn(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for said, want := range map[string]string{
		"You sit down in the armchair to rest.":           "I sat down in the armchair to rest.",
		"You pull out a chair and sit down at the table.": "I pulled out a chair and sat down at the table.",
	} {
		if got := JournalRemembered(b, said); got != want {
			t.Error(got)
		}
	}
}
