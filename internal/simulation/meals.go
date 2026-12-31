// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Townsfolk eat (docs/plans/food-and-sleep.md, step 3). In a sized town:
//   - Food within reach can be eaten where it is, loose or in an open
//     container, by the same reach rule as taking it. Food in someone else's
//     hands can't.
//   - Every home's larder (a house's pantry, or a smaller home's one
//     cupboard, box or trunk) fills again each morning: an egg for everyone
//     who lives there and two to spare. Townsfolk homes gain a cupboard.
//   - Townsfolk eat breakfast at home at a minute of their own (a worker's
//     a few minutes before setting off, or not at all once it's time to go), by the
//     player's actions: they walk to the larder, open it, eat an egg and
//     close it again. Someone whose larder is empty goes without.
//   - Eating together is better. A meal eaten on the same floor as someone
//     else who ate within the hour, on the street within a few steps, pleases
//     both, each for as long as their nature holds a pleasure (pleasure.go).
//     A family at breakfast eats together. Someone grieving isn't lifted by it.
const (
	breakfastLatest = 10 * 60 // Breakfast is over by ten.
	breakfastSpread = 60      // Minutes after the eggs are laid when someone means to eat.
)

// Seeded: each draws its own (seeded_number.go).
var (
	mealCompanyWithin = seededNumber{"meal company within", 45, 75} // Minutes: someone who ate this recently shares the meal.
	breakfastTime     = seededNumber{"breakfast time", 5, 15}       // Minutes a worker leaves for breakfast before setting off.
)

var mealsPhraseIDs = []string{"eat-together", "scene-landmark-others-living-room", "scene-landmark-others-bedroom"}

func (b *Town) eatsMeals() bool { return true }

// ateToday reports whether someone has eaten on this town day.
func (b *Town) ateToday(e SpatialEntity, tick int64) bool {
	return e.AteBy > 0 && townDay(e.AteBy-1) == townDay(tick)
}

// breakfastMinute is the minute of the day this person means to eat: for a
// worker, a few minutes before they set off.
func (b *Town) breakfastMinute(id string, day int64) int64 {
	minute := layingMinute + int64(seededSample(b.Seed, "breakfast/"+id, uint64(day))%breakfastSpread)
	if b.mealHabits() {
		minute = b.habitMinute(id, day) // Each their own habit (meal_habits.go).
	}
	if b.worksShifts(id) {
		_, start, _ := b.outingPlan(id, day)
		minute = max(b.earliestBreakfast(), min(minute, start-b.minutesOf(id, breakfastTime)))
	}
	if leave, ok := b.setsOffForWork(id); ok {
		minute = max(b.earliestBreakfast(), min(minute, leave-b.minutesOf(id, breakfastTime))) // The workplace's staff (cast_homes.go).
	}
	return minute
}

// lateForWork reports whether a worker is due out already: no time for
// breakfast. On the first morning a shop opening at seven, when the story
// starts, means going without.
func (b *Town) lateForWork(id string, tick int64) bool {
	if leave, ok := b.setsOffForWork(id); ok {
		return b.ClockMinute(tick) >= leave // The workplace's staff (cast_homes.go).
	}
	if !b.worksShifts(id) {
		return false
	}
	_, start, _ := b.outingPlan(id, townDay(tick))
	return b.ClockMinute(tick) >= start
}

// larderOn is where a home keeps food: a house's pantry, or the one
// cupboard, box or trunk a smaller home has.
func (b *Town) larderOn(floorID string) string {
	var stores []string
	for _, id := range b.containersOn(floorID) {
		e := b.Entities[id]
		if e.Kind == Container && e.Placement.Cell.FloorID == floorID && e.Placement.HolderID == "" {
			if e.Name == "pantry" {
				return id
			}
			stores = append(stores, id)
		}
	}
	slices.Sort(stores)
	if len(stores) == 0 {
		return ""
	}
	return stores[0]
}

