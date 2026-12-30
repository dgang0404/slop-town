// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

type Attendance struct {
	RosterDay              int64
	Roster                 Standing
	NextLunch, OfferedMeal int64
	Worked, Day, MealDay   int64
	Minutes, Notices       int
	GameDay                int64  `json:",omitempty"` // The day of the last work game, and how many that day (shift_list.go).
	Games                  int    `json:",omitempty"`
	GamesStarted           uint64 `json:",omitempty"`
}

func (b *Town) shiftHere(id string, tick int64) (*Business, int64, int64, bool) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	e := b.Entities[id]
	if b.businessAt(e.Placement.Cell) == nil {
		return nil, 0, 0, false
	}
	floor, _, start, end, ok := b.workShiftOf(id)
	if id == b.playerID() && b.PlayerJob != "" && !ok {
		floor, start, end, ok = b.InteriorID, openingMinute, closingMinute, true
	}
	minute := b.ClockMinute(tick)
	if !ok || !e.aware() || minute < start || minute >= end || floor != e.Placement.Cell.FloorID || b.offWork(id, townDay(tick)) {
		return nil, 0, 0, false
	}
	return b.businessOn(floor), start, end, true
}
func (b *Town) recordBreak(id string, e *SpatialEntity, tick int64, reason ActionKind, minutes int, needed bool) {
	bz, _, _, ok := b.shiftHere(id, tick)
	if !ok {
		return
	}
	a := &e.Attendance
	if a.Day != townDay(tick) {
		a.Day, a.Minutes = townDay(tick), 0
	}
	b.keepHours(id, e, tick)
	if reason == ActionEat && a.MealDay != a.Day {
		a.MealDay = a.Day
		return
	}
	if needed {
		return
	}
	a.Minutes += minutes
	if bz == nil || bz.Worker == id || a.Minutes <= b.rangeFor("breaks/"+id, 20, 45) {
		return
	}
	boss := b.Entities[bz.Worker]
	if boss.aware() && !boss.away(tick) && boss.Placement.Cell.FloorID == e.Placement.Cell.FloorID && boss.Careful >= b.rangeFor("notice/"+id+"/"+bz.Worker, 1, maxStat) {
		a.Notices++
		a.Minutes = 0
	}
}
func (b *Town) serves(bz *Business, id string, tick int64) bool {
	e := b.Entities[id]
	if !b.employedAt(bz, id) || e.away(tick) || !e.aware() || e.Dead || e.Placement.Cell.FloorID != bz.FloorID {
		return false
	}
	if id != bz.Worker && b.Entities[bz.Worker].away(tick) {
		if b.standing(id) == Unsatisfactory {
			return false
		}
		_, _, _, ok := b.shiftHere(id, tick)
		return ok && b.activity(ActionWork).Cover
	}
	return true
}
func (b *Town) longShift(id string, start, end int64) bool {
	return end-start >= int64(b.rangeFor("long-shift/"+id, 4*60, 6*60))
}
func (b *Town) lunchDue(id string, e SpatialEntity, start, end, tick int64) bool {
	if !b.longShift(id, start, end) || e.Attendance.MealDay == townDay(tick) {
		return false
	}
	span := int(end - start)
	when := start + int64(b.rangeFor("meal-time/"+id, span/3, span*2/3)) - int64(e.Careful)
	return b.ClockMinute(tick) >= when
}

