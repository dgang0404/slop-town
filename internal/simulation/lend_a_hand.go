// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Lending a hand at work (docs/plans/depth.md, item 9, second step; owner
// decision of 7 December 2026: thanks and skill, no pay yet). In a
// sized town anyone can ask a workplace worker who is on duty
// “Could I lend a hand with the work?”:
//   - Most say yes and ask them to knead the dough at the prep bench. Someone
//     prickly sometimes keeps it in hand, by the seed.
//   - Kneading there that day, with the worker in sight, finishes it. The
//     worker thanks them, is pleased, and warms to them. The kneading itself
//     is the practice, as always: strength, and the knead learned.
//   - Once a day. The task shows in tasks until it's done.
//
// The same rules hold for anyone who asks.
//
// Up to the task (owner request, 7 December 2026). The work
// asks for the stats its task uses, from the catalog: kneading is the bake
// task, so strength and coordination. Someone short in either is turned down
// kindly, in words, “It's heavy work, the kneading.” or “It takes a knack,
// shaping the dough.”, and can come back once they're up to it. Kneading alone
// practises both (from version 208). Nothing is shown as a number.
// handNeed is how much of each stat a task asks of a helper, out of 10.
const handNeed = 4

const (
	workIntent = "ask_work"
)

// WorkLine asks a worker on duty for something to do.
var WorkLine = SpeechLine{Topic: "work", Intent: workIntent, Tone: "warm"}

var lendHandPhraseIDs = []string{"work-offer", "work-yes", "work-no", "work-done-today", "work-thanks", "task-open-work", "task-done-work"}

var handTaskPhraseIDs = []string{"work-too-heavy", "work-needs-knack", "work-not-up-to"}

// handTaskStats are the stats the work asks for, from its row in the catalog.
func (b *Town) handTaskStats() []string {
	task := b.handTask()
	for _, post := range b.staffPosts() {
		j := b.WorkJobs[post.Role]
		for _, d := range []catalog.Duty{j.Prep, j.Front} {
			if d.Action == task && len(d.Practice) > 0 {
				return d.Practice
			}
		}
	}
	return []string{"strength", "coordination"}
}

// handTask is the work a helper is given: the making, or where nothing is
// made (a school, a library), the keeper's own work.
func (b *Town) handTask() string {
	if task := b.makingAction(); task != "" {
		return task
	}
	for _, post := range b.staffPosts() {
		j := b.WorkJobs[post.Role]
		for _, d := range []catalog.Duty{j.Prep, j.Front} {
			if d.Action != "" {
				return d.Action
			}
		}
	}
	return ""
}

// handTaskWords fills a line's slots with that work.
func (b *Town) handTaskWords(extra map[string]string) map[string]string {
	words := b.taskWords(b.handTask(), extra)
	if b.makingAction() == "" {
		words["bench"] = words["station"] // Where that work is done: the desk, the shelves.
	}
	return words
}

// shortFor is the first stat the speaker hasn't enough of for the task, if any.
func (b *Town) shortFor(speaker string) string {
	e := b.Entities[speaker]
	for _, stat := range b.handTaskStats() {
		if level, _, _ := e.statPractice(stat); *level < handNeed {
			return stat
		}
	}
	return ""
}

// notUpToWords is how a worker turns down a helper who isn't up to the task.
func (b *Town) notUpToWords(stat string) string {
	switch stat {
	case "strength":
		return b.fillPhrase("work-too-heavy", "It's heavy work, the "+b.Tasks[b.handTask()].Doing+". Maybe another time.", b.handTaskWords(nil))
	case "coordination":
		return b.fillPhrase("work-needs-knack", "It takes a knack, "+b.Tasks[b.handTask()].Doing+" "+b.Tasks[b.handTask()].Thing+". Maybe another time.", b.handTaskWords(nil))
	}
	return b.phrase("work-not-up-to", "Thanks, but it's not work I can hand over just now.")
}

// canOfferHand reports whether the speaker may ask this listener for work now.
func (b *Town) canOfferHand(speaker, listener string) bool {
	return b.MinuteClock && speaker != listener &&
		b.isStaffMember(listener) && b.onShift(listener) && !b.isChild(speaker)
}

