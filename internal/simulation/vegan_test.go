// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var animalFood = regexp.MustCompile(`(?i)\b(sausages?|bacon|ham|pork|beef|steak|lamb|duck|turkey|chicken|nuggets?|hamburger|meat\w*|fish|kippers|crab|eggs?|wings?|stew|soup|pasty)\b`)
var plantFood = regexp.MustCompile(`(?i)(bean|mushroom|plant|lentil|chickpea|cauliflower|vegetable|aubergine|barley|jackfruit|tofu|squash|chestnut|nut loaf|onion|carrot|leek|pumpkin|okra|\bpea\b)`)

// In a vegan-only town nothing to eat comes from an animal: not the coop's
// eggs, the larders', the shops' wares, or what their chains bring.
func TestAVeganTown(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 12; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge, Vegan: true}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(seed, err)
		}
		b := c.town
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
		check := func(what, name string) {
			if animalFood.MatchString(name) && !plantFood.MatchString(name) {
				t.Errorf("seed %d: %s is %q", seed, what, name)
			}
		}
		eggs := 0
		for id, e := range b.Entities {
			if e.Food {
				check(id, e.Name)
			}
			if e.Egg != "" {
				eggs++
				check(id, b.eggInside(e.Egg))
			}
		}
		if eggs == 0 {
			t.Fatal(seed, "no eggs were laid")
		}
		kinds := []string{b.InteriorKind}
		for i := range b.Businesses {
			kinds = append(kinds, b.Businesses[i].Kind)
		}
		if slices.Contains(kinds, "butcher") || slices.Contains(kinds, "fishmonger") {
			t.Fatal(seed, "a butcher's or fishmonger's opened")
		}
		for i := range b.Businesses {
			for _, w := range b.waresOf(&b.Businesses[i]) {
				check("a ware", w.Name)
			}
		}
		for _, in := range b.WorkplaceInputs {
			check("a delivery", in.Goods)
		}
		check("the stock", b.Stock.Name)
		for kind, work := range b.PlaceWork {
			for _, task := range work {
				check("a task at "+kind, task.Words.Thing)
			}
		}
		for _, words := range b.Tasks {
			check("a task", words.Thing)
		}
		for n := 1; n <= 5; n++ {
			check("talk", b.eggWords(b.TownsfolkID(n)))
		}
		if !strings.Contains(strings.Join(b.preview(), " "), "vegan") {
			t.Fatal(seed, "the new-game look doesn't say so")
		}
		restores(t, b, c)
	}
}

// An ordinary town keeps its eggs, and no egg crosses over.
func TestAnOrdinaryTownKeepsItsEggs(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownVillage, 0, -1, nil).town
	if b.validEggKind("cow/bean-burger") || !b.validEggKind("cow/hamburger") || b.veganLine() != "" {
		t.Fatal("an ordinary town's eggs changed")
	}
	b.Vegan = true
	if !b.validEggKind("cow/bean-burger") || b.validEggKind("cow/hamburger") {
		t.Fatal("a vegan town laid a hamburger")
	}
}
