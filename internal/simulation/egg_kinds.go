// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Many kinds of egg (owner's note, 9 December 2026: “you have to say what
// egg … we can have a lot of different eggs”). In a sized town, meat
// comes in eggs that hold a dish already cooked, and there are many of them:
//   - Each town's coop keeps three animals, drawn by the seed from those that
//     lay: hens, cows, pigs, turkeys, ducks and sheep.
//   - Each egg holds one of its animal's dishes, drawn by the seed for that
//     egg, and is named for it: a meatball egg holds meatballs in gravy, a
//     sausage egg a string of sausages. So the coop holds a different mix
//     each morning.
//   - In a vegan-only town they hold plant food instead (vegan.go).
//   - Bread is still bread and a carrot still a carrot: only meat is laid.
//
// The names and what's inside come from the catalog (egg-name-<animal>-<dish>,
// egg-inside-<animal>-<dish>). An egg's kind is saved as “animal/dish”; older
// towns keep the animal alone.

// coopAnimals is how many animals a town's coop keeps.
const coopAnimals = 3

// eggKinds are the animals that lay and the dishes each one's eggs can hold,
// with the catalog's fallback name and filling.
type eggKind struct {
	animal string
	dishes [][3]string // key, egg name, what's inside
	plant  [][3]string // the same, in a vegan-only town (vegan.go)
}

var eggKinds = []eggKind{
	{"hen", [][3]string{
		{"nuggets", "nugget egg", "chicken nuggets"},
		{"drumstick", "drumstick egg", "fried drumstick"},
		{"wings", "wing egg", "chicken wings"},
		{"pot-pie", "pot pie egg", "chicken pot pie"}}, [][3]string{
		{"chickpea", "chickpea nugget egg", "chickpea nuggets"},
		{"cauliflower", "cauliflower wing egg", "crisp cauliflower wings"},
		{"mushroom-pie", "mushroom pie egg", "mushroom pot pie"}}},
	{"cow", [][3]string{
		{"hamburger", "hamburger egg", "hamburger"},
		{"meatballs", "meatball egg", "meatballs in gravy"},
		{"steak", "steak egg", "steak"},
		{"meatloaf", "meatloaf egg", "meatloaf"}}, [][3]string{
		{"bean-burger", "bean burger egg", "bean burger"},
		{"lentil-balls", "lentil ball egg", "lentil balls in gravy"},
		{"nut-loaf", "nut loaf egg", "nut loaf"}}},
	{"pig", [][3]string{
		{"bacon", "bacon egg", "rashers of bacon"},
		{"sausages", "sausage egg", "sausages"},
		{"ham", "ham egg", "ham"},
		{"pork-chop", "pork chop egg", "pork chop"}}, [][3]string{
		{"mushroom-bacon", "mushroom bacon egg", "rashers of smoky mushroom"},
		{"bean-sausages", "bean sausage egg", "bean sausages"},
		{"aubergine", "aubergine steak egg", "grilled aubergine steak"}}},
	{"turkey", [][3]string{
		{"leg", "turkey leg egg", "roast turkey leg"},
		{"slices", "roast turkey egg", "slices of roast turkey"}}, [][3]string{
		{"squash", "stuffed squash egg", "stuffed squash"},
		{"chestnut", "chestnut roast egg", "slices of chestnut roast"}}},
	{"duck", [][3]string{
		{"roast", "roast duck egg", "roast duck"},
		{"pancakes", "duck pancake egg", "duck pancakes"}}, [][3]string{
		{"jackfruit", "jackfruit pancake egg", "jackfruit pancakes"},
		{"tofu", "crispy tofu egg", "crispy tofu"}}},
	{"sheep", [][3]string{
		{"chops", "lamb chop egg", "lamb chops"},
		{"stew", "lamb stew egg", "lamb stew"}}, [][3]string{
		{"hotpot", "vegetable hotpot egg", "vegetable hotpot"},
		{"barley", "barley stew egg", "barley stew"}}},
}

var eggKindPhraseIDs = []string{"coop-detail-animals", "coop-animal-hen", "coop-animal-cow", "coop-animal-pig",
	"coop-animal-turkey", "coop-animal-duck", "coop-animal-sheep"}

func init() {
	for _, k := range eggKinds {
		for _, d := range k.all() {
			eggKindPhraseIDs = append(eggKindPhraseIDs, "egg-name-"+k.animal+"-"+d[0], "egg-inside-"+k.animal+"-"+d[0])
		}
	}
}

