// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Work at the workplace (full-town-cleanup.md, step 3, part 4, piece 3). One
// action, work, does the task whose station is within reach: kneading the
// dough at the bench, fetching the flour at the supplies, serving or watching
// by the door. Each task has its own words, length and the stats it trains,
// all from the catalog (task_words, work_task), and the player works the
// stations as the staff do. Typing a task's own words picks it.

// stationOrder is the order a workplace's tasks are offered in: the bench,
// the supplies, then the door.
var stationOrder = []string{"bench", "desk", "chair", "supplies", "entrance"}

// workplaceTasks are the tasks the workplace's jobs do, each once, by
// station and then by name.
func (b *Town) workplaceTasks() []catalog.Duty {
	seen := map[string]bool{}
	var out []catalog.Duty
	var duties []catalog.Duty
	for _, j := range b.WorkJobs {
		duties = append(duties, j.Prep, j.Front)
	}
	if b.PlayerWork != nil {
		duties = append(duties, *b.PlayerWork) // The player's own task, a hand's too (player_job.go).
	}
	for _, d := range duties {
		if d.Action != "" && !seen[d.Action] {
			seen[d.Action] = true
			out = append(out, d)
		}
	}
	slices.SortFunc(out, func(x, y catalog.Duty) int {
		if c := cmp.Compare(slices.Index(stationOrder, x.Equipment), slices.Index(stationOrder, y.Equipment)); c != 0 {
			return c
		}
		return cmp.Compare(x.Action, y.Action)
	})
	return out
}

// tasksInReach are the workplace's tasks whose station the actor stands by.
func (b *Town) tasksInReach(actorID string) []catalog.Duty {
	cell := b.Entities[actorID].Placement.Cell
	if t, ok := b.contractedTask(actorID); ok {
		if at, found := b.taskSpot(b.businessAt(cell), t); found && inReach(at, cell) {
			return []catalog.Duty{t.Duty}
		}
	}
	if b.InteriorID == "" || !b.inPlace(cell, b.InteriorID) {
		return nil
	}
	var out []catalog.Duty
	for _, d := range b.workplaceTasks() {
		if b.equipmentInReach(d.Equipment, cell) {
			out = append(out, d)
		}
	}
	return out
}

// stationName is what a task's station is called here: the bench and the
// supplies by their own names, the door by the catalog's word.
func (b *Town) stationName(equipment string) string {
	switch equipment {
	case "bench", "desk", "chair":
		return b.prepBenchName()
	case "supplies":
		if e, ok := b.Entities[b.supplyHolderID()]; ok && e.Name != "" {
			return e.Name
		}
	}
	return b.phrase("station-door", "door")
}

// shopStationName is what a shop's own station or supplies are called, so the
// fishmonger is sent to the slab and not to the workplace's bench.
func (b *Town) shopStationName(bz *Business, equipment string) string {
	id := bz.FloorID + "/station"
	switch equipment {
	case "entrance":
		return b.phrase("station-door", "door")
	case "supplies":
		id = bz.FloorID + "/supplies"
	}
	if e := b.Entities[id]; e.Name != "" {
		return e.Name
	}
	return b.stationName(equipment)
}

// taskMinutes is how long one session of a task takes in this town, from
// its range; taskRest how long before another teaches the hands anything new.
func (b *Town) taskMinutes(action string) int64 {
	m := b.Tasks[action]
	return m.MinutesLeast + int64(seededSample(b.Seed, "task/"+action+"/minutes", 0)%uint64(max(1, m.MinutesMost-m.MinutesLeast+1)))
}

func (b *Town) taskRest(action string) int64 {
	m := b.Tasks[action]
	return m.RestLeast + int64(seededSample(b.Seed, "task/"+action+"/rest", 0)%uint64(max(1, m.RestMost-m.RestLeast+1)))
}

// taskWords fills a task line's slots with the town's words for it.
func (b *Town) taskWords(action string, extra map[string]string) map[string]string {
	m := b.Tasks[action]
	d, _ := b.workplaceTask(action)
	words := map[string]string{"verb": m.Verb, "doing": m.Doing, "done": m.Done, "thing": m.Thing,
		"Verb": capitalFirst(m.Verb), "Done": capitalFirst(m.Done), "bench": b.prepBenchName(), "station": b.stationName(d.Equipment)}
	for k, v := range extra {
		words[k] = v
	}
	return words
}

