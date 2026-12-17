// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// generateStreet creates the common outdoor floor before buildings are placed.
// The geography draw fixes the initial street entrance for replay.
func generateStreet(worldID string, clock *Timeline) (*Town, int, error) {
	if !validID(worldID) || clock == nil || clock.Tick() != 0 || clock.draws["geography"] != 0 {
		return nil, 0, fmt.Errorf("town generation requires a world ID and an unused geography stream at tick zero")
	}
	draw, err := clock.Draw("geography")
	if err != nil {
		return nil, 0, err
	}
	row := 1 + int(draw&1)
	prefix := url.PathEscape(worldID) + "/"
	b := &Town{WorldID: worldID, FloorID: prefix + "ground", StreetID: prefix + "street", Seed: clock.seed, GeneratorVersion: 1, ContentVersion: 1, Cells: newCells(roomHeight)}
	for _, cells := range b.Cells {
		for x := range cells {
			cells[x].SpaceID = b.StreetID
		}
	}
	b.Entities = map[string]SpatialEntity{prefix + "player": {Name: "player", Kind: Actor, Placement: Placement{Cell: CellPosition{b.FloorID, 1, row}}}}
	return b, row, nil
}
func (b *Town) validateGround() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	if !validID(b.WorldID) || b.FloorID != prefix+"ground" || b.StreetID != prefix+"street" {
		return fmt.Errorf("invalid town ground identities")
	}
	return nil
}

// startOnTheDoorstep puts the player on their workplace's doorstep, the
// square in front of its door, wherever the seed put it on the street
// (varied layouts, piece 1): not the old corner's square at the head of the
// street.
func (b *Town) startOnTheDoorstep() {
	bz := b.workplaceEntry()
	if bz == nil || !b.isFloorCell(bz.Outside) {
		return
	}
	id := b.playerID()
	e := b.Entities[id]
	e.Placement = Placement{Cell: bz.Outside}
	b.Entities[id] = e
}
