// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Up to three jobs share a week's working days, a day for each in turn, so no
// two shifts can overlap (docs/plans/town-calendar.md; owner, 28 December 2026:
// "you can only do up to 3"). Each day still has a real walk to its own workplace.
// Whoever plays keeps the jobs they had when they take another. Townsfolk keep
// theirs by nature, and when they're short of money.
const mostJobs = 3

var (
	keepsOldJob = seededNumber{"keeping a job beside a new one", 15, 45} // In a hundred.
	shortKeeps  = seededNumber{"another job for the money", 20, 40}      // More, when they're short.
)

// jobs are the jobs somebody has taken, the newest first.
func (e SpatialEntity) jobs() (jobs []*Contract) {
	for _, j := range []*Contract{e.Contract, e.SecondJob, e.ThirdJob} {
		if j != nil {
			jobs = append(jobs, j)
		}
	}
	return jobs
}

func (e *SpatialEntity) setJobs(jobs []*Contract) {
	e.Contract, e.SecondJob, e.ThirdJob = nil, nil, nil
	for i, at := range []**Contract{&e.Contract, &e.SecondJob, &e.ThirdJob} {
		if i < len(jobs) {
			*at = jobs[i]
		}
	}
}

func (e SpatialEntity) worksOn(floor string) bool {
	return slices.ContainsFunc(e.jobs(), func(j *Contract) bool { return j.Floor == floor })
}

// jobDay is which of so many jobs a day's for: the working days of each week, in turn.
func (b *Town) jobDay(id string, day int64, jobs int) int {
	worked := 0
	for slot := range (day - 1) % weekLength {
		if !b.freeSlot(id, slot) {
			worked++
		}
	}
	return worked % jobs
}

func (b *Town) contractOn(id string, day int64) *Contract {
	if c := b.covering(id, day); c != nil {
		return &c.Job // Somebody else's, for the day (shift_trade.go).
	}
	e := b.Entities[id]
	if e.SecondJob == nil || day < 1 {
		return e.Contract
	}
	jobs := e.jobs()
	return jobs[b.jobDay(id, day, len(jobs))]
}
func (b *Town) patternFor(id string, j Contract) string {
	return []string{"full", "part", "study", "split"}[b.rangeFor("week/"+id+"/"+j.Role, 0, 3)]
}
func (b *Town) appoint(id string, e *SpatialEntity, j Contract) {
	had := e.jobs()
	if len(had) == 0 && id != b.playerID() {
		if old, ok := b.ownPost(id); ok && b.isTownsfolk(id) && old.Duty.Action != "" {
			had = append(had, &old) // A post of the town's own making is kept the same way.
		}
	}
	jobs := []*Contract{&j}
	for _, old := range had {
		if old.Floor != j.Floor && len(jobs) < mostJobs && b.keepsJob(id, *e, *old, len(jobs)) {
			jobs = append(jobs, old)
		}
	}
	e.setJobs(jobs)
}

// keepsJob is whether somebody goes on with a job they had, beside so many others.
func (b *Town) keepsJob(id string, e SpatialEntity, old Contract, others int) bool {
	if id == b.playerID() {
		return true // They can leave any of them when they like (job_centre.go).
	}
	odds := b.numberOf(id, keepsOldJob) + 5*modifier(e.Careful)
	if b.hasMoney() && e.Money < b.moneyKeptBack(id) {
		odds += b.numberOf(id, shortKeeps)
	}
	return b.chance("jobs/keeps/"+id+"/"+old.Floor, uint64(townDay(b.now)), 100, int64(max(1, odds/others)))
}

