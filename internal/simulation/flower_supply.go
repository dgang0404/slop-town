// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

var flowerIDs = []string{"plant-route-florist", "plant-route-herb-shop", "flower-crops", "garden-tulips", "garden-fern", "garden-rose", "garden-heather"}

func (b *Town) flowers() []string { return strings.Fields(b.phraseBody("flower-crops", "")) }

func (b *Town) flowerKind(name string) string {
	if name != "" {
		for _, crop := range b.flowers() {
			if _, item, ok := strings.Cut(b.phraseBody("garden-"+crop, ""), "|"); ok && item == name {
				return crop
			}
		}
	}
	return ""
}

// The public planters have a border for cuttings alongside the mint.
// A home harvest supplies one spare cutting. The grower keeps what they picked.
func (b *Town) localCuttings(bz *Business, day int64) map[string]int {
	stock := map[string]int{}

	crops := b.flowers()
	if b.plantTrade(bz) == "herb-shop" {
		crops = b.herbs()
		for _, crop := range crops {
			if name, season := b.cropData(crop, (day-1)*minutesPerDay); season {
				stock[name] = b.rangeFor("herb bed/"+bz.FloorID+"/"+crop, stockLeast, stockMost)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Gone || e.Dead {
			continue
		}
		if e.Kind == Planter {
			for _, crop := range crops {
				if b.plantTrade(bz) == "herb-shop" && crop != "mint" {
					continue
				}
				if name, season := b.cropData(crop, (day-1)*minutesPerDay); season {
					stock[name] += b.rangeFor("cuttings/"+id+"/"+crop, stockLeast, stockMost)
					if e.Growth.NewLeaves {
						stock[name]++
					}
				}
			}
		}
		if g := e.Garden; g != nil && g.Spare != "" && slices.Contains(crops, g.Spare) {
			if name, season := b.cropData(g.Spare, (day-1)*minutesPerDay); season {
				stock[name]++
			}
			copy := *g
			copy.Spare = ""
			e.Garden = &copy
			b.Entities[id] = e
		}
	}
	return stock
}

func (b *Town) openBuckets(bz *Business, day int64) {
	for name, ids := range b.stockOf(bz) {
		if b.planted(name) {
			for _, id := range ids {
				item := b.Entities[id]
				item.ForSale = ""
				b.Entities[id] = item
				b.makeGone(id)
			}
		}
	}
	// Once a carrier has the round, only the handover puts stock on sale.
	if b.hasSupplyChains() {
		for _, route := range b.supplyChainsOn(day) {
			if route.customer.FloorID == bz.FloorID {
				return
			}
		}
	}
	if b.breakOn(bz, day) == "" {
		b.fillBuckets(bz, day)
	}
}

func (b *Town) fillBuckets(bz *Business, day int64) {
	stock := b.localCuttings(bz, day)
	if b.plantTrade(bz) == "herb-shop" {
		b.herbStock(stock)
	}
	for _, w := range b.waresOf(bz) {
		if n := stock[w.Name]; n > 0 {
			b.putOut(bz, w, n)
		}
	}
}
