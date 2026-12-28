// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

const ActionYard ActionKind = "yard"

var yardIDs = []string{"yard-last", "yard-fit-builder", "yard-fit-glazier", "yard-fit-roofer", "yard-fit-plumber", "yard-fit-electrician", "yard-roofer", "yard-glazier", "yard-plumber", "yard-electrician", "yard-builder", "yard-order", "yard-step", "yard-site", "yard-mend", "yard-slip", "yard-fixed", "yard-seen", "yard-wait", "yard-lesson", "yard-refuse", "yard-known"}

// A work order belongs to the yard. The address stays with the job even
// if a different household moves in. No general condition is attached to it.
type YardRepair struct {
	Floor, Trade, Address string
	Site                  CellPosition
	Posted, Next          int64
	Left, Pieces          int
	Door, Part            string `json:",omitempty"` // The broken part of a building it's for (building_parts.go).
}

func (b *Town) yardTrade(role string) bool {
	return (role != "plumber" && role != "electrician") || (b.Setting != "garden-town" && b.Setting != "after-the-floods")
}

func (b *Town) postRepair(tick int64) {
	// A later shift can have work too. Never replace an unfinished order.
	minute := b.ClockMinute(tick)
	if b.Phrases["yard-order"] == "" || len(b.Homes) == 0 || minute < openingMinute || minute >= closingMinute || minute != openingMinute && (b.Repair == nil || b.Repair.Next != tick) {
		return
	}
	if r := b.Repair; r != nil && r.Left > 0 && b.serviceKind(b.businessOn(r.Floor)) == "builders-yard" {
		return
	}
	var yards []*Business
	for i := range b.Businesses {
		if z := &b.Businesses[i]; b.serviceKind(z) == "builders-yard" {
			yards = append(yards, z)
		}
	}
	if len(yards) == 0 {
		return
	}
	if door, part := b.brokenForYard(); part != nil { // What's broken comes before what's loose.
		z := yards[0]
		address, outside := b.buildingAddress(door)
		stream := "yard/broken/" + strconv.FormatInt(tick, 10)
		b.Repair = &YardRepair{Floor: z.FloorID, Site: outside, Address: address, Trade: part.trade, Door: door, Part: part.id, Posted: tick, Next: tick + b.minutesOf(stream, seededNumber{"work order interval", 125, 210}), Left: b.rangeFor(stream+"/work", 6, 13)}
		b.Repair.Pieces = b.Repair.Left
		b.note(z.Worker, "yard_posted", EventPayload{Body: part.trade, Shop: z.FloorID})
		return
	}
	stream := "yard/orders/" + strconv.FormatInt(tick, 10)
	z := yards[b.rangeFor(stream, 0, len(yards)-1)]
	start := b.rangeFor(stream+"/door", 0, len(b.Homes)-1)
	for i := range b.Homes {
		h := &b.Homes[(start+i)%len(b.Homes)]
		if h.Vacant || h.Number == 0 || !b.outdoors(h.Outside) {
			continue
		}
		roles := []string{"builder", "roofer", "glazier"}
		if b.yardTrade("plumber") {
			roles = append(roles, "plumber", "electrician")
		}
		trade := roles[b.rangeFor(stream+"/role", 0, len(roles)-1)]
		b.Repair = &YardRepair{Floor: z.FloorID, Site: h.Outside, Address: strconv.Itoa(h.Number) + " " + b.streetNameOn(h.Outside), Trade: trade, Posted: tick, Next: tick + b.minutesOf(stream, seededNumber{"work order interval", 125, 210}), Left: b.rangeFor(stream+"/work", 6, 13)}
		b.Repair.Pieces = b.Repair.Left
		b.note(z.Worker, "yard_posted", EventPayload{Body: trade, Shop: z.FloorID})
		return
	}
}

