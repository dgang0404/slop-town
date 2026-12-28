// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Rules that once counted turns move onto town time one at a time. Each step
// raises ClockRules, so a minute-clock save keeps the rules it was made with.
const (
	routineOnTownTime     = 1 // The workers' stations, shifts and check-ins.
	longActionsOnTownTime = 2 // Resting, kneading and watering take several minutes.
	plantsOnTownTime      = 3 // Mint unfolds and regrows over hours, not minutes.
	mailOnTownTime        = 4 // A letter takes three hours to arrive, not three minutes.
	openingHours          = 5 // The workplace closes in the evening and the workers sit in the back overnight.
	bakingOnTownTime      = 6 // Kneads count as practice at most once an hour, while the dough rises.
	fatigueOnTownTime     = 7 // About an hour of walking tires someone, not five steps.
	feelingsOnTownTime    = 8 // Relief lasts about an hour and a heavy answer about four.
	latestClockRules      = feelingsOnTownTime
)

// The workplace is open from 7:00 until 18:00 on town time.
const (
	openingMinute = 7 * 60
	closingMinute = 18 * 60
)

// workplaceOpen reports whether the workers keep their routine at this tick. On
// the 24-turn day and in older minute-clock saves the workplace never closes.
func (b *Town) workplaceOpen(tick int64) bool {
	if b.shopDown(b.workplaceEntry()) {
		return false // building_ruin.go
	}
	if !b.MinuteClock || b.ClockRules < openingHours {
		return true
	}
	minute := b.ClockMinute(tick)
	for _, post := range b.staff {
		if shiftIncludes(b.WorkJobs[post.Role], minute) {
			return true
		}
	}
	return false
}

// makingCounts is whether a session at the bench teaches anything: not until
// the task's rest has passed since the last one that did (the dough rising,
// the icing setting). On the 24-turn day a turn is about an hour, so every
// session counts.
func (b *Town) makingCounts(actor SpatialEntity) bool {
	if !b.MinuteClock || b.ClockRules < bakingOnTownTime || actor.MakeTick == 0 {
		return true
	}
	return b.now-actor.MakeTick >= b.makingRest()
}

// routineLeg is how long the workers stay with one station before switching.
// It was four turns. On town time it is fifteen minutes, so a round between
// the shopfront and the prep area takes half an hour.
func (b *Town) routineLeg() int64 {
	if b.MinuteClock {
		return b.minutes(livedInLeg) // About an hour at each station (livedin.go).
	}
	if b.MinuteClock && b.ClockRules >= routineOnTownTime {
		return 15
	}
	return 4
}

// A shift is eight legs: 32 turns, or two hours on town time.
func (b *Town) workShiftIndex(tick int64) int64 { return (tick - 1) / (8 * b.routineLeg()) }

// How long each long action takes on town time, and how it is described.
var (
	longActionMinutes = map[ActionKind]int64{ActionRest: 15, ActionWork: 1 /* the task's own length: longMinutesFor */, ActionWater: 5, ActionSleep: 8 * 60, ActionNap: napShortest, ActionBathe: 15 /* each person's own: longMinutesFor */}
	longActionVerb    = map[ActionKind]string{ActionRest: "resting", ActionWork: "working", ActionWater: "watering", ActionSleep: "sleeping", ActionNap: "napping", ActionBathe: "bathing"}
)

// longMinutes is how many minutes an action takes, or 0 for a one-turn action.
func (b *Town) longMinutes(action ActionKind) int64 {
	if !b.MinuteClock || b.ClockRules < longActionsOnTownTime {
		return 0
	}
	if a, ok := b.extraActivity(action); ok {
		return int64(a.Minutes)
	}
	if action == ActionTrain {
		return b.minutes(lessonMinutes) // master.go
	}
	if action == ActionCabinet {
		return b.minutes(cabinetMinutes) // job_cabinet.go
	}
	return longActionMinutes[action]
}

