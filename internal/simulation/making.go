// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The workplace's making task (full-town-cleanup.md, step 3, part 6): what
// is worked at its bench, by kind of place. Kneading the dough at a workplace,
// piping the icing at a confectionery, whisking a sauce at a restaurant: the
// catalog gives the words and two ranges, and the seed picks within them for
// each town. The town keeps its task, so a save replays without the catalog.

// Two sessions that count earn one lasting improvement at the bench.
const trainedSessions = 2

// atPrepBench reports whether the actor stands at the workplace's bench, the
// only place its making task works, so the actions list offers it only there.
func (b *Town) atPrepBench(actorID string) bool {
	cell := b.Entities[actorID].Placement.Cell
	if !b.inPlace(cell, b.InteriorID) {
		return false
	}
	return b.equipmentInReach("bench", cell) // Beside the bench will do (everyday.go).
}

// makingMinutes is how long one session of the making takes in this town (work.go).
func (b *Town) makingMinutes() int64 { return b.taskMinutes(b.makingAction()) }

// makingRest is how long before another session of the making teaches the
// hands anything new (the dough rising, the icing setting).
func (b *Town) makingRest() int64 { return b.taskRest(b.makingAction()) }

// makingWords fills a making line's slots with the town's task (work.go).
func (b *Town) makingWords(extra map[string]string) map[string]string {
	return b.taskWords(b.makingAction(), extra)
}

// MakingWords is the making task as the terminal offers it: "knead the dough".
func (b *Town) MakingWords() string {
	m := b.making()
	if m.Verb == "" {
		return ""
	}
	return m.Verb + " " + m.Thing
}

func capitalFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// making is the workplace's making task: kneading the dough at a workplace.
func (b *Town) making() catalog.TaskWords {
	return b.Tasks[b.makingAction()]
}

// makingAction is the workplace's making, by action: the first making duty
// of its posts, the keeper's first ("make" at a workplace, "forge" at a
// smithy), or "" where nobody makes anything (piece 6).
func (b *Town) makingAction() string {
	roles := []string{}
	for _, post := range b.staffPosts() {
		roles = append(roles, post.Role)
	}
	roles = append(roles, slices.Sorted(maps.Keys(b.WorkJobs))...)
	for _, role := range roles {
		j := b.WorkJobs[role]
		for _, d := range []catalog.Duty{j.Prep, j.Front} {
			if d.Kind == "making" {
				return d.Action
			}
		}
	}
	return ""
}

func validTaskWords(m catalog.TaskWords) error {
	if m.Verb == "" || m.Doing == "" || m.Done == "" || m.Thing == "" || m.Rough == "" || m.Good == "" ||
		m.MinutesLeast < 1 || m.MinutesMost < m.MinutesLeast || m.RestLeast < 1 || m.RestMost < m.RestLeast {
		return fmt.Errorf("invalid task words %q", m.Verb)
	}
	return nil
}

// validateTasks checks the workplace's task words: every task its jobs do
// has its own, and each is whole.
func (b *Town) validateTasks() error {
	for role, j := range b.WorkJobs {
		for _, d := range []catalog.Duty{j.Prep, j.Front} {
			if _, ok := b.Tasks[d.Action]; !ok {
				return fmt.Errorf("missing words for %q's task %q", role, d.Action)
			}
		}
	}
	for _, m := range b.Tasks {
		if err := validTaskWords(m); err != nil {
			return err
		}
	}
	return nil
}

func (b *Town) validateMaking(id string, actor SpatialEntity) error {
	onTownTime := b.MinuteClock && b.ClockRules >= bakingOnTownTime && actor.Kind == Actor
	if actor.MakeTick < 0 || (actor.MakeTick != 0 && (!onTownTime || actor.MakingSessions == 0)) ||
		(onTownTime && actor.MakingSessions != 0 && actor.MakeTick == 0) {
		return fmt.Errorf("invalid making time for %q", id)
	}

	if actor.Kind != Actor {
		if actor.MakingBouts != 0 || actor.MakingSessions != 0 {
			return fmt.Errorf("unexpected making practice for %q", id)
		}
		return nil
	}
	if actor.MakingBouts < 0 || actor.MakingBouts > 1 || actor.MakingSessions < 0 || actor.MakingSessions > trainedSessions {
		return fmt.Errorf("invalid making practice for %q", id)
	}
	if actor.MakingSessions == trainedSessions && actor.MakingBouts != 1 {
		return fmt.Errorf("missing making skill for %q", id)
	}
	if actor.MakingBouts == 0 && actor.MakingSessions == trainedSessions {
		return fmt.Errorf("invalid making skill for %q", id)
	}
	return nil
}
