// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// SplitWalkArrival separates the destination reached from the other news in
// a version-one walk receipt. Use the selected reference and the name visible
// on that turn, including when two destinations share a name.
func (r Result) SplitWalkArrival() (string, ObservedTarget) {
	i := strings.LastIndexByte(r.Message, '\n')
	if i < 0 || r.SelectedTarget == "" || r.ContinueWalk {
		return r.Message, ObservedTarget{}
	}
	for _, target := range r.Observation.Targets {
		if target.Ref == r.SelectedTarget && matchesWalkWithinReach(r.Message[i+1:], target.Name) {
			return r.Message[:i], target
		}
	}
	return r.Message, ObservedTarget{}
}

// Resolve one ordinary step on a shortest visible route. Each subsequent
// step must be submitted against the new state after the residents act.
func (b *Town) approach(actorID, target string) (spatialEffect, *actionFailure) {
	actor := b.Entities[actorID]
	start := actor.Placement.Cell
	dest, err := b.PositionOf(target)
	if err != nil {
		return spatialEffect{}, b.targetUnavailable()
	}
	if inReach(start, dest) {
		name := b.nameSeenBy(actorID, target)
		return spatialEffect{}, b.namedActionFail("within_reach", "fail-within-reach", "You are already within reach of the "+name+".", map[string]string{"name": name})
	}
	if h := b.homeAt(start); h != nil && dest.FloorID != start.FloorID && h.onFloor(dest.FloorID) {
		// On another floor of the same home: up or down the stairs, by the
		// way known, not by sight (upstairs.go).
		if _, dir, ok := b.routeStep(start, func(c CellPosition) bool { return inReach(c, dest) }); ok {
			effect, failure := b.move(actorID, actor, dir)
			effect.payload.Target = target
			return effect, failure
		}
	}
	type step struct {
		at    CellPosition
		first Direction
	}
	queue := []step{{at: start}}
	seen := b.maskFor(start.FloorID)
	seen[start.Y][start.X] = true
	opaque := b.opaqueCells(start.FloorID)
	sight := b.withCover(opaque, actor.HiddenBehind)
	for i := 0; i < len(queue); i++ {
		curr := queue[i]
		for _, dir := range []Direction{North, East, South, West} {
			next, _ := curr.at.neighbor(dir)
			if !b.isFloorCell(next) || seen[next.Y][next.X] || opaque[next.Y][next.X] || !sight.canSee(start.X, start.Y, next.X, next.Y) {
				continue
			}
			seen[next.Y][next.X] = true
			first := curr.first
			if first == "" {
				first = dir
			}
			if inReach(next, dest) {
				effect, failure := b.move(actorID, actor, first)
				effect.payload.Target = target
				effect.message = b.walkTowardMessage(b.theWho(b.nameSeenBy(actorID, target)))
				return effect, failure
			}
			queue = append(queue, step{next, first})
		}
	}
	return spatialEffect{}, b.actionFail("route_blocked", "fail-route-blocked", "You can't see a clear route there.")
}
