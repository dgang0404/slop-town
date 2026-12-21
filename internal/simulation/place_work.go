// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The work at each kind of place in town (full-town-cleanup.md, step 3, part
// 4, piece 4): a smith hammers the iron at the anvil, a florist arranges the
// flowers at the bench. Each task has its duty (its station, its kind of
// work, the stats it trains) and its words and timings, from the catalog's
// task_words under the kind's ID. The town keeps the work of the kinds it
// has, as it keeps what they sell.

// takePlaceWork keeps the catalog's work for the town's kinds of place. A
// pack's kind with a catalog kind's ID is that kind, and has its work; one
// of its own has none until a pack gives it some.
func (b *Town) takePlaceWork(setup TownSetup, kinds []BusinessKind) error {
	if setup.StreetBusinesses == nil {
		return nil
	}
	rows, err := setup.StreetBusinesses()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if len(row.Work) == 0 || !slices.ContainsFunc(kinds, func(k BusinessKind) bool { return k.ID == row.ID }) {
			continue
		}
		if b.PlaceWork == nil {
			b.PlaceWork = map[string][]catalog.PlaceTask{}
		}
		b.PlaceWork[row.ID] = slices.Clone(row.Work)
	}
	return nil
}

// validPlaceWork checks each kind's work: a kind in town, each task once and
// whole, and its station one the place has.
func (b *Town) validPlaceWork() error {
	for kind, work := range b.PlaceWork {
		k, ok := BusinessKind{}, false
		for _, c := range b.businessList() {
			if c.ID == kind {
				k, ok = c, true
			}
		}
		if z := b.publicPlace(kind); z != nil {
			k, ok = *z.Service, true
		}
		if !ok || len(work) == 0 {
			return fmt.Errorf("work for unknown place %q", kind)
		}
		for i, task := range work {
			if err := validateDuty(task.Duty); err != nil {
				return err
			}
			if err := validTaskWords(task.Words); err != nil {
				return err
			}
			if slices.ContainsFunc(work[:i], func(t catalog.PlaceTask) bool { return t.Duty.Action == task.Duty.Action }) {
				return fmt.Errorf("task %q twice at %q", task.Duty.Action, kind)
			}
			if slices.Contains(shopStations, task.Duty.Equipment) && task.Duty.Equipment != k.Station {
				return fmt.Errorf("no %s for %q at %q", task.Duty.Equipment, task.Duty.Action, kind)
			}
			for j, role := range task.Roles {
				if slices.Contains(task.Roles[:j], role) || slices.ContainsFunc(work[:i], func(t catalog.PlaceTask) bool { return slices.Contains(t.Roles, role) }) {
					return fmt.Errorf("two tasks for %q at %q", role, kind)
				}
			}
		}
	}
	return nil
}

// roleTask is the task someone does at their place: their role's, or the
// keeper's, for the keeper and for a helper with no role of their own.
func (b *Town) roleTask(bz *Business, id string) (catalog.PlaceTask, bool) {
	if j := b.contractOn(id, townDay(b.now)); j != nil && j.Floor == bz.FloorID {
		for _, t := range b.PlaceWork[bz.Kind] {
			if t.Duty.Action == j.Duty.Action {
				return t, true
			}
		}
	}
	for _, role := range []string{roleOf(bz, id), ""} {
		for _, task := range b.PlaceWork[bz.Kind] {
			if slices.Contains(task.Roles, role) {
				return task, true
			}
		}
	}
	return catalog.PlaceTask{}, false
}

// taskSpot is where a task is done in its place: at the station, at the
// supplies, or by the door; false when that thing is gone or moved.
func (b *Town) taskSpot(bz *Business, task catalog.PlaceTask) (CellPosition, bool) {
	id, kind := bz.FloorID+"/station", Bench
	switch task.Duty.Equipment {
	case "entrance":
		return bz.Entry, true
	case "supplies":
		id, kind = bz.FloorID+"/supplies", Container
	}
	e := b.Entities[id]
	if e.Kind != kind || e.Gone || e.Placement.HolderID != "" {
		return CellPosition{}, false
	}
	return e.Placement.Cell, true
}

// workSpot is someone's task at the shop they work at, and where it's done.
func (b *Town) workSpot(bz *Business, id string) (catalog.PlaceTask, CellPosition, bool) {
	if b.isWorkplace(bz) {
		return catalog.PlaceTask{}, CellPosition{}, false // Its staff and hands keep their own posts (staff.go).
	}
	task, ok := b.roleTask(bz, id)
	if !ok {
		return catalog.PlaceTask{}, CellPosition{}, false
	}
	spot, ok := b.taskSpot(bz, task)
	return task, spot, ok
}

// atTheTask reports whether someone is at their task's spot this half hour,
// or else by the door. Each keeps their own share of the day at it, from a
// quarter to three quarters, by the seed.
func (b *Town) atTheTask(id string, tick int64) bool {
	share := 1 + seededSample(b.Seed, "work/share/"+id, 0)%3
	slot := uint64(townDay(tick))*48 + uint64(b.ClockMinute(tick)/30)
	return seededSample(b.Seed, "work/at/"+id, slot)%4 < share
}

// workToPost steps someone, inside the shop they work at on their shift,
// to their task's spot or back to the door, as the half hour has it.
func (b *Town) workToPost(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz := b.workplaceOf(id)
	if bz == nil || e.Seated || e.Placement.HolderID != "" || e.Placement.Cell.FloorID != bz.FloorID {
		return spatialEffect{}, false
	}
	_, spot, ok := b.workSpot(bz, id)
	if !ok {
		return spatialEffect{}, false
	}
	goal := bz.Entry
	if b.standing(id) != Unsatisfactory && b.atTheTask(id, tick) {
		goal = spot
	}
	if e.Placement.Cell == goal {
		return spatialEffect{}, false
	}
	if _, dir, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return c == goal }); ok {
		return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
	}
	return spatialEffect{}, false
}
