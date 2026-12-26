// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Lunch out (docs/plans/follow-ups.md, part 2; owner, 20 December 2026:
// "everyone is working at their workplace, no one goes out really to other
// spots"). When a worker's lunch is due, they may walk out to another
// place that's open, a café or a pub first for the table, and eat their
// packed lunch there or buy something to eat with the same actions as the
// player, so whoever is in sees it, sit a while with whoever's at the
// table, and walk back. Whether they go is a check with how outgoing they
// are and whether they value their leisure; one away at a time, so the
// place isn't left empty. Back at work, the day goes on as before.

const lunchOutTarget = 10 // A worker goes out for lunch on a d20 check against this.

var lunchOutLength = seededNumber{"lunch out", 30, 50} // Minutes a lunch out takes, there and back.

var lunchSit = seededNumber{"lunch sit", 8, 14} // Of those, the least they leave for eating.

// lunchPlace is the nearest open place, other than their own work, with a
// table to eat a packed lunch at, or food someone can afford: where someone
// they like is working first, then one with a table.
func (b *Town) lunchPlace(id string, tick int64) string {
	e := b.Entities[id]
	own, _, _, _, _ := b.workShiftOf(id)
	from := e.Placement.Cell
	if bz := b.businessAt(from); bz != nil {
		from = bz.Outside
	}
	packed := b.carriedFood(id) != ""
	// Near enough to get there and back with time left to eat.
	furthest := (b.numberOf(id, lunchOutLength) - b.number(lunchSit)) / 2
	best, bestScore := "", 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.FloorID == own || bz.Shut || b.notShop(bz) || !b.shopOpen(bz, tick) || !b.staffedNow(bz) || b.barred(id, bz, tick) {
			continue
		}
		if !(packed && b.hasTable(bz.FloorID)) && b.lunchFood(id, bz.FloorID, tick) == "" {
			continue // Somewhere to eat what they brought, or to buy something.
		}
		steps := b.streetSteps(from, bz.Outside)
		if steps > furthest {
			continue
		}
		score := 1000 - steps
		if b.hasTable(bz.FloorID) {
			score += 500
		}
		if slices.ContainsFunc(staffOf(bz), func(w string) bool { return e.Affection[w] >= likedLevel && b.onShiftHere(w) }) {
			score += 800 // Where someone they like is working: a visit as well as lunch.
		}
		if best == "" || score > bestScore {
			best, bestScore = bz.FloorID, score
		}
	}
	return best
}

// lunchFood is the cheapest food for sale at a place someone can pay for.
func (b *Town) lunchFood(id, floor string, tick int64) string {
	bz := b.businessOn(floor)
	if bz == nil {
		return ""
	}
	money, best, price := b.Entities[id].Money, "", int64(0)
	for k, f := range b.Entities {
		if f.Gone || !f.Food || f.Drink || f.ForSale != floor || f.Placement.HolderID != "" {
			continue
		}
		p := b.priceFor(id, bz, f.Name, townDay(tick))
		if p <= money && (best == "" || p < price || p == price && k < best) {
			best, price = k, p
		}
	}
	return best
}

// goesOutForLunch is whether a worker goes out for lunch today.
func (b *Town) goesOutForLunch(id string, tick int64) bool {
	e := b.Entities[id]
	mods := []int{modifier(e.Outgoing)}
	if b.holds(id, "leisure") {
		mods = append(mods, 2)
	}
	return b.check("lunch/out/"+id, uint64(townDay(tick)), lunchOutTarget, mods...)
}

