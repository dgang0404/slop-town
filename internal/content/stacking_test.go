// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"encoding/json"
	"fmt"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"maps"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// stackedTown makes a village from the real packs in content/, named in order.
func stackedTown(t *testing.T, seed int64, ids ...string) *simulation.Town {
	t.Helper()
	var lists *simulation.TownContent
	if len(ids) > 0 {
		dirs := make([]string, len(ids))
		for i, id := range ids {
			dirs[i] = "../../content/" + id
		}
		var err error
		if lists, err = Compose(dirs); err != nil {
			t.Fatal(err)
		}
	}
	b, err := simulation.TownSetup{Difficulty: simulation.Easy, Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Town: simulation.TownVillage, Content: lists}.Generate("town", simulation.NewTimeline(seed))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// townMakeup is what a town is made of, as JSON: its layout, street,
// businesses, homes and past, and each person and thing by name, kind and
// place, with each person's family, hope and nature. Inner numbers that
// follow from what people value, such as trust, are left out, since a pack's
// values list may tilt them on purpose: the mystery leans its town toward
// honesty. Mystery weapons are left out with the mystery.
func townMakeup(t *testing.T, b *simulation.Town) map[string]any {
	t.Helper()
	type thing struct {
		Name, Kind, Goal, Partner string
		Placement                 simulation.Placement
		Parents                   []string
		Nature                    [5]int
		Strength, Charm           int
	}
	things := map[string]thing{}
	for id, e := range b.Entities {
		if e.Weapon != "" {
			continue
		}
		things[id] = thing{e.Name, string(e.Kind), e.Goal, e.Partner, e.Placement, e.Parents,
			[5]int{e.Outgoing, e.Curious, e.Careful, e.Warm, e.Nerves}, e.Strength, e.Charm}
	}
	data, err := json.Marshal(map[string]any{"cells": b.Cells, "street": b.Street, "businesses": b.Businesses, "homes": b.Homes,
		"history": b.History, "quests": b.Quests, "population": b.Population, "home": b.Home, "things": things})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// withoutQuestWiring drops quest rows and the seeded keepsake reward from makeup
// maps. The mystery plan can change who may keep that reward before play begins.
func withoutQuestWiring(m map[string]any) {
	delete(m, "quests")
	things, ok := m["things"].(map[string]any)
	if !ok {
		return
	}
	delete(things, "town/keepsake")
}

// withoutGraveyard drops the graveyard a town with death in it adds at the
// far end of its street: its place on the list, its gate, and the squares
// its plot takes, which are made like the same squares in the town without
// it. The street may end running south, when the plot adds a row, or east,
// when it doesn't (street_plan.go).
func withoutGraveyard(m, like map[string]any) {
	list, _ := m["businesses"].([]any)
	var kept []any
	for _, x := range list {
		bz, _ := x.(map[string]any)
		if bz["Kind"] != "graveyard" {
			kept = append(kept, x)
			continue
		}
		things, _ := m["things"].(map[string]any)
		gate, _ := things[bz["Door"].(string)].(map[string]any)
		delete(things, bz["Door"].(string))
		cells, _ := m["cells"].([]any)
		likeCells, _ := like["cells"].([]any)
		if len(cells) > len(likeCells) {
			cells = cells[:len(likeCells)]
		}
		at, _ := gate["Placement"].(map[string]any)["Cell"].(map[string]any)
		gx, gy := int(at["X"].(float64)), int(at["Y"].(float64))
		for y := range cells {
			row, _ := cells[y].([]any)
			likeRow, _ := likeCells[y].([]any)
			if len(row) > len(likeRow) {
				row = row[:len(likeRow)]
			}
			for x := range row {
				if (x-gx)*(x-gx)+(y-gy)*(y-gy) <= 1 { // The gate and the square in front of it.
					row[x] = likeRow[x]
				}
			}
			cells[y] = row
		}
		m["cells"] = cells
	}
	m["businesses"] = kept
}

// firstDifference names the first field where two towns differ, or "".
func firstDifference(path string, a, b any) string {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			return path
		}
		keys := slices.Sorted(maps.Keys(x))
		for k := range y {
			if _, ok := x[k]; !ok {
				keys = append(keys, k)
			}
		}
		for _, k := range keys {
			if d := firstDifference(path+"."+k, x[k], y[k]); d != "" {
				return d
			}
		}
		return ""
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return path
		}
		for i := range x {
			if d := firstDifference(fmt.Sprintf("%s[%d]", path, i), x[i], y[i]); d != "" {
				return d
			}
		}
		return ""
	}
	if fmt.Sprint(a) != fmt.Sprint(b) {
		return path
	}
	return ""
}

