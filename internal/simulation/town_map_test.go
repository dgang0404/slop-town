// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// A shop the player has been into goes on the town map, numbered on its
// street, and fast travel takes them back to its door (town_map.go).
func TestTownMap(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := townCatalog(TownSetup{Difficulty: Easy, Practice: true, SecondTable: true, MinuteClock: true, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns,
		PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
		Town: TownCustom, Population: 9, Businesses: 1, BusinessesChosen: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	bz := &b.Businesses[0]
	m := b.townMap(player)
	if m == nil || len(m.Streets) == 0 || !m.Streets[0].Main || m.Streets[0].Name != b.StreetName() {
		t.Fatal(m)
	}
	for minute := 0; !c.town.openAt(&c.town.Businesses[0], c.clock.Tick()+1); minute++ {
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
	}
	for i := range 40 {
		c.Submit(player, spatialProposal(c, fmt.Sprint("in-", i), ActionGoInto, ActionArgs{Target: bz.FloorID}))
		if c.town.Entities[player].Placement.Cell.FloorID == bz.FloorID {
			break
		}
	}
	name := "the " + b.shopName(bz)
	var found *MapPlace
	for _, st := range c.town.townMap(player).Streets { // c.town: each turn makes a new town.
		for i, p := range st.Places {
			if p.Ref == bz.FloorID {
				found = &st.Places[i]
			}
		}
	}
	if found == nil || found.Name != name || !found.Here || found.Tag == "" {
		t.Fatal("the shop isn't on the map:", c.town.townMap(player))
	}
	for i := range 30 { // Out and away.
		c.Submit(player, spatialProposal(c, fmt.Sprint("out-", i), ActionGoOut, ActionArgs{}))
		if c.town.Entities[player].Placement.Cell.FloorID != bz.FloorID {
			break
		}
	}
	for i := range 6 {
		c.Submit(player, spatialProposal(c, fmt.Sprint("away-", i), ActionMove, ActionArgs{Direction: North}))
	}
	arrived := false
	for i := range 40 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("travel-", i), ActionTravel, ActionArgs{Target: bz.FloorID}))
		if strings.Contains(r.Message, "You arrive outside "+name+".") {
			arrived = true
			break
		}
		if r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if !arrived || c.town.Entities[player].Placement.Cell != bz.Outside {
		t.Fatal("didn't arrive", c.town.Entities[player].Placement.Cell, bz.Outside)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}
