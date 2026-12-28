// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

// Data-only activities have their own namespace. Repeating the same
// command spends one minute, like an existing hobby.
func (b *Town) extraActivity(action ActionKind) (Activity, bool) {
	key, ok := strings.CutPrefix(string(action), "activity-")
	if !ok {
		return Activity{}, false
	}
	a := b.Rules.Activities[key]
	return a, a.Minutes > 0
}
func (b *Town) planActivity(id string, e SpatialEntity, p Proposal, a Activity) (spatialEffect, *actionFailure) {
	if !e.aware() || p.ByName || p.Args != (ActionArgs{}) {
		return spatialEffect{}, b.targetUnavailable()
	}
	switch p.Action {
	case showActivityKind:
		return b.planShow(id, e) // stage_show.go
	case roomActivity:
		return b.planRoom(id, e) // night_rooms.go
	}
	if way := b.touchWay(p.Action); way != "" {
		return b.planTouch(id, e, way) // self_touch.go
	}
	if b.trades() && b.isDose(p.Action) && e.Packets == 0 && e.BusyWith != p.Action {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-trade-dry", "You haven't got any.")}
	}
	message := b.jobLine(id, "start", map[string]string{"activity": a.Label})
	return spatialEffect{kind: "actor_waited", activity: p.Action, entityID: id, entity: e, message: message}, nil
}
func (b *Town) betweenTurns(e SpatialEntity, action ActionKind, tick int64) bool {
	a := b.activity(action)
	return a.Leave != "turn" || a.Interval == 0 || e.BusyUntil < tick || (e.BusyUntil-tick)%int64(a.Interval) == 0
}

// Pack one actual item from the larder when setting out. It remains in
// inventory until eaten, and can be given away like any other meal.
func (b *Town) packMeal(id, floor string, tick int64, activity ActionKind) {
	h := b.homeOf(id)
	if h == nil || floor != h.FloorID {
		return
	}
	a := b.activity(activity)
	if !a.FarFood {
		_, _, start, end, ok := b.workShiftOf(id)
		if !ok || end-start < int64(b.rangeFor("long-shift/"+id, 4*60, 6*60)) || b.offWork(id, townDay(tick)) || b.ClockMinute(tick) > end {
			return
		}
	}
	if b.carriedFood(id) != "" {
		return
	}
	store := b.larderOn(floor)
	if store == "" {
		return
	}
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		f := b.Entities[item]
		if f.Placement.HolderID != store || !f.Food || f.Drink || f.Gone || b.canCarryThing(id, item, f, true) != nil {
			continue
		}
		f.Placement = Placement{HolderID: id}
		b.Entities[item] = f
		return
	}
}
func (b *Town) prepareActivity(event Event, action ActionKind) {
	id := event.ActorID
	e := b.Entities[id]
	if e.BusyWith == action && e.BusyUntil >= event.Tick {
		return
	}
	if b.activity(action).FarFood {
		b.packMeal(id, e.Placement.Cell.FloorID, event.Tick, action)
	}
}
