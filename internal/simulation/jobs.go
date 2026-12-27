// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

// Stats in residents' jobs (docs/plans/stats.md, owner decision 4: a
// resident's job draws on, and trains, the stats it uses). The workers' round
// takes them between the prep area inside the door and the shopfront outside
// it. While they're on duty at a station, the work there is practice for the
// stats it uses:
//   - The baker works dough at the prep bench (strength and coordination) and
//     serves at the shopfront (charm).
//   - The porter hauls in the prep area (strength) and keeps an eye on the
//     door and the street at the shopfront (perception).
//
// A job is steady practice, not a burst of it: each stat counts one session a
// town day from work, so a worker rises a level every few working days.
// It runs on town time only; the 24-turn day has no hours to count.
// Practice never decides whether the work happens: a worker at any level, or
// any outgoing level, does the same round.
const (
	jobGap  = minutesPerDay // Minutes between sessions of practice from work.
	maxStat = 10            // Every stat's top level.
)

// statPractice gives a stat's level, its count of sessions, and when the last
// session was.
func (e *SpatialEntity) statPractice(stat string) (level, sessions *int, last *int64) {
	switch stat {
	case "strength":
		return &e.Strength, &e.StrengthPractice, &e.StrengthTick
	case "intellect":
		return &e.Intellect, &e.IntellectPractice, &e.IntellectTick
	case "charm":
		return &e.Charm, &e.CharmPractice, &e.CharmTick
	case "coordination":
		return &e.Coordination, &e.CoordinationPractice, &e.CoordinationTick
	}
	return &e.Perception, &e.PerceptionPractice, &e.PerceptionTick
}

// onDutyAt is the station a worker is working at now: "prep", "shopfront" or
// nothing when they're on the way, resting or the workplace is shut. On a day
// off they're only visiting, wherever they stand (days_off.go).
func (b *Town) onDutyAt(id string, tick int64) string {
	e := b.Entities[id]
	if e.away(tick) || e.Kind != Actor || e.Dead || e.Seated || e.Fatigue >= fatigueLimit || e.HiddenBehind != "" {
		return ""
	}
	goal, station := b.shiftStation(id, tick)
	if e.Placement.HolderID != "" || e.Placement.Cell != goal || b.offWork(id, townDay(tick)) {
		return ""
	}
	return station
}

// workPractice lets each worker's job train the stats it uses.
func (b *Town) workPractice(tick int64) {
	if !b.MinuteClock {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, post := range b.staffPosts() {
		id := prefix + post.LocalID()
		trains := b.assignedDuty(id, post.Role, tick).Practice
		b.trainAtWork(id, trains, tick)
	}

	b.handsPractise(tick) // staff.go

	for i := range b.Businesses {
		shop := &b.Businesses[i]
		if b.isWorkplace(shop) {
			continue // Its staff and hands train at their stations (staff.go).
		}
		for _, id := range staffOf(shop) { // Helpers too (staff.go).
			e := b.Entities[id]
			door := b.Entities[shop.Door]
			if !b.openAt(shop, tick) || door.Kind != Door || door.Gone || e.Seated || e.Dead || e.HiddenBehind != "" || e.Fatigue >= fatigueLimit {
				continue
			}
			task, spot, ok := b.workSpot(shop, id) // place_work.go
			switch {
			case ok && e.Placement.Cell == spot:
				b.trainAtWork(id, task.Duty.Practice, tick) // At their own task.
			case inReach(e.Placement.Cell, shop.Entry):
				b.trainAtWork(id, b.BusinessDuty.Practice, tick) // By the door, as everyone who works a shop.
			}
		}
	}
}
func (b *Town) trainAtWork(id string, trains []string, tick int64) {
	if len(trains) == 0 || b.Entities[id].away(tick) {
		return
	}
	e := b.Entities[id]
	for _, stat := range trains {
		level, sessions, last := e.statPractice(stat)
		if *level == 0 || (*last != 0 && tick-*last < jobGap) || (stat == "strength" && b.hungryLabour(e)) {
			continue // Hungry labour trains nothing toward strength (practice_counts.go).
		}
		b.practiseAbility(level, sessions, last, maxStat, tick)
	}
	b.Entities[id] = e
}
