// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

type Proficiency struct {
	Skill, Practice int
	Last            int64
}
type WorkRecord struct {
	Repute        int
	Skills        map[string]Proficiency
	Grade, Effort int
	Kind          string
	Next          int64
	Mistake       string
	SawAt         int64
}

const (
	mishap = iota + 1
	poor
	partial
	sound
	fine
)

func (b *Town) effort(id string, tick int64, choice string) int {
	e := b.Entities[id]
	switch choice {
	case "easy":
		return b.rangeFor("ease/"+id, 1, calmLevel)
	case "hard":
		return b.rangeFor("push/"+id, focusedLevel, maxStat)
	}
	return max(1, min(maxStat, (b.rangeFor("effort/"+id, 1, maxStat)+e.Careful)/2+e.Mood))
}

// The natural extremes of the die still stand. Distance from the target
// separates a close call from a bad mistake or particularly fine work.
func (b *Town) workCheck(id string, d catalog.Duty, tick int64, effort, decision int) int {
	return b.workCheckDie(id, d, tick, effort, decision, 0)
}

// workCheckDie is the check with the die given, when a job's mini-game stands
// in for it (job_games.go); 0 rolls it.
func (b *Town) workCheckDie(id string, d catalog.Duty, tick int64, effort, decision, given int) int {
	e := b.Entities[id]
	skill := e.Record.Skills[d.Kind]
	sum := 0
	for _, name := range d.Practice {
		level, _, _ := e.statPractice(name)
		sum += modifier(*level)
	}
	stat := sum / max(1, len(d.Practice))
	if d.Kind == "making" {
		stat += modifier(e.Coordination) + modifier(e.Intellect) + modifier(e.Strength) + e.MakingBouts*b.rangeFor("knack/"+id, 2, 4)
	}
	personal := modifier(e.Outgoing)
	if d.Kind != "serving" {
		personal = -personal
	}
	stream := "task/check/" + id + "/" + d.Action
	target := b.rangeFor("demand/"+d.Action, 8, 13) + max(0, slices.Index(Difficulties, b.difficulty()))
	if b.harderWork(id, d.Kind) {
		target += harderBy // The boss hands the skilled the harder jobs.
	}
	bonus := stat + skill.Skill + min(skill.Practice, modifier(maxStat)) + modifier(effort) + e.Mood + personal + decision + b.BodyModifier(id, tick)
	die := int(seededSample(b.Seed, stream, uint64(tick))%20) + 1
	hit := b.check(stream, uint64(tick), target, bonus)
	if given > 0 {
		die = given
		hit = die == 20 || die != 1 && die+bonus >= target
	}
	margin := die + bonus - target
	if hit {
		if die == 20 || margin >= b.rangeFor("fine/"+id, 4, 7) {
			return fine
		}
		return sound
	}
	if die == 1 || margin <= -b.rangeFor("slip/"+id, 6, 10) {
		return mishap
	}
	if margin >= -b.rangeFor("close/"+id, 2, 4) {
		return partial
	}
	return poor
}
func (b *Town) learnTask(id string, e *SpatialEntity, kind string, tick int64, limit int, shown bool) {
	r := &e.Record
	p := r.Skills[kind]
	if p.Skill >= limit || !shown && p.Last > 0 && tick-p.Last < int64(b.rangeFor("practice/"+id, 40, 85)) {
		return
	}
	p.Practice++
	p.Last = max(1, tick)
	if shown || p.Practice >= b.rangeFor("sessions/"+id+"/"+kind, 2, 5) {
		p.Skill++
		p.Practice = 0
	}
	r.Skills = maps.Clone(r.Skills)
	if r.Skills == nil {
		r.Skills = map[string]Proficiency{}
	}
	r.Skills[kind] = p
}
func (b *Town) resolveTask(id string, e *SpatialEntity, d catalog.Duty, tick int64, choice string, decision int) int {
	return b.resolveTaskDie(id, e, d, tick, choice, decision, 0)
}

