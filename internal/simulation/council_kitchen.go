// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The free kitchen and rations (docs/plans/council-and-care.md, part 4).
// The council keeps a kitchen at its hall, open at midday and early in the
// evening at seeded times, where anyone grown can sit down to a plain hot
// meal for nothing. On a day a food chain breaks (the greengrocer's, the
// butcher's or the fishmonger's deliveries go wrong), the kitchen hands out
// rations instead: nobody goes hungry, but a ration isn't tasty, and whoever
// eats one is a little lower for it. From hard up it bites harder (owner, 15
// December 2026): some larders aren't filled that morning, there are only so
// many rations, and some people go a day short. A meal there is eaten in company, as
// any meal is. Townsfolk who are hungry with nothing at home, or have gone
// a day without, go along when they're free; now and then someone who just
// likes the company goes too. The same for the player, who eats there with
// `kitchen`.

const ActionKitchen ActionKind = "kitchen"

var (
	kitchenNoon    = seededNumber{"kitchen noon", 11*60 + 30, 12*60 + 30} // When the midday meal is served, in minutes after midnight.
	kitchenEvening = seededNumber{"kitchen evening", 17 * 60, 17*60 + 30} // When the evening meal is served.
	kitchenOpenFor = seededNumber{"kitchen open for", 60, 90}             // Minutes each meal is served for.
	larderShort    = seededNumber{"larder short", 25, 45}                 // Out of a hundred homes: larders not filled on a day a food chain breaks, from hard up.
	rationsMade    = seededNumber{"rations made", 5, 10}                  // For every hundred people, the rations there are on such a day.
	kitchenCompany = seededNumber{"kitchen company", 3, 10}               // Out of a hundred: how likely someone hungry with food at home goes for the company, before their nature.
)

// foodSuppliers are the trades whose chains carry food.
var foodSuppliers = []string{"greengrocer", "butcher", "fishmonger"}

// kitchenServing reports whether the kitchen is serving at this minute.
func (b *Town) kitchenServing(tick int64) bool {
	if b.hall() == nil || b.shopDown(b.hall()) || !b.MinuteClock {
		return false
	}
	m, open := b.ClockMinute(tick), int64(b.number(kitchenOpenFor))
	for _, from := range []int64{int64(b.number(kitchenNoon)), int64(b.number(kitchenEvening))} {
		if m >= from && m < from+open {
			return true
		}
	}
	return false
}

// kitchenSoon reports whether a meal is served within the next half hour
// or now: time to set off.
func (b *Town) kitchenSoon(tick int64) bool {
	return b.kitchenServing(tick) || b.kitchenServing(tick+30)
}

// rationDay reports whether a food chain broke on this day.
func (b *Town) rationDay(day int64) bool {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Shut || b.townKept(bz) {
			continue
		}
		from, _, ok := b.supplierOf(bz)
		if !ok || !slices.Contains(foodSuppliers, from.kind) {
			continue
		}
		if b.breakOn(bz, day) != "" {
			return true
		}
	}
	return false
}

// goesShort reports whether a break in a food chain leaves some people short:
// from hard up. On easy and medium food is still found.
func (b *Town) goesShort() bool {
	switch b.difficulty() {
	case "", Easy, Medium:
		return false
	}
	return true
}

// larderMissed reports whether this home's larder isn't filled today.
func (b *Town) larderMissed(floor string, day int64) bool {
	return b.goesShort() && b.rationDay(day) && b.chance("larder/short/"+floor, uint64(day), 100, int64(b.number(larderShort)))
}

// rationsLeft is how many are still to be handed out today, or -1 when
// there's no end to them.
func (b *Town) rationsLeft(day int64) int {
	if !b.goesShort() || !b.rationDay(day) {
		return -1
	}
	made := max(1, b.townsfolkCount()*b.number(rationsMade)/100)
	if b.RationsDay == day {
		made -= b.RationsGiven
	}
	return max(0, made)
}

// kitchenOffered reports whether someone can sit down to a meal: at the hall
// or the shelter (shelter.go) while it's served, grown, and not fed since it began.
func (b *Town) kitchenOffered(id string) bool {
	e := b.Entities[id]
	return b.kitchenServing(b.now) && b.atKitchen(id) && !b.isChild(id) && e.AteBy <= b.now-int64(b.number(kitchenOpenFor))
}