func (b *Town) repairWords(key string) string {
	r := b.Repair
	if key == "mend" {
		// The first and last passes have their own lines. Cycle the middle
		// ones by the work actually done, so a miss does not move them on.
		id := "yard-fit-" + r.Trade
		parts := strings.Split(b.phraseBody(id, ""), "|")
		if len(parts) > 2 && r.Pieces >= r.Left {
			var part string
			switch {
			case r.Pieces == r.Left:
				part = parts[0]
			case r.Left == 2:
				part = parts[len(parts)-1]
			default:
				part = parts[1+(r.Pieces-r.Left-1)%(len(parts)-2)]
			}
			// The pass's words, its slots filled and spelled as the town spells.
			return b.spelled(b.wordsAt(part, id, map[string]string{"left": strconv.Itoa(r.Left)}, wordMoment{tick: b.now}), b.region())
		}
	}
	if key == "fixed" && b.Phrases["yard-last"] != "" && seededSample(b.Seed, "yard/last", uint64(r.Posted))%2 == 0 {
		key = "last"
	}
	fault := b.phrase("yard-"+r.Trade, "a loose frame")
	if r.Part != "" {
		fault = b.phrase("part-fault-"+r.Part, "a broken "+r.Part)
	}
	return b.fillPhrase("yard-"+key, "There is a repair at {address}.", map[string]string{"address": r.Address, "fault": fault})
}

func (b *Town) yardTeacher(id string, z *Business) string {
	if b.serviceKind(z) != "builders-yard" {
		return ""
	}
	for _, who := range staffOf(z) {
		if who != id && b.freeForService(who) && b.serviceShift(who) == z && inReach(b.Entities[id].Placement.Cell, b.Entities[who].Placement.Cell) {
			return who
		}
	}
	return ""
}

func (b *Town) yardOptions(id string) []string {
	if b.Phrases["yard-order"] == "" {
		return nil
	}
	e := b.Entities[id]
	at := e.Placement.Cell
	z := b.businessAt(at)
	r := b.Repair
	if b.serviceKind(z) != "builders-yard" && (r == nil || r.Left == 0 || e.RepairOrder != r.Posted || !b.outdoors(at)) {
		return nil
	}
	if !b.freeForService(id) {
		return nil
	}
	var options []string
	duty := b.serviceShift(id)
	if (duty == nil || duty == z) && e.YardLesson != townDay(b.now) && b.yardTeacher(id, z) != "" {
		options = append(options, "learn")
	}
	if r == nil || r.Left == 0 || duty == nil || duty.FloorID != r.Floor || b.serviceKind(duty) != "builders-yard" {
		return options
	}
	if e.RepairOrder != r.Posted {
		if duty == z {
			options = append(options, "take")
		}
	} else if inReach(at, r.Site) {
		options = append(options, "mend")
	} else if duty == z || b.outdoors(at) {
		options = append(options, "go")
	}
	return options
}

func (b *Town) yardSkill(id string) int {
	n := b.Entities[id].Joinery
	if b.serviceKind(b.serviceShift(id)) == "builders-yard" {
		n = max(n, b.rangeFor("yard/training/"+id, 2, 5))
	}
	return n
}

