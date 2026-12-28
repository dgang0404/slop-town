// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Friends lending a hand to pull a building down, with the building pack
// (docs/plans/mods.md, "Taking one down, settled": "Friends can help"; the owner,
// 28 December 2026). A friend who's beside whoever's at it may join in, and does
// an hour's worth of their own. The careful won't touch one that's somebody's
// home or work, and whoever's it is holds it against everybody who did.
const (
	downHandAt   = 10 // To beat, for a friend to join in,
	downMinded   = 4  // and what's taken off when somebody lives or works there.
	downHandNear = 2  // Squares off they can be.
)

var downHelpIDs = []string{"ruin-hand-one", "ruin-hand-more"}

// downHands are the friends who join in this hour.
func (b *Town) downHands(id string, homes []*Home, shop *Business) (out []string) {
	at := b.Entities[id].Placement.Cell
	minded := b.mindsRuin(homes, shop, id) != ""
	for _, who := range b.sortedActors() {
		e := b.Entities[who]
		near := e.Placement.HolderID == "" && e.Placement.Cell.FloorID == at.FloorID && manhattanDistance(e.Placement.Cell, at) <= downHandNear
		if who == id || who == b.playerID() || !near || !e.aware() || e.Dead || b.isChild(who) || !b.isTownsfolk(who) || b.residentBusy(who, b.now) || !b.fond(who, id) {
			continue
		}
		if shop != nil && slices.Contains(staffOf(shop), who) || slices.ContainsFunc(homes, func(h *Home) bool { return h.livesIn(who) }) {
			continue // Not their own.
		}
		off := 0
		if minded {
			if off = -downMinded; b.careful(who) {
				continue
			}
		}
		if b.check("ruin/hand/"+who, uint64(b.now), downHandAt, modifier(e.Warm), off) {
			out = append(out, who)
		}
	}
	return out
}

func (b *Town) downHandsSaid(hands []string) string {
	var names []string
	for _, who := range hands {
		names = append(names, capitalize(b.theName(who)))
	}
	if len(names) == 1 {
		return b.fillPhrase("ruin-hand-one", "{name} gets a shoulder to it beside you, and more of it comes away.", map[string]string{"name": names[0]})
	}
	return b.fillPhrase("ruin-hand-more", "{names} get stuck in beside you, and it goes in great lumps.", map[string]string{"names": joinAnd(names)})
}

// lentHands is the hour it takes them, and whoever minds minding them too.
func (b *Town) lentHands(event Event, by *SpatialEntity, owner string) {
	for _, who := range strings.Fields(event.Payload.Hands) {
		e := b.Entities[who]
		e.BusyWith, e.BusyUntil, e.Seated, e.HiddenBehind = by.BusyWith, by.BusyUntil, false, ""
		b.Entities[who] = e
		if owner != "" {
			b.react(reaction{who: owner, about: who, feeling: feelIrritated, steps: 1})
		}
	}
}
