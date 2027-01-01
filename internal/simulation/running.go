// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Running (docs/plans/travel.md, “Running”). A runner covers twice the ground
// in a minute and tires several times as fast, so the fit last longest. It's
// a way of going, not an action of its own: every trip is run until they
// slow down, tire or go indoors. People run together by their own yes, as
// they walk together.

// ActionRun starts running, or with Body "stop" slows to a walk.
const ActionRun ActionKind = "run"

// runs reports whether someone is running now: by themselves, or beside
// whoever leads.
func (b *Town) runs(id string) bool {
	if w := b.Entities[id].WalkWith; w != nil && !w.Leads {
		return w.Runs && b.Entities[w.Other].Running
	}
	return b.Entities[id].Running || b.outForARun(id)
}

// keenRunner is someone who likes to run: a seeded leaning, helped by being
// strong, coordinated and used to walking.
func (b *Town) keenRunner(id string) bool {
	e := b.Entities[id]
	return b.rangeFor("run/keen/"+id, 1, 10)+modifier(e.Strength)+modifier(e.Coordination)+e.fitness() >= 9
}

// outForARun is a keen townsperson taking today's outing at a run, while
// they're fresh.
func (b *Town) outForARun(id string) bool {
	e := b.Entities[id]
	return id != b.playerID() && e.Outing != "" && e.WalkWith == nil && b.mayRun(e) && e.Fatigue <= 1 && b.keenRunner(id) &&
		b.chance("run/today/"+id, uint64(townDay(b.now)), 100, int64(b.rangeFor("run/often/"+id, 10, 40)))
}

// mayRun reports whether someone's body is up to it.
func (b *Town) mayRun(e SpatialEntity) bool {
	return e.aware() && e.HeldUntil == 0 && e.Fatigue < fatigueLimit && !b.exhausted(e) && !b.famishedBody(e)
}

func (b *Town) famishedBody(e SpatialEntity) bool { return e.Hungry && b.hungerOn() }

// runCost is how many more strides a running square takes than a walked one.
// Being fit brings it down.
func (b *Town) runCost(id string) int {
	e := b.Entities[id]
	return max(1, b.rangeFor("run/cost/"+id, 2, 3)-e.fitness()-max(0, modifier(e.Strength)))
}

// strideOn takes a runner's second square of the minute, and more for someone
// quickened (brawl_magic.go). Anything but more of the same trip, such as a
// door or the way indoors, waits for the next.
func (b *Town) strideOn(id string, p Proposal, first spatialEffect) spatialEffect {
	at := *b
	for range b.strides(id) - 1 {
		next := at.oneStride(id, p, first)
		if next.entity.Placement == first.entity.Placement {
			break
		}
		first = next
		at.Entities = maps.Clone(at.Entities)
		at.Entities[id] = first.entity
	}
	return first
}

func (b *Town) oneStride(id string, p Proposal, first spatialEffect) spatialEffect {
	if first.yieldID != "" || first.kind != "actor_moved" || first.entityID != id || p.Action == ActionWalkWith || b.building(first.entity.Placement.Cell) != "" {
		return first
	}
	ahead := *b
	ahead.Entities = maps.Clone(b.Entities)
	ahead.Entities[id] = first.entity
	next, failure := ahead.resolveStep(id, p)
	if failure != nil || next.yieldID != "" || next.kind != "actor_moved" || next.entityID != id || ahead.building(next.entity.Placement.Cell) != "" {
		return first
	}
	return next
}

// planRun starts running, or stops.
func (b *Town) planRun(id string, actor SpatialEntity, stop bool) (spatialEffect, *actionFailure) {
	if stop {
		if !actor.Running {
			return spatialEffect{}, b.actionUnavailable("fail-run-stop", "You aren't running.")
		}
		actor.Running = false
		return spatialEffect{kind: "actor_waited", message: b.walkLine(id, id, "run-slow", "You slow to a walk."), entityID: id, entity: actor}, nil
	}
	switch w := actor.WalkWith; {
	case b.runs(id):
		return spatialEffect{}, b.actionUnavailable("fail-run-already", "You're already running. Go where you like.")
	case b.building(actor.Placement.Cell) != "":
		return spatialEffect{}, b.actionUnavailable("fail-run-inside", "There's no room to run in here. Go outside first.")
	case w != nil && !w.Leads:
		return spatialEffect{}, b.actionUnavailable("fail-run-following", "You're going at somebody else's pace. Walk alone first.")
	case !b.mayRun(actor):
		return spatialEffect{}, b.actionUnavailable("fail-run-tired", "You haven't a run in you. Rest, or eat something, first.")
	}
	actor.Running, actor.Seated = true, false
	return spatialEffect{kind: "actor_waited", message: b.walkLine(id, id, "run-start", "You break into a run."), entityID: id, entity: actor}, nil
}

// advanceRuns slows everyone who can't run any more, and tells the player.
func (b *Town) advanceRuns(primary Event, events []Event, tick int64) []Event {
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if !e.Running {
			continue
		}
		indoors := b.building(e.Placement.Cell) != ""
		if b.mayRun(e) && !e.Seated && !indoors && (id == b.playerID() || e.WalkWith != nil && e.WalkWith.Leads) {
			continue
		}
		e.Running = false
		b.Entities[id] = e
		if id == b.playerID() && !indoors && e.aware() && !e.Seated {
			events = append(events, primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", "run_ended",
				EventPayload{Target: id, Body: b.walkLine(id, id, "run-spent", "Your legs are done. You slow to a walk.")}))
		}
	}
	return events
}

// runWelcome is how someone asked to run feels about it, on top of how they
// feel about the company: the fit and the fresh say yes more easily.
func (b *Town) runWelcome(id string) int {
	e := b.Entities[id]
	fit := modifier(e.Strength) + e.fitness() - e.Fatigue - b.rangeFor("run/reluctant/"+id, 0, 3)
	if b.keenRunner(id) {
		fit += b.rangeFor("run/eager/"+id, 3, 5)
	}
	return fit
}

// runRemarks are said between breaths, in a save without walking.sql's words.
var runRemarks = []string{"I can't talk and breathe.", "Is it much further?", "Mind the puddle.", "My legs will have words with me tomorrow.", "Don't look back. Nobody's chasing us."}
