// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

const ActionApply ActionKind = "apply"

func (b *Town) employedAt(z *Business, id string) bool {
	if z == nil {
		return false
	}
	if j := b.contractOn(id, townDay(b.now)); j != nil {
		return j.Floor == z.FloorID
	}
	return worksAt(z, id) || id == b.playerID() && b.PlayerJob != "" && b.isWorkplace(z)
}
func (b *Town) vacancy(z *Business, id string) (Contract, bool) {
	if z == nil || z.Shut || z.Worker == "" && z.Service == nil || b.employedAt(z, id) {
		return Contract{}, false
	}
	slots := b.rangeFor("vacancies/"+z.FloorID, 1, 1+len(z.Helpers))
	var options []Contract
	for _, j := range b.Postings {
		if j.Floor == z.FloorID {
			options = append(options, j)
		}
	}
	if len(options) == 0 {
		return Contract{}, false
	}
	for _, e := range b.Entities {
		if !e.Dead && (e.worksOn(z.FloorID)) {
			slots--
		}
	}
	if slots <= 0 {
		return Contract{}, false
	}
	return options[b.rangeFor("opening/"+id+"/"+z.FloorID, 0, len(options)-1)], true
}
func (b *Town) applyFor(id string, tick int64) (spatialEffect, *actionFailure) {
	return b.askEmployer(id, tick, b.businessAt(b.Entities[id].Placement.Cell), false)
}
func (b *Town) askEmployer(id string, tick int64, z *Business, posted bool) (spatialEffect, *actionFailure) {
	e := b.Entities[id]
	unavailable := func(key string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.jobLine(id, key, nil)}
	}
	if e.Leaving != nil || !e.aware() || b.isChild(id) || z == nil || z.Shut || e.HeldUntil != 0 {
		return unavailable("apply-where")
	}
	if b.barred(id, z, tick) {
		return spatialEffect{}, b.turnedAway(id)
	}
	// A second shift elsewhere doesn't make this employer a new one.
	// The menu tries this same action before it offers an application.
	if e.worksOn(z.FloorID) || b.employedAt(z, id) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-job-here", "You already work here.")
	}
	if len(e.jobs()) >= mostJobs && id == b.playerID() {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-jobs-three", "You have three jobs already. Leave one at the job centre first.")
	}
	boss := b.Entities[z.Worker]
	if posted && boss.Dead || !posted && (!boss.aware() || boss.away(tick) || boss.Placement.Cell.FloorID != z.FloorID) {
		return unavailable("apply-away")
	}
	j, open := b.vacancy(z, id)
	today := townDay(tick)
	key := "full"
	if open {
		key = "decline"
		stat := e.Careful
		if len(j.Duty.Practice) > 0 {
			level, _, _ := e.statPractice(j.Duty.Practice[0])
			stat = *level
		}
		if b.check("hiring/"+z.FloorID+"/"+id, uint64(today), b.rangeFor("standards/"+z.Worker, 8, 15), modifier(stat), modifier(boss.Warm), modifier(e.Charm), b.BodyModifier(id, tick), max(-coverRecordTo, min(coverRecordTo, e.Covered[z.FloorID]))) {
			key = "accept"
			b.appoint(id, &e, j)
			e.WorkTask = ""
			e.Attendance = e.Attendance.newJob()
			e.Record.Repute = 0
		}
	}
	e.AppliedDay = today
	return spatialEffect{kind: "job_asked", entityID: id, entity: e, message: b.jobLine(z.Worker, key, map[string]string{"role": j.Role}), payload: EventPayload{Target: z.Worker}}, nil
}
func (b *Town) applicationTurn(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	if e.AppliedDay == townDay(tick) || b.isChild(id) || e.away(tick) || e.BusyUntil >= tick || b.isStaffMember(id) {
		return spatialEffect{}, false
	}
	z := b.businessAt(e.Placement.Cell)
	if z == nil || b.employedAt(z, id) || z.Worker == "" {
		return spatialEffect{}, false
	}
	if !b.lookingForWork(id, tick) {
		return spatialEffect{}, false
	}
	if !slices.ContainsFunc(b.Postings, func(j Contract) bool { return j.Floor == z.FloorID }) {
		return spatialEffect{}, false
	}
	result, err := b.applyFor(id, tick)
	return result, err == nil
}