// resolveTaskDie is resolveTask with a job's mini-game standing in for the die.
func (b *Town) resolveTaskDie(id string, e *SpatialEntity, d catalog.Duty, tick int64, choice string, decision, given int) int {
	effort := b.effort(id, tick, choice)
	grade := b.workCheckDie(id, d, tick, effort, decision, given)
	// What they chose shows in how it ends: more wrong than right never comes
	// out well, and getting it right never comes out badly (work_choices.go).
	answered := slices.Contains(taskAnswers, choice) && given == 0
	switch {
	case answered && decision < 0:
		grade = min(grade, partial)
	case answered && decision >= 2:
		grade = max(grade, sound)
	}
	e.Record.Grade, e.Record.Effort, e.Record.Kind = grade, effort, d.Kind
	b.review(id, e, grade, tick)
	b.learnTask(id, e, d.Kind, tick, b.rangeFor("mastery/"+id, 4, 7), false)
	if grade >= sound && b.harderWork(id, d.Kind) {
		b.extraPractice(id, e, d.Kind, b.rangeFor("mastery/"+id, 4, 7)) // A harder job done well teaches twice over.
	}
	if effort >= focusedLevel {
		e.ActiveMinutes += b.rangeFor("pushed/"+id, 4, 12)
	}
	if grade == mishap {
		feel(&e.Embarrassed, &e.EmbarrassedFade, &e.Pleased, &e.PleasedFade, b.embarrassedStepOf(id, *e), FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed)
	}
	return grade
}
func (b *Town) afterTask(id string, tick int64) {
	e := b.Entities[id]
	r := e.Record
	front := r.Kind == "serving"
	if front && e.Outgoing <= introvertedLevel || !front && e.Outgoing >= outgoingLevel {
		b.strain(id, b.rangeFor("wear/"+id, 1, 2))
	} else {
		e.recoverSocially(b.socialStep(), b.socialStep())
		b.Entities[id] = e
	}
	if r.Grade != fine && r.Grade != mishap {
		return
	}
	for _, other := range b.peopleOn(e.Placement.Cell.FloorID) {
		o := b.Entities[other]
		if id == other || !o.aware() || o.away(tick) || !inReach(o.Placement.Cell, e.Placement.Cell) || e.HiddenBehind != "" {
			continue
		}
		if r.Grade == fine {
			if b.likes(other, id) || o.Warm >= b.rangeFor("thanks/"+id, traitMiddle, maxStat) {
				b.warmTo(other, id)
			}
			continue
		}
		if o.Perception >= b.rangeFor("saw-slip/"+other+"/"+id, 1, maxStat) {
			o.Record.Mistake = id
			o.Record.SawAt = tick
			b.Entities[other] = o
		}
	}
}
func (b *Town) taskRound(id string, e *SpatialEntity, tick int64) {
	if tick < e.Record.Next {
		return
	}
	z := b.businessAt(e.Placement.Cell)
	if z == nil {
		return
	}
	var d catalog.Duty
	if b.isStaffMember(id) {
		d = b.assignedDuty(id, b.role(id), tick)
		if d.Action == b.makingAction() {
			return
		} // The daily batch has its own round.
	} else if j := b.contractOn(id, townDay(tick)); j != nil {
		d = j.Duty
	} else if h := b.handOf(id); h != nil {
		d = b.handDuty(h)
	} else if t, ok := b.roleTask(z, id); ok {
		d = t.Duty
	}
	if d.Action == "" {
		return
	}
	b.resolveTask(id, e, d, tick, "", 0)
	e.Record.Next = tick + int64(b.rangeFor("interval/"+id, 25, 65))
	b.Entities[id] = *e
	b.afterTask(id, tick)
	*e = b.Entities[id]
}

// Harder work (owner, 24 December 2026: "pair harder tasks with extra
// practice"). Once someone is skilled at a kind of work, a seeded two or
// three, the boss gives them the harder jobs: the check's target rises,
// and a harder job done soundly or better counts twice toward practice.
// The same for townsfolk and player.
const harderBy = 2 // How much harder the harder jobs are, in docs/plans/fixed-numbers.md.

func (b *Town) harderWork(id, kind string) bool {
	return b.Entities[id].Record.Skills[kind].Skill >= b.rangeFor("harder/"+id, 2, 3)
}

// extraPractice adds a second session's practice, up to the limit.
func (b *Town) extraPractice(id string, e *SpatialEntity, kind string, limit int) {
	p := e.Record.Skills[kind]
	if p.Skill >= limit {
		return
	}
	p.Practice++
	if p.Practice >= b.rangeFor("sessions/"+id+"/"+kind, 2, 5) {
		p.Skill++
		p.Practice = 0
	}
	e.Record.Skills = maps.Clone(e.Record.Skills)
	e.Record.Skills[kind] = p
}
