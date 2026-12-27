// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Big towns are laid out differently every time (owner, 26 December 2026):
// side streets run all four ways, off each other as well as off the main
// street, at different lengths; no two streets lie on the same ground, and
// every front door can be walked to.
func TestBigTownsAreLaidOutDifferently(t *testing.T) {
	t.Parallel()
	ways, lengths, maps := map[Direction]bool{}, map[int]bool{}, map[string]bool{}
	branched := false
	for _, seed := range []int64{1, 2, 3, 5} {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		b := c.town
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
		ground := map[[2]int]string{}
		lay := func(floor string, cells [][]TownCell) {
			for y := range cells {
				for x := range cells[y] {
					at := CellPosition{FloorID: floor, X: x, Y: y}
					if !b.isFloorCell(at) {
						continue
					}
					p, ok := b.sheetOf(at)
					if other := ground[p]; !ok || other != "" {
						t.Fatal(seed, at, "lies on", other)
					}
					ground[p] = floor
				}
			}
		}
		lay(b.FloorID, b.Cells)
		for i := range b.SideStreets {
			s := &b.SideStreets[i]
			lay(s.FloorID, s.Cells)
			ways[s.Way], lengths[s.long()] = true, true
			branched = branched || s.Corner.FloorID != b.FloorID
		}
		from := b.streetPlan(b.streetStations()).walk[0]
		for _, p := range b.allPlots() {
			if _, _, ok := b.routeStep(from, func(at CellPosition) bool { return at == p.front }); !ok && p.front != from {
				t.Fatal(seed, "no way to the door at", p.door)
			}
		}
		// People reckon how long a walk takes, near enough to be on time.
		for i, h := range b.Homes {
			to := b.Businesses[i%len(b.Businesses)].Outside
			at, steps := h.Outside, 0
			for ; at != to && steps < 400; steps++ {
				next, _, ok := b.routeStep(at, func(c CellPosition) bool { return c == to })
				if !ok {
					t.Fatal(seed, "no way from", h.Outside, "to", to)
				}
				at = next
			}
			if told := b.streetSteps(h.Outside, to); told < steps-2 || told > steps+4+steps/4 { // Never late; a little early where a bend can be cut across.
				t.Error(seed, b.StreetShape.Kind, "from", h.Outside, "to", to, "is", steps, "steps, not", told)
			}
			if i >= 40 {
				break
			}
		}
		plan, err := b.TownPlan(player)
		if err != nil {
			t.Fatal(err)
		}
		maps[strings.Join(plan.Rows, "\n")] = true
	}
	if len(ways) != 4 || len(lengths) < 5 || !branched || len(maps) != 4 {
		t.Fatal("much the same towns:", ways, lengths, branched, len(maps))
	}
}

// Two streets off one corner, a street running the wrong way from its corner
// and an unknown way are refused.
func TestBadSideStreetsAreRefused(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(b *Town){
		"same corner": func(b *Town) { b.SideStreets[1].Corner = b.SideStreets[0].Corner },
		"wrong way":   func(b *Town) { b.SideStreets[0].Way = turnRound(b.SideStreets[0].Way) },
		"no such way": func(b *Town) { b.SideStreets[0].Way = "sideways" },
		"wide":        func(b *Town) { b.SideStreets[0].Cells = slices.Concat(b.SideStreets[0].Cells, b.SideStreets[0].Cells) },
	} {
		b := townWith(t, 42, TownCustom, 100, -1, nil).town
		spoil(b)
		if b.Validate() == nil {
			t.Error(name, "passed")
		}
	}
}