// Remove a former helper from the original roster when accepting a
// contract elsewhere. The staged minute must not edit the previous save.
func (b *Town) changePost(id string, e SpatialEntity) {
	if e.Contract == nil || b.Entities[id].Contract == e.Contract {
		return
	}
	b.releasePost(id, e)
}
func (b *Town) releasePost(id string, e SpatialEntity) {
	if id == b.playerID() {
		b.PlayerJob, b.PlayerWork = "", nil
		for _, j := range e.jobs() {
			if j.Floor == b.InteriorID {
				b.PlayerJob, b.PlayerWork = j.Role, &j.Duty
			}
		}
		return
	}
	if i := slices.IndexFunc(b.hands, func(h Hand) bool { return h.ID == id }); i >= 0 {
		b.keepRoutes(e.AppliedDay)
		b.hands = slices.Delete(slices.Clone(b.hands), i, i+1)
		b.Businesses = slices.Clone(b.Businesses)
		b.putWorkforce()
		return
	}
	for n := range b.Businesses {
		z := &b.Businesses[n]
		if b.notShop(z) && z.Service == nil {
			continue
		}
		i := slices.Index(z.Helpers, id)
		if i < 0 {
			continue
		}
		b.keepRoutes(e.AppliedDay)
		b.Businesses = slices.Clone(b.Businesses)
		z = &b.Businesses[n]
		z.Helpers = slices.Delete(slices.Clone(z.Helpers), i, i+1)
		if len(z.Roles) > i {
			z.Roles = slices.Delete(slices.Clone(z.Roles), i, i+1)
		}
		return
	}
}

// Willingness varies with the day. Keeping a shop takes priority over
// changing jobs. A day off can give a worker time to look elsewhere.
func (b *Town) lookingForWork(id string, tick int64) bool {
	e := b.Entities[id]
	if e.Leaving != nil || e.AppliedDay == townDay(tick) || b.isChild(id) || b.isStaffMember(id) || !b.isTownsfolk(id) {
		return false
	}
	if old := b.workplaceOf(id); old != nil && (old.Worker == id || b.notShop(old) && old.Service == nil) {
		return false
	} else if b.closedForAWhile(old) {
		return true // Its helpers look for work (trouble.go).
	}
	if b.worksShifts(id) && (e.Curious < b.rangeFor("job-change/"+id, traitMiddle, maxStat) || !b.offWork(id, townDay(tick))) {
		return false
	}
	return b.chance("look-for-work/"+id, uint64(townDay(tick)), maxStat, int64(e.Careful))
}

// Visit an open door by the usual route. The keeper can be away by
// the time the applicant arrives, or the job may already have gone.
func (b *Town) jobVisit(id string, tick int64) string {
	if !b.lookingForWork(id, tick) {
		return ""
	}
	if z := b.publicPlace("job-centre"); z != nil && b.openAt(z, tick) && b.check("notice board/"+id, uint64(townDay(tick)), b.rangeFor("ask around/"+id, 8, 14), modifier(b.Entities[id].Careful)) {
		return z.FloorID
	}
	var places []string
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if !b.placeOpen(z.FloorID, tick) || b.barred(id, z, tick) {
			continue
		}
		if _, ok := b.vacancy(z, id); ok {
			places = append(places, z.FloorID)
		}
	}
	if len(places) == 0 {
		return ""
	}
	return places[seededSample(b.Seed, "visit-employer/"+id, uint64(townDay(tick)))%uint64(len(places))]
}

// A change of roster must not move today's other departures into the
// past. Keep assigned carriers by identity across the edit and a save.
// A departure still falls back to the normal draw if its carrier left.
type DispatchPlan struct {
	Day     int64
	Carrier map[string]string
}

func (b *Town) keepRoutes(day int64) {
	if day <= 0 || !b.hasSupplyChains() {
		return
	}
	p := &DispatchPlan{Day: day, Carrier: map[string]string{}}
	for _, route := range b.supplyChainsOn(day) {
		p.Carrier[route.customer.FloorID] = route.carrier
	}
	b.Dispatch = p
}
func (b *Town) firstCarrier(to string, team []string, day int64) uint64 {
	if p := b.Dispatch; p != nil && p.Day == day {
		if i := slices.Index(team, p.Carrier[to]); i >= 0 {
			return uint64(i)
		}
	}
	return uint64(b.rota(to, len(team), day)) // Another of them every day (chain_parts.go).
}
