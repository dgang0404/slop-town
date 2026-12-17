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
		}
	}
	return nil
}