// TaskCommand is a task as the terminal offers it: "fetch the flour".
func (b *Town) TaskCommand(action string) string {
	if t, ok := b.contractedTask(b.playerID()); ok && action == t.Duty.Action {
		return t.Words.Verb + " " + t.Words.Thing
	}
	m, ok := b.Tasks[action]
	if !ok {
		return ""
	}
	return m.Verb + " " + m.Thing
}

// WorkCommands are the workplace's tasks as commands, by action.
func (b *Town) WorkCommands() map[string]string {
	out := map[string]string{}
	if t, ok := b.contractedTask(b.playerID()); ok {
		out[t.Duty.Action] = b.TaskCommand(t.Duty.Action)
	}
	for action := range b.Tasks {
		out[action] = b.TaskCommand(action)
	}
	return out
}

func (b *Town) workplaceTask(action string) (catalog.Duty, bool) {
	for _, d := range b.workplaceTasks() {
		if d.Action == action {
			return d, true
		}
	}
	return catalog.Duty{}, false
}

// typedTask is the task typed words mean: its verb, and its thing or none.
func (b *Town) typedTask(typed string) (catalog.Duty, bool) {
	verb, rest, _ := strings.Cut(strings.TrimSpace(typed), " ")
	for _, d := range b.workplaceTasks() {
		m := b.Tasks[d.Action]
		if m.Verb == verb && (rest == "" || rest == m.Thing || "the "+rest == m.Thing) {
			return d, true
		}
	}
	return catalog.Duty{}, false
}

// chosenTask is the task asked for: named, typed, or else the first in reach.
func (b *Town) chosenTask(actorID string, args ActionArgs) (catalog.Duty, bool) {
	if t, ok := b.contractedTask(actorID); ok && (args.Task == "" || args.Task == t.Duty.Action) && (args.Body == "" || args.Body == t.Words.Verb+" "+t.Words.Thing) {
		return t.Duty, true
	}
	switch {
	case args.Task == "make" && b.makingAction() != "":
		return b.workplaceTask(b.makingAction()) // "make" is the place's own making: forging at a smithy.
	case args.Task != "":
		return b.workplaceTask(args.Task)
	case args.Body != "":
		return b.typedTask(args.Body)
	}
	near := b.tasksInReach(actorID)
	own := b.ownTask(actorID) // The player's own work first (player_job.go).
	if i := slices.IndexFunc(near, func(d catalog.Duty) bool { return d.Action == own }); i >= 0 {
		return near[i], true
	}
	if len(near) > 0 {
		return near[0], true
	}
	if own != "" {
		return b.workplaceTask(own) // Not in reach: they're told where to stand for it.
	}
	return catalog.Duty{}, false
}