// lunchOutTurn is a worker's move on a lunch out: setting off, walking
// there, buying, eating and sitting, then back to work.
func (b *Town) lunchOutTurn(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day := townDay(tick)
	if e.LunchDay != day {
		if e.Attendance.MealDay == day || e.Attendance.NextLunch > tick || b.businessAt(e.Placement.Cell) == nil {
			return spatialEffect{}, false // Fed, or not at work: nothing to decide (cheap first; it's every turn).
		}
		bz, start, end, on := b.shiftHere(id, tick)
		if !on || bz == nil || e.Attendance.MealDay == day || e.Attendance.NextLunch > tick || !b.lunchDue(id, e, start, end, tick) ||
			b.breakInProgress(bz.FloorID, tick) || b.isChild(id) || !b.goesOutForLunch(id, tick) {
			return spatialEffect{}, false
		}
		place := b.lunchPlace(id, tick)
		e.LunchDay, e.LunchAt, e.LunchBack = day, place, tick+int64(b.numberOf(id, lunchOutLength))
		if place == "" {
			e.LunchBack = 0 // Nowhere to go: lunch at work, as ever.
		}
		b.Entities[id] = e
	}
	if e.LunchAt == "" || tick >= e.LunchBack {
		if e.LunchAt != "" {
			e.LunchAt = "" // Back to work by the day's own way (outings.go).
			b.Entities[id] = e
		}
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if at.FloorID != e.LunchAt {
		if bz := b.businessAt(at); bz != nil && bz.FloorID != e.LunchAt {
			return act(Proposal{Action: ActionGoOut}), true
		}
		if effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionGoInto, Args: ActionArgs{Target: e.LunchAt}}); fail == nil {
			return effect, true
		}
		return b.stepToward(scope, id, b.businessOn(e.LunchAt).Outside), true
	}
	if e.Attendance.MealDay != day {
		if food := b.carriedFood(id); food != "" {
			if effect := act(Proposal{Action: ActionEat, Args: ActionArgs{Target: food}}); effect.kind != "" {
				e = b.Entities[id]
				e.Attendance.MealDay = day
				b.Entities[id] = e
				if effect.entityID == id {
					effect.entity.Attendance.MealDay = day
				}
				return effect, true
			}
		}
		if food := b.lunchFood(id, e.LunchAt, tick); food != "" {
			if effect := act(Proposal{Action: ActionBuy, Args: ActionArgs{Target: food}}); effect.kind != "" {
				return effect, true
			}
		}
		e.LunchBack = tick // Nothing to be had: back to work.
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	if !e.Seated {
		if dir, ok := b.tableStep(at); ok {
			return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
		}
		return act(Proposal{Action: ActionRest}), true // A sit down with whoever's in (table_seats.go).
	}
	return spatialEffect{}, true
}

// validLunchOut checks a lunch out kept on someone.
func (b *Town) validLunchOut(id string, e SpatialEntity) error {
	if e.ErrandDay < 0 {
		return fmt.Errorf("invalid errand day for %q", id)
	}
	if e.LunchAt == "" && e.LunchDay >= 0 && e.LunchBack >= 0 {
		return nil // Not out, or back.
	}
	if e.Kind != Actor || e.LunchDay < 1 || b.businessOn(e.LunchAt) == nil || !slices.Contains(b.sortedActors(), id) {
		return fmt.Errorf("invalid lunch out for %q", id)
	}
	return nil
}

// errandTarget is the number to beat, on a d20, to buy something on a
// visit to a shop; a careful spender is less likely to.
const errandTarget = 9

// errandBuy is someone on an outing to a shop buying something there,
// once a day, by the same action as the player: the cheapest ware they can
// spare the money for, at most a third of what they have.
func (b *Town) errandBuy(id string, e SpatialEntity, place string, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day := townDay(tick)
	bz := b.businessOn(place)
	if e.ErrandDay == day || bz == nil || b.notShop(bz) || !b.staffedNow(bz) || e.Placement.Cell.FloorID != place || b.isChild(id) {
		return spatialEffect{}, false
	}
	back := ""
	if o, ok := b.owedHaggleAt(id, place); ok { // Back for a ware they said they'd think over (owed.go).
		yes := b.owedYes(id, o.With, o)
		b.settleOwed(id, o.With, o, yes)
		if e = b.Entities[id]; yes {
			back = o.Keep["haggle_ware"]
		}
	}
	e.ErrandDay = day // Once a day, bought or not.
	b.Entities[id] = e
	// What presses most on them, by what they can spare (shop_needs.go):
	// food for an empty larder doesn't wait on the whim.
	var names []string
	for _, w := range b.Entities {
		if !w.Gone && w.ForSale == place && w.Placement.HolderID == "" && w.Kind == Item && !slices.Contains(names, w.wareName()) {
			names = append(names, w.wareName())
		}
	}
	needed := ""
	if back == "" {
		needed = b.neededWare(id, bz, names, day, func(name string, price int64, staple bool) bool {
			return staple && price <= e.Money || price*3 <= e.Money
		})
	}
	staple := false
	if w, ok := b.wareNamed(bz, needed); ok {
		staple = wareUse(w) == wareStaple
	}
	if back == "" && !staple && !b.check("errand/"+id, uint64(day), errandTarget, -modifier(e.Careful), modifier(e.Outgoing)) {
		return spatialEffect{}, false
	}
	ware, price := "", int64(0)
	for k, w := range b.Entities {
		if w.Gone || w.ForSale != place || w.Placement.HolderID != "" || w.Kind != Item || back != "" && w.Name != back || needed != "" && w.wareName() != needed {
			continue
		}
		p := b.priceFor(id, bz, w.Name, day)
		if (p*3 <= e.Money || (back != "" || staple) && p <= e.Money) && (ware == "" || p < price || p == price && k < ware) {
			ware, price = k, p
		}
	}
	if ware == "" {
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionBuy, Args: ActionArgs{Target: ware}})
	return effect, effect.kind != ""
}
