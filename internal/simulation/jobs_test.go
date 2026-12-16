// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// workDays has the player wait through whole town days while the workers do
// their rounds, and records each worker's stats at the end of every day.
func workDays(t *testing.T, c *Coordinator, days int) []map[string]SpatialEntity {
	t.Helper()
	var ends []map[string]SpatialEntity
	for d := range days {
		for m := range minutesPerDay {
			if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("day-", d, "-", m), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		ends = append(ends, map[string]SpatialEntity{"baker": c.town.Entities[workerID(t, c.town, 0)], "porter": c.town.Entities[workerID(t, c.town, 1)]})
	}
	return ends
}

// Each worker's job trains the stats it uses, one session a stat a day, and
// a level takes as many sessions as the level.
func TestJobsTrainTheWorkers(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := fullFeelingsTown(t, 42)
	start := map[string]SpatialEntity{"baker": c.town.Entities[workerID(t, c.town, 0)], "porter": c.town.Entities[workerID(t, c.town, 1)]}
	const days = 4
	ends := workDays(t, c, days)
	// A day's round includes the day's baking. Each wait runs from 7:00 to
	// 7:00, so a day's end has seen the next morning's batch too.
	// On the baker's day off nobody bakes (days_off.go), so the next batch
	// comes a day later.
	baker := workerID(t, c.town, 0)
	for i := 1; i < len(ends); i++ {
		was, now := ends[i-1]["baker"], ends[i]["baker"]
		off := c.town.offWork(baker, was.BakedDay+1)
		if now.Batch == 0 || now.BakedDay != was.BakedDay+1 && !(off && (now.BakedDay == was.BakedDay || now.BakedDay == was.BakedDay+2)) {
			t.Fatal("the baker didn't bake on their rounds", i, was.BakedDay, now.BakedDay, off)
		}
	}
	trained := map[string][]string{"baker": {"strength", "coordination", "charm"}, "porter": {"strength", "perception"}}
	// Days off train nothing (days_off.go).
	working := map[string]int{}
	for role, n := range map[string]int{"baker": 0, "porter": 1} {
		for day := int64(1); day <= days; day++ {
			if !c.town.offWork(workerID(t, c.town, n), day) {
				working[role]++
			}
		}
	}
	firstDayOff := map[string]bool{"baker": c.town.offWork(workerID(t, c.town, 0), 1), "porter": c.town.offWork(workerID(t, c.town, 1), 1)}
	for role, stats := range trained {
		for _, stat := range []string{"strength", "intellect", "charm", "coordination", "perception"} {
			was, first, last := start[role], ends[0][role], ends[len(ends)-1][role]
			level0, sessions0, _ := was.statPractice(stat)
			level1, sessions1, _ := first.statPractice(stat)
			level4, sessions4, _ := last.statPractice(stat)
			if slices.Contains(stats, stat) {
				// Work gives one session a day (jobGap); in a full town other
				// things a worker does may add more, never less. Count the
				// sessions from the start to the end, through the levels.
				progress, level, sessions := 0, *level0, *sessions0
				for level < *level4 || (level == *level4 && sessions < *sessions4) {
					if sessions++; sessions >= c.town.sessionsFor(level) {
						level, sessions = level+1, 0
					}
					progress++
				}
				if *sessions1+*level1 <= *sessions0+*level0 && !firstDayOff[role] || level != *level4 || sessions != *sessions4 || progress < working[role] {
					t.Fatal(role, stat, "levels", *level0, *level4, "sessions", *sessions0, *sessions4, "progress", progress)
				}
				t.Logf("%s %s: %d sessions in %d working days", role, stat, progress, working[role])
			} else if *level4 != *level0 {
				t.Fatal(role, stat, "trained by a job that doesn't use it")
			}
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("job practice doesn't restore")
	}
}

// A worker is on duty only at their station during opening hours, standing
// and not hiding.
func TestOnDuty(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	baker := workerID(t, b, 0)
	door := b.Entities[b.streetDoorID()].Placement.Cell
	tick := int64(1)
	for !b.workplaceOpen(tick) {
		tick++
	}
	goal := workStation(door, tick, b.routineLeg())
	want := "shopfront"
	if goal.X > door.X {
		want = "prep"
	}
	moveTo(b, baker, Placement{Cell: goal})
	withTraits(b, baker, func(e *SpatialEntity) { e.Seated, e.Fatigue = false, 0 })
	if got := b.onDutyAt(baker, tick); got != want {
		t.Fatal(got, want)
	}
	withTraits(b, baker, func(e *SpatialEntity) { e.Seated = true })
	if b.onDutyAt(baker, tick) != "" {
		t.Fatal("on duty sitting down")
	}
	withTraits(b, baker, func(e *SpatialEntity) { e.Seated = false })
	away := goal
	away.Y = (goal.Y + 1) % roomHeight
	moveTo(b, baker, Placement{Cell: away})
	if b.onDutyAt(baker, tick) != "" {
		t.Fatal("on duty away from the station")
	}
}
