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
		ends = append(ends, map[string]SpatialEntity{"baker": c.town.Entities["town/baker"], "porter": c.town.Entities["town/porter"]})
	}
	return ends
}

// Each worker's job trains the stats it uses, one session a stat a day, and
// a level takes as many sessions as the level.
func TestJobsTrainTheWorkers(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := feelingsTown(t, 42)
	start := map[string]SpatialEntity{"baker": c.town.Entities["town/baker"], "porter": c.town.Entities["town/porter"]}
	const days = 4
	ends := workDays(t, c, days)
	// A day's round includes the day's baking. Each wait runs from 7:00 to
	// 7:00, so a day's end has seen the next morning's batch too.
	for i := 1; i < len(ends); i++ {
		if was, now := ends[i-1]["baker"], ends[i]["baker"]; now.BakedDay != was.BakedDay+1 || now.Batch == 0 {
			t.Fatal("the baker didn't bake on their rounds", i, was.BakedDay, now.BakedDay)
		}
	}
	trained := map[string][]string{"baker": {"strength", "coordination", "charm"}, "porter": {"strength", "perception"}}
	for role, stats := range trained {
		for _, stat := range []string{"strength", "intellect", "charm", "coordination", "perception"} {
			was, first, last := start[role], ends[0][role], ends[len(ends)-1][role]
			level0, _, _ := was.statPractice(stat)
			_, sessions1, _ := first.statPractice(stat)
			level4, sessions4, _ := last.statPractice(stat)
			if slices.Contains(stats, stat) {
				// One session a day; a level takes as many sessions as the level.
				wantLevel, wantSessions := *level0, 0
				for range days {
					if wantSessions++; wantSessions >= c.town.sessionsFor(wantLevel) {
						wantLevel, wantSessions = wantLevel+1, 0
					}
				}
				if *sessions1 != 1 || *level4 != wantLevel || *sessions4 != wantSessions {
					t.Fatal(role, stat, "sessions after a day", *sessions1, "levels", *level0, *level4, "want", wantLevel, wantSessions)
				}
			} else if *level4 != *level0 {
				t.Fatal(role, stat, "trained by a job that doesn't use it")
			}
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("job practice doesn't restore")
	}
}

// Practice never changes the round: the workers walk the same way with the
// rule as without it, and the 24-turn day has no job practice.
func TestJobsDontChangeTheRound(t *testing.T) {
	t.Parallel()
	scenario(t)
	round := func(version int) []CellPosition {
		c := feelingsTown(t, 42)
		c.town.ContentVersion = version
		var cells []CellPosition
		for m := range 600 {
			c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", m), ActionWait, ActionArgs{}))
			cells = append(cells, c.town.Entities["town/baker"].Placement.Cell, c.town.Entities["town/porter"].Placement.Cell)
		}
		return cells
	}
	if !slices.Equal(round(jobsVersion), round(perceptionVersion)) {
		t.Fatal("job practice changed the workers' round")
	}
	c := secondTableTown(t, true)
	before := c.town.Entities["town/baker"]
	for m := range 48 {
		c.Submit("town/player", spatialProposal(c, fmt.Sprint("turn-", m), ActionWait, ActionArgs{}))
	}
	if after := c.town.Entities["town/baker"]; after.StrengthPractice != before.StrengthPractice || after.CharmPractice != before.CharmPractice {
		t.Fatal("the 24-turn day counted job practice")
	}
}

// A worker is on duty only at their station during opening hours, standing
// and not hiding.
func TestOnDuty(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	door := b.Entities["town/door"].Placement.Cell
	tick := int64(1)
	for !b.workplaceOpen(tick) {
		tick++
	}
	goal := workStation(door, tick, b.routineLeg())
	want := "shopfront"
	if goal.X > door.X {
		want = "prep"
	}
	moveTo(b, "town/baker", Placement{Cell: goal})
	withTraits(b, "town/baker", func(e *SpatialEntity) { e.Seated, e.Fatigue = false, 0 })
	if got := b.onDutyAt("town/baker", tick); got != want {
		t.Fatal(got, want)
	}
	withTraits(b, "town/baker", func(e *SpatialEntity) { e.Seated = true })
	if b.onDutyAt("town/baker", tick) != "" {
		t.Fatal("on duty sitting down")
	}
	withTraits(b, "town/baker", func(e *SpatialEntity) { e.Seated = false })
	away := goal
	away.Y = (goal.Y + 1) % roomHeight
	moveTo(b, "town/baker", Placement{Cell: away})
	if b.onDutyAt("town/baker", tick) != "" {
		t.Fatal("on duty away from the station")
	}
}
