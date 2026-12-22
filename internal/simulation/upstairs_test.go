// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The player's house has its bedroom upstairs: they wake there, by the bed,
// go down the stairs to go out, and a save keeps the upstairs and checks it.
func TestThePlayerWakesUpstairs(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{Difficulty: Easy, Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: TownVillage,
		BusinessesChosen: false}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	home, at := b.Home, b.Entities[player].Placement.Cell
	if home.Kind != houseHome || home.OtherFloorID == "" || at.FloorID != home.OtherFloorID || b.homePlace(at) != InBedroom {
		t.Fatal("not waking upstairs", home.Kind, at)
	}
	if bed := b.Entities["town/bed"].Placement.Cell; bed.FloorID != home.OtherFloorID {
		t.Fatal("the bed isn't upstairs", bed)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a save with an upstairs")
	}
	if r := c.Submit(player, spatialProposal(c, "out", ActionGoOut, ActionArgs{})); r.Status != "accepted" || !c.town.saidAs("spatial-stairs-down", r.Message) {
		t.Fatal(r)
	}
	if at := c.town.Entities[player].Placement.Cell; at.FloorID != home.FloorID || c.town.homePlace(at) == InBedroom {
		t.Fatal("not downstairs", at)
	}
	if r := c.Submit(player, spatialProposal(c, "out-2", ActionGoOut, ActionArgs{})); r.Status != "accepted" || c.town.atHome(c.town.Entities[player].Placement.Cell) {
		t.Fatal(r)
	}
	b = c.town
	pantry := b.Entities["town/pantry"].Placement.Cell // Walled in, the pantry can't be reached: refused.
	b.Home.Cells[pantry.Y-1][pantry.X].Wall, b.Home.Cells[pantry.Y][pantry.X+1].Wall = true, true
	if restores(t, b, c) {
		t.Fatal("accepted a home with a square nobody can reach")
	}
	b.Home.Cells[pantry.Y-1][pantry.X].Wall, b.Home.Cells[pantry.Y][pantry.X+1].Wall = false, false
	b.Stairs = nil // A house with no way up is refused on loading.
	if restores(t, b, c) {
		t.Fatal("accepted a house with no stair")
	}
}

// A family's house has its bedrooms upstairs too. They wake up there, come
// down for the day, and climb back up to sleep.
func TestAFamilySleepsUpstairs(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var home Home
	for seed := int64(1); seed <= 20 && home.OtherFloorID == ""; seed++ {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
		for _, h := range c.town.Homes {
			if h.Kind == houseHome {
				home = h
			}
		}
	}
	if home.OtherFloorID == "" {
		t.Fatal("no family house in twenty villages")
	}
	where := func() (up, down int) {
		for _, id := range home.household() {
			switch at := c.town.Entities[id].Placement.Cell.FloorID; at {
			case home.OtherFloorID:
				up++
			case home.FloorID:
				down++
			}
		}
		return
	}
	if up, _ := where(); up != len(home.household()) {
		t.Fatal("not everyone wakes upstairs", up, home.household())
	}
	for minute := 1; ; minute++ { // 5:00 to noon: everyone awake comes down, and most go out.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if c.town.ClockMinute(c.clock.Tick()) >= 12*60 {
			break
		}
	}
	for _, id := range home.household() {
		if e := c.town.Entities[id]; !e.Asleep && e.Placement.Cell.FloorID == home.OtherFloorID {
			t.Fatal("still upstairs at noon", id)
		}
	}
	slept := 0
	for minute := 0; c.town.ClockMinute(c.clock.Tick()) != 3*60; minute++ { // To three in the morning.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("night-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	for _, id := range home.household() {
		if e := c.town.Entities[id]; e.Asleep {
			slept++
			if e.Placement.Cell.FloorID != home.OtherFloorID {
				t.Fatal("asleep downstairs", id)
			}
		}
	}
	if slept == 0 || !slices.ContainsFunc(c.History(), func(e Event) bool { return e.ActorID != player && e.Payload.Destination.FloorID == home.OtherFloorID }) {
		t.Fatal("nobody climbed to bed", slept)
	}
}