// longMinutesFor is how long someone's long action takes: for work, the
// length of the task they're at, from its range (work.go).
func (b *Town) longMinutesFor(id string, action ActionKind) int64 {
	if action == ActionWork && b.longMinutes(action) > 0 {
		if task := b.Entities[id].WorkTask; task != "" {
			if t, ok := b.contractedTask(id); ok && task == t.Duty.Action {
				m := t.Words
				return int64(b.rangeFor("duration/"+task, int(m.MinutesLeast), int(m.MinutesMost)))
			}
			return b.taskMinutes(task)
		}
		return b.makingMinutes()
	}
	if action == ActionBathe && b.longMinutes(action) > 0 {
		return b.minutesOf(id, batheTakes) // washing.go
	}
	if action == ActionChainPart && b.longMinutes(action) > 0 {
		return b.minutesOf(id, chainPartTakes) // chain_parts.go
	}
	if action == ActionMendPart && b.longMinutes(action) > 0 {
		return b.minutesOf(id, mendPartTakes) // building_parts.go
	}
	if action == ActionGather && b.longMinutes(action) > 0 {
		return b.minutesOf(id, gatherTakes) // gathering.go
	}
	if action == ActionBuild && b.longMinutes(action) > 0 {
		return b.minutesOf(id, buildTakes) // building_site.go
	}
	if action == ActionMake && b.longMinutes(action) > 0 {
		return b.minutesOf(id, makeTakes) // crafting.go
	}
	if action == ActionMend && b.longMinutes(action) > 0 {
		return b.minutesOf(id, mendTakes) // condition.go
	}
	if action == ActionDentist && b.longMinutes(action) > 0 {
		return b.minutesOf(id, toothTakes) // teeth.go
	}
	return b.longMinutes(action)
}

// busyMinute carries on a long action the actor already started. The action's
// effect happened on its first minute; the minutes after are spent finishing.
// Asking for the same action again within its time carries on with it.
func (b *Town) busyMinute(actorID string, action ActionKind) (spatialEffect, bool) {
	actor := b.Entities[actorID]
	if b.now <= 0 || b.longMinutes(action) == 0 || actor.BusyWith != action || actor.BusyUntil < b.now {
		return spatialEffect{}, false
	}
	if a, ok := b.extraActivity(action); ok {
		if way := b.touchWay(action); way != "" && !b.touchAlone(actorID) {
			actor.BusyWith, actor.BusyUntil = "", 0
			b.Entities[actorID] = actor
			message := ""
			if actorID == b.playerID() {
				message = b.packLine("touch-stop", "Someone's about. You stop.")
			}
			return spatialEffect{kind: "actor_waited", message: message, entityID: actorID, entity: actor}, true
		}
		key := "carry"
		if actor.BusyUntil == b.now {
			key = "finish"
		}
		message := b.jobLine(actorID, key, map[string]string{"activity": a.Label})
		if key == "finish" {
			if told := b.touchFinishMessage(actorID, action); told != "" {
				message = told
			}
		} else if told := b.touchCarry(actorID, b.touchWay(action)); told != "" && b.touchWay(action) != "" {
			message = told
		}
		return spatialEffect{kind: "actor_waited", message: message, entityID: actorID, entity: actor}, true
	}
	message := b.longKeepMessage(actorID, action)
	if actor.BusyUntil == b.now {
		message = b.longFinishMessage(actorID, action)
		if action == ActionStudy {
			b.finishStudy(actorID, &actor, b.now) // reading.go
		}
		switch action {
		case ActionSleep:
			message = b.groggyWakeWords(actor, b.now, b.wakeWords(actor)+b.innWaking(actor)) // How the night went (sleep_quality.go, sleep_length.go).
		case ActionNap:
			message = b.napWakeWords() // sleep_length.go
		case ActionBathe:
			b.bathed(actorID, &actor, b.now) // washing.go
			message = b.phrase("bathe-finish", "You dry off and dress. You feel better for it.")
		}
	}
	return spatialEffect{kind: "actor_waited", message: message, entityID: actorID, entity: actor}, true
}

