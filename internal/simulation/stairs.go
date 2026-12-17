// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Stairs (varied layouts, piece 2, 17 December 2026). A stair joins two
// floors: its foot on the lower one and its head on the upper. Going up from
// the foot, or down from the head, is a step like any other: it takes a
// turn, anyone standing there can be met, and a walk somewhere finds its way
// through it (travel.go), the same for the player and the townsfolk. The
// upstairs of homes and shops (piece 3) and the steps of a hill (piece 6)
// are stairs.

// Up and down are the two ways along a stair.
const (
	Up   Direction = "up"
	Down Direction = "down"
)

// Stair joins the square at its foot to the square at its head.
type Stair struct {
	Foot CellPosition `json:"foot"`
	Head CellPosition `json:"head"`
}

// stairStep is where going up or down from a square leads, if a stair is there.
func (b *Town) stairStep(at CellPosition, dir Direction) (CellPosition, bool) {
	for _, s := range b.Stairs {
		switch {
		case dir == Up && at == s.Foot:
			return s.Head, true
		case dir == Down && at == s.Head:
			return s.Foot, true
		}
	}
	return at, false
}

// stairWays are the ways along a stair from a square: up from a foot, down
// from a head.
func (b *Town) stairWays(at CellPosition) []Direction {
	var ways []Direction
	for _, dir := range []Direction{Up, Down} {
		if _, ok := b.stairStep(at, dir); ok {
			ways = append(ways, dir)
		}
	}
	return ways
}

// addStair joins two squares on different floors, the foot below the head.
func (b *Town) addStair(foot, head CellPosition) error {
	b.Stairs = append(b.Stairs, Stair{Foot: foot, Head: head})
	if err := b.validStairs(); err != nil {
		b.Stairs = b.Stairs[:len(b.Stairs)-1]
		return err
	}
	return nil
}

// validStairs checks each stair: two open squares on different floors, and
// no square the end of two stairs.
func (b *Town) validStairs() error {
	ends := map[CellPosition]bool{}
	for i, s := range b.Stairs {
		if s.Foot.FloorID == s.Head.FloorID || !b.isFloorCell(s.Foot) || !b.isFloorCell(s.Head) || ends[s.Foot] || ends[s.Head] {
			return fmt.Errorf("invalid stair %d", i)
		}
		ends[s.Foot], ends[s.Head] = true, true
	}
	return nil
}
