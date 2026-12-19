package simulation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Varied layouts are done (roadmap step 2): three seeds give visibly
// different streets, and the player walks in play from the street, in at
// their own front door and up the stairs to their bedroom.
func TestVariedLayoutsAreDone(t *testing.T) {
	t.Parallel()
	drawn := map[string]int64{}
	kinds := map[string]bool{}
	for _, seed := range []int64{1, 2, 3} {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		var rows []string
		for _, row := range b.Cells {
			line := ""
			for _, cell := range row {
				line += map[bool]string{true: "#", false: "."}[cell.Wall]
			}
			rows = append(rows, line)
		}
		street := strings.Join(rows, "\n")
		if other, ok := drawn[street]; ok {
			t.Fatal("seeds", other, "and", seed, "drew the same street")
		}
		drawn[street], kinds[b.StreetShape.Kind] = seed, true
	}
	if len(kinds) < 2 {
		t.Fatal("three seeds, one shape of street:", kinds)
	}

	c, err := (TownSetup{Difficulty: Easy, Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: TownVillage}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	home := c.town.Home
	if home.OtherFloorID == "" {
		t.Fatal("the player's home has no upstairs")
	}
	for i := range 2 { // Down the stairs and out of the door.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("out-", i), ActionGoOut, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if at := c.town.Entities[player].Placement.Cell; at.FloorID != c.town.FloorID {
		t.Fatal("not out on the street", at)
	}
	for _, dir := range []Direction{North, South, East, West} { // A step away down the street first.
		if r := c.Submit(player, spatialProposal(c, "away", ActionMove, ActionArgs{Direction: dir})); r.Status == "accepted" {
			break
		}
	}
	for i := 0; !c.town.atHome(c.town.Entities[player].Placement.Cell); i++ { // "go home", a step a turn.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("home-", i), ActionGoHome, ActionArgs{})); r.Status != "accepted" || i > 60 {
			t.Fatal("couldn't walk home:", r)
		}
	}
	climbed := false
	for i := range 30 { // Up the stairs to bed, square by square.
		at := c.town.Entities[player].Placement.Cell
		if at.FloorID == home.OtherFloorID {
			break
		}
		_, dir, ok := c.town.routeStep(at, func(p CellPosition) bool { return p.FloorID == home.OtherFloorID })
		if !ok {
			t.Fatal("no way upstairs from", at)
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: dir})); r.Status != "accepted" {
			t.Fatal(i, dir, r)
		}
		climbed = climbed || dir == Up
	}
	if at := c.town.Entities[player].Placement.Cell; at.FloorID != home.OtherFloorID || !climbed || c.town.homePlace(at) != InBedroom {
		t.Fatal("didn't walk up to the bedroom", at, climbed)
	}
}
