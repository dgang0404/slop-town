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

// A plot, a house coming down and a broken window are each drawn as what they
// are, where they are.
func TestBuildingsLookAsTheyAre(t *testing.T) {
	t.Parallel()
	c, b, h := buildingTown(t, 42)
	moveTo(b, player, Placement{Cell: h.Outside})
	seen := func(door string) (string, bool) {
		t.Helper()
		view, err := b.Squares(c.scope, player)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range view.Squares {
			for _, sq := range row {
				if sq.Building != nil && sq.Building.Front && sq.Building.Door == door {
					return sq.Building.State, true
				}
			}
		}
		for _, o := range view.Beyond {
			if o.Front && o.Door == door {
				return o.State, true
			}
		}
		return "", false
	}
	look := func(want string) {
		t.Helper()
		if got, ok := seen(h.Door); !ok || got != want {
			t.Fatalf("drawn as %q (%v), not %q", got, ok, want)
		}
	}
	look("")
	b.keepPart(h.Door, "window", BrokenPart{Condition: conditionBroken, By: player, Tick: b.now})
	look(LookWindow)
	b.keepRuin(h.Door, &Ruin{By: player, Need: 8, Goes: 2, Last: 1})
	look(LookPulled)
	b.keepRuin(h.Door, &Ruin{By: player, Need: 8, Goes: 8, Last: 1, Down: 1, Left: 8})
	look(LookRubble)
	b.keepRuin(h.Door, &Ruin{By: player, Need: 8, Goes: 8, Last: 1, Down: 1, Up: 3})
	look(LookWalls)
	b.standAgain(h.Door)
	look("")

	plots := b.freePlots()
	if len(plots) == 0 {
		t.Fatal("no plots")
	}
	council := b.Council.clone()
	council.Builds = append(council.Builds, Build{Asker: player, Door: plots[0].door, Given: 1, Plan: BuildPlan{Rooms: 1, Walls: "brick"}})
	b.Council = council
	x := &b.Council.Builds[len(b.Council.Builds)-1]
	moveTo(b, player, Placement{Cell: plots[0].front})
	for _, step := range []struct {
		goes int
		want string
	}{{0, LookPlot}, {1, LookGround}, {5, LookWalls}, {11, LookRoof}, {15, LookFittings}, {houseGoes, ""}} {
		x.Goes = step.goes
		if got, ok := seen("site/" + player); !ok || got != step.want {
			t.Fatalf("after %d goes the plot is drawn as %q (%v), not %q", step.goes, got, ok, step.want)
		}
	}
}