// trackLongAction records the actor's long action after their turn. It reports
// whether this turn carried one on, and whether the command goes on next turn.
// Anything meant for the actor stops it; they can choose the action again.
func (b *Town) trackLongAction(before *Town, actorID string, action ActionKind, asked int, tick int64, addressed bool) (busy, more bool, stop string) {
	was := before.Entities[actorID]
	actor := b.Entities[actorID]
	if actor.Choice.Task != "" && action == ActionWork || actor.Making != nil && action == ActionMake || action == ActionBuild && actor.BusyWith != ActionBuild { // Waiting on their choice.
		return false, false, ""
	}
	if was.away(tick) {
		return true, tick+1 < was.Pause.Until, ""
	}
	b.relieve(&actor, action, tick)
	if was.BusyWith != action {
		saved := b.now
		b.now = tick                              // What a pack's activity does, it does at this turn's time.
		b.tookDose(actorID, &actor, action, tick) // heavy_drink.go
		b.tookShow(actorID, &actor, action)       // stage_show.go
		b.tookRoom(actorID, &actor, action, tick) // night_rooms.go
		b.now = saved
	}
	relief := action == ActionToilet && actor.ToiletWent != was.ToiletWent || action == ActionEat || action == ActionRest // Not on the way to the toilet.
	on := false
	if relief {
		_, _, _, on = b.shiftHere(actorID, tick)
	}
	if relief && (on || b.gameOf(actorID) != "") && !(action == was.BusyWith && was.BusyUntil >= tick) {
		real := action == ActionToilet || action == ActionEat && (was.Hungry || before.peckish(actorID, tick)) || action == ActionRest && (was.Fatigue > 0 || was.Exhausted || was.Groggy)
		b.recordBreak(actorID, &actor, tick, action, int(b.breakLength(actorID, action)), real)
		if was.BusyWith == "" || was.BusyUntil < tick {
			b.pause(actorID, &actor, action, tick)
			b.Entities[actorID] = actor
			return false, tick+1 < actor.Pause.Until, ""
		}
	}
	if relief && was.BusyWith != "" && was.BusyUntil >= tick && was.BusyWith != action {
		b.pause(actorID, &actor, action, tick)
		b.Entities[actorID] = actor
		return false, tick+1 < actor.Pause.Until, ""
	}
	if action != ActionStudy && was.BusyWith == ActionStudy && was.ReadingFrom > 0 && tick > was.ReadingFrom {
		b.finishStudy(actorID, &actor, tick) // A sitting cut short still counts (reading.go).
		actor.BusyWith, actor.BusyUntil, actor.ReadingFrom = "", 0, 0
	}
	busy = was.BusyWith == action && was.BusyUntil >= tick && b.longMinutes(action) > 0
	// A game's next turn, or another look at a pet, isn't a fresh start
	// while the need they were told of lasts.
	quick := before.gameOf(actorID) != "" || quickHobby(action)
	if quick && actor.Pause.Offered != "" && b.breakNeed(actorID, actor, tick, action, true) == "" {
		actor.Pause.Offered = ""
	}
	if !busy && !quick && (was.BusyWith != action || tick > was.BusyUntil+1) {
		actor.Pause.Offered = "" // A shift's next task straight after the last isn't a fresh start: they've had their answer.
	}
	b.exert(&actor, action)
	switch minutes := b.actionMinutes(actorID, action, asked); {
	case busy:
	case action.Hobby() != "": // Its seeded duration was recorded when practice began.
	case action == ActionPerform: // Preparation was recorded when the chance was taken (hobby_show.go).
	case action == ActionPlayPiece: // As long as the piece (playing_music.go).
	case action == ActionStudy: // The sitting's length was recorded when it began (reading.go).
	case minutes > 0:
		actor.BusyWith, actor.BusyUntil = action, tick+minutes-1
	default:
		actor.BusyWith, actor.BusyUntil = "", 0
	}
	sleeping := actor.BusyWith == ActionSleep || actor.BusyWith == ActionNap
	if actor.Asleep && (!sleeping || actor.BusyUntil <= tick) {
		actor.Asleep, actor.WakeAt = false, 0 // Done sleeping, or doing something else: awake (night.go).
		if actor.BusyWith == ActionNap || !sleeping && was.BusyWith == ActionNap {
			b.napped(&actor, awakeFrom(actor), tick) // A nap isn't a night (sleep_length.go).
		} else {
			b.woke(actorID, &actor, tick) // hunger.go
		}
	}
	b.Entities[actorID] = actor
	if b.tableTurn(action) || quickHobby(action) {
		if game := b.gameOf(actorID); game != "" || quickHobby(action) {
			prompt := b.breakPrompt(actorID, &actor, action, tick)
			b.Entities[actorID] = actor
			return busy, false, prompt
		}
	}
	if actor.BusyWith == "" || actor.BusyUntil <= tick {
		return busy, false, ""
	}
	if action == ActionCabinet && !busy {
		return busy, false, "" // The coin's in: the game window opens before the go's minutes pass (job_cabinet.go).
	}
	if addressed {
		if _, ok := b.extraActivity(action); ok {
			return busy, false, ""
		}
		return busy, false, b.longStopMessage(actorID, action)
	}
	if prompt := b.breakPrompt(actorID, &actor, action, tick); prompt != "" {
		b.Entities[actorID] = actor
		return busy, false, prompt
	}
	return busy, true, ""
}