// doWork is a session of the chosen task.
func (b *Town) doWork(actor SpatialEntity, view Observation, args ActionArgs) (spatialEffect, *actionFailure) {
	actorID := view.ObserverID
	if args.Until == "shift" {
		if _, _, _, ok := b.shiftHere(actorID, b.now); !ok {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.notOnShift(actorID)}
		}
	}
	if q := actor.Choice; q.Task != "" && !notWorkGame(q.Task) && q.Cell == actor.Placement.Cell && args.Task == "" && args.Body == "" {
		args.Task = q.Task
	}
	duty, ok := b.chosenTask(actorID, args)
	if !ok {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-work-nothing", "There's no work within reach here.", nil)
	}
	words := b.taskWords(duty.Action, nil)
	if actor.Kind != Actor {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-work-unavailable", "You can't "+b.TaskCommand(duty.Action)+" here.", words)
	}
	cell := actor.Placement.Cell
	m := b.Tasks[duty.Action]
	near := b.inPlace(cell, b.InteriorID) && b.equipmentInReach(duty.Equipment, cell)
	if t, ok := b.contractedTask(actorID); ok && t.Duty.Action == duty.Action {
		m = t.Words
		spot, found := b.taskSpot(b.businessAt(cell), t)
		near = found && inReach(spot, cell)
		words["station"] = b.shopStationName(b.businessAt(cell), duty.Equipment)
		words["verb"], words["thing"] = m.Verb, m.Thing
	}
	if !near {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-work-need-station",
			"You need to stand at the "+words["station"]+" to "+b.TaskCommand(duty.Action)+".", words)
	}
	if effect, ok := b.mendTurn(actorID, actor); ok {
		return effect, nil // condition.go
	}
	// The board can vary independently of the task that earns practice.
	board := duty
	if g := actor.Choice.Game; g != nil && actor.Choice.Task == duty.Action && actor.Choice.Cell == actor.Placement.Cell {
		board.Kind = g.Kind
	} else if args.Stream == "game" {
		if actor.Attendance.playedToday(b.now) {
			return spatialEffect{}, b.namedActionFail("action_unavailable", "job-game-none", "There’s no more work game today.", nil)
		}
		board.Kind = b.dailyWorkGame(actorID, actor.Attendance)
	}
	gameDie, prompt, said, playing := b.jobGameTurn(actorID, &actor, board, m, args.Stream) // job_games.go
	if board.Kind != duty.Kind && args.Stream == "game" && actor.Choice.Game != nil {
		// A different board uses its own instructions, without inventing a duty here.
		intro := b.lineAt("job-game-how-"+board.Kind, jobGameHows[board.Kind], nil, wordMoment{person: actorID, key: "how"})
		prompt = intro + " " + b.jobGameAsk(actorID, actor.Choice, m) + " " + b.jobLine(actorID, "auto", nil)
	}
	decision := 0
	if !playing {
		decision, prompt, said = b.taskChoice(actorID, &actor, duty, m, args.Stream)
	}
	if prompt != "" {
		return spatialEffect{kind: "actor_waited", message: prompt, entityID: actorID, entity: actor}, nil
	}
	actor.WorkTask = duty.Action
	if _, _, _, on := b.shiftHere(actorID, b.now); on {
		actor.Attendance.Worked = townDay(b.now)
	}
	making := duty.Kind == "making"
	grade := b.resolveTaskDie(actorID, &actor, duty, b.now, args.Stream, decision, gameDie)
	practice := false
	if making { // The making is learned: two sessions with a rest between (making.go).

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
	}
	message := m.Rough
	switch grade {
	case sound:
		message = m.Good
	case fine:
		message = m.Good + " " + b.jobLine(actorID, "fine", nil)
	case partial:
		message += " " + b.jobLine(actorID, "partial", nil)
	case mishap:
		message += " " + b.jobLine(actorID, "slip", nil)
	}
	for _, stat := range duty.Practice { // What the task trains (task_practice).
		if stat == "strength" {
			b.practiseStrength(&actor, b.now)
			continue
		}
		level, sessions, last := actor.statPractice(stat)
		b.practiseAbility(level, sessions, last, maxStat, b.now)
	}
	if said != "" {
		message = said + " " + message // How the last choice went.
	}
	message += b.mentorTip(actorID, duty.Kind, grade)
	worker := ""
	if making || duty.Action == b.handTask() {
		if worker = b.helpedWith(view, actor); worker != "" {
			actor.HelpedDay = actor.HelpingDay
			message += "\n" + b.workThanks(worker) // Lending a hand (lend_a_hand.go).
		}
	}
	if duty.Kind == "serving" {
		for _, target := range view.Targets {
			if b.serving(actorID, target.Ref) {
				talk := b.serveTalk(actorID, target.Ref)
				talk.entity = actor
				if strings.Contains(talk.payload.Dialogue.Reply, justLooking) {
					message = b.lineAt("job-browse", "You leave them to look round, and say where you'll be if they want you.", nil, wordMoment{person: actorID, key: target.Ref, tick: b.now})
				}
				talk.message += "\n" + message
				return talk, nil
			}
		}
	}
	b.dirtyHands(&actor) // washing.go
	return spatialEffect{
		kind:     "work_done",
		payload:  EventPayload{MakingPractice: practice, WorkHelped: worker, Task: duty.Action},
		entityID: actorID,
		entity:   actor,
		message:  message,
	}, nil
}

// validWorkTask checks the task someone last worked at.
func (b *Town) validWorkTask(id string, actor SpatialEntity) error {
	if actor.WorkTask == "" {
		return nil
	}
	if !b.hasTask(actor.WorkTask) || actor.Kind != Actor {
		return fmt.Errorf("invalid work task for %q", id)
	}
	return nil
}