// JobDays is each of the observer's jobs and the days of the week it's on, when they've
// more than one.
func (b Town) JobDays(scene Scene) (lines []string) {
	b.now = scene.tick
	id := scene.ObserverID
	jobs := b.Entities[id].jobs()
	if len(jobs) < 2 {
		return nil
	}
	for i, j := range jobs {
		var days []string
		for slot := range int64(weekLength) {
			if !b.freeSlot(id, slot) && b.jobDay(id, slot+1, len(jobs)) == i {
				days = append(days, b.calendarDay(slot).Weekday)
			}
		}
		lines = append(lines, b.fillPhrase("job-days", "{role}: {days}.", map[string]string{"role": capitalize(b.jobTitle(*j)), "days": joinAnd(days)}))
	}
	return lines
}
func (b *Town) contractedHours(id string, j Contract, z *Business) (int64, int64) {
	if c := b.covering(id, townDay(b.now)); c != nil && c.Job.Floor == j.Floor {
		return c.Start, c.End // shift_trade.go
	}
	start, end := int64(openingMinute), int64(closingMinute)
	if !b.isWorkplace(z) {
		k := b.kindOf(z)
		start, end = int64(k.Opens)*60, int64(k.Closes)*60
	}
	length := b.rangeFor("hours/"+j.Floor+"/"+id, 6*60, 9*60)
	pattern := b.patternFor(id, j)
	if pattern != "full" {
		length = b.rangeFor("short/"+j.Floor+"/"+id, 3*60, 5*60)
	}
	offset := int64(b.rangeFor("starts/"+id, 0, max(0, int(end-start)-length)))
	if pattern == "study" {
		offset = max(0, end-start-int64(length))
	}
	return b.adjustShift(id, start+offset, min(end, start+offset+int64(length)), start, end)
}
func (b *Town) shiftPay(id string, j Contract, tick int64) {
	z := b.businessOn(j.Floor)
	if z == nil || z.Shut {
		return
	}
	start, end := b.contractedHours(id, j, z)
	paidOff := b.onTimeOff(id, townDay(tick)) // time_off.go
	if end != b.ClockMinute(tick) || b.offWork(id, townDay(tick)) && !paidOff {
		return
	}
	e := b.Entities[id]
	if !paidOff && e.Attendance.Worked != townDay(tick) {
		return
	}
	fund := b.wageFund(z) // public_pay.go
	if b.isWorkplace(z) {
		fund = &b.WorkplaceMoney
	}
	wage := b.troubleWage(z, b.wageOf(j.Floor, id)) // trouble.go
	if wage == 0 {
		return
	}
	wage = b.coverPay(id, j, wage) // shift_trade.go
	b.pay(id, fund, max(1, wage*(end-start)/int64(b.rangeFor("full-hours/"+j.Floor, 7*60, 9*60))))
}

