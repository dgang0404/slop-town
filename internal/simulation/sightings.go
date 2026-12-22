// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Sightings on the map (owner, 22 December 2026: "one time I saw a fox but a
// sprite didn't appear, same with the bugs"; docs/plans/tile-view.md,
// "Everything seen gets a tile"). Animals and bugs aren't things in the
// world: the simulation reasons about the street and the spot. What someone
// has seen is kept with them (an animal's watch, a bug's sighting), and only
// that, so a missed look shows nothing. The square is where it was seen.

// Sighting is an animal or a bug the observer has seen, where they saw it.
type Sighting struct {
	Ref  string       `json:"ref"`  // "wild/fox" or "bug/" and the bug's ID.
	Name string       `json:"name"` // As the observer knows it: "fox".
	Kind string       `json:"kind"` // SightAnimal or SightBug.
	Cell CellPosition `json:"cell"`
}

// The kinds of sighting, as the map draws them.
const (
	SightAnimal = "animal"
	SightBug    = "bug"
)

// detail is what the map draws it by: an animal's kind; any bug alike.
func (s Sighting) detail() string {
	if s.Kind == SightAnimal {
		return s.Name
	}
	return ""
}

const wildSpotReach = 4 // Squares away an animal may be seen from.

// wildSpot is the square an animal is seen on: a seeded open square near the
// one who saw it, on their floor.
func (b *Town) wildSpot(id string, at CellPosition, kind string) CellPosition {
	grid := b.grid(at.FloorID)
	var open []CellPosition
	for y := at.Y - wildSpotReach; y <= at.Y+wildSpotReach; y++ {
		for x := at.X - wildSpotReach; x <= at.X+wildSpotReach; x++ {
			if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[y]) || grid[y][x].Wall || (x == at.X && y == at.Y) {
				continue
			}
			open = append(open, CellPosition{FloorID: at.FloorID, X: x, Y: y})
		}
	}
	if len(open) == 0 {
		return at
	}
	return open[seededSample(b.Seed, "wild/spot/"+id+"/"+kind, uint64(b.now))%uint64(len(open))]
}

// sightings are the animal and the bug the observer has seen and can still
// see, on squares in sight.
func (b *Town) sightings(actorID string, at CellPosition, visible [][]bool) []Sighting {
	inSight := func(c CellPosition) bool {
		return c.FloorID == at.FloorID && c.Y >= 0 && c.Y < len(visible) && c.X >= 0 && c.X < len(visible[c.Y]) && visible[c.Y][c.X]
	}
	var out []Sighting
	if w := b.watching(actorID, b.now); w != nil && w.Spot != nil && inSight(*w.Spot) {
		out = append(out, Sighting{Ref: "wild/" + w.Kind, Name: w.Kind, Kind: SightAnimal, Cell: *w.Spot})
	}
	if c := b.Entities[actorID].Collecting; c != nil && c.Caught == "" && c.Seen != "" && b.now <= c.Until && inSight(c.At) {
		if i := slices.IndexFunc(b.Bugs, func(bug TownBug) bool { return bug.ID == c.Seen }); i >= 0 {
			out = append(out, Sighting{Ref: "bug/" + c.Seen, Name: b.Bugs[i].Name, Kind: SightBug, Cell: c.At})
		}
	}
	return out
}

// The names the map gives a stair's two ends.
const (
	StairsUp   = "stairs up"
	StairsDown = "stairs down"
)

// addStairs puts the ends of stairs in sight on the map: the foot goes up,
// the head goes down (stairs.go).
func (v *SquareView) addStairs(b *Town, at CellPosition, visible [][]bool) {
	put := func(c CellPosition, name string, dir Direction) {
		if c.FloorID != at.FloorID || c.Y >= len(visible) || c.X >= len(visible[c.Y]) || !visible[c.Y][c.X] || c.Y >= len(v.Squares) || c.X >= len(v.Squares[c.Y]) {
			return
		}
		v.Squares[c.Y][c.X].Things = append(v.Squares[c.Y][c.X].Things, ObservedThing{Ref: fmt.Sprintf("stairs/%s/%d/%d", dir, c.X, c.Y), Name: name, Kind: KindStairs, Detail: string(dir)})
	}
	for _, s := range b.Stairs {
		put(s.Foot, StairsUp, Up)
		put(s.Head, StairsDown, Down)
	}
}

// KindStairs is the kind the map draws a stair's end by.
const KindStairs = "stairs"
