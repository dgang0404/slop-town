// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const squareLimit = 4
const crowdVersion = 286

func (b *Town) limitsCrowds() bool { return b.ContentVersion >= crowdVersion || b.practiceSide != nil }

func (b *Town) onBoard(id string, e SpatialEntity) bool {
	return !e.Dead && e.Placement.Cell.FloorID != "" && (b.practiceSide == nil || b.practiceSide[id] != 0)
}

func (b *Town) fightingHere(id string) bool {
	return b.Entities[id].aware() && (b.practiceSide[id] != 0 || b.underAttack(id) || b.inBout(id))
}

// A single pass per route, not per square explored.
func (b *Town) blockedByPeople() map[CellPosition]bool {
	if !b.limitsCrowds() {
		return nil
	}
	blocked := map[CellPosition]bool{}
	counts := map[CellPosition]int{}
	for _, id := range b.idsOfKind(Actor) {
		e := b.Entities[id]
		if !b.onBoard(id, e) {
			continue
		}
		at := e.Placement.Cell
		counts[at]++
		if counts[at] >= squareLimit || b.fightingHere(id) {
			blocked[at] = true
		}
	}
	return blocked
}

// People in a full passage can exchange places on an ordinary step.
// Never move a sleeping, occupied or fighting person to make room.
func (b *Town) passage(id string, from, to CellPosition) (string, *actionFailure) {
	if !b.limitsCrowds() || from == to {
		return "", nil
	}
	n, yield := 0, ""
	for _, other := range b.idsOfKind(Actor) {
		e := b.Entities[other]
		if other == id || e.Placement.Cell != to || !b.onBoard(other, e) {
			continue
		}
		if b.fightingHere(other) {
			return "", &actionFailure{"movement_blocked", "There's a fight there. You can join in from beside them."}
		}
		n++
		if yield == "" && other != b.playerID() && e.aware() && !e.Seated && e.BusyWith == "" && e.HeldUntil <= b.now && b.gameOf(other) == "" {
			yield = other
		}
	}
	if n < squareLimit {
		return "", nil
	}
	if yield != "" && inReach(from, to) && !b.fightingHere(id) {
		for _, other := range b.idsOfKind(Actor) {
			if b.Entities[other].Placement.Cell == from && b.fightingHere(other) {
				return "", &actionFailure{"movement_blocked", "Nobody can step into the fight to let you past."}
			}
		}
		return yield, nil
	}
	return "", &actionFailure{"movement_blocked", "Four people are there already and nobody can step aside."}
}

// NeedsExcuse identifies a step that would ask someone to make room.
func (b *Town) NeedsExcuse(id string, d Direction) bool {
	from := b.Entities[id].Placement.Cell
	to, ok := b.stepFrom(from, d)
	if !ok {
		return false
	}
	who, _ := b.passage(id, from, to)
	return who != ""
}

// Group arrivals and scheduled placements can bypass ordinary steps.
// Settle overflow on reachable neighbouring floor, never through a shut door.
func (b *Town) spreadCrowd() bool {
	if !b.limitsCrowds() {
		return true
	}
	count := map[CellPosition]int{}
	var extra []string
	for _, id := range b.idsOfKind(Actor) {
		e := b.Entities[id]
		if !b.onBoard(id, e) {
			continue
		}
		at := e.Placement.Cell
		count[at]++
		if count[at] > squareLimit {
			extra = append(extra, id)
		}
	}
	if len(extra) == 0 {
		return true
	}
	blocked := b.blockedByPeople()
	for _, id := range extra {
		e := b.Entities[id]
		start := e.Placement.Cell
		queue := []CellPosition{start}
		seen := map[CellPosition]bool{start: true}
	search:
		for i := 0; i < len(queue); i++ {
			for _, dir := range []Direction{North, East, South, West} {
				next, _ := queue[i].neighbor(dir)
				if seen[next] || !b.isFloorCell(next) {
					continue
				}
				seen[next] = true
				if door, ok := b.doorAt(next); ok && !b.Entities[door].Open {
					continue
				}
				if !blocked[next] && count[next] < squareLimit {
					e.Placement.Cell = next
					e.Seated, e.HiddenBehind = false, ""
					b.Entities[id] = e
					count[next]++
					count[start]--
					break search
				}
				queue = append(queue, next)
			}
		}
		if e.Placement.Cell == start {
			return false
		}
	}
	return true
}

// Entering a building and leaving it are single actions across floors.
// Keep anyone who makes room on their own side of the threshold.
func (b *Town) checkArrival(id string, effect *spatialEffect) *actionFailure {
	from, to := b.Entities[id].Placement.Cell, effect.entity.Placement.Cell
	if from == to || to.FloorID == "" {
		return nil
	}
	blocked := b.blockedByPeople()
	if !blocked[to] {
		return nil
	}
	if effect.kind == "actor_went_in" || effect.kind == "actor_went_out" {
		for _, dir := range []Direction{North, East, South, West} {
			step, _ := to.neighbor(dir)
			if !b.isFloorCell(step) || blocked[step] || b.frontDoorway(step) {
				continue
			}
			if _, door := b.doorAt(step); door {
				continue
			}
			who, fail := b.passage(id, step, to)
			if fail != nil {
				return fail
			}
			effect.yieldID, effect.yieldAt = who, step
			return nil
		}
	}
	return &actionFailure{"movement_blocked", "There's no room to arrive there safely."}
}
