// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Street furniture: the public phone and the mint planter stand on the
// street, each on a square the seed picks (full-town-cleanup.md, step 3,
// part 5). They used to stand beside the player's first square, as the
// first test workplace had them.

// addStreetFurniture places the street phone and the planter once the
// street, its food and its tables are laid out.
func (b *Town) addStreetFurniture() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	free := b.freeStreetSquares()
	for _, thing := range []struct {
		id string
		e  SpatialEntity
	}{
		{prefix + "street-phone", SpatialEntity{Name: "street phone", Kind: Telephone}},
		{prefix + "mint", SpatialEntity{Name: "mint planter", Kind: Planter, CloseDetail: "a brass watering spout over the soil"}},
	} {
		if len(free) == 0 {
			return fmt.Errorf("no room on the street for the %s", thing.e.Name)
		}
		i := int(seededSample(b.Seed, "street/furniture/"+thing.id, 0) % uint64(len(free)))
		thing.e.Placement = Placement{Cell: free[i]}
		b.Entities[thing.id] = thing.e
		free = append(free[:i], free[i+1:]...)
	}
	return nil
}

// freeStreetSquares are the main street's open squares, in order, that
// aren't a doorway, the player's first square, or already taken by a fixed
// thing or someone seated. The graveyard's row at the far end is left out
// (graveyard.go): a pack that brings it doesn't move the furniture.
func (b *Town) freeStreetSquares() []CellPosition {
	taken := map[CellPosition]bool{b.Entities[b.playerID()].Placement.Cell: true}
	for _, e := range b.Entities {
		if e.Placement.HolderID == "" && (e.Kind != Actor || e.Seated) {
			taken[e.Placement.Cell] = true
		}
	}
	var free []CellPosition
	plan := b.streetPlan(b.streetRows()) // Not the graveyard's (street_plan.go).
	for y, row := range b.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if !cell.Wall && cell.SpaceID == b.StreetID && !taken[at] && plan.isWalk(at) {
				free = append(free, at)
			}
		}
	}
	return free
}