func (b *Town) yardAction(id, cmd string) (spatialEffect, *actionFailure) {
	fail := func() (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionUnavailable("yard-wait", "There is no yard work here now.")
	}
	if !slices.Contains(b.yardOptions(id), cmd) {
		return fail()
	}
	e := b.Entities[id]
	at := e.Placement.Cell
	z := b.businessAt(at)
	r := b.Repair
	p := EventPayload{}
	var line string
	switch cmd {
	case "learn":
		teacher := b.yardTeacher(id, z)
		p.Target = teacher
		cmd = "refuse"
		if b.willingTeacher(id, teacher) {
			cmd = "lesson"
			if b.yardSkill(id) >= b.yardSkill(teacher) {
				cmd = "known"
			}
		}
		line = b.phrase("yard-"+cmd, "“Another time.”")
	case "take":
		line = b.repairWords("order")
		p.Shop = r.Floor
	case "go":
		if z != nil {
			return b.goOut(id, e)
		}
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, r.Site) })
		if !ok {
			return fail()
		}
		return b.walkTowards(id, e, next, dir, b.repairWords("step"), b.repairWords("site"), inReach(next, r.Site))
	case "mend":
		p.Shop = r.Floor
		bonus := b.yardSkill(id)
		role := roleOf(b.businessOn(r.Floor), id)
		if j := b.contractOn(id, townDay(b.now)); j != nil {
			role = j.Role
		}
		if role == r.Trade {
			bonus += b.rangeFor("yard/specialty/"+id, 1, 3)
		}
		if !b.check("yard/fit/"+id, uint64(b.now), b.rangeFor("yard/job/"+r.Trade, 10, 16), bonus, modifier(e.Coordination), modifier(e.Careful), b.BodyModifier(id, b.now)) {
			cmd = "slip"
		} else if r.Left == 1 {
			cmd = "fixed"
		}
		line = b.repairWords(cmd)
	}
	p.Body = cmd
	return spatialEffect{entityID: id, entity: e, kind: "yard_" + cmd, payload: p, message: line}, nil
}

func (b *Town) finishYardTurn(event Event) SpatialEntity {
	id, p := event.ActorID, event.Payload
	e := b.Entities[id]
	day := townDay(event.Tick)
	switch p.Body {
	case "lesson", "known", "refuse":
		if p.Body == "lesson" && b.yardSkill(id) < b.yardSkill(p.Target) {
			b.noteTuition(id, p.Target, "joinery", event.Tick)
			e = b.Entities[id]
			e.Joinery = b.yardSkill(id) + 1
		}
		e.YardLesson = day
	case "take":
		e.RepairOrder = b.Repair.Posted
		e.Attendance.Worked = day
	case "mend", "fixed", "slip":
		if p.Body != "slip" {
			job := *b.Repair
			job.Left--
			b.Repair = &job
			if job.Left == 0 && job.Part != "" { // building_parts.go
				b.keepPart(job.Door, job.Part, BrokenPart{})
				b.partPutRight(job.Door, job.Part)
			}
			b.fineWork(id, event.Tick)
			e = b.Entities[id]
		}
		e.Attendance.Worked = day
	}
	return e
}

func (b *Town) yardTurn(id string) (spatialEffect, bool) {
	if b.Phrases["yard-order"] == "" {
		return spatialEffect{}, false
	}
	e := b.Entities[id]
	if (b.Repair == nil || b.Repair.Left == 0 || e.RepairOrder != b.Repair.Posted && e.Placement.Cell.FloorID != b.Repair.Floor) && (e.YardLesson == townDay(b.now) || b.outdoors(e.Placement.Cell) || !b.isYardVisit(e)) {
		return spatialEffect{}, false
	}
	opts := b.yardOptions(id)
	for _, cmd := range opts {
		if cmd == "learn" && !b.check("yard/curious/"+id, uint64(townDay(b.now)), b.rangeFor("yard/interest/"+id, 10, 16), modifier(e.Curious)) {
			continue
		}
		if cmd == "take" && (seededSample(b.Seed, "yard/start/"+id, uint64(b.now))%uint64(b.rangeFor("yard/round/"+id, 10, 35)) != 0 || !b.check("yard/start/"+id, uint64(b.now), b.rangeFor("yard/willing/"+id, 6, 12), modifier(e.Careful), b.BodyModifier(id, b.now))) {
			continue
		}
		effect, failure := b.yardAction(id, cmd)
		return effect, failure == nil
	}
	return spatialEffect{}, false
}

func (b *Town) isYardVisit(e SpatialEntity) bool {
	return b.serviceKind(b.businessAt(e.Placement.Cell)) == "builders-yard"
}
