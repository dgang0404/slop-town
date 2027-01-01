// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

const ActionDrill ActionKind = "drill"

var drillIDs = []string{"bucket-drill-hand", "bucket-drill-steady", "bucket-drill-splash", "bucket-drill-bell", "bucket-drill-start", "bucket-drill-ready", "bucket-drill-pass", "bucket-drill-slip", "bucket-drill-done", "bucket-drill-watch", "bucket-drill-seen", "bucket-drill-shaken", "bucket-drill-wait"}

// The line is at the station door. Nobody is bound to a seat or a future turn.
type BucketDrill struct {
	Floor string
	Until int64
	Left  int
}

func (b *Town) serviceKind(z *Business) string {
	if z == nil || z.Shut {
		return ""
	}
	if b.isWorkplace(z) {
		return b.InteriorKind
	}
	return z.Kind
}

// Check hours even after someone steps out to the job.
func (b *Town) serviceShift(id string) *Business {
	floor, _, start, end, ok := b.workShiftOf(id)
	if !ok && id == b.playerID() && b.PlayerJob != "" {
		floor, start, end, ok = b.InteriorID, openingMinute, closingMinute, true
	}
	minute := b.ClockMinute(b.now)
	if !ok || minute < start || minute >= end || b.offWork(id, townDay(b.now)) {
		return nil
	}
	return b.businessOn(floor)
}

func (b *Town) freeForService(id string) bool {
	return b.freeToHelp(id) && !b.Entities[id].needsToilet(b.now)
}

// A routine toilet break can wait while someone needs the hospital.
func (b *Town) freeToHelp(id string) bool {
	e := b.Entities[id]
	return e.aware() && e.HeldUntil == 0 && e.WalkWith == nil && (e.OutTogether == nil || e.OutTogether.Until <= b.now) && !b.residentBusy(id, b.now) && b.gameOf(id) == "" && !b.grieving(id) && !b.exhausted(e) && e.Carrying == ""
}

func (b *Town) drillOptions(id string) []string {
	if b.Phrases["bucket-drill-start"] == "" {
		return nil
	}
	at := b.Entities[id].Placement.Cell
	z := b.businessAt(at)
	d := b.Drill
	if d == nil || d.Left == 0 || b.now >= d.Until {
		if b.serviceKind(z) == "fire-station" && b.serviceShift(id) == z && b.freeForService(id) && (d == nil || b.now >= d.Until) {
			return []string{"start"}
		}
		return nil
	}
	station := b.businessOn(d.Floor)
	if b.serviceKind(station) != "fire-station" || z != station && !inReach(at, station.Outside) {
		return nil
	}
	if duty := b.serviceShift(id); duty != nil && duty != station || !b.freeForService(id) {
		return nil
	}
	if z == station {
		return []string{"respond"}
	}
	return []string{"pass", "watch"}
}

func (b *Town) drillAction(id, cmd string) (spatialEffect, *actionFailure) {
	if !slices.Contains(b.drillOptions(id), cmd) {
		return spatialEffect{}, b.actionUnavailable("bucket-drill-wait", "There is no drill here now.")
	}
	e := b.Entities[id]
	if cmd == "respond" {
		return b.goOut(id, e)
	}
	result := cmd
	if cmd == "pass" {
		if !b.check("drill/pass/"+id, uint64(b.now), b.rangeFor("drill/target/"+id, 8, 13), modifier(e.Coordination), modifier(e.Careful), b.BodyModifier(id, b.now)) {
			result = "slip"
		} else if b.Drill.Left == 1 {
			result = "done"
		}
	}
	floor := e.Placement.Cell.FloorID
	if cmd != "start" {
		floor = b.Drill.Floor
	}
	word := result
	if result == "pass" && b.Phrases["bucket-drill-hand"] != "" {
		words := []string{"pass", "hand", "steady"}
		word = words[seededSample(b.Seed, "drill/words/"+id, uint64(b.now))%uint64(len(words))]
	} else if result == "slip" && b.Phrases["bucket-drill-splash"] != "" && seededSample(b.Seed, "drill/splash/"+id, uint64(b.now))%2 == 0 {
		word = "splash"
	}
	return spatialEffect{kind: "bucket_" + result, entityID: id, entity: e, payload: EventPayload{Shop: floor, Body: result}, message: b.phrase("bucket-drill-"+word, "The drill continues.")}, nil
}

func (b *Town) finishDrillTurn(event Event) SpatialEntity {
	id, p := event.ActorID, event.Payload
	switch p.Body {
	case "start":
		actor := b.Entities[id]
		actor.DrilledDay = townDay(event.Tick)
		b.Entities[id] = actor
		z := b.businessOn(p.Shop)
		b.Drill = &BucketDrill{Floor: p.Shop, Until: event.Tick + b.minutesOf(p.Shop, seededNumber{"drill length", 18, 34}), Left: b.rangeFor("bucket line/"+p.Shop, 5, 10)}
		for _, who := range b.sortedActors() {
			e := b.Entities[who]
			if who == id || !e.aware() || e.Placement.Cell.FloorID != p.Shop && !b.withinEarshot(who, z.Outside, b.rangeFor("practice bell/"+p.Shop, 5, 10)) {
				continue
			}
			b.note(who, "practice_bell", EventPayload{Shop: p.Shop})
			if !b.check("bell/startle/"+who, uint64(event.Tick), b.rangeFor("bell/steady/"+who, 3, 6), -modifier(e.Nerves), b.BodyModifier(who, event.Tick)) {
				b.react(reaction{who: who, feeling: feelLow, steps: b.rangeFor("bell/shock/"+who, 1, 2)})
				b.note(who, "practice_startled", EventPayload{})
			}
		}
	case "pass", "done":
		d := *b.Drill
		d.Left--
		b.Drill = &d
		b.fineWork(id, event.Tick)
	case "watch":
		e := b.Entities[id]
		b.lookClosely(&e, event.Tick)
		return e
	}
	return b.Entities[id]
}

func (b *Town) drillTurn(id string) (spatialEffect, bool) {
	if b.Phrases["bucket-drill-start"] == "" {
		return spatialEffect{}, false
	}
	e := b.Entities[id]
	if b.Drill == nil || b.Drill.Left == 0 || b.Drill.Until <= b.now {
		if b.serviceKind(b.businessAt(e.Placement.Cell)) != "fire-station" || e.DrilledDay == townDay(b.now) || seededSample(b.Seed, "drill/call/"+id, uint64(b.now))%uint64(b.rangeFor("drill/rhythm/"+id, 65, 140)) != 0 || !b.check("drill/initiative/"+id, uint64(townDay(b.now)), b.rangeFor("drill/keen/"+id, 7, 13), modifier(e.Careful)) {
			return spatialEffect{}, false
		}
	}
	options := b.drillOptions(id)
	if len(options) == 0 {
		return spatialEffect{}, false
	}
	cmd := options[0]
	if b.serviceShift(id) == nil {
		if !b.check("drill/interest/"+id, uint64(b.Drill.Until), b.rangeFor("drill/interest/"+id, 10, 16), modifier(e.Curious)) {
			return spatialEffect{}, false
		}
		if cmd == "pass" && !b.check("drill/help/"+id, uint64(b.now), b.rangeFor("drill/help/"+id, 8, 14), modifier(e.Warm)) {
			cmd = "watch"
		}
	}
	effect, fail := b.drillAction(id, cmd)
	return effect, fail == nil
}
