// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const ActionJobs ActionKind = "job_board"

var jobsIDs = []string{"job-centre-names", "board-post", "board-desk", "board-work", "board-rough", "board-good", "board-left", "board-notice", "board-finished", "board-gone", "board-empty", "board-list"}

func (b *Town) addExchange(row catalog.StreetBusiness, reserved int) {
	for _, t := range row.Work {
		if t.Duty.Action != "keep" {
			continue
		}
		role := b.phrase("board-post", "employment clerk")
		t.Roles = []string{"", role}
		t.Words.Moments = nil
		t.Words.Verb, t.Words.Doing, t.Words.Done = "file", "filing", "filed"
		t.Words.Thing = b.phrase("board-work", "the vacancies")
		t.Words.Rough = b.phrase("board-rough", "One notice is out of date.")
		t.Words.Good = b.phrase("board-good", "The work notices are in order.")
		b.addService(BusinessKind{"job-centre", b.serviceName("job-centre"), role, b.rangeFor("exchange/open", 7, 9), b.rangeFor("exchange/close", 16, 18), t.Duty.Equipment}, []catalog.PlaceTask{t}, []string{role}, b.phrase("board-desk", "notice board"), reserved)
		return
	}
}

func (b *Town) exchangeOpen(id string) bool {
	z := b.publicPlace("job-centre")
	e := b.Entities[id]
	return z != nil && e.Placement.Cell.FloorID == z.FloorID && b.openAt(z, b.now) && !b.isChild(id) && e.aware() && e.HeldUntil == 0
}

type jobNotice struct {
	text  string
	place *Business
}

func (b *Town) notices(id string) []jobNotice {
	if !b.exchangeOpen(id) || b.Entities[id].Leaving != nil {
		return nil
	}
	e := b.Entities[id]
	var out []jobNotice
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.barred(id, z, b.now) || e.Contract != nil && e.Contract.Floor == z.FloorID || e.SecondJob != nil && e.SecondJob.Floor == z.FloorID {
			continue
		}
		if j, ok := b.vacancy(z, id); ok {
			out = append(out, jobNotice{"apply for " + b.jobTitle(j), z})
		}
	}
	return out
}
func (b *Town) leaveChoices(id string) []string {
	e := b.Entities[id]
	if e.Leaving != nil {
		return nil
	}
	var out []string
	for _, post := range []*Contract{e.Contract, e.SecondJob} {
		if post != nil {
			out = append(out, "leave "+b.jobTitle(*post))
		}
	}
	if e.Contract == nil && !b.isStaffMember(id) && !b.isOfficer(id) {
		z := b.workplaceOf(id)
		if b.handOf(id) != nil || z != nil && z.Worker != id {
			out = append(out, "leave "+b.Career(id))
		}
	}
	return out
}
func (b *Town) jobsOptions(id string) []string {
	if !b.exchangeOpen(id) {
		return nil
	}
	out := []string{"list"}
	for _, n := range b.notices(id) {
		out = append(out, n.text)
	}
	return append(out, b.leaveChoices(id)...)
}
func (b *Town) jobsAction(id, cmd string) (spatialEffect, *actionFailure) {
	if b.exchangeOpen(id) {
		e := b.Entities[id]
		if cmd == "list" {
			var jobs []string
			for _, n := range b.notices(id) {
				jobs = append(jobs, "jobs "+n.text)
			}
			line := b.phrase("board-empty", "There are no openings today.")
			if len(jobs) > 0 {
				line = b.phrase("board-list", "The board lists these openings.") + "\n" + strings.Join(jobs, ".\n") + "."
			}
			return spatialEffect{kind: "jobs_read", entityID: id, entity: e, message: line}, nil
		}
		for i, leave := range b.leaveChoices(id) {
			if strings.EqualFold(cmd, leave) {
				e.AppliedDay = townDay(b.now)
				second := i != 0
				if floor, _, start, end, ok := b.workShiftOf(id); ok && !b.offWork(id, townDay(b.now)) && b.ClockMinute(b.now) >= start && b.ClockMinute(b.now) < end {
					chosen := e.Contract
					if second {
						chosen = e.SecondJob
					}
					if chosen == nil || chosen.Floor == floor {
						e.Leaving = &JobNotice{End: tickAt(townDay(b.now), end), Second: second}
						return spatialEffect{kind: "job_notice", entityID: id, entity: e, message: b.phrase("board-notice", "You will leave at the end of the shift.")}, nil
					}
				}
				endJob(&e, second)
				return spatialEffect{kind: "job_left", entityID: id, entity: e, message: b.phrase("board-left", "You give up the post.")}, nil
			}
		}
		for _, n := range b.notices(id) {
			if strings.EqualFold(cmd, n.text) {
				return b.askEmployer(id, b.now, n.place, true)
			}
		}
	}
	return spatialEffect{}, b.actionUnavailable("board-gone", "That post is unavailable.")
}

func (b *Town) exchangeTurn(id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	if e.AppliedDay == townDay(tick) || !b.exchangeOpen(id) || !b.freeForService(id) || b.serviceShift(id) != nil {
		return spatialEffect{}, false
	}
	if choices := b.leaveChoices(id); len(choices) > 0 && e.Record.Repute < 0 && b.check("leave/"+id, uint64(townDay(tick)), b.rangeFor("leave threshold/"+id, 15, 20), modifier(e.Curious), -modifier(e.Careful)) {
		r, f := b.jobsAction(id, choices[b.rangeFor("leave post/"+id, 0, len(choices)-1)])
		return r, f == nil
	}
	if !b.lookingForWork(id, tick) {
		return spatialEffect{}, false
	}
	options := b.notices(id)
	if len(options) == 0 {
		return spatialEffect{}, false
	}
	n := options[b.rangeFor("notice/"+id, 0, len(options)-1)]
	r, f := b.askEmployer(id, tick, n.place, true)
	return r, f == nil
}

// Leave only the post named. Pay for the last shift still comes from the
// original employer, before the vacancy opens.
type JobNotice struct {
	End    int64
	Second bool
}

func endJob(e *SpatialEntity, second bool) {
	if !second {
		e.Contract = e.SecondJob
	}
	e.SecondJob = nil
	e.WorkTask = ""
	e.Attendance = Attendance{}
	e.Record.Repute = 0
	e.Leaving = nil
}
func (b *Town) finishNotice(id string) {
	e := b.Entities[id]
	if e.Leaving == nil {
		return
	}
	endJob(&e, e.Leaving.Second)
	b.releasePost(id, e)
	b.Entities[id] = e
	b.note(id, "notice_finished", EventPayload{})
}
