// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The allotments, the first piece: the place (docs/plans/growing.md; owner,
// 25 December 2026, by the question tool: "farms on the trail, plots in
// town"). Shared plots on the street, with an allotment secretary and plot
// stewards, their shifts, work, moments, mottoes and keepsakes
// (allotments.sql). They have a draw of their own among the street's
// places, like the herb shop, so they come in a town only where the seed
// puts them, and they're never the player's workplace. A big town the draw
// left without them has them all the same, as one more place on its street,
// kept by a grown-up with no other work: they're where its people garden.

const allotmentsKind = "allotments"

// addAllotments opens the allotments in a big town the draw left without
// them, with the first of those still free as the secretary. A town whose
// places the player chose keeps to its number.
func (b *Town) addAllotments(chosen int, kinds []BusinessKind, free []int) error {
	if chosen >= 0 || !b.sized() || !b.bigTown() || len(free) == 0 ||
		slices.ContainsFunc(b.Businesses, func(z Business) bool { return z.Kind == allotmentsKind }) {
		return nil
	}
	i := slices.IndexFunc(kinds, func(k BusinessKind) bool { return k.ID == allotmentsKind })
	if i < 0 {
		return nil // Not in this setting.
	}
	bz := Business{Kind: allotmentsKind, FloorID: b.shopFloorID(len(b.Businesses), allotmentsKind), Worker: b.TownsfolkID(free[0])}
	cells, marks, err := b.shopFloor(bz.FloorID)
	if err != nil {
		return err
	}
	bz.Cells, bz.Entry = cells, marks['e']
	b.Businesses = append(b.Businesses, bz)
	return nil
}