// Use a packed meal first. Otherwise buy from a stocked counter. Delivery
// from another shop is included in the time away from the post.
func (b *Town) lunch(id string, e *SpatialEntity, tick int64) bool {
	food := b.carriedFood(id)
	if food == "" {
		var best string
		for _, k := range slices.Sorted(maps.Keys(b.Entities)) {
			f := b.Entities[k]
			if f.Gone || !f.Food || f.Drink || f.ForSale == "" || f.Placement.HolderID != "" {
				continue
			}
			bz := b.businessOn(f.ForSale)
			if bz == nil || b.barred(id, bz, tick) || !b.shopOpen(bz, tick) || b.priceFor(id, bz, f.Name, townDay(tick)) > e.Money {
				continue
			}
			if f.ForSale == e.Placement.Cell.FloorID {
				best = k
				break
			}
			if best == "" && slices.ContainsFunc(staffOf(bz), func(w string) bool { return b.serves(bz, w, tick) }) {
				best = k
			}
		}
		if best == "" {
			return false
		}
		food = best
		f := b.Entities[food]
		bz := b.businessOn(f.ForSale)
		price := b.priceFor(id, bz, f.Name, townDay(tick))
		e.Money -= price
		b.takeSale(bz, price)        // taxes.go
		b.keepPokerPurse(id, -price) // A hand can be under way when lunch comes.
		f.ForSale = ""
		b.Entities[food] = f
	}
	if b.mindsWashing(id, "meal", tick) {
		washHands(e, tick) // washing.go
	}
	b.ate(Event{ActorID: id, Tick: tick, Payload: EventPayload{Target: food}}, e)
	b.relieve(e, ActionEat, tick)
	return true
}
func (b *Town) breakRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id == b.playerID() || e.Kind != Actor || !e.aware() || e.away(tick) {
			continue
		}
		action := e.BusyWith
		if e.BusyUntil < tick {
			action = ""
		}
		game := b.gameOf(id)
		if game != "" {
			action = game
		}
		_, start, end, on := b.shiftHere(id, tick)
		if on {
			if e.BusyWith == ActionStudy && e.ReadingFrom > 0 {
				b.finishStudy(id, &e, tick)
				e.BusyWith, e.BusyUntil = "", 0
			}
			action = ActionWork
			e.Attendance.Worked = townDay(tick)
			b.taskRound(id, &e, tick)
		}
		if action == "" || action == ActionRest {
			continue
		}
		// The resident round already charges the walk between stations
		// and chooses a resting place when the worker tires.
		resident := on && b.isStaffMember(id)
		if !resident {
			b.exert(&e, action)
		}
		b.Entities[id] = e
		need := b.breakNeed(id, e, tick, action, game != "" || b.betweenTurns(e, action, tick))
		if need == ActionToilet {
			if b.activity(action).FarToilet && !b.toiletTaken(id, tick) {
				beenToToilet(&e, tick)
				b.pause(id, &e, ActionToilet, tick)
				b.Entities[id] = e
			}
			continue
		}
		meal := on && b.lunchDue(id, e, start, end, tick)
		if meal && e.LunchDay != townDay(tick) && b.goesOutForLunch(id, tick) {
			continue // Out for lunch, on their own turn (lunch_out.go).
		}
		if meal {
			if e.Attendance.NextLunch > tick {
				continue
			}
			floor := e.Placement.Cell.FloorID
			if b.breakInProgress(floor, tick) {
				continue
			}
			need = ActionEat
		}
		switch need {
		case ActionEat:
			if on && !meal && !e.Hungry || e.Attendance.MealDay == townDay(tick) && !e.Hungry {
				continue
			}
			if e.Attendance.NextLunch > tick {
				continue
			}
			if !b.lunch(id, &e, tick) {
				e.Attendance.NextLunch = tick + int64(b.rangeFor("retry-lunch/"+id, 10, 25))
				b.Entities[id] = e
				continue
			}
			e.Attendance.MealDay = townDay(tick)
		case ActionRest:
			if resident {
				continue
			}
			if e.Exhausted && e.RestedAt > 0 && tick-e.RestedAt < int64(b.rangeFor("rest-gap/"+id, 90, 180)) {
				continue
			}
			e.RestedAt = tick
			b.restLegs(&e) // walking_level.go
			e.Fatigue, e.Strides, e.WalkedCells = 0, 0, 0
			e.SeekingRestSpot = false
			b.relieve(&e, ActionRest, tick)
		default:
			continue
		}
		b.pause(id, &e, need, tick)
		b.Entities[id] = e
	}
}

func (b *Town) breakInProgress(floor string, tick int64) bool {
	for _, id := range b.idsOfKind(Actor) {
		if b.Entities[id].Placement.Cell.FloorID == floor && b.Entities[id].away(tick) {
			return true
		}
	}
	return false
}
