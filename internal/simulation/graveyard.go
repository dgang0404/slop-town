// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// The graveyard (docs/plans/food-and-sleep.md, step 13, second part; the
// owner's decision of 11 December 2026). A town with death in it has a
// graveyard on its street, where the funeral is held and the grave stays.
// It's a place like a shop: a plot with a gate on the street, open by day
// and locked at night, kept by a sexton drawn from the townsfolk before the
// shops take on theirs. Townsfolk don't go there for company, nobody hides
// a weapon there, and it takes on no helpers. A town too small to spare a
// grown-up for it has none.
var graveyardKind = BusinessKind{ID: "graveyard", Name: "graveyard", Job: "sexton", Opens: 8, Closes: 17} // Day hours, leaving the evening to the mystery, as the station does.

// wantsGraveyard reports whether a town being made gets a graveyard.
func (b *Town) wantsGraveyard() bool { return b.Town != "" && b.allows(ThemeDeath) }

// addGraveyard opens the graveyard at the far end of the street, on a row
// of its own past everyone's homes, so no home or shop moves for it. Its
// sexton is a grown-up with no work of their own, the first the seed picks;
// a town with nobody free has no graveyard.
func (b *Town) addGraveyard() {
	if !b.wantsGraveyard() || b.streetRows() == 0 {
		return
	}
	spare := b.spareGrownUps("town/sexton")
	if len(spare) == 0 {
		return
	}
	bz := Business{Kind: graveyardKind.ID, FloorID: b.shopFloorID(len(b.Businesses), graveyardKind.ID), Worker: b.TownsfolkID(spare[0])}
	b.addPublicDoor(bz, b.streetRows())
}

func (b *Town) addPublicDoor(bz Business, row int) {
	lines := splitPlan(publicPlan(bz.Kind)) // The shelter's has beds (shelter.go).
	bz.Cells = newCellsWide(len(lines), len(lines[0]))
	for y, line := range lines {
		for x, tile := range line {
			bz.Cells[y][x] = TownCell{SpaceID: bz.FloorID, Wall: tile == '#'}
			if tile == 'e' {
				bz.Entry = CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			}
		}
	}
	if bz.Service != nil || b.endRows() == 0 { // A public place's own row, or the far row, if it isn't there yet.
		b.growStreet(row + 1)
	}
	plan := b.streetPlan(row + 1)
	p := plan.plots[2*row] // The station's first plot (street_plan.go), unless it stands back from the street's end.
	if p.along != plan.end() {
		p = plan.plots[2*row+1]
	}
	b.openDoorway(p)
	bz.Door, bz.Number, bz.Outside = bz.FloorID+"-door", p.number, b.outsideOf(p)
	b.Businesses = append(b.Businesses, bz)
	b.Entities[bz.Door] = SpatialEntity{Name: b.businessDoorName(&bz), Kind: Door, Placement: Placement{Cell: p.door}}
}

// graveyard is the town's graveyard, or nil.
func (b *Town) graveyard() *Business {
	for i := range b.Businesses {
		if b.isGraveyard(&b.Businesses[i]) {
			return &b.Businesses[i]
		}
	}
	return nil
}

func (b *Town) isGraveyard(bz *Business) bool {
	return bz.Kind == graveyardKind.ID && b.allows(ThemeDeath)
}

// townKept reports whether a place is one the town keeps, the law's
// station or the graveyard, rather than a shop: nobody goes there for
// company, hides anything there, or helps out there.
func (b *Town) townKept(bz *Business) bool {
	return bz.Service != nil || b.isStation(bz) || b.isGraveyard(bz) || b.isHall(bz)
}

// notShop reports whether a business is not one of the town's shops: kept
// by the town, or the workplace, which is listed and run on its own
// (workplace_floor.go).
func (b *Town) notShop(bz *Business) bool { return b.townKept(bz) || b.isWorkplace(bz) }

// validGraveyard checks the graveyard: only in a town with death in it, and
// only one.
func (b *Town) validGraveyard() error {
	n := 0
	for i := range b.Businesses {
		if b.Businesses[i].Kind != graveyardKind.ID {
			continue
		}
		n++
		if !b.isGraveyard(&b.Businesses[i]) || len(b.Businesses[i].Helpers) > 0 {
			return fmt.Errorf("invalid graveyard")
		}
	}
	if n > 1 {
		return fmt.Errorf("two graveyards")
	}
	return nil
}