// The base game, the mystery alone, the magic alone, and both together, on
// the same seeds. Each mod adds only its own things:
//   - The mystery changes nothing the town is made of but its graveyard:
//     take away the mystery, its weapons and the graveyard at the far end
//     of the street, and the town is the same, whether it was
//     added to the base game or to the magic town.
//   - The magic town is the base game's town with the magic's lists: no
//     mystery, no death, and every name, street, business and keepsake from
//     the base lists or the magic pack.
//   - The order the packs are named in doesn't matter.
func TestModsStack(t *testing.T) {
	magic, err := Compose([]string{"../../content/hedge-magic"})
	if err != nil {
		t.Fatal(err)
	}
	for seed := range int64(12) {
		base := stackedTown(t, seed)
		mystery := stackedTown(t, seed, "murder-mystery")
		magicTown := stackedTown(t, seed, "hedge-magic")
		both := stackedTown(t, seed, "hedge-magic", "murder-mystery")
		reversed := stackedTown(t, seed, "murder-mystery", "hedge-magic")

		if mystery.Mystery == nil || both.Mystery == nil || base.Mystery != nil || magicTown.Mystery != nil {
			t.Fatal(seed, "the mystery is where it shouldn't be, or missing")
		}
		baseMap, mysteryMap := townMakeup(t, base), townMakeup(t, mystery)
		withoutQuestWiring(baseMap)
		withoutQuestWiring(mysteryMap)
		withoutGraveyard(mysteryMap, baseMap)
		if d := firstDifference("town", baseMap, mysteryMap); d != "" {
			t.Fatal(seed, "the mystery changed the base town at", d)
		}
		magicMap, bothMap := townMakeup(t, magicTown), townMakeup(t, both)
		withoutQuestWiring(magicMap)
		withoutQuestWiring(bothMap)
		withoutGraveyard(bothMap, magicMap)
		if d := firstDifference("town", magicMap, bothMap); d != "" {
			t.Fatal(seed, "the mystery changed the magic town at", d)
		}
		a, _ := json.Marshal(both)
		r, _ := json.Marshal(reversed)
		if string(a) != string(r) {
			t.Fatal(seed, "the order the packs were named in changed the town")
		}
		if both.Mystery.Weapon == "" || both.Mystery.Victim == "" {
			t.Fatal(seed, "the stacked mystery has no weapon")
		}

		// The magic town's own things come from the base lists or the magic pack.
		street := magicTown.Street
		if !slices.ContainsFunc(magic.StreetNames, func(n simulation.NameEntry) bool { return n.ID == street }) {
			t.Fatal(seed, "street", street, "isn't the magic pack's")
		}
		if magicTown.Law == nil || magicTown.Law.Job != "warden" {
			t.Fatal(seed, "the magic town's law isn't its wardens", magicTown.Law, magicTown.Population, len(magicTown.Businesses))
		}
		for _, bk := range magicTown.Businesses {
			if bk.Kind == magicTown.Law.ID || bk.FloorID == magicTown.InteriorID {
				continue // The law's lodge, and the player's workplace (workplace_floor.go).
			}
			if !slices.ContainsFunc(magic.Businesses, func(k simulation.BusinessKind) bool { return k.ID == bk.Kind }) {
				t.Fatal(seed, "business", bk.Kind, "isn't on the magic town's list")
			}
		}
		if slices.Contains(magicTown.Content.Themes, "death") {
			t.Fatal(seed, "the magic town allows death")
		}
	}
}

// Both packs voice the same lines: the packs are applied by ID, so the
// mystery's voice wins whichever order they're named in, and the magic's
// other lines stay.
func TestPackVoicesStack(t *testing.T) {
	for _, order := range [][]string{{"hedge-magic", "murder-mystery"}, {"murder-mystery", "hedge-magic"}} {
		lists, err := Compose([]string{"../../content/" + order[0], "../../content/" + order[1]})
		if err != nil {
			t.Fatal(err)
		}
		if got := lists.Voice["reply-no-news"]; got != "Nothing. I've kept my head down." {
			t.Fatal(order, got)
		}
		if got := lists.Voice["gesture-help-no~plain"]; got != "waves you off" {
			t.Fatal(order, got)
		}
		if got := lists.Voice["gesture-reply-greet-known~plain"]; got != "looks up sharply" {
			t.Fatal(order, got)
		}
	}
	lists, err := Compose([]string{"../../content/hedge-magic"})
	if err != nil {
		t.Fatal(err)
	}
	if got := lists.Voice["reply-greet-known"]; got != "Well met again!" {
		t.Fatal(got)
	}
}
