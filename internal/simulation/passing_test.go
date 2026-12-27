// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// Anyone's death is found, told round, grieved, laid out and buried, several
// at once, a shopkeeper's as well as a neighbour's, each in their own grave.
func TestEveryDeathHasItsFuneral(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, brawlPack(t))
	b := c.town
	if b.graveyard() == nil || b.publicPlace("undertaker") == nil {
		t.Fatal("no graveyard or undertaker")
	}
	var dead []string
	for i := range b.Businesses { // Someone who keeps a shop.
		if bz := &b.Businesses[i]; !b.notShop(bz) && b.isTownsfolk(bz.Worker) {
			dead = append(dead, bz.Worker)
			break
		}
	}
	for _, bereaved := range []bool{true, false} { // Those with a family first.
		for _, id := range b.sortedActors() {
			family := slices.ContainsFunc(b.sortedActors(), func(o string) bool { return !slices.Contains(dead, o) && b.related(o, id) })
			if len(dead) < 3 && b.isTownsfolk(id) && !b.isChild(id) && !slices.Contains(dead, id) && b.homeOf(id) != nil && family == bereaved && !b.isOfficer(id) && b.graveyard().Worker != id {
				dead = append(dead, id)
			}
		}
	}
	if len(dead) != 3 {
		t.Fatal(dead)
	}
	for _, id := range dead {
		b.die(id, "", "no breath, and no pulse", c.clock.Tick())
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	mourned := false
	for n := 0; n < 9*minutesPerDay; n++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(n, r)
		}
		b = c.town
		buried := 0
		for _, id := range dead {
			if b.buriedBody(id) {
				buried++
			}
		}
		if _, on := b.funeralHere(player); on {
			t.Fatal("the player is at home")
		}
		for _, id := range b.sortedActors() {
			mourned = mourned || b.mourns(id) != ""
		}
		if buried == len(dead) {
			break
		}
	}
	graves := map[CellPosition]bool{}
	for _, id := range dead {
		p, _ := b.deathOf(id)
		t.Logf("%s: seen %d by %q, heard %d, laid out %d, funeral %d, buried %d", b.Entities[id].Name, p.SeenTick, p.FoundBy, p.FoundTick, p.LaidOut, p.FuneralTick, p.Buried)
		if !p.Found || p.LaidOut == 0 || p.Buried == 0 {
			t.Error("not seen to the end:", p)
		}
		graves[b.Entities[b.graveOf(id)].Placement.Cell] = true
	}
	if len(graves) != len(dead) || !mourned {
		t.Fatal("graves:", graves, "mourned:", mourned)
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}
