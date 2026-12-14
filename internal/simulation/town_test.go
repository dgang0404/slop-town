// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"maps"
	"reflect"
	"strings"
	"testing"
)

// townOf is a town without businesses, as towns were before them (step 5).
func townOf(t *testing.T, seed int64, size string, population int, content *TownContent) *Coordinator {
	t.Helper()
	return townWith(t, seed, size, population, 0, content)
}

// townWith is a town with the businesses asked for, or as many as the seed picks for -1.
func townWith(t *testing.T, seed int64, size string, population, businesses int, content *TownContent) *Coordinator {
	t.Helper()
	c, err := (TownSetup{Difficulty: Hard, Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: size, Population: population,
		Businesses: businesses, BusinessesChosen: businesses >= 0, Content: content}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The player's choice reads as a village, a town, a large town, a city or a
// number of residents.
func TestParseTown(t *testing.T) {
	t.Parallel()
	for choice, want := range map[string][2]any{"": {"", 0}, "village": {TownVillage, 0}, "town": {TownTown, 0}, "7": {TownCustom, 7}, "100": {TownCustom, 100}, "large": {TownLarge, 0}, "city": {TownCity, 0}, "420": {TownCustom, 420}} {
		if size, n, err := ParseTown(choice); err != nil || size != want[0] || n != want[1] {
			t.Fatal(choice, size, n, err)
		}
	}
	for _, bad := range []string{"6", "421", "metropolis", "-3", "hamlet"} {
		if _, _, err := ParseTown(bad); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
}

// A village has 7 to 12 residents and a town 13 to 24, the four included;
// the seed picks how many, and a custom town has exactly what was chosen.
func TestTownSizes(t *testing.T) {
	t.Parallel()
	seen := map[int]bool{}
	for seed := range int64(40) {
		v := townOf(t, seed, TownVillage, 0, nil).town
		townsfolkHomes := len(v.Homes) - len(v.castIDs()) // The four have flats too (cast_homes.go).
		if v.Population < 7 || v.Population > 12 || len(v.Census()) != v.Population || townsfolkHomes <= 0 || townsfolkHomes > v.Population-4 {
			t.Fatal(seed, v.Population, len(v.Census()))
		}
		seen[v.Population] = true
		if tn := townOf(t, seed, TownTown, 0, nil).town; tn.Population < 13 || tn.Population > 24 || len(tn.Census()) != tn.Population {
			t.Fatal(seed, tn.Population)
		}
	}
	if len(seen) < 4 {
		t.Fatal("the seed hardly varies a village's size", seen)
	}
	if b := townOf(t, 42, TownCustom, 9, nil).town; b.Population != 9 || len(b.Homes) <= 4 || len(b.Homes) > 5+4 || b.ContentVersion != latestContentVersion {
		t.Fatal(b.Population, len(b.Homes))
	}
	for _, setup := range []TownSetup{
		{SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownCustom, Population: 6},
		{SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownCustom, Population: MaxPopulation + 1},
		{SecondTable: true, MinuteClock: true, Town: "metropolis"},
		{Practice: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownVillage},
		{SecondTable: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownVillage},
	} {
		if _, err := setup.NewCoordinator(Scope{"town", "main"}, 42); err == nil {
			t.Fatal(setup, "was accepted")
		}
	}
}

// Every townsperson has a name of their own, a home of their own, and every
// trait and stat by the same rules as everyone else. The four are unchanged.
func TestTownsfolk(t *testing.T) {
	t.Parallel()
	plain := feelingsTown(t, 42).town
	c := townOf(t, 42, TownTown, 0, nil)
	b := c.town
	for id, e := range plain.Entities {
		if plain.isStaffMember(id) {
			person := b.firstWorker(plain.role(id))
			if person == id || b.Entities[person].Kind != Actor || b.Entities[person].Name != e.Name || b.Entities[person].Placement != e.Placement {
				t.Fatal("worker lost their role or starting station", id, person)
			}
			continue // The generated worker's personal traits are drawn using their individual ID.
		}
		sized := withoutSizedTownExtras(b.Entities[id])
		if e.Kind == Actor {
			if len(e.Hobbies) != 0 || len(sized.Hobbies) == 0 {
				t.Fatal("hobbies belong to actors in sized towns", id)
			}
			sized.Hobbies = nil
		}
		sized.Values = nil // In a sized town, the four hold values, like everyone (values.go).
		sized.Goal = ""    // And in a sized town a life goal (goals.go).
		sized.Fighting = 0 // And in a sized town a fighting stat (master.go).
		sized.Spare = 0    // Only adults in a sized town have a poker reserve (holdem.go).
		sized.Money = 0    // And in a town with money, a purse (money.go).
		if e.Kind == Actor && id != "town/player" && !reflect.DeepEqual(e, sized) {
			t.Fatal("a bigger town changed", id)
		}
	}
	names := map[string]bool{}
	for n := 1; n <= b.Population-4; n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		first, last, ok := strings.Cut(e.Name, " ")
		if !ok || names[e.Name] || first == "" || last == "" {
			t.Fatal(id, e.Name)
		}
		names[e.Name] = true
		home := *b.homeOf(id)
		if e.Placement.Cell != home.Entry || !home.livesIn(id) || e.Outgoing < 1 || e.Nerves < 1 || e.Strength < 2 || e.Intellect < 2 ||
			e.Charm < 2 || e.Coordination < 2 || e.Perception < 1 || e.EmotionalEndurance < 1 {
			t.Fatal(id, e)
		}
		if e.PronounSubject == "" || e.PronounObject == "" || e.PronounPossessive == "" {
			t.Fatal("missing pronouns", id)
		}
	}
	// The same seed makes the same town; another seed, another.
	again := townOf(t, 42, TownTown, 0, nil).town
	if !maps.EqualFunc(b.Entities, again.Entities, func(x, y SpatialEntity) bool { return reflect.DeepEqual(x, y) }) {
		t.Fatal("the same seed made a different town")
	}
	other := townOf(t, 43, TownTown, 0, nil).town
	if other.Entities[b.TownsfolkID(1)].Name == b.Entities[b.TownsfolkID(1)].Name && other.Entities[b.TownsfolkID(2)].Name == b.Entities[b.TownsfolkID(2)].Name {
		t.Fatal("another seed made the same people")
	}
	if !restores(t, b, c) {
		t.Fatal("a town doesn't restore")
	}
}

// Before they set off (7:30 at the earliest), at home on their own floor plans, the townsfolk see and hear nothing of the
// bakery, and play goes on as before.
func TestTownsfolkStayHome(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	for i := range 30 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	b := c.town
	for n := 1; n <= b.Population-4; n++ {
		id := b.TownsfolkID(n)
		// In a sized town, they eat breakfast at home first, and see their own cupboard and what's in it.
		if b.Entities[id].Placement.Cell.FloorID != b.homeOf(id).FloorID {
			t.Fatal(id, "left home")
		}
		for _, e := range b.Notebooks[id] {
			if at, err := b.PositionOf(e.Target); e.Target != "" && err == nil && at.FloorID != b.homeOf(id).FloorID {
				t.Fatal(id, "saw beyond home", e)
			}
		}
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore after play")
	}
}

// A pack can change the name lists, and a list too short for the town fails.
func TestTownNamesFromPacks(t *testing.T) {
	t.Parallel()
	pack := Pack{Ref: PackRef{"names", 1},
		GivenNames:  &ListEdit[NameEntry]{Mode: ListReplace, Entries: []NameEntry{{"ada", "Ada"}, {"bo", "Bo"}, {"cy", "Cy"}}},
		FamilyNames: &ListEdit[NameEntry]{Mode: ListReplace, Entries: []NameEntry{{"stone", "Stone"}, {"brook", "Brook"}}},
	}
	lists, err := ComposeContent([]Pack{pack})
	if err != nil {
		t.Fatal(err)
	}
	b := townOf(t, 42, TownCustom, 9, lists).town
	for n := 1; n <= 5; n++ {
		if name := b.Entities[b.TownsfolkID(n)].Name; !strings.Contains("Ada Bo Cy", strings.Fields(name)[0]) {
			t.Fatal(name)
		}
	}
	if _, err := (TownSetup{SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownCustom, Population: 11, Content: lists}).NewCoordinator(Scope{"town", "main"}, 42); err == nil {
		t.Fatal("six names made seven people")
	}
	bad := Pack{Ref: PackRef{"bad", 1}, GivenNames: &ListEdit[NameEntry]{Entries: []NameEntry{{"two-words", "Mary Ann"}}}}
	if _, err := ComposeContent([]Pack{bad}); err == nil {
		t.Fatal("a name with a space was accepted")
	}
}

// A tampered town is rejected.
func TestBrokenTownIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"population": func(b *Town) { b.Population++ },
		"no size":    func(b *Town) { b.Town = "" },
		"older town": func(b *Town) { b.ContentVersion = tuningVersion },
		"same names": func(b *Town) {
			withTraits(b, b.TownsfolkID(2), func(e *SpatialEntity) { e.Name = b.Entities[b.TownsfolkID(1)].Name })
		},
		"outgoing": func(b *Town) {
			withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.Outgoing = e.Outgoing%10 + 1 })
		},
		"home's owner":  func(b *Town) { b.Homes[0].Owner = "town/baker" },
		"walls":         func(b *Town) { b.Homes[0].Cells[0][0].Wall = false },
		"extra":         func(b *Town) { b.Entities["town/townsfolk-99"] = b.Entities[b.TownsfolkID(1)] },
		"dead resident": func(b *Town) { withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.Dead = true }) },
	} {
		b := townOf(t, 42, TownVillage, 0, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	if b := feelingsTown(t, 42).town; len(b.Homes) != 0 || b.Population != 0 || b.ContentVersion != latestTableVersion {
		t.Fatal("today's bakery got a town")
	}
}
