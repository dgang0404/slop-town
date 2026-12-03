// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// generateStreet creates the common outdoor floor before buildings are placed.
// The geography draw fixes the initial street entrance for replay.
func generateStreet(worldID string, clock *Timeline) (*Bakery, int, error) {
	if !validID(worldID) || clock == nil || clock.Tick() != 0 || clock.draws["geography"] != 0 {
		return nil, 0, fmt.Errorf("town generation requires a world ID and an unused geography stream at tick zero")
	}
	draw, err := clock.Draw("geography")
	if err != nil {
		return nil, 0, err
	}
	row := 1 + int(draw&1)
	prefix := url.PathEscape(worldID) + "/"
	b := &Bakery{WorldID: worldID, FloorID: prefix + "ground", StreetID: prefix + "street", Seed: clock.seed, GeneratorVersion: 1, ContentVersion: 1, Cells: newCells(bakeryHeight)}
	for _, cells := range b.Cells {
		for x := range cells {
			cells[x].SpaceID = b.StreetID
		}
	}
	b.Entities = map[string]SpatialEntity{prefix + "player": {Name: "player", Kind: Actor, Placement: Placement{Cell: CellPosition{b.FloorID, 1, row}}}}
	return b, row, nil
}
func (b *Bakery) validateGround() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	if !validID(b.WorldID) || b.FloorID != prefix+"ground" || b.StreetID != prefix+"street" {
		return fmt.Errorf("invalid town ground identities")
	}
	return nil
}
