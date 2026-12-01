// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Clashes and kinship (docs/plans/inner-life.md, step 1). Two people clash on
// a trait when one is at 7 or more and the other at 3 or less, and share it
// when both are at the same end. When one would warm to the other:
//   - clashes outnumbering shared ends by two or more slow it: it takes two
//     warm moments to warm one step. The first is kept as a half step.
//   - shared ends outnumbering clashes by two or more speed it: an extra
//     step, as for a warm person.
//
// It is one-way in effect, since each warms in their own moments, but the
// fit itself is mutual. Trust is untouched. Nothing announces it.
const kinshipVersion = 83

// fit is how two people's natures meet: shared ends minus clashes.
func (b *Bakery) fit(a, c string) int {
	x, y := b.Entities[a], b.Entities[c]
	if x.Nerves == 0 || y.Nerves == 0 {
		return 0 // Without traits, nobody clashes.
	}
	end := func(level int) int {
		switch {
		case level >= focusedLevel:
			return 1
		case level != 0 && level <= calmLevel:
			return -1
		}
		return 0
	}
	fit := 0
	for _, pair := range [][2]int{{x.Outgoing, y.Outgoing}, {x.Curious, y.Curious}, {x.Careful, y.Careful}, {x.Warm, y.Warm}, {x.Nerves, y.Nerves}} {
		switch p, q := end(pair[0]), end(pair[1]); {
		case p == 0 || q == 0:
		case p == q:
			fit++
		default:
			fit--
		}
	}
	return fit
}

// Suits describes how two people's natures meet, for developer tools.
func (b *Bakery) Suits(a, c string) string {
	switch fit := b.fit(a, c); {
	case b.ContentVersion < kinshipVersion:
		return ""
	case fit >= 2:
		return "kindred"
	case fit <= -2:
		return "at odds"
	}
	return ""
}

// Kin lists, by ID, the people someone is kindred with and at odds with.
func (b *Bakery) Kin(id string) (kindred, atOdds []string) {
	for _, other := range slices.Sorted(maps.Keys(b.Entities)) {
		if other == id || b.Entities[other].Kind != Actor {
			continue
		}
		switch b.Suits(id, other) {
		case "kindred":
			kindred = append(kindred, other)
		case "at odds":
			atOdds = append(atOdds, other)
		}
	}
	return kindred, atOdds
}

// warmingPace is how id's warming to toward goes: 0 for a held half step,
// 1 as usual, 2 for kindred spirits. It updates the half step it keeps.
func (b *Bakery) warmingPace(e *SpatialEntity, id, toward string) int {
	if b.ContentVersion < kinshipVersion {
		return 1
	}
	switch fit := b.fit(id, toward); {
	case fit >= 2:
		return 2
	case fit <= -2:
		half := e.HalfWarm[toward]
		next := maps.Clone(e.HalfWarm)
		if half {
			delete(next, toward)
		} else {
			if next == nil {
				next = map[string]bool{}
			}
			next[toward] = true
		}
		if len(next) == 0 {
			next = nil
		}
		e.HalfWarm = next
		if !half {
			return 0
		}
	}
	return 1
}

func (b *Bakery) validHalfWarm(id string, e SpatialEntity) error {
	for _, other := range slices.Sorted(maps.Keys(e.HalfWarm)) {
		if b.ContentVersion < kinshipVersion || e.Kind != Actor || other == id || b.Entities[other].Kind != Actor || !e.HalfWarm[other] {
			return fmt.Errorf("invalid half step of warming for %q", id)
		}
	}
	return nil
}
