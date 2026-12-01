// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Values (docs/plans/inner-life.md, step 4). People care about things:
// honesty, family, hard work and so on. Each person holds each value from −3
// to +3, hidden like everything else.
//   - The town's culture. The values list is a content list. Each entry has a
//     lean, where the town's people lean on it, so a pack sets a town's
//     culture by changing leans, and can add values of its own.
//   - Households pass it on. Each household leans the way its town does,
//     give or take a step from the seed. Children hold their household's
//     values. Each grown-up varies from their household by a step at most,
//     and holds up to two values of their own, well apart from the town's.
//   - The player starts with no leanings, as they start in the middle of
//     every trait.
//
// First effects, for anyone who holds a value at +2 or more:
//   - Honesty: a lie found out costs the liar a step more of their trust.
//   - Family: they warm to their family a step faster.
//   - Privacy: they tell what they've seen or heard only to people they know,
//     and never to anyone they distrust.
const (
	valuesVersion = 86
	maxValue      = 3
	heldValue     = 2 // From here, a value guides what someone does.
	maxOwnValues  = 2

	valueHonesty = "honesty"
	valueFamily  = "family"
	valuePrivacy = "privacy"

	privateReply = "I'd rather keep that to myself."
)

// Value is one thing people may care about, and where the town leans on it.
type Value struct {
	ID   string
	Name string
	Lean int // The town's culture: from −3 to +3.
}

// values is the base game's list: a town that leans gently toward
// neighbourliness and hard work.
var values = []Value{
	{"honesty", "honesty", 0},
	{"family", "family", 0},
	{"hard-work", "hard work", 1},
	{"neighbourliness", "neighbourliness", 1},
	{"tradition", "tradition", 0},
	{"privacy", "privacy", 0},
	{"craft", "craft", 0},
	{"leisure", "leisure", 0},
}

func validValueEntry(v Value) bool {
	return plainText(v.Name, 40) && !strings.ContainsAny(v.Name, "{}") && v.Lean >= -maxValue && v.Lean <= maxValue
}

func (b *Bakery) valueList() []Value {
	if b.Content != nil && len(b.Content.Values) > 0 {
		return b.Content.Values
	}
	return values
}

// holds reports whether someone holds a value strongly enough to act on it.
func (b *Bakery) holds(id, value string) bool {
	return b.ContentVersion >= valuesVersion && b.Entities[id].Values[value] >= heldValue
}

// step is −1, 0 or +1 from the seed.
func (b *Bakery) valueStep(stream string) int {
	return int(seededSample(b.Seed, stream, 0)%3) - 1
}

func clampValue(v int) int { return min(max(v, -maxValue), maxValue) }

// addValues gives everyone in a new town their values.
func (b *Bakery) addValues() {
	if b.ContentVersion < valuesVersion {
		return
	}
	list := b.valueList()
	households := map[string]map[string]int{}
	for _, h := range b.Homes {
		lean := map[string]int{}
		for _, v := range list {
			lean[v.ID] = clampValue(v.Lean + b.valueStep("values/home/"+h.FloorID+"/"+v.ID))
		}
		for _, id := range h.household() {
			households[id] = lean
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Kind != Actor || id == b.playerID() {
			continue
		}
		held := map[string]int{}
		for _, v := range list {
			base, ok := households[id][v.ID]
			if !ok {
				base = v.Lean
			}
			if !b.isChild(id) {
				base = clampValue(base + b.valueStep("values/"+id+"/"+v.ID))
			}
			held[v.ID] = base
		}
		if !b.isChild(id) {
			own := int(seededSample(b.Seed, "values/own/"+id, 0) % (maxOwnValues + 1))
			order := slices.Clone(list)
			shuffle(b.Seed, "values/own-order/"+id, order)
			for _, v := range order[:min(own, len(order))] {
				if v.Lean >= 0 {
					held[v.ID] = clampValue(v.Lean - maxValue) // Well apart from the town's.
				} else {
					held[v.ID] = clampValue(v.Lean + maxValue)
				}
			}
		}
		maps.DeleteFunc(held, func(_ string, level int) bool { return level == 0 })
		if len(held) == 0 {
			held = nil
		}
		e.Values = held
		b.Entities[id] = e
	}
}

// Values lists someone's values, strongest first, for developer tools.
func (b *Bakery) ValuesOf(id string) []string {
	var out []string
	for _, v := range b.valueList() {
		if level := b.Entities[id].Values[v.ID]; level != 0 {
			out = append(out, fmt.Sprintf("%s %+d", v.Name, level))
		}
	}
	return out
}

// lieCost is what a lie found out costs a teller in this person's trust: an
// honest person minds it a step more.
func (b *Bakery) lieCost(id, from string) int {
	cost := b.rumorCost(from)
	if b.holds(id, valueHonesty) {
		cost++
	}
	return cost
}

// isFamily reports whether two people are family: a partner, or someone they live with.
func (b *Bakery) isFamily(id, other string) bool {
	if b.Entities[id].Partner == other {
		return true
	}
	home := b.homeOf(id)
	return home != nil && b.homeOf(other) == home
}

// keepsToThemselves reports whether a private person won't tell this asker
// what they've seen or heard: someone they don't know, or distrust.
func (b *Bakery) keepsToThemselves(id, asker string) bool {
	if !b.holds(id, valuePrivacy) {
		return false
	}
	known := b.recognizes(id, asker) || (b.isTownsfolk(id) && b.isTownsfolk(asker))
	return !known || b.distrusts(id, asker)
}

func (b *Bakery) validValues(id string, e SpatialEntity) error {
	if e.Values == nil {
		return nil
	}
	if b.ContentVersion < valuesVersion || e.Kind != Actor || len(e.Values) == 0 {
		return fmt.Errorf("invalid values for %q", id)
	}
	for v, level := range e.Values {
		if !slices.ContainsFunc(b.valueList(), func(x Value) bool { return x.ID == v }) || level == 0 || level < -maxValue || level > maxValue {
			return fmt.Errorf("invalid value %q for %q", v, id)
		}
	}
	return nil
}
