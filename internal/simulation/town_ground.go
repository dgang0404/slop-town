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

// startAtHome begins the first morning with everyone at home, where they
// last slept (varied layouts, piece 1c, owner, 17 December 2026): the
// townsfolk asleep until their own waking time, then up, breakfast and the
// walk to work as on any morning (night.go); the player awake at home. A
// night of unknown length leaves nobody groggy or exhausted.
func (b *Town) startAtHome() {
	if !b.nightOn() {
		return
	}
	for id, e := range b.Entities {
		home := b.homeOf(id)
		if e.Kind != Actor || e.Dead || home == nil || !b.isFloorCell(home.Entry) {
			continue
		}
		e.Placement, e.HiddenBehind, e.Seated = Placement{Cell: b.wakingSquare(home)}, "", false
		if id == b.playerID() {
			b.toiletAfterWaking(id, &e, 0) // Up already (toilet.go).
		} else {
			b.lieDown(id, &e, 0) // sleep_quality.go
			e.Asleep, e.WakeAt, e.SleptNight, e.SleptAt = true, b.wakeTick(id, 0), 0, 0
		}
		b.Entities[id] = e
	}
	b.wakeUp(0) // Anyone up at five.
}