// MoveByMove reports an action taken one choice at a time, so there is no
// task to take up again after a break.
func MoveByMove(action ActionKind) bool {
	return quickHobby(action) || slices.Contains([]ActionKind{ActionCards, ActionBridge, ActionPoker, ActionFootball, ActionCricket, ActionSport, ActionDominoes, ActionBingo}, action)
}

// quickHobby is a moment's hobby, a minute at a time.
func quickHobby(action ActionKind) bool {
	return action == ActionBugs || action == ActionPet || action == ActionGarden || action == ActionPlot || action == ActionWildlife
}

// A resident keeps to a long action the same way. They let their turns pass
// until it is over, and a new long action starts its time.
func (b *Town) residentBusy(id string, tick int64) bool {
	actor := b.Entities[id]
	return actor.away(tick) || actor.BusyWith != "" && actor.BusyUntil >= tick
}

func (b *Town) trackResidentAction(id string, action ActionKind, tick int64) {
	if !b.MinuteClock || b.ClockRules < longActionsOnTownTime {
		return
	}
	actor := b.Entities[id]
	b.relieve(&actor, action, tick)
	b.tookDose(id, &actor, action, tick) // heavy_drink.go
	b.tookShow(id, &actor, action)       // stage_show.go
	b.tookRoom(id, &actor, action, tick) // night_rooms.go
	if actor.BusyWith == ActionStudy && actor.ReadingFrom != 0 {
		b.finishStudy(id, &actor, tick)
	}
	actor.BusyWith, actor.BusyUntil, actor.ReadingFrom = "", 0, 0
	if minutes := b.actionMinutes(id, action, 0); minutes > 0 {
		actor.BusyWith, actor.BusyUntil = action, tick+minutes-1
	}
	b.Entities[id] = actor
}

// The long action behind each resident event kind.
var residentLongAction = map[string]ActionKind{"actor_rested": ActionRest, "work_done": ActionWork, "plant_watered": ActionWater}

// growthHour is how many turns stand for one hour of plant growth.
func (b *Town) growthHour() int64 {
	if b.MinuteClock && b.ClockRules >= plantsOnTownTime {
		return 60
	}
	return 1
}

// stridesPerLevel is how many steps raise fatigue by one level. On the
// 24-turn day a step stands for a long walk, so each one counts. On town time
// twelve steps make a level, so walking for about an hour tires someone out.
func (b *Town) stridesPerLevel() int {
	if b.MinuteClock && b.ClockRules >= fatigueOnTownTime {
		return 12
	}
	return 1
}

// stepsSinceRest is how many fatigue-building steps the actor has taken
// since they last sat down, short of being tired.
func (b *Town) stepsSinceRest(actor SpatialEntity) int {
	return actor.Fatigue*b.stridesOf(actor) + actor.Strides
}

// How long relief and a heavy answer last. On the 24-turn day they count
// turns. On town time ReliefTurns and WeightTurns count minutes instead:
// relief is a quick feeling of about an hour, and a heavy answer is an
// everyday worry that takes a few hours to fade (group-talk-feelings.md §3).
func (b *Town) reliefLength() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 60
	}
	return reliefDuration
}

func (b *Town) weightLength() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 4 * 60
	}
	return weightDuration
}