// stockLarders fills every home's larder each morning: an egg for everyone
// who lives there and two to spare.
func (b *Town) stockLarders(day int64) {
	homes := slices.Clone(b.Homes)
	if b.Home != nil {
		homes = append(homes, *b.Home)
	}
	for _, h := range homes {
		larder := b.larderOn(h.FloorID)
		if larder == "" || b.larderMissed(h.FloorID, day) { // From hard up, on a day a food chain breaks (council_kitchen.go).
			continue
		}
		held := 0
		for _, e := range b.Entities {
			if e.Placement.HolderID == larder && e.Food {
				held++
			}
		}
		for n := range len(h.household()) + b.number(pantryEggs) - 1 - held { // Enough for everyone there, and two to spare.
			kept := b.coopLayers() // egg_kinds.go
			animal := kept[seededSample(b.Seed, fmt.Sprintf("larder/%s/%d", h.FloorID, day), uint64(n))%uint64(len(kept))]
			b.newEgg(fmt.Sprintf("%s/larder-egg-%d-%s-%d", url.PathEscape(b.WorldID), day, url.PathEscape(h.FloorID), n), animal, larder)
		}
	}
}

// reachableFood reports whether food is within someone's reach to eat where it is.
func (b *Town) reachableFood(actorID string, item SpatialEntity) bool {
	if !b.eatsMeals() || item.Gone {
		return false
	}
	at := b.Entities[actorID].Placement.Cell
	if item.Placement.HolderID != "" {
		return b.openContainerInReach(at, item.Placement.HolderID)
	}
	return inReach(at, item.Placement.Cell)
}

// mealCompanions are those who share a meal eaten by id at tick.
func (b *Town) mealCompanions(id string, tick int64) []string {
	if !b.eatsMeals() {
		return nil
	}
	at := b.Entities[id].Placement.Cell
	var with []string
	for _, other := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[other]
		if other == id || e.Kind != Actor || !e.aware() || e.AteBy == 0 || tick+1-e.AteBy > b.minutes(mealCompanyWithin) ||
			e.Placement.Cell.FloorID != at.FloorID || b.outdoors(at) && manhattanDistance(at, e.Placement.Cell) > closeWatch {
			continue
		}
		with = append(with, other)
	}
	return with
}

// shareMeal pleases the eater and those they ate with.
func (b *Town) shareMeal(eater *SpatialEntity, eaterID string, with []string, tick int64) {
	if len(with) == 0 {
		return
	}
	if b.mealHabits() {
		// The eater's own feelings, then each companion's (meal_habits.go).
		b.Entities[eaterID] = *eater
		b.mealWith(eaterID, with, tick)
		*eater = b.Entities[eaterID]
		for _, id := range with {
			b.mealWith(id, []string{eaterID}, tick)
		}
		return
	}
	grieving := func(id string) bool { return b.hasGrief() && b.mourns(id) != "" } // Grief isn't lifted by a meal.
	if !grieving(eaterID) {
		feel(&eater.Pleased, &eater.PleasedFade, &eater.Embarrassed, &eater.EmbarrassedFade, b.pleasedStepFor(eaterID), FeltPleased, FeltMorePleased, FeltEased)
	}
	for _, id := range with {
		if grieving(id) {
			continue
		}
		e := b.Entities[id]
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
		b.Entities[id] = e
	}
}

// togetherLine is what eating with someone adds to the eater's line.
func (b *Town) togetherLine(with []string) string {
	if len(with) == 0 || b.hasGrief() && b.mourns(b.playerID()) != "" && (!b.mealHabits() || b.griefWeighs(b.playerID(), b.now)) {
		return ""
	}
	return " " + b.phrase("eat-together", "It's nicer, eating with someone.")
}

