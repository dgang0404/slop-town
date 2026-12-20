// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

var closerIDs = []string{"closer-standing", "closer-seated", "closer-wear", "closer-dim", "closer-low", "closer-light", "closer-open", "closer-shut"}

// Only the outline is legible from a distance. A garment belongs to the
// person for the day, and a mark on a door stays with that door.
func (b *Town) closerAppearance(ref string, at CellPosition, near bool) string {
	e := b.Entities[ref]
	m := wordMoment{key: ref, tick: b.now}
	var lines []string
	add := func(id string) {
		if s := b.lineAt(id, "", nil, m); s != "" {
			lines = append(lines, s)
		}
	}
	switch e.Kind {
	case Actor:
		if !e.aware() || e.HiddenBehind != "" || b.dimAt(at) {
			return ""
		}
		m.person = ref
		if e.Seated || b.atTheTable(e) {
			add("closer-seated")
		} else if e.Carrying == "" {
			add("closer-standing")
		}
		if near {
			m.stable = true
			if !b.isChild(ref) { // The same all their life, and nothing to do with how they identify.
				add("closer-build")
				add("closer-face")
			}
			m.key = fmt.Sprintf("%s/%d", ref, townDay(b.now))
			add("closer-wear")
		}
	case Door:
		m.place = b.placeKind(at)
		light := b.timeOfDay(b.now)
		switch {
		case b.dimAt(at) || light == "night" || light == "late evening":
			add("closer-dim")
			near = false
		case light == "early morning" || light == "evening":
			add("closer-low")
		default:
			add("closer-light")
		}
		if near {
			m.stable = true
			if e.Open {
				add("closer-open")
			} else {
				add("closer-shut")
			}
		}
	}
	return strings.Join(lines, " ")
}
