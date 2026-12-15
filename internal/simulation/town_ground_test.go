// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestStreetBeforeBuildings(t *testing.T) {
	t.Parallel()
	b, entry, err := generateStreet("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.validateGround(); err != nil {
		t.Fatal(err)
	}
	places := b.Locations()
	if len(places) != 1 || places[0].Kind != "street" || b.InteriorID != "" {
		t.Fatal(places)
	}
	at, err := b.PositionOf("town/player")
	if err != nil || b.LocationAt(at) != b.StreetID {
		t.Fatal(at, err)
	}
	for _, row := range b.Cells {
		for _, cell := range row {
			if cell.SpaceID != b.StreetID {
				t.Fatal(cell)
			}
		}
	}
	b.addWorkplaceInterior(entry)
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if b.LocationAt(at) != b.StreetID || len(b.Locations()) != 2 {
		t.Fatal(b.Locations())
	}
}
