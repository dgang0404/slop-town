// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Walking to a square (owner, 23 December 2026: "click a square the player
// can see, then Enter … walks there"). An approach may name a square in the
// walker's own sight, "square/X/Y" on the floor they're on, as well as a
// person or thing. Each turn is one ordinary step on a shortest route in
// sight; the walk goes on until they stand there, and stops, like any walk,
// for someone speaking to them or a shout for help. The same for anyone.

const squarePrefix = "square/"

// SquareRef is the approach target for a square on the walker's floor.
func SquareRef(x, y int) string { return fmt.Sprintf("%s%d/%d", squarePrefix, x, y) }

// squareOf reads a square's reference, on the floor the walker is on.
func squareOf(ref string, floor string) (CellPosition, bool) {
	rest, ok := strings.CutPrefix(ref, squarePrefix)
	if !ok {
		return CellPosition{}, false
	}
	var x, y int
	if n, err := fmt.Sscanf(rest, "%d/%d", &x, &y); err != nil || n != 2 || SquareRef(x, y) != ref {
		return CellPosition{}, false
	}
	return CellPosition{FloorID: floor, X: x, Y: y}, true
}

// approachSquare is one step toward a square in sight.
func (b *Town) approachSquare(actorID, ref string) (spatialEffect, *actionFailure) {
	actor := b.Entities[actorID]
	start := actor.Placement.Cell
	dest, ok := squareOf(ref, start.FloorID)
	if !ok || !b.isFloorCell(dest) {
		return spatialEffect{}, b.targetUnavailable()
	}
	if dest == start {
		return spatialEffect{}, b.actionFail("within_reach", "fail-square-here", "You're already there.")
	}
	opaque := b.opaqueCells(start.FloorID)
	sight := b.withCover(opaque, actor.HiddenBehind)
	if opaque[dest.Y][dest.X] || !sight.canSee(start.X, start.Y, dest.X, dest.Y) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-square-unseen", "You can't see that spot from here.")
	}
	type step struct {
		at    CellPosition
		first Direction
	}
	blocked := b.blockedByPeople()
	queue := []step{{at: start}}
	seen := b.maskFor(start.FloorID)
	seen[start.Y][start.X] = true
	for i := 0; i < len(queue); i++ {
		curr := queue[i]
		for _, dir := range []Direction{North, East, South, West} {
			next, _ := curr.at.neighbor(dir)
			if blocked[next] && next != dest || !b.isFloorCell(next) || seen[next.Y][next.X] || opaque[next.Y][next.X] || !sight.canSee(start.X, start.Y, next.X, next.Y) {
				continue
			}
			seen[next.Y][next.X] = true
			first := curr.first
			if first == "" {
				first = dir
			}
			if next == dest {
				effect, failure := b.move(actorID, actor, first)
				effect.payload.Target = ref
				if actor.Fighter == nil || !b.flying(actorID) || !b.outdoors(effect.payload.Destination) {
					effect.message = b.fillPhrase("spatial-walk-square", "You walk over there.", nil)
				}
				return effect, failure
			}
			queue = append(queue, step{next, first})
		}
	}
	return spatialEffect{}, b.actionFail("route_blocked", "fail-route-blocked", "You can't see a clear route there.")
}

// squareWalkGoesOn says whether a walk to a square goes on after this step,
// and whether it stopped short for something on the way.
func (b *Town) squareWalkGoesOn(actorID, ref string, interrupted bool, events []Event) (goesOn, paused bool) {
	at := b.Entities[actorID].Placement.Cell
	dest, ok := squareOf(ref, at.FloorID)
	switch {
	case !ok || at == dest:
		return false, false
	case interrupted || b.addressed(actorID, events) || b.helpCalled(actorID, events):
		return false, true
	}
	return true, false
}