// onShift reports whether a worker's shift is on now and they're up and about.
func (b *Town) onShift(id string) bool {
	e := b.Entities[id]
	j, ok := b.WorkJobs[b.role(id)]
	return ok && e.Kind == Actor && e.aware() && shiftIncludes(j, b.ClockMinute(b.now))
}

// workReply is how a worker answers, and whether they gave the speaker work.
func (b *Town) workReply(speaker, listener string) (string, bool) {
	e, today := b.Entities[speaker], townDay(b.now)
	if e.HelpedDay == today {
		return b.phrase("work-done-today", "You've done plenty today. Thank you."), false
	}
	if stat := b.shortFor(speaker); stat != "" {
		return b.notUpToWords(stat), false // Up to the task, or not.
	}
	if b.prickly(listener) && seededSample(b.Seed, "lend-hand/"+listener+"/"+speaker, uint64(today))%2 == 0 {
		return b.phrase("work-no", "Thanks, but I've got it in hand."), false
	}
	return b.fillPhrase("work-yes", "You could {verb} {thing} at the {bench} for me.", b.handTaskWords(nil)), true
}

// takeOnWork remembers that the speaker said they'd help.
func (b *Town) takeOnWork(event Event) {
	if !event.Payload.Dialogue.WorkGiven {
		return
	}
	e := b.Entities[event.ActorID]
	e.HelpingFor, e.HelpingDay = event.Payload.Target, townDay(event.Tick)
	b.Entities[event.ActorID] = e
}

// helpedWith reports whose work this knead finishes, if any.
func (b *Town) helpedWith(view Observation, actor SpatialEntity) string {
	worker := actor.HelpingFor
	if worker == "" || actor.HelpingDay != townDay(b.now) || actor.HelpedDay == actor.HelpingDay {
		return ""
	}
	if !view.hasTarget(worker) {
		return "" // They thank whoever they saw do it.
	}
	return worker
}

// thankForWork pleases the worker the actor helped.
func (b *Town) thankForWork(event Event) {
	worker := event.Payload.WorkHelped
	if worker == "" {
		return
	}
	person := b.Entities[worker]
	feel(&person.Pleased, &person.PleasedFade, &person.Embarrassed, &person.EmbarrassedFade, b.pleasedStepFor(worker), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[worker] = person
	b.kindnessDone(worker, event.ActorID, kindHand, event.Tick) // To thank them for again (kindness.go).
	b.warmTo(worker, event.ActorID)
}

func (b *Town) workThanks(worker string) string {
	speaker := capitalize(b.theName(worker))
	return b.fillPhrase("work-thanks", speaker+" nods. “That's a real help, thank you.”", map[string]string{"speaker": speaker})
}

// openWork is the work this character took on today and hasn't done.
func (b *Town) openWork(actor string, today int64) []string {
	e := b.Entities[actor]
	if e.HelpingFor == "" || e.HelpingDay != today || e.HelpedDay == today {
		return nil
	}
	return []string{b.fillPhrase("task-open-work", "{Verb} {thing} at the {bench} for {worker}.",
		b.handTaskWords(map[string]string{"worker": b.theName(e.HelpingFor)}))}
}

// doneWork is the work this character finished today.
func (b *Town) doneWork(actor string, today int64) []string {
	e := b.Entities[actor]
	if e.HelpingFor == "" || e.HelpedDay != today {
		return nil
	}
	return []string{b.fillPhrase("task-done-work", "{Done} {thing} for {worker}.", b.handTaskWords(map[string]string{"worker": b.theName(e.HelpingFor)}))}
}

func (b *Town) validHelping(id string, e SpatialEntity) error {
	if e.HelpingFor == "" && e.HelpingDay == 0 && e.HelpedDay == 0 {
		return nil
	}
	if e.Kind != Actor || !b.isStaffMember(e.HelpingFor) || e.HelpingDay < 1 ||
		(e.HelpedDay != 0 && e.HelpedDay != e.HelpingDay) || e.HelpingFor == id {
		return fmt.Errorf("invalid work taken on by %q", id)
	}
	return nil
}
