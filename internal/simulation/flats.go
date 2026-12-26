// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Flats over shops (varied layouts, piece 3, 17 December 2026). The seed
// lets the rooms over some of the town's shops, from none to as many as
// there are shops and townsfolk living alone or as a couple. A flat's street
// door stands right beside its shop's, on the same side of the street, and
// opens on a hall at the foot of the stairs; the flat is up them (upstairs.go).

// flatPair is a home made a flat over a shop: their places in the lists.
type flatPair struct{ home, shop int }

// flatsOverShops draws which homes become flats, and over which shops.
func (b *Town) flatsOverShops() []flatPair {
	var homes, shops []int
	for i := range b.Homes {
		if h := &b.Homes[i]; h.Kind == apartmentHome && b.isTownsfolk(h.Owner) {
			homes = append(homes, i)
		}
	}
	for i := range b.Businesses {
		if b.Businesses[i].Service == nil && !b.isGraveyard(&b.Businesses[i]) && !b.trailSite(&b.Businesses[i]) { // No flat over a wood (trail_sites.go).
			shops = append(shops, i)
		}
	}
	most := min(len(homes), len(shops))
	if most == 0 {
		return nil
	}
	n := int(seededSample(b.Seed, "flats/count", 0) % uint64(most+1))
	shuffle(b.Seed, "flats/homes", homes)
	shuffle(b.Seed, "flats/shops", shops)
	pairs := make([]flatPair, n)
	for k := range n {
		pairs[k] = flatPair{homes[k], shops[k]}
	}
	return pairs
}

// besideShops moves each flat's plot to the one beside its shop, on the
// same side of the same street, before the plots are given out: homes take
// the first plots, the businesses the next. A flat with no free plot beside
// its shop stays an ordinary flat.
func (b *Town) besideShops(plots []plot, pairs []flatPair) []flatPair {
	fixed := map[int]bool{}
	for _, p := range pairs {
		fixed[len(b.Homes)+p.shop] = true
	}
	var kept []flatPair
	for _, p := range pairs {
		shop := plots[len(b.Homes)+p.shop]
		k := slices.IndexFunc(plots, func(q plot) bool {
			return q.door.FloorID == shop.door.FloorID && q.door.X == shop.door.X && (q.number == shop.number+2 || q.number == shop.number-2)
		})
		if k < 0 || fixed[k] && k != p.home {
			continue
		}
		plots[p.home], plots[k] = plots[k], plots[p.home]
		fixed[p.home] = true
		kept = append(kept, p)
	}
	return kept
}

// makeFlat turns a home into the flat over a shop: the flat up the stairs,
// the hall at the street door.
func (b *Town) makeFlat(h *Home, bz *Business) error {
	h.Kind, h.Over = flatHome, bz.FloorID
	h.Cells = planCells(homeStyles[flatHome].plan, h.FloorID, nil)
	return b.addUpstairs(h, func(tile byte, at CellPosition) {
		if tile == 'e' {
			h.Entry = at // In at the street door.
		}
	})
}

// validFlat checks a flat over a shop: the shop is there, with no other flat
// over it, and their doors stand side by side.
func (b *Town) validFlat(h *Home) error {
	bz := b.businessOn(h.Over)
	if bz == nil || b.isGraveyard(bz) || h.Outside.FloorID != bz.Outside.FloorID || h.Number != bz.Number+2 && h.Number != bz.Number-2 ||
		b.Entities[h.Door].Placement.Cell.X != b.Entities[bz.Door].Placement.Cell.X {
		return fmt.Errorf("invalid flat over %q", h.Over)
	}
	for i := range b.Homes {
		if other := &b.Homes[i]; other.Owner != h.Owner && other.Over == h.Over {
			return fmt.Errorf("two flats over %q", h.Over)
		}
	}
	return nil
}

// overShop is the shop a flat is over, or nil.
func (b *Town) overShop(h *Home) *Business {
	if h == nil || h.Over == "" {
		return nil
	}
	return b.businessOn(h.Over)
}