// The ordinary arrival and interruption checks still run on every turn.
func (b *Town) continueShift(before *Town, scope Scope, id string, tick int64, events []Event, scene Scene, serves bool, r *Result) {
	if r.Message == "" || r.Status != "accepted" {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	z, start, end, ok := b.shiftHere(id, tick)
	if !ok || z == nil || b.ClockMinute(tick)+1 >= end {
		r.ContinueWalk = false
		if !serves || !ok || z == nil {
			r.Message += "\n" + b.notOnShift(id)
		} // A planned shift announces the end after payroll.
		return
	}
	if serves {
		// Give the planner the next minute at a boundary, without asking the player.
		for _, part := range b.shiftPartsFor(id, start, end) {
			if part.End == b.ClockMinute(tick)+1 {
				r.ContinueWalk = false
				return
			}
		}
	}
	if noticed, _ := b.waitNoticed(before, scope, id, events, scene, tick); noticed {
		r.ContinueWalk = false
		return
	}
	for _, t := range scene.Targets {
		if serves {
			break // Left to get on with it, they see to whoever comes in (day_blocks.go).
		}
		if t.Ref != id && b.Entities[t.Ref].aware() && !b.employedAt(z, t.Ref) && b.Entities[t.Ref].Placement.Cell.FloorID == z.FloorID {
			r.ContinueWalk = false
			r.Message += "\n" + b.jobLine(id, "customer", nil)
			return
		}
	}
	e := b.Entities[id]
	// trackLongAction may already have offered this need. Carrying on
	// after that choice must advance the shift, even before the next meal.
	if need := b.breakNeed(id, e, tick, ActionWork, true); need != "" {
		if before.Entities[id].Pause.Offered != need {
			r.Message += b.breakPrompt(id, &e, ActionWork, tick)
			b.Entities[id] = e
			r.ContinueWalk = false
			return
		}
	} else if e.Attendance.OfferedMeal != townDay(tick) && b.lunchDue(id, e, start, end, tick) {
		e.Attendance.OfferedMeal = townDay(tick)
		b.Entities[id] = e
		r.Message += "\n" + b.jobLine(id, "pause-eat", nil)
		r.ContinueWalk = false
		return
	}
	r.ContinueWalk = !e.away(tick) && !e.down() && !slices.ContainsFunc(events, func(v Event) bool { return v.ActorID == id && v.Kind == "actor_hit" })
}

// notOnShift is why someone can't work a shift here now: it starts later,
// it's somewhere else, or it's over.
func (b *Town) notOnShift(id string) string {
	floor, _, start, end, ok := b.workShiftOf(id)
	minute := b.ClockMinute(b.now)
	if !ok || b.offWork(id, townDay(b.now)) || minute >= end {
		return b.jobLine(id, "end", nil)
	}
	if minute < start {
		return b.jobLine(id, "early", map[string]string{"start": fmt.Sprintf("%02d:%02d", start/60, start%60)})
	}
	if floor != b.Entities[id].Placement.Cell.FloorID {
		return b.jobLine(id, "elsewhere", nil)
	}
	return b.jobLine(id, "end", nil)
}

// MyShift reports only the observer's own appointment on the day seen.
func (b Town) MyShift(scene Scene) string {
	b.now = scene.tick
	id := scene.ObserverID
	day := townDay(b.now)
	_, _, start, end, ok := b.workShiftOf(id)
	if !ok {
		return b.jobLine(id, "seeking", nil)
	}
	if b.offWork(id, day) {
		return b.jobLine(id, "free-day", nil)
	}
	role := b.Career(id)
	if j := b.contractOn(id, day); j != nil {
		role = b.jobTitle(*j)
	}
	clock := func(m int64) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }
	return b.jobLine(id, "roster", map[string]string{"start": clock(start), "end": clock(end), "role": role})
}

// WorkPlace is where the observer has a job today, and whether they are there.
func (b Town) WorkPlace(scene Scene) (name string, there bool) {
	b.now = scene.tick
	floor := b.ownWork(scene.ObserverID)
	if floor == "" || b.offWork(scene.ObserverID, townDay(b.now)) {
		return "", false
	}
	at := b.Entities[scene.ObserverID].Placement.Cell
	return b.placeName(floor), at.FloorID == floor || b.inPlace(at, floor)
}

// WorkWays are the ways to do the task in reach beyond simply doing it, each a
// word for “work”. Serving is talk, so it has no questions or sorting to do.
func (b Town) WorkWays(scene Scene) []string {
	b.now = scene.tick
	ways := []string{"easy", "hard"}
	duties := b.tasksInReach(scene.ObserverID)
	if len(duties) == 0 || duties[0].Kind == "serving" {
		return ways
	}
	ways = append(ways, "choices")
	if sorts(duties[0], b.wordsFor(scene.ObserverID, duties[0].Action)) {
		ways = append(ways, "sort")
	}
	return ways
}

// Reserve time for an ordinary sitting before leaving for a late shift.
// The same study, travel, interruption and practice rules still apply.
func (b *Town) studyBeforeShift(id string, tick int64) (spatialEffect, bool) {
	day := townDay(tick)
	j := b.contractOn(id, day)
	if j == nil || b.patternFor(id, *j) != "study" || b.offWork(id, day) || b.homeOf(id) == nil || b.homeAt(b.Entities[id].Placement.Cell) != b.homeOf(id) {
		return spatialEffect{}, false
	}
	_, departure, _ := b.outingPlan(id, day)
	when := departure - b.readingMinutes(id) - int64(b.rangeFor("study-gap/"+id, 10, 45))
	if b.ClockMinute(tick) != when {
		return spatialEffect{}, false
	}
	effect, failure := b.planStudy(id)
	return effect, failure == nil
}
