// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Trees, bushes and flowers out of doors (owner, 22 December 2026, by the
// question tool: real things, seeded, seen and looked at closely; the map
// draws each). They grow on the street's pavements and on its square or
// green, never on a doorway or in front of one, and nobody carries them off.
// Nobody is told of them at every step: they're seen, on the map and in
// what's near, and looked at closely like anything else. Where each stands
// and what it is follows from the town's seed and its street, so a game
// begun before them gets the same ones when it's opened.

// The kinds of growing thing, as their ids end.
const (
	sceneryTree    = "tree"
	sceneryBush    = "bush"
	sceneryFlowers = "flowers"
)

var sceneryFallback = map[string][2]string{
	sceneryTree:    {"oak", "moss on its shady side"},
	sceneryBush:    {"holly bush", "sparrows bickering somewhere inside it"},
	sceneryFlowers: {"bed of marigolds", "bees busy among them"},
}

// sceneryEvery is how many free squares there are, on average, to one
// growing thing: each town its own, some leafier than others.
var sceneryEvery = seededNumber{"scenery every", 3, 7}

// addScenery plants the street once; a town that has its growing things
// keeps them.
func (b *Town) addScenery() {
	prefix := url.PathEscape(b.WorldID) + "/"
	for id := range b.Entities {
		if strings.HasPrefix(id, prefix+"scenery-") {
			return
		}
	}
	if len(b.Cells) == 0 || b.StreetID == "" {
		return
	}
	plan := b.streetPlan(b.streetRows()) // Not the graveyard's (street_plan.go).
	open := func(x, y int) bool {
		return y >= 0 && y < len(b.Cells) && x >= 0 && x < len(b.Cells[y]) && !b.Cells[y][x].Wall && b.Cells[y][x].SpaceID == b.StreetID
	}
	offWalk := func(x, y int) bool { return open(x, y) && !plan.isWalk(CellPosition{FloorID: b.FloorID, X: x, Y: y}) }
	// The street's real doors, but not a graveyard's gate: a pack that brings
	// the graveyard doesn't move a tree (graveyard.go).
	gate := ""
	if g := b.graveyard(); g != nil {
		gate = g.Door
	}
	doors := map[[2]int]bool{}
	for id, e := range b.Entities {
		if e.Kind == Door && id != gate && e.Placement.HolderID == "" && e.Placement.Cell.FloorID == b.FloorID {
			doors[[2]int{e.Placement.Cell.X, e.Placement.Cell.Y}] = true
		}
	}
	door := func(x, y int) bool { return doors[[2]int{x, y}] }
	start := b.Entities[b.playerID()].Placement.Cell
	for y, row := range b.Cells {
		for x := range row {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if !open(x, y) || offWalk(x, y) || door(x, y) || at == start || plan.steep(at) || plan.onBridge(at) {
				continue
			}
			nearDoor := false
			for _, d := range [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
				nearDoor = nearDoor || door(x+d[0], y+d[1])
			}
			if nearDoor {
				continue
			}
			roll := seededSample(b.Seed, fmt.Sprintf("scenery/%d/%d", x, y), 0)
			middle := plan.middle[[2]int{x, y}] && !plan.patch[[2]int{x, y}]
			every := uint64(b.number(sceneryEvery))
			if middle {
				every *= 3 // The walk itself gets the odd tub of flowers, no more.
			}
			if roll%every != 0 {
				continue
			}
			kind := sceneryFlowers
			switch pick := (roll / every) % 10; {
			case middle:
			case plan.patch[[2]int{x, y}] && pick < 5, pick < 3:
				kind = sceneryTree
			case pick < 7:
				kind = sceneryBush
			}
			b.plantScenery(fmt.Sprintf("%sscenery-%d-%d-%s", prefix, x, y, kind), kind, at)
		}
	}
}

func (b *Town) plantScenery(id, kind string, at CellPosition) {
	m := wordMoment{stable: true, key: id, place: "street"}
	fallback := sceneryFallback[kind]
	b.Entities[id] = SpatialEntity{
		Name:        b.lineAt("scenery-"+kind+"-name", fallback[0], nil, m),
		Kind:        Plant,
		CloseDetail: b.lineAt("scenery-"+kind+"-detail", fallback[1], nil, m),
		Placement:   Placement{Cell: at},
	}
}

// validScenery is a growing thing where one can grow.
func (b *Town) validScenery(id string, e SpatialEntity) error {
	if e.Kind != Plant {
		return nil
	}
	if e.Portable || e.Placement.HolderID != "" || !b.outdoors(e.Placement.Cell) || fixedLook(id) == "" {
		return fmt.Errorf("invalid growing thing %q", id)
	}
	return nil
}

// A town's climate, for the words that fit it: trees, bushes, flowers.
const (
	climateCold      = "cold"
	climateTemperate = "temperate"
	climateHot       = "hot"
	climateDry       = "dry"
	climateWet       = "wet"
)

// Climates are the climates a town can have, for the new-game menu.
func Climates() []string {
	return []string{climateCold, climateTemperate, climateHot, climateDry, climateWet}
}

// pickClimate is the climate asked for, or the seed's (owner, 21 December
// 2026: chosen in the new-game menu, with Surprise me leaving it to the seed).
func (b *Town) pickClimate(asked string) error {
	climates := Climates()
	if asked != "" && !slices.Contains(climates, asked) {
		return fmt.Errorf("unknown climate %q", asked)
	}
	if asked == "" {
		asked = climates[seededSample(b.Seed, "climate", 0)%uint64(len(climates))]
	}
	b.Climate = asked
	return nil
}

// climate is the town's; a town from before there were climates is temperate.
func (b *Town) climate() string {
	if b.Climate == "" {
		return climateTemperate
	}
	return b.Climate
}
