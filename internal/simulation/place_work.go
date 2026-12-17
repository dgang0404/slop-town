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

// makingAt is a kind of place's craft: its keeper's making work, if it has
// any.
func (b *Town) makingAt(kind string) (catalog.PlaceTask, bool) {
	for _, task := range b.PlaceWork[kind] {
		if task.Duty.Kind == "making" && slices.Contains(task.Roles, "") {
			return task, true
		}
	}
	return catalog.PlaceTask{}, false
}

// craftStation is the square of a craft's station in its own shop, if the
// shop has a craft and its station still stands.
func (b *Town) craftStation(bz *Business) (catalog.PlaceTask, CellPosition, bool) {
	task, ok := b.makingAt(bz.Kind)
	station := b.Entities[bz.FloorID+"/station"]
	if !ok || b.isWorkplace(bz) || station.Kind != Bench || station.Gone || station.Placement.HolderID != "" {
		return catalog.PlaceTask{}, CellPosition{}, false
	}
	return task, station.Placement.Cell, true
}

// atTheCraft reports whether someone working at a craft is at its station
// this half hour, or else by the door. Each keeps their own share of the day
// at the bench, from a quarter to three quarters of it, by the seed.
func (b *Town) atTheCraft(id string, tick int64) bool {
	share := 1 + seededSample(b.Seed, "craft/share/"+id, 0)%3
	slot := uint64(townDay(tick))*48 + uint64(b.ClockMinute(tick)/30)
	return seededSample(b.Seed, "craft/bench/"+id, slot)%4 < share
}

// craftToStation steps a craft's worker, inside their own shop on their
// shift, to its station or back to the door, as the half hour has it.
func (b *Town) craftToStation(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz := b.workplaceOf(id)
	if bz == nil || e.Seated || e.Placement.HolderID != "" || e.Placement.Cell.FloorID != bz.FloorID {
		return spatialEffect{}, false
	}
	_, station, ok := b.craftStation(bz)
	if !ok {
		return spatialEffect{}, false
	}
	goal := bz.Entry
	if b.atTheCraft(id, tick) {
		goal = station
	}
	if e.Placement.Cell == goal {
		return spatialEffect{}, false
	}
	if _, dir, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return c == goal }); ok {
		return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
	}
	return spatialEffect{}, false
}
