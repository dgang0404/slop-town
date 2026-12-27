// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The market hall (docs/plans/workplaces-and-economy.md, "Places a town is
// still missing"; the owner's answers, 27 December 2026). A big town has one,
// added like the allotments so no other place is lost to it. A few stalls are
// open every day. One day a week is market day: every stall is taken, there's
// more on each, and a lot of the town comes.
//
//   - What's sold. Odds and ends (market.sql), some of them each ordinary day
//     and all of them on market day, and the town's own crops while they're
//     being picked, by the bag and for less than a shop asks. What's gone is
//     gone till the next morning.
//   - Haggling is the shops' own (loops.go), over what's out today.
//   - News. People who'd keep it to themselves in the street will tell you
//     what they've heard here, all but the quietest.
//   - A date, or an hour with a friend, can be arranged here like a café
//     (shared_trip.go).

const (
	marketKind         = "market-hall"
	marketCropLeast    = 1 // What a bag of the town's own crop costs here.
	marketCropMost     = 2
	marketNewsOutgoing = introvertedLevel + 1 // How outgoing somebody is before they share their news here.
)

// Seeded: each draws its own (seeded_number.go).
var (
	marketStallOut  = seededNumber{"market stall out", 35, 60} // Out of a hundred, how likely each of the odds and ends is there on an ordinary day.
	marketDayExtra  = seededNumber{"market day extra", 2, 4}   // How many more of everything on market day.
	marketDayGoes   = seededNumber{"market day goes", 30, 50}  // Out of a hundred, somebody's free market day they go along.
	marketOtherGoes = seededNumber{"market other goes", 3, 8}  // And any other day.
)

var marketIDs = []string{"market-today", "market-soon", "market-crops"}

func (b *Town) marketWeekday() int64 {
	return int64(seededSample(b.Seed, "market/weekday", 0) % 7)
}

// marketDay reports whether a town day (from 1) is market day.
func (b *Town) marketDay(day int64) bool { return (day-1)%7 == b.marketWeekday() }

// marketWares are the town's own crops as the hall sells them, whatever the
// season.
func (b *Town) marketWares(bz *Business) []catalog.Ware {
	if bz.Kind != marketKind {
		return nil
	}
	var wares []catalog.Ware
	for _, c := range b.cropsGoingTo("greengrocer") {
		wares = append(wares, catalog.Ware{Kind: marketKind, Name: b.plotBag(c), Least: marketCropLeast, Most: marketCropMost, Food: true, Use: "treat"})
	}
	return wares
}

// cropsIn are the crops being picked on a town day, by their bag.
func (b *Town) cropsIn(day int64) []string {
	season := calendarDay(day - 1).Season
	var bags []string
	for _, c := range b.cropsGoingTo("greengrocer") {
		if slices.Contains(strings.Fields(c.Harvest), season) {
			bags = append(bags, b.plotBag(c))
		}
	}
	return bags
}

// marketHas reports whether a ware is on the stalls on a town day.
func (b *Town) marketHas(bz *Business, w catalog.Ware, day int64) bool {
	if slices.ContainsFunc(b.marketWares(bz), func(c catalog.Ware) bool { return c.Name == w.Name }) {
		return slices.Contains(b.cropsIn(day), w.Name)
	}
	return b.marketDay(day) || b.chance("market/has/"+w.Name, uint64(day), 100, int64(b.number(marketStallOut)))
}

// marketExtra is how much more of everything a place puts out on a day.
func (b *Town) marketExtra(bz *Business, day int64) int {
	if bz.Kind != marketKind || !b.marketDay(day) {
		return 0
	}
	return b.number(marketDayExtra)
}

// clearMarket takes away what isn't on the stalls today, at opening.
func (b *Town) clearMarket(bz *Business, day int64) {
	if bz.Kind != marketKind {
		return
	}
	stock := b.stockOf(bz)
	for _, w := range b.waresOf(bz) {
		if b.marketHas(bz, w, day) {
			continue
		}
		for _, id := range stock[w.Name] {
			e := b.Entities[id]
			e.ForSale = ""
			b.Entities[id] = e
			b.makeGone(id)
		}
	}
}

// marketLine is how the hall looks to somebody in it, and when market day is.
func (b *Town) marketLine(bz *Business, tick int64) string {
	if bz == nil || bz.Kind != marketKind || !b.shopOpen(bz, tick) {
		return ""
	}
	day := townDay(tick)
	line := b.phrase("market-today", "It's market day, and there isn't an empty stall in the place.")
	if !b.marketDay(day) {
		line = b.fillPhrase("market-soon", "A few stalls are open. Market day is {day}, says the board.",
			map[string]string{"day": b.nextOn(b.marketWeekday(), int64(b.kindOf(bz).Closes*60))})
	}
	if len(b.cropsIn(day)) > 0 && b.hasMoney() {
		line += " " + b.phrase("market-crops", "What's just been picked is at the front, and it won't last.")
	}
	return line
}

// atMarket reports whether somebody is in the hall while it's open.
func (b *Town) atMarket(id string, tick int64) bool {
	bz := b.businessOn(b.Entities[id].Placement.Cell.FloorID)
	return bz != nil && bz.Kind == marketKind && b.shopOpen(bz, tick)
}

// marketErrand is somebody's outing to the market, or nowhere: most likely on
// market day.
func (b *Town) marketErrand(id string, tick int64) string {
	day, odds := townDay(tick), marketOtherGoes
	if b.marketDay(day) {
		odds = marketDayGoes
	}
	if !b.chance("market/errand/"+id, uint64(day), 100, int64(b.numberOf(id, odds))) {
		return ""
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == marketKind && b.shopOpen(bz, tick) && !b.employedAt(bz, id) && !b.barred(id, bz, tick) && b.ShoppedDay[id] != day+1 {
			return bz.FloorID
		}
	}
	return ""
}