// planKitchen is sitting down to the kitchen's meal, or a ration.
func (b *Town) planKitchen(id string) (spatialEffect, *actionFailure) {
	if !b.kitchenOffered(id) {
		if b.kitchenServing(b.now) && b.atKitchen(id) {
			return spatialEffect{}, &actionFailure{code: "already_in_state", message: b.phrase("fail-kitchen-fed", "You've eaten here already.")}
		}
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-kitchen", "The kitchen at the hall isn't serving just now.")}
	}
	ration := b.rationDay(townDay(b.now))
	if b.rationsLeft(townDay(b.now)) == 0 {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-kitchen-out", "The day's rations have all gone. There'll be more tomorrow.")}
	}
	line := b.phraseWith("kitchen-meal", "You're handed a bowl of soup and a heel of bread, and find a seat.", nil)
	if ration {
		line = b.phraseWith("kitchen-ration", "You're handed the day's ration. It fills you, and that's all it does.", nil)
	}
	body := "meal"
	if ration {
		body = "ration"
	}
	return spatialEffect{kind: "kitchen_meal", payload: EventPayload{Body: body}, message: line + b.togetherLine(b.mealCompanions(id, b.now)),
		entityID: id, entity: b.Entities[id]}, nil
}

// ateAtKitchen feeds the eater: hunger put right, the days without food
// counted back to nothing, the meal shared, and a ration a little lowering.
func (b *Town) ateAtKitchen(event Event, eater *SpatialEntity) {
	b.toiletAfterMeal(event.ActorID, eater, false, event.Tick)
	b.shareMeal(eater, event.ActorID, b.mealCompanions(event.ActorID, event.Tick), event.Tick)
	eater.AteBy = event.Tick + 1
	eater.Hungry, eater.DaysUnfed = false, 0
	if event.Payload.Body == "ration" {
		b.moveMood(event.ActorID, eater, -1)
		if day := townDay(event.Tick); b.RationsDay != day {
			b.RationsDay, b.RationsGiven = day, 0
		}
		b.RationsGiven++
	}
}

// needsKitchen reports whether a townsperson goes to the kitchen today:
// hungry with nothing to eat at home, a day or more without food, or, now
// and then, for the company.
func (b *Town) needsKitchen(id string, tick int64) bool {
	e := b.Entities[id]
	if id == b.playerID() || b.isChild(id) || e.Dead || e.AteBy > e.WokeAt && !e.Hungry {
		return false
	}
	if e.DaysUnfed > 0 || e.Hungry && !b.foodAtHome(id) {
		return true
	}
	chance := b.numberOf(id, kitchenCompany) + e.Outgoing/2
	return e.Hungry && seededSample(b.Seed, "kitchen/company/"+id, uint64(townDay(tick)))%100 < uint64(chance)
}

// foodAtHome reports whether someone's larder has anything in it.
func (b *Town) foodAtHome(id string) bool {
	home := b.homeOf(id)
	if home == nil {
		return false
	}
	larder := b.larderOn(home.FloorID)
	if larder == "" {
		return false
	}
	for _, f := range b.Entities {
		if f.Placement.HolderID == larder && f.Food && !f.Gone {
			return true
		}
	}
	return false
}

// kitchenTurn walks someone who needs it to the hall when a meal is served,
// and sits them down to it.
func (b *Town) kitchenTurn(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	// Hunger with nothing at home comes before a visit or a stroll; work,
	// company and being busy keep their place (footballFree).
	if !b.kitchenSoon(tick) || !b.needsKitchen(id, tick) || b.rationsLeft(townDay(tick)) == 0 || b.Entities[id].WalkWith != nil || !b.footballFree(id, tick) {
		return planned
	}
	h := b.hall()
	if b.atKitchen(id) {
		if !b.kitchenServing(tick) {
			return spatialEffect{} // Waiting for it to open.
		}
		if effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionKitchen}); fail == nil {
			return effect
		}
		return planned
	}
	if step := b.walkToHall(scope, id, h); step.kind != "" {
		return step
	}
	return planned
}

// walkToHall is a step of the way into the hall, from anywhere in town: the
// trip into a place (travel.go), out of wherever they are first if the trip
// can't start there.
func (b *Town) walkToHall(scope Scope, id string, h *Business) spatialEffect {
	if effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionGoInto, Args: ActionArgs{Target: h.FloorID}}); fail == nil {
		return effect
	}
	if effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionGoOut}); fail == nil {
		return effect
	}
	return b.stepToward(scope, id, h.Outside)
}

// kitchenSeen is someone else eating at the kitchen, as one there sees it.
func (b *Town) kitchenSeen(viewer string, e Event) string {
	if e.Kind != "kitchen_meal" || e.ActorID == viewer || !b.atKitchen(viewer) {
		return ""
	}
	return b.fillPhrase("kitchen-seen", "{name} sits down to a plate at the long table.", map[string]string{"name": capitalize(b.theName(e.ActorID))})
}
