// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The workplace's making task (full-town-cleanup.md, step 3, part 6): what
// is worked at its bench, by kind of place. Kneading the dough at a bakery,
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

// makingMinutes is how long one session takes in this town, from the task's range.
func (b *Town) makingMinutes() int64 {
	m := b.making()
	return m.MinutesLeast + int64(seededSample(b.Seed, "making/minutes", 0)%uint64(m.MinutesMost-m.MinutesLeast+1))
}

// makingRest is how long before another session teaches the hands anything
// new (the dough rising, the icing setting), from the task's range.
func (b *Town) makingRest() int64 {
	m := b.making()
	return m.RestLeast + int64(seededSample(b.Seed, "making/rest", 0)%uint64(m.RestMost-m.RestLeast+1))
}

// makingWords fills a making line's slots with the town's task.
func (b *Town) makingWords(extra map[string]string) map[string]string {
	m := b.making()
	words := map[string]string{"verb": m.Verb, "doing": m.Doing, "done": m.Done, "thing": m.Thing,
		"Verb": capitalFirst(m.Verb), "Done": capitalFirst(m.Done), "bench": b.prepBenchName()}
	for k, v := range extra {
		words[k] = v
	}
	return words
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

// making is the workplace's making task: kneading the dough at a bakery.
func (b *Town) making() catalog.TaskWords {
	return b.Tasks["make"]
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

func (b *Town) makeAtBench(actor SpatialEntity, view Observation) (spatialEffect, *actionFailure) {
	actorID := view.ObserverID
	if actor.Kind != Actor {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-make-unavailable", "You can't "+b.MakingWords()+" here.", b.makingWords(nil))
	}
	if !b.atPrepBench(actorID) {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-make-need-bench", "You need to stand at the "+b.prepBenchName()+" to "+b.MakingWords()+".", b.makingWords(nil))
	}
	light := actor.MakingBouts >= 1
	message := b.makingMessage(light)
	practice := false
	if actor.MakingBouts < 1 && b.makingCounts(actor) {
		if b.MinuteClock && b.ClockRules >= bakingOnTownTime {
			actor.MakeTick = b.now
		}
		actor.MakingSessions++
		if b.quickLearner(actor) {
			actor.MakingSessions = trainedSessions // A quick learner needs one session, not two.
		}
		if actor.MakingSessions >= trainedSessions {
			actor.MakingBouts = 1
			practice = true
		}
	}
	b.practiseStrength(&actor, b.now) // Work at the bench is hard work for the arms.

	b.practice(&actor.Coordination, &actor.CoordinationPractice, &actor.CoordinationTick, maxCoordination, b.now) // And a deft hand (coordination.go).

	worker := b.helpedWith(view, actor)
	if worker != "" {
		actor.HelpedDay = actor.HelpingDay
		message += "\n" + b.workThanks(worker) // Lending a hand (lend_a_hand.go).
	}
	return spatialEffect{
		kind:     "work_made",
		payload:  EventPayload{MakingPractice: practice, WorkHelped: worker},
		entityID: actorID,
		entity:   actor,
		message:  message,
	}, nil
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
