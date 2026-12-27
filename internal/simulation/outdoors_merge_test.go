// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A dead person's pets go to someone who lived with them, or else stray.
func TestPetsOfTheDeadFindSomeone(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	var shared, alone string
	for _, id := range b.sortedActors() {
		if h := b.homeOf(id); h != nil && id != b.playerID() && len(h.household()) > 1 && shared == "" {
			shared = id
		} else if h != nil && id != b.playerID() && len(h.household()) == 1 {
			alone = id
		}
	}
	for _, owner := range []string{shared, alone} {
		if owner == "" {
			continue
		}
		p := b.newPet("left/"+owner, "dog", owner)
		p.Walking = 5
		b.Pets = []Pet{p}
		b.Mystery = &Mystery{Passing: Passing{Victim: owner, Done: true}}
		withTraits(b, owner, func(e *SpatialEntity) { e.Dead = true })
		b.rehomePets()
		if b.Pets[0].Owner != owner {
			t.Fatal("passed on before anyone knew")
		}
		b.Mystery.Found = true
		b.rehomePets()
		got := b.Pets[0]
		if got.Owner == owner || got.Walking != 0 || got.Stray != (got.Owner == "") || b.validPets() != nil {
			t.Fatal(got, b.validPets())
		}
		if owner == shared && !b.homeOf(shared).livesIn(got.Owner) {
			t.Fatal("went outside the household", got.Owner)
		}
	}
}

// Every town sells what the pets and the bug collectors need, and not at
// every shop.
func TestSundriesAreForSaleSomewhere(t *testing.T) {
	t.Parallel()
	for seed := range int64(6) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for _, name := range sundries {
			sell, shops := 0, 0
			for i := range b.Businesses {
				wares := b.waresOf(&b.Businesses[i])
				if b.notShop(&b.Businesses[i]) || len(wares) == 0 {
					continue
				}
				shops++
				if slices.ContainsFunc(wares, func(w catalog.Ware) bool { return w.Name == name }) {
					sell++
				}
			}
			if shops > 0 && sell == 0 {
				t.Error(seed, "nobody sells a", name)
			}
		}
	}
}

// With several matches on, a newcomer joins the one beside them.
func TestJoiningTheMatchBesideYou(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	id := b.playerID()
	here := b.Entities[id].Placement.Cell
	far := here
	far.FloorID = "elsewhere"
	a, c, d, f := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3), b.TownsfolkID(4)
	withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false })
	b.Football = &Kickabout{Cell: far, Phase: "play", Sides: [2][]string{{a}, {c}}}
	near := &Kickabout{Cell: here, Phase: "play", Sides: [2][]string{{d}, {f}}}
	b.OtherFootball = []*Kickabout{near}
	if !b.knowsForTalk(id, d) && !b.knowsForTalk(id, f) {
		t.Skip("strangers in this town")
	}
	if got := b.footballFor(id); got != near {
		t.Fatal("not the match beside them", got)
	}
}

// Any game can be left to the character, and chess and draughts finish so.
func TestLetMyCharacterPlayEverySport(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	for _, name := range sportNames {
		g, _ := b.startContest(b.playerID(), b.TownsfolkID(1), name, b.now)
		moves := g.choices()
		if !slices.Contains(moves, autoMove) || moves[len(moves)-1] != "leave game" {
			t.Fatal(name, moves)
		}
		for range 2000 {
			if g.Done {
				break
			}
			if line := b.playContest(&g, ""); strings.TrimSpace(line) == "" {
				t.Fatal(name, "a silent turn")
			}
		}
		if !g.Done {
			t.Fatal(name, "never ended")
		}
	}
}

// The shared packs still hold their species after a town is made from them.
func TestTwoTownsDrawFromOnePack(t *testing.T) {
	t.Parallel()
	c := &TownContent{}
	if err := c.addSpecies([]Species{{ID: "Q1", Scientific: "Apis mellifera", Country: "CAN", Group: "Insecta", Month: 6}}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		b := &Town{Seed: 3, Content: c}
		b.addLocalSpecies()
		if len(b.Bugs) != 1 || len(b.Content.byCountry) != 0 {
			t.Fatal("species missing", len(b.Bugs))
		}
	}
}

// A pet that shies away can be approached again some other day.
func TestAPetThinksAgain(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	id := b.playerID()
	p := b.newPet("shy", "rabbit", id)
	p.refuse(id)
	b.Pets = []Pet{p}
	for tick := b.now; tick < b.now+30*minutesPerDay; tick++ {
		b.petRounds(tick)
		if !b.Pets[0].refused(id) {
			return
		}
	}
	t.Fatal("refused for good")
}
