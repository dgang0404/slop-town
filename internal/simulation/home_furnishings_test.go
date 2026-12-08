// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The player's home is furnished from the catalog: plain to see, with its
// details kept for a closer look.
func TestHomesAreFurnishedFromTheCatalog(t *testing.T) {
	for _, difficulty := range []string{Easy, Medium, Hard, SuperHard} {
		names := map[string]bool{}
		for seed := range int64(6) {
			c := villageAt(t, difficulty, seed)
			b := c.town
			if b.ContentVersion < homeFurnishingVersion || b.Home == nil {
				t.Fatal("no home", difficulty, b.ContentVersion)
			}
			var pieces []string
			for id, e := range b.Entities {
				if strings.HasPrefix(id, b.Home.FloorID+"/") && e.Kind == Bench {
					pieces = append(pieces, id)
					names[e.Name] = true
					if e.CloseDetail == "" || strings.HasSuffix(e.CloseDetail, ".") || e.Placement.Cell.FloorID != b.Home.FloorID {
						t.Fatal("piece", id, e)
					}
				}
			}
			if len(pieces) != len(homeFixtureCells[b.Home.Kind]) {
				t.Fatal("furniture", difficulty, b.Home.Kind, pieces)
			}
			if err := b.Validate(); err != nil {
				t.Fatal("furnished home invalid", err)
			}
			if !restores(t, b, c) {
				t.Fatal("furnished home doesn't restore", difficulty, seed)
			}
		}
		if difficulty == Easy && len(names) < 4 {
			t.Fatal("houses all furnished alike", names)
		}
	}
	// Plain from afar, its detail only within reach.
	c := villageAt(t, Easy, 42)
	b := c.town
	seat := b.Home.FloorID + "/seat"
	moveTo(b, player, Placement{Cell: b.Home.Entry})
	view, _ := b.Observe(c.scope, player)
	far, detail := b.examination(view, seat)
	if detail != "" || strings.Contains(far, " .") || !strings.HasPrefix(far, "You find the "+b.Entities[seat].Name) {
		t.Fatal("from afar", far)
	}
	moveTo(b, player, Placement{Cell: b.Entities[seat].Placement.Cell})
	view, _ = b.Observe(c.scope, player)
	if near, detail := b.examination(view, seat); detail == "" || !strings.Contains(near, ", "+detail+".") {
		t.Fatal("up close", near)
	}
	// An older town has no furniture at home.
	b.ContentVersion = recalledFeelingsVersion
	if err := b.addHomeFurnishings(TownSetup{RoomFixtures: lexicon.RoomFixtures}, c.clock); err != nil || b.validHomeFurnishing(seat, b.Entities[seat]) {
		t.Fatal("older town furnished", err)
	}
}

// villageAt is a catalog village on this difficulty, with the player's home.
func villageAt(t *testing.T, difficulty string, seed int64) *Coordinator {
	t.Helper()
	c, err := (TownSetup{Difficulty: difficulty, Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings,
		FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: TownVillage}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(difficulty, seed, err)
	}
	return c
}

// Every townsperson's flat is furnished too, seeded per household.
func TestTownsfolkHomesAreFurnished(t *testing.T) {
	seats := map[string]bool{}
	for seed := range int64(4) {
		c := villageAt(t, Easy, seed)
		b := c.town
		if len(b.Homes) == 0 {
			t.Fatal("no townsfolk homes", seed)
		}
		for _, h := range b.Homes {
			seat, picture := b.Entities[h.FloorID+"/seat"], b.Entities[h.FloorID+"/picture"]
			if seat.Kind != Bench || picture.Kind != Bench || seat.CloseDetail == "" || seat.SubtleDetail == "" || seat.QuietSound == "" {
				t.Fatal("an unfurnished flat", h.FloorID, seat, picture)
			}
			if h.Cells[seat.Placement.Cell.Y][seat.Placement.Cell.X].Wall || seat.Placement.Cell == h.Entry {
				t.Fatal("furniture in the way", h.FloorID)
			}
			seats[seat.Name] = true
		}
		if !restores(t, b, c) {
			t.Fatal("furnished flats don't restore")
		}
		// An older town's flats stay bare, and furniture there won't validate.
		b.ContentVersion = lookAroundVersion
		if b.validHomeFurnishing(b.Homes[0].FloorID+"/seat", b.Entities[b.Homes[0].FloorID+"/seat"]) {
			t.Fatal("older town accepted a furnished flat")
		}
	}
	if len(seats) < 2 {
		t.Fatal("every flat has the same seat", seats)
	}
}
