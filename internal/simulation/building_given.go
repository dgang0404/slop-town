// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The home somebody left for one they built goes to whoever needs it (the owner,
// 27 December 2026; docs/plans/mods.md, "Handing a building over goes by the
// government"). A few days on, the council gives it to someone with nowhere
// better: somebody sleeping at the shelter first, then a lodger at the inn. They
// bring their bed over, sleep there from then on, and think well of whoever left
// it. With nobody in need it stands empty.
var givenAfter = seededNumber{"days before an empty home is given out", 2, 5}

// given reports whether the council gave this home to somebody.
func (h *Home) given() bool { return h.Given > 0 }

// rehomed reports whether somebody lives in a home the council gave them.
func (b *Town) rehomed(id string) bool {
	h := b.homeOf(id)
	return h != nil && h.given()
}

// needsHome is who an empty home would do most for, or "".
func (b *Town) needsHome() string {
	var able []string
	for _, id := range b.sortedActors() {
		if h := b.homeOf(id); b.innCould(id) && b.livesAlone(id) && !h.given() && !h.built() {
			able = append(able, id)
		}
	}
	lodgers := b.lodgers()
	for _, need := range []func(string) bool{b.shelterGuest, func(id string) bool { return slices.Contains(lodgers, id) }} {
		if i := slices.IndexFunc(able, need); i >= 0 {
			return able[i]
		}
	}
	return ""
}

// giveHomes is the council's morning round of homes left empty by builders.
func (b *Town) giveHomes(today int64) {
	if !b.builds() {
		return
	}
	for i := -1; i < len(b.Homes); i++ { // The player's old one first.
		h := b.Home
		if i >= 0 {
			h = &b.Homes[i]
		}
		if h == nil || h.Left == 0 || !h.Vacant || h.Door == "" || h.Host != "" || b.ruined(h.Door) || today < h.Left+b.minutesOf(h.FloorID, givenAfter) {
			continue
		}
		if id := b.needsHome(); id != "" {
			b.giveHome(i, []string{id}, today)
		}
	}
}

// giveHome moves a household into one of them.
func (b *Town) giveHome(i int, household []string, today int64) {
	household = slices.Clone(household)
	b.Homes = slices.Clone(b.Homes)
	if b.Home != nil {
		home := *b.Home
		b.Home = &home
	}
	b.residentIndex = nil
	keep, leave := b.Home, b.homeOf(household[0])
	if i >= 0 {
		keep = &b.Homes[i]
	}
	b.carryOver(leave, keep)
	leave.Members, leave.Vacant, leave.Given = nil, true, 0
	if b.ruined(leave.Door) {
		leave.Left = today // Once it's back up, it's for somebody else (building_ruin.go).
	}
	keep.Members, keep.Vacant, keep.Given = household, false, today
	b.addressesChanged()
	b.leaveStuff(keep) // building_neglect.go
	for _, id := range household {
		b.warmTo(id, keep.Owner)
		e := b.Entities[id]
		b.gladden(id, &e)
		b.Entities[id] = e
	}
}

// validGiven checks the marks on a home the council had back.
func (b *Town) validGiven(h *Home) error {
	if h.Left == 0 && h.Given == 0 {
		return nil
	}
	if !b.builds() || h.Left < 0 || h.Given < 0 || h.given() == h.Vacant || h.given() && (h.Left == 0 || h.Given < h.Left || h.livesIn(h.Owner)) {
		return fmt.Errorf("invalid mark on the home %q left", h.Owner)
	}
	return nil
}
