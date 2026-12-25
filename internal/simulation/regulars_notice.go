// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Regulars notice someone getting better at their work (owner, 24 December
// 2026: "getting better showing … regulars noticing"). A regular (regulars.go)
// in the place where someone they know is on shift may remark on it once
// their skill has grown since the last time, by how outgoing and warm the
// regular is: "You've got the hang of that now." The worker warms to them.
// The same for the player as for anyone; the player, as the one who notices,
// says their own words in talk.

const regularNoticedKind = "regular_noticed"

// applyRegularsNotice adds a remark for each regular who notices, once a day each.
func (b *Town) applyRegularsNotice(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	tick := clock.Tick()
	if tick%regularEvery != 0 {
		return events, nil
	}
	day := townDay(tick)
	for _, worker := range b.sortedActors() {
		bz := b.businessOn(b.shiftFloor(worker))
		if bz == nil || !b.onShiftHere(worker) || b.Entities[worker].Placement.Cell.FloorID != bz.FloorID {
			continue
		}
		kind, words, ok := b.workHere(worker, bz)
		if !ok {
			continue
		}
		skill := b.Entities[worker].Record.Skills[kind].Skill
		if skill < 1 {
			continue
		}
		for _, id := range b.sortedActors() {
			e := b.Entities[id]
			r := e.Bonds[worker]
			if id == worker || id == b.playerID() || !e.aware() || e.Dead || e.Placement.Cell.FloorID != bz.FloorID || b.employedAt(bz, id) ||
				r.SawSkill >= skill || r.SawDay == day+1 || !b.regulars(id, worker) || !b.seesPerson(id, worker) {
				continue
			}
			if !b.check("regular/notice/"+id+"/"+worker, uint64(day), b.rangeFor("regular/notice/"+id, 8, 14), modifier(e.Outgoing), modifier(e.Warm)) {
				continue
			}
			b.changeBond(id, worker, func(r *Bond) { r.SawSkill, r.SawDay = skill, day+1 })
			b.warmTo(worker, id)
			body := ""
			if worker == b.playerID() {
				body = b.fillPhrase("regular-noticed", "{who} stops to watch you {doing} {thing}. “You've got the hang of that now.”",
					map[string]string{"who": capitalized(b.theName(id)), "doing": words.Doing, "thing": words.Thing})
			}
			effect := spatialEffect{kind: regularNoticedKind, entityID: worker, entity: b.Entities[worker], message: body,
				payload: EventPayload{Target: id, Body: body, Verdict: strconv.Itoa(skill)}}
			action := primary.child(primary.Sequence+uint64(len(events))+1, worker, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&action, effect, clock); err != nil {
				return nil, err
			}
			events = append(events, action)
			break // One remark to a worker a sweep.
		}
	}
	return events, nil
}

// workHere is the kind and words of someone's work on shift at a place: a
// shop's task, or the workplace's (work.go).
func (b *Town) workHere(id string, bz *Business) (string, catalog.TaskWords, bool) {
	if t, ok := b.contractedTask(id); ok {
		return t.Duty.Kind, t.Words, true
	}
	if j := b.contractOn(id, townDay(b.now)); j != nil && j.Floor == bz.FloorID {
		if m, ok := b.Tasks[j.Duty.Action]; ok {
			return j.Duty.Kind, m, true
		}
	}
	if t, ok := b.roleTask(bz, id); ok {
		return t.Duty.Kind, t.Words, true
	}
	return "", catalog.TaskWords{}, false
}
