// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// What things are made of (docs/plans/materials.md, step 1). Everything made
// in town is of some material: a seeded pick from what that kind of thing can
// be, out of what its setting has. It's a fact about the thing, the same each
// time anyone looks, worked out from the seed and never stored, unless
// somebody made the thing themselves. It does two things so far: whoever looks
// closely can tell, and what a thing weighs follows from it.

// Material is something things are made of.
type Material struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Family  string         `json:"family"`            // wood, metal, stone, glass, clay, cloth, leather, paper, plant, wax, resin, or a pack's own.
	Density int            `json:"density"`           // 1 to 5.
	Harms   map[string]int `json:"harms,omitempty"`   // How badly each kind of harm (drop, use, wet, or a pack's own) does for it, up to 15 (condition.go).
	Brittle bool           `json:"brittle,omitempty"` // A drop breaks it outright.
	Looks   []string       `json:"looks"`             // What's seen of it, to follow “It's made of”.
	Also    []string       `json:"also,omitempty"`    // Other words in a thing's name that say it's this.
	Only    []string       `json:"only,omitempty"`    // The settings that have it, when not all do.
	Not     []string       `json:"not,omitempty"`     // The settings that don't.
}

// ThingKind is a kind of thing.
type ThingKind struct {
	ID     string   `json:"id"`
	Names  []string `json:"names"`           // What such things are called: whole names, or the last words of longer ones.
	Size   int      `json:"size"`            // 1 to 5.
	MadeOf []string `json:"made_of"`         // Material IDs, or none for what grows.
	Craft  string   `json:"craft,omitempty"` // The trade that makes and mends it.
}

const (
	materialMost  = 5 // The most a size or a density can be.
	weightDivisor = 5 // A thing weighs its size times its density over this, so a stool is about 3 and a cup 1.
	materialTexts = 80
)

var materialIDs = []string{"thing-made-of"}

func (b *Town) materialList() []Material {
	if b.Content != nil && len(b.Content.Materials) > 0 {
		return b.Content.Materials
	}
	return materials
}

func (b *Town) thingKindList() []ThingKind {
	if b.Content != nil && len(b.Content.ThingKinds) > 0 {
		return b.Content.ThingKinds
	}
	return thingKinds
}

// thingHead is a name without what's in it or on it: “bag” of “bag of nails”.
func thingHead(name string) string {
	for _, cut := range []string{" of ", " with ", " in "} {
		name, _, _ = strings.Cut(name, cut)
	}
	return name
}

// kindOfThing finds a thing's kind by its name: the whole name first, then
// its last words, the longest that fit.
func (b *Town) kindOfThing(name string) *ThingKind {
	kinds := b.thingKindList()
	find := func(n string) *ThingKind {
		for i := range kinds {
			if slices.Contains(kinds[i].Names, n) {
				return &kinds[i]
			}
		}
		return nil
	}
	name = strings.ToLower(name)
	if k := find(name); k != nil {
		return k
	}
	for words := strings.Fields(thingHead(name)); len(words) > 0; words = words[1:] {
		if k := find(strings.Join(words, " ")); k != nil {
			return k
		}
	}
	return nil
}

func (m Material) inSetting(setting string) bool {
	return (len(m.Only) == 0 || slices.Contains(m.Only, setting)) && !slices.Contains(m.Not, setting)
}

// madeOf is what a thing is made of, or nil for what isn't made: food, what
// grows, and whatever no list knows.
func (b *Town) madeOf(id string, e SpatialEntity) *Material {
	if e.Kind != Item && e.Kind != Bench && e.Kind != Container && e.Kind != Telephone || e.Food {
		return nil
	}
	list := b.materialList()
	at := func(mid string) *Material {
		if i := slices.IndexFunc(list, func(m Material) bool { return m.ID == mid }); i >= 0 {
			return &list[i]
		}
		return nil
	}
	if e.Material != "" {
		return at(e.Material)
	}
	kind := b.kindOfThing(e.Name)
	if kind == nil || len(kind.MadeOf) == 0 {
		return nil
	}
	name := strings.ToLower(e.Name)
	if !slices.Contains(kind.Names, name) { // “Roll of leather” is leather; a tin of polish isn't polish.
		name = thingHead(name)
	}
	words := strings.Fields(name)
	for i := range list { // “Leather notebook” says so itself.
		if slices.ContainsFunc(words, func(w string) bool { return w == list[i].Name || slices.Contains(list[i].Also, w) }) {
			return &list[i]
		}
	}
	wooden := slices.Contains(words, "wooden") || slices.Contains(words, "wood")
	var fits []*Material
	for i := range list {
		m := &list[i]
		if usual := slices.Contains(kind.MadeOf, m.ID); m.inSetting(b.Setting) && (wooden && m.Family == "wood" || !wooden && usual) {
			fits = append(fits, m)
		}
	}
	if len(fits) == 0 {
		return nil
	}
	return fits[seededSample(b.Seed, "material/"+id, 0)%uint64(len(fits))]
}

// thingWeight is what a thing weighs by its size and what it's made of, or 0
// when that isn't known.
func (b *Town) thingWeight(id string, e SpatialEntity) int {
	m := b.madeOf(id, e)
	if m == nil {
		return 0
	}
	return max(1, (b.kindOfThing(e.Name).Size*m.Density+weightDivisor/2)/weightDivisor)
}

// materialLook is what somebody close enough sees it's made of (examine.go).
func (b *Town) materialLook(id string) string {
	m := b.madeOf(id, b.Entities[id])
	if m == nil {
		return ""
	}
	look := m.Looks[seededSample(b.Seed, "material/look/"+id, 0)%uint64(len(m.Looks))]
	return b.fillPhrase("thing-made-of", "It's made of {look}.", map[string]string{"look": look})
}

func validMaterial(m Material) bool {
	plain := func(s string) bool { return s != "" && len(s) <= materialTexts && !strings.ContainsAny(s, "{}") }
	for kind, much := range m.Harms {
		if !ValidPackID(kind) || much < 1 || much > harmOutOf {
			return false
		}
	}
	return plain(m.Name) && ValidPackID(m.Family) && m.Density >= 1 && m.Density <= materialMost && len(m.Looks) > 0 && !slices.ContainsFunc(m.Looks, func(l string) bool { return !plain(l) })
}

func validThingKind(k ThingKind) bool {
	return k.Size >= 1 && k.Size <= materialMost && len(k.Names) > 0 && !slices.Contains(k.Names, "") && !slices.ContainsFunc(k.MadeOf, func(m string) bool { return !ValidPackID(m) })
}
