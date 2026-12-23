// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// A shop closed for good opens again under somebody new (roadmap step 6's
// leftovers; docs/plans/hidden-purposes.md). Its old keeper, out of work, looks
// for work as anyone does (apply.go). Some days on, a grown-up townsperson with
// no work takes the shop on, by the same rule for whoever it is; with nobody
// free just then, it waits a few days more.
const (
	reopenLeast, reopenMost           = 4, 14 // Days after it closed.
	reopenAgainLeast, reopenAgainMost = 3, 7  // Days more, with nobody free.
)

// Seeded: each draws its own (seeded_number.go).
var reopenMinute = seededNumber{"reopen minute", 7 * 60, 9*60 + 30} // The morning they take it on.

// reopenTick is a seeded morning some days after a tick.
func (b *Town) reopenTick(stream string, after int64, least, most int) int64 {
	return tickAt(townDay(after)+int64(b.rangeFor(stream, least, most)), b.minutesOf(stream, reopenMinute))
}

// freeToTakeOn are the grown-up townsfolk who could take on a shop: those
// with no work, or else those working for somebody else who fancy a change,
// by the rule anyone changes jobs by (apply.go). Keepers and the workplace's
// own staff stay where they are.
func (b *Town) freeToTakeOn(old string) []string {
	var idle, change []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if id == old || e.Dead || e.HeldUntil != 0 || e.Leaving != nil || b.isChild(id) || b.isStaffMember(id) || b.keepsAShop(id) {
			continue
		}
		switch {
		case !b.worksShifts(id):
			idle = append(idle, id)
		case e.Curious >= b.rangeFor("job-change/"+id, traitMiddle, maxStat):
			change = append(change, id)
		}
	}
	if len(idle) > 0 {
		return idle
	}
	return change
}

// keepsAShop reports whether someone keeps a business that's open.
func (b *Town) keepsAShop(id string) bool {
	return slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Worker == id && !bz.Shut })
}

// reopen is the morning somebody new takes on a shop closed for good.
func (b *Town) reopen(i int, tick int64) {
	p := b.Purposes[i]
	j := slices.IndexFunc(b.Businesses, func(bz Business) bool { return bz.Shut && bz.Worker == p.Keeper })
	if j < 0 {
		b.changePurpose(i, func(p *Purpose) { p.Reopens = 0 }) // Nothing left to reopen.
		return
	}
	free := b.freeToTakeOn(p.Keeper)
	if len(free) == 0 {
		b.changePurpose(i, func(p *Purpose) {
			p.Reopens = b.reopenTick(fmt.Sprint("purpose/", i, "/reopens/", p.Reopens), tick, reopenAgainLeast, reopenAgainMost)
		})
		return
	}
	who := free[b.rangeFor(fmt.Sprint("purpose/", i, "/reopener"), 0, len(free)-1)]
	if e := b.Entities[who]; b.worksShifts(who) { // They leave the work they had.
		e.Contract, e.SecondJob, e.WorkTask, e.Attendance, e.Leaving = nil, nil, "", Attendance{}, nil
		b.releasePost(who, e)
		b.Entities[who] = e
	}
	b.Businesses = slices.Clone(b.Businesses)
	b.Businesses[j].Worker, b.Businesses[j].Shut = who, false
	b.changePurpose(i, func(p *Purpose) { p.Reopened = who })
	door := b.Entities[p.Trace]
	door.CloseDetail = b.fillPhrase(storyPrefix[p.Kind]+p.Story+"-sign-reopened", "a card in the window: “Open again, under {new}”",
		map[string]string{"new": b.Entities[who].Name})
	b.Entities[p.Trace] = door
	b.note(who, "shop_taken_on", EventPayload{Target: p.Keeper})
}

// validReopening checks a shop's reopening: only one closed for good, by
// somebody else.
func (b *Town) validReopening(p Purpose) error {
	if p.Reopens == 0 && p.Reopened == "" {
		return nil
	}
	if p.Kind != purposeDecision || p.Ended != endedChanged || b.handsOn(p) || p.Reopened == p.Keeper ||
		p.Reopened != "" && b.Entities[p.Reopened].Kind != Actor {
		return fmt.Errorf("invalid reopening in %q", p.Story)
	}
	return nil
}