func (b *Town) eggKindsOn() bool { return true }

// all are every dish an animal's eggs can hold in any town.
func (k eggKind) all() [][3]string { return slices.Concat(k.dishes, k.plant) }

// dishesOf are an animal's dishes in this town, or none.
func (b *Town) dishesOf(animal string) [][3]string {
	for _, k := range eggKinds {
		if k.animal == animal {
			if b.Vegan {
				return k.plant
			}
			return k.dishes
		}
	}
	return nil
}

// coopLayers are the animals in this town's coop.
func (b *Town) coopLayers() []string {
	if !b.eggKindsOn() {
		return layers
	}
	var all []string
	for _, k := range eggKinds {
		all = append(all, k.animal)
	}
	var kept []string
	for n := uint64(0); len(kept) < coopAnimals; n++ { // Three different animals.
		animal := all[seededSample(b.Seed, "coop-animals", n)%uint64(len(all))]
		if !slices.Contains(kept, animal) {
			kept = append(kept, animal)
		}
	}
	slices.SortFunc(kept, func(x, y string) int { return animalOrder(x) - animalOrder(y) }) // Hens first.
	return kept
}

// eggKind is the kind of egg this id holds: in a sized town, one of the
// animal's dishes, drawn for the egg.
func (b *Town) eggKind(id, animal string) string {
	dishes := b.dishesOf(animal)
	if !b.eggKindsOn() || len(dishes) == 0 {
		return animal
	}
	return animal + "/" + dishes[seededSample(b.Seed, "egg-dish/"+id, 0)%uint64(len(dishes))][0]
}

// layKinds lays this many eggs in the coop, in the order of their kinds, so
// that like sits with like.
func (b *Town) layKinds(day int64, count int) {
	kept := b.coopLayers()
	var kinds []string
	for n := range count {
		draw := fmt.Sprintf("laid/%d/%d", day, n)
		animal := kept[seededSample(b.Seed, draw, 0)%uint64(len(kept))]
		dishes := b.dishesOf(animal)
		kinds = append(kinds, animal+"/"+dishes[seededSample(b.Seed, draw, 1)%uint64(len(dishes))][0])
	}
	slices.SortFunc(kinds, func(x, y string) int { return kindOrder(x) - kindOrder(y) })
	for n, kind := range kinds {
		b.newEgg(fmt.Sprintf("%s/egg-%d-%02d", url.PathEscape(b.WorldID), day, n), kind, b.coopID())
	}
}

// animalOrder places an animal in the list.
func animalOrder(animal string) int {
	return slices.IndexFunc(eggKinds, func(k eggKind) bool { return k.animal == animal })
}

// kindOrder places a kind in the list: by animal, then dish.
func kindOrder(kind string) int {
	animal, dish, _ := strings.Cut(kind, "/")
	at := 0
	for _, k := range eggKinds {
		for _, d := range k.all() {
			if k.animal == animal && d[0] == dish {
				return at
			}
			at++
		}
	}
	return at
}

// eggDish is the dish's fallback name and filling for a kind “animal/dish”.
func eggDish(kind string) (name, inside string, ok bool) {
	animal, dish, found := strings.Cut(kind, "/")
	if !found {
		return "", "", false
	}
	for _, k := range eggKinds {
		for _, d := range k.all() {
			if k.animal == animal && d[0] == dish {
				return d[1], d[2], true
			}
		}
	}
	return "", "", false
}

// coopDetail is the coop's closer look, naming its animals.
func (b *Town) coopDetail() string {
	if !b.eggKindsOn() {
		return b.phrase("coop-detail", "two hens, a cow and a pig dozing in the straw behind it")
	}
	var named []string
	for _, animal := range b.coopLayers() {
		name := b.phrase("coop-animal-"+animal, animal)
		named = append(named, indefinite(name)+" "+name)
	}
	list := strings.Join(named[:len(named)-1], ", ") + " and " + named[len(named)-1]
	return b.fillPhrase("coop-detail-animals", list+" dozing in the straw behind it", map[string]string{"animals": list})
}

// validEggKind checks a saved egg's kind.
func (b *Town) validEggKind(kind string) bool {
	if !strings.Contains(kind, "/") {
		return slices.Contains(layers, kind) || b.eggKindsOn() && b.dishesOf(kind) != nil
	}
	animal, dish, _ := strings.Cut(kind, "/")
	return b.eggKindsOn() && slices.ContainsFunc(b.dishesOf(animal), func(d [3]string) bool { return d[0] == dish })
}
