// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The allotments, the first piece: the place (docs/plans/growing.md; owner,
// 25 December 2026, by the question tool: "farms on the trail, plots in
// town"). Shared plots on the street, with an allotment secretary and plot
// stewards, their shifts, work, moments, mottoes and keepsakes
// (allotments.sql). They're no part of the street's draw, so no town loses
// another place to them, and they're never the player's workplace: every
// big town has them as one more place on its street, kept by a grown-up
// with no other work. They're where its people garden.

const (
	allotmentsKind = "allotments"
	greenhouseKind = "greenhouse" // Benches under glass, where crops grow out of their season (greenhouse.sql).
)

// ownPlotKind is whether a kind of place is one where people grow their own.
func ownPlotKind(kind string) bool { return kind == allotmentsKind || kind == greenhouseKind }

// addOwnPlots opens the allotments, the greenhouse and then the goods yard
// (goods_yard.go) in a big town, and a dining room if it has one (dining.go),
// each kept by the next grown-up still free. A town whose places the player
// chose keeps to its number.
func (b *Town) addOwnPlots(chosen int, kinds []BusinessKind, free []int) error {
	added := []string{allotmentsKind, greenhouseKind, goodsYardKind, villageHallKind, bathsKind, observatoryKind, iceParlourKind, townInnKind, marketKind, laundryKind, dentistKind, musicShopKind}
	if chosen < 0 { // dining.go
		if room := b.diningChoice(kinds); diningRoomKind(room) {
			added = append(added, room)
		}
	}
	before := len(b.Businesses)
	for _, kind := range added {
		// The next hand still free: a place this town leaves out uses none.
		if err := b.addOwnPlot(kind, chosen, kinds, free[min(len(b.Businesses)-before, len(free)):]); err != nil {
			return err
		}
	}
	opened := len(b.Businesses) - before      // A smaller town opens few of them, and their hands are free for the rest.
	if last := len(free) - 1; last > opened { // The last is left for the gym.
		if err := b.addTeachers(chosen, kinds, free[opened:last]); err != nil { // teaching_places.go
			return err
		}
	}
	return b.addGym(chosen, kinds, free[min(opened, len(free)):]) // brawl_gym.go
}

func (b *Town) addOwnPlot(kind string, chosen int, kinds []BusinessKind, free []int) error {
	if chosen >= 0 || !b.sized() || !b.bigTown() || len(free) == 0 ||
		slices.ContainsFunc(b.Businesses, func(z Business) bool { return z.Kind == kind }) {
		return nil
	}
	if !slices.ContainsFunc(kinds, func(k BusinessKind) bool { return k.ID == kind }) {
		return nil // Not in this setting.
	}
	bz := Business{Kind: kind, FloorID: b.shopFloorID(len(b.Businesses), kind), Worker: b.TownsfolkID(free[0])}
	cells, marks, err := b.shopFloor(bz.FloorID)
	if err != nil {
		return err
	}
	bz.Cells, bz.Entry = cells, marks['e']
	b.Businesses = append(b.Businesses, bz)
	return nil
}
