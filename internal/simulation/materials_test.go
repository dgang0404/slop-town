// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The base lists hold together: every material can be used by something, and
// every kind of thing can be made of something in every setting.
func TestMaterialsHoldTogether(t *testing.T) {
	t.Parallel()
	if err := checkList("materials", materials, func(m Material) string { return m.ID }, validMaterial); err != nil {
		t.Fatal(err)
	}
	if err := checkList("thing_kinds", thingKinds, func(k ThingKind) string { return k.ID }, validThingKind); err != nil {
		t.Fatal(err)
	}
	settings := []string{"after-the-floods", "colony", "fifties", "garden-town", "present-day", "twenties", "a-pack's-own"}
	used, names := map[string]bool{}, map[string]string{}
	for _, k := range thingKinds {
		for _, n := range k.Names {
			if was := names[n]; was != "" {
				t.Error(n, "is both", was, "and", k.ID)
			}
			names[n] = k.ID
		}
		if len(k.MadeOf) == 0 {
			continue
		}
		for _, s := range settings {
			if !slices.ContainsFunc(materials, func(m Material) bool { return slices.Contains(k.MadeOf, m.ID) && m.inSetting(s) }) {
				t.Error("a", k.ID, "can't be made of anything in", s)
			}
		}
		for _, id := range k.MadeOf {
			used[id] = true
			if !slices.ContainsFunc(materials, func(m Material) bool { return m.ID == id }) {
				t.Error(k.ID, "is made of", id, "which isn't a material")
			}
		}
	}
	for _, m := range materials {
		if !used[m.ID] && len(m.Also) == 0 && m.ID != "salvaged-alloy" {
			t.Error("nothing is made of", m.ID)
		}
	}
}

// Everything in towns of several settings that isn't food is of a kind, its
// material is one its setting has, and its weight is one people can lift.
func TestEverythingIsMadeOfSomething(t *testing.T) {
	t.Parallel()
	unknown, families, weights := map[string]bool{}, map[string]int{}, map[int]int{}
	for seed := range int64(6) {
		c := townWith(t, seed+3, TownLarge, 0, -1, nil)
		b := c.town
		for id, e := range b.Entities {
			if e.Food || e.Gone || e.Kind != Item && e.Kind != Bench && e.Kind != Container && e.Kind != Telephone {
				continue
			}
			if b.kindOfThing(e.Name) == nil {
				unknown[string(e.Kind)+" "+e.Name] = true
				continue
			}
			m := b.madeOf(id, e)
			if m == nil {
				if len(b.kindOfThing(e.Name).MadeOf) > 0 {
					t.Error(b.Setting, e.Name, "is made of nothing")
				}
				continue
			}
			if named := strings.Contains(strings.ToLower(e.Name), m.Name); !named && !m.inSetting(b.Setting) {
				t.Error(e.Name, "of", m.Name, "in", b.Setting)
			}
			families[m.Family]++
			if e.Kind == Item {
				w := b.weightOf(id, e)
				weights[w]++
				if w > 4 && e.Weight == 0 {
					t.Error("too heavy to carry:", e.Name, m.Name, w)
				}
			}
			if look := b.materialLook(id); look != b.materialLook(id) || strings.ContainsAny(look, "{}") || look == "" {
				t.Error("look", look)
			}
		}
		if err := b.Validate(); err != nil {
			t.Error(seed, err)
		}
	}
	names := make([]string, 0, len(unknown))
	for n := range unknown {
		names = append(names, n)
	}
	slices.Sort(names)
	t.Log(families, weights)
	if len(names) > 0 {
		t.Errorf("%d of no kind: %s", len(names), strings.Join(names, "; "))
	}
}

// What the shops sell is all of a kind too, whether or not a town had one.
func TestEveryWareIsAKindOfThing(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	var unknown []string
	for _, ware := range b.CatalogWares {
		if !ware.Food && b.kindOfThing(ware.Name) == nil {
			unknown = append(unknown, ware.Name)
		}
	}
	if len(unknown) > 0 {
		t.Error(unknown)
	}
	for name, want := range map[string]string{"leather notebook": "leather", "silver ring": "silver", "woollen scarf": "wool", "felt hat": "felt", "china dog": "china", "iron hook": "iron", "roll of leather": "leather", "bolt of felt": "felt"} {
		if m := b.madeOf("x", SpatialEntity{Kind: Item, Name: name}); m == nil || m.ID != want {
			t.Error(name, "is", m)
		}
	}
	made := SpatialEntity{Kind: Item, Name: "stool", Material: "oak"}
	pine := SpatialEntity{Kind: Item, Name: "stool", Material: "pine"}
	if oak, light := b.weightOf("x", made), b.weightOf("x", pine); oak <= light {
		t.Error("oak", oak, "pine", light)
	}
}

// A pack's material and kind of thing work with no code of their own.
func TestAPacksMaterial(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"moon", 1},
		Materials:  &ListEdit[Material]{Mode: ListAdd, Entries: []Material{{ID: "moonstone", Name: "moonstone", Family: "stone", Density: 5, Looks: []string{"moonstone, glowing a little"}}}},
		ThingKinds: &ListEdit[ThingKind]{Mode: ListAdd, Entries: []ThingKind{{ID: "orb", Names: []string{"orb"}, Size: 2, MadeOf: []string{"moonstone"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 7, TownTown, 0, -1, lists)
	b := c.town
	orb := SpatialEntity{Kind: Item, Name: "orb", Portable: true}
	b.Entities["town/orb"] = orb
	if m := b.madeOf("town/orb", orb); m == nil || m.ID != "moonstone" || b.weightOf("town/orb", orb) != 2 || b.materialLook("town/orb") != "It's made of moonstone, glowing a little." {
		t.Error(m, b.weightOf("town/orb", orb), b.materialLook("town/orb"))
	}
}

// A shop takes in a delivery its keeper couldn't lift: it goes on the counter.
func TestAHeavyDeliveryIsTakenIn(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	b.now = tickAt(3, 11*60)
	bz := &b.Businesses[0]
	me := b.playerID()
	freeAt(b, me, b.counterOf(bz))
	freeAt(b, bz.Worker, b.counterOf(bz))
	id := "town/heavy-crate"
	b.Entities[id] = SpatialEntity{Kind: Item, Name: "crate of tools", Portable: true, Weight: 9, Placement: Placement{HolderID: me}}
	keeper := b.Entities[bz.Worker]
	keeper.Strength = 2
	b.Entities[bz.Worker] = keeper
	if _, no := b.give(me, b.Entities[me], id, bz.Worker); no == nil {
		t.Error("lifted a crate too heavy for them")
	}
	b.Deliveries = append(b.Deliveries, Delivery{Item: id, Carrier: me, To: bz.FloorID, Until: b.now + 60})
	if _, no := b.give(me, b.Entities[me], id, bz.Worker); no != nil {
		t.Error("turned a delivery away:", no.message)
	}
}