// breakfast is a townsperson's move toward eating at home this minute, if
// they're due to eat and have food there. ok is false when they aren't.
func (b *Town) breakfast(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	home := b.homeOf(id)
	if !b.eatsMeals() || home == nil || e.Placement.Cell.FloorID != home.FloorID {
		return spatialEffect{}, false
	}
	minute := b.ClockMinute(tick)
	larder := b.larderOn(home.FloorID)
	if larder != "" && b.hungerOn() && (minute >= breakfastLatest || minute < b.earliestBreakfast()) {
		return b.supper(id, e, tick, larder, act) // hunger.go
	}
	if larder == "" || minute < b.earliestBreakfast() || minute >= breakfastLatest || b.skipsBreakfast(id) {
		return spatialEffect{}, false
	}
	store := b.Entities[larder]
	near := inReach(e.Placement.Cell, store.Placement.Cell)
	if b.ateToday(e, tick) {
		if near && store.Open && !b.stillToEat(home, tick) {
			return act(Proposal{Action: ActionClose, Args: ActionArgs{Target: larder}}), true // Tidy, after eating.
		}
		return spatialEffect{}, false
	}
	if minute < b.breakfastMinute(id, townDay(tick)) || b.lateForWork(id, tick) {
		return spatialEffect{}, false
	}
	var food []string
	for fid, f := range b.Entities {
		if f.Placement.HolderID == larder && f.Food && !f.Gone {
			food = append(food, fid)
		}
	}
	if len(food) == 0 {
		return spatialEffect{}, false // Nothing in; they go without.
	}
	switch {
	case !near:
		return b.homeWalk(e.Placement.Cell, store.Placement.Cell, act), true // By heart, at home (upstairs.go).
	case !store.Open:
		return act(Proposal{Action: ActionOpen, Args: ActionArgs{Target: larder}}), true
	}
	slices.Sort(food)
	return act(Proposal{Action: ActionEat, Args: ActionArgs{Target: food[0]}}), true
}

// addLarders gives each townsperson's home a cupboard to keep food in, where
// its plan has one.
func (b *Town) addLarders() {
	if !b.eatsMeals() {
		return
	}
	for _, h := range b.Homes {
		style := homeStyles[h.Kind]
		if style.store == "" || b.larderOn(h.FloorID) != "" {
			continue
		}
		tile, store, name := byte('c'), style.store, style.storeName
		if style.store2 != "" {
			tile, store, name = 'd', style.store2, style.name2 // A house's pantry, not its wardrobe.
		}
		for y, line := range style.plan {
			if x := strings.IndexByte(line, tile); x >= 0 {
				b.Entities[h.Owner+"-"+store] = SpatialEntity{Name: name, Kind: Container,
					Placement: Placement{Cell: CellPosition{FloorID: h.FloorID, X: x, Y: y}}}
			}
		}
	}
}

// othersRoom is a room of a home as someone who doesn't live there names
// it: “in the bedroom”, not “in your bedroom”. It's "" for other places, or
// in a practice town, when townsfolk first stood about their rooms.
func (b *Town) othersRoom(k PerceptionKind) string {
	if !b.eatsMeals() {
		return ""
	}
	switch k {
	case InLivingRoom:
		return b.phrase("scene-landmark-others-living-room", "in the living room")
	case InBedroom:
		return b.phrase("scene-landmark-others-bedroom", "in the bedroom")
	}
	return ""
}

// landmarkFor is a landmark as this observer names it.
func (b *Town) landmarkFor(observerID string, k PerceptionKind) string {
	if other := b.othersRoom(k); other != "" {
		if here := b.homeAt(b.Entities[observerID].Placement.Cell); here != nil && here != b.homeOf(observerID) {
			return other
		}
	}
	return b.landmarkPhrase(k)
}

// stillToEat reports whether anyone at home is due to eat and hasn't: the
// larder stays open for them.
func (b *Town) stillToEat(home *Home, tick int64) bool {
	for _, id := range home.household() {
		e := b.Entities[id]
		if e.aware() && e.Placement.Cell.FloorID == home.FloorID && !b.ateToday(e, tick) && !b.skipsBreakfast(id) && b.ClockMinute(tick) >= b.breakfastMinute(id, townDay(tick)) { // Not someone who never eats breakfast.
			return true
		}
	}
	return false
}

// chore reports whether a sighting is someone eating or at a larder: not
// news worth offering unasked.
func (b *Town) chore(f NotebookEntry) bool {
	if !b.eatsMeals() {
		return false
	}
	switch f.Action {
	case ActionEat:
		return true
	case ActionOpen, ActionClose:
		e := b.Entities[f.Target]
		return e.Kind == Container && b.atHome(e.Placement.Cell)
	}
	return false
}

// VisibleLarder names only the observer's own food cupboard in sight.
// A closed cupboard gives no hint of what is inside.
func (b *Town) VisibleLarder(view Observation) string {
	h := b.homeOf(view.ObserverID)
	if h == nil || b.Entities[view.ObserverID].Placement.Cell.FloorID != h.FloorID {
		return ""
	}
	id := b.larderOn(h.FloorID)
	for _, target := range view.Targets {
		if target.Ref == id {
			return target.Name
		}
	}
	return ""
}
