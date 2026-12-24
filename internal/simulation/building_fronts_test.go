// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Out of doors, the shop whose door is in sight is drawn behind it, never on
// the street, and named as the street knows it; indoors there are none
// (owner, 23 December 2026: buildings and memory).
func TestBuildingsAlongTheStreet(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	me := b.playerID()
	var shop *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door != "" && bz.Service == nil && (b.Law == nil || bz.Kind != b.Law.ID) {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Fatal("no shop with a street door")
	}
	moveTo(b, me, Placement{Cell: shop.Outside})
	view, err := b.Squares(c.scope, me)
	if err != nil {
		t.Fatal(err)
	}
	fronts := 0
	for y, row := range view.Squares {
		for x, sq := range row {
			bd := sq.Building
			if bd == nil {
				continue
			}
			if b.isFloorCell(CellPosition{FloorID: view.Floor, X: x, Y: y}) {
				t.Fatal("a building drawn on the street at", x, y)
			}
			if bd.Door == shop.Door {
				if bd.Kind != BuildingShop || bd.Name != b.shopName(shop) {
					t.Fatal("the shop is drawn as", bd.Kind, bd.Name)
				}
				if bd.Front {
					fronts++
				}
			}
		}
	}
	for _, o := range view.Beyond { // Past the edge, never on it.
		if o.Y >= 0 && o.Y < len(view.Squares) && o.X >= 0 && o.X < len(view.Squares[o.Y]) {
			t.Fatal("a square past the edge is on the street's own squares:", o.X, o.Y)
		}
		if o.Door == shop.Door && o.Front {
			fronts++
		}
	}
	if fronts != 1 {
		t.Fatal("the shop's front isn't drawn once behind its door:", fronts)
	}
	moveTo(b, me, Placement{Cell: shop.Entry})
	inside, err := b.Squares(c.scope, me)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range inside.Squares {
		for _, sq := range row {
			if sq.Building != nil {
				t.Fatal("a building drawn indoors")
			}
		}
	}
}
