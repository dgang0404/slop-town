// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Eating (docs/plans/food-and-sleep.md, step 1; the owner's decisions of 9
// December 2026). In a sized town, anyone can eat food they carry: the
// player and townsfolk by the same rule. Eaten food is gone from the world
// but stays on record, as a wilted sprig does, and whoever sees it is told
// “The clerk eats the apple.” and remembers it. Hunger, and what a meal does
// for someone, come in later steps; this one only records when each person
// last ate. The street's food stand holds the first food.
var eatingPhraseIDs = []string{"eat-done", "drink-done", "drink-merry", "fail-not-food", "narr-actor-eats", "journal-saw-eat", "journal-outcome-verb-eat"}

// ActionEat eats food the actor carries.
const ActionEat ActionKind = "eat"

func (b *Town) eats() bool { return true }

// markFood marks the food a new town starts with as something to eat.
func (b *Town) markFood() {
	if !b.eats() {
		return
	}
	id := url.PathEscape(b.WorldID) + "/stand-food"
	if e, ok := b.Entities[id]; ok && e.Kind == Item {
		e.Food = true
		b.Entities[id] = e
	}
}

// eat plans eating something the actor carries.
func (b *Town) eat(actorID string, actor SpatialEntity, itemID string) (spatialEffect, *actionFailure) {
	item := b.Entities[itemID]
	if !item.Food {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-not-food", "You can't eat the "+item.Name+".", map[string]string{"name": item.Name})
	}
	if item.Placement.HolderID != actorID && !b.reachableFood(actorID, item) { // Or within reach (meals.go).
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-not-carrying", "You aren't carrying that.")
	}
	return spatialEffect{kind: "item_eaten", payload: EventPayload{Target: itemID},
		message:  b.eatLine(item) + b.eatIce(actorID, item) + b.chewLine(actorID) + b.togetherLine(b.mealCompanions(actorID, b.now)) + b.heavyAfter(actorID, item), // An egg is cracked open (food_eggs.go), shared (meals.go).
		entityID: actorID, entity: actor}, nil
}

// ate takes eaten food out of the world and notes, on the eater as the
// action leaves them, when they last ate.
func (b *Town) ate(event Event, eater *SpatialEntity) {
	item := b.Entities[event.Payload.Target]
	drink := item.Drink
	b.makeGone(event.Payload.Target)
	b.toiletAfterMeal(event.ActorID, eater, drink, event.Tick)                                 // toilet.go
	b.shareMeal(eater, event.ActorID, b.mealCompanions(event.ActorID, event.Tick), event.Tick) // meals.go
	eater.AteBy = event.Tick + 1
	eater.Hungry, eater.DaysUnfed = false, 0   // Fed: the ailment is put right (hunger.go, famished.go).
	b.ateIce(event.ActorID, eater, item)       // ice_cream.go
	b.chewed(event.ActorID, eater, event.Tick) // teeth.go
	if looseningDrink(item) {
		b.loosen(event.ActorID, eater)  // mild_drink.go
		b.tookAle(event.ActorID, eater) // heavy_drink.go
	}
}

// validFood checks the food marks: only items are food, only people eat,
// and only in a sized town.
func (b *Town) validFood(id string, e SpatialEntity) error {
	if e.Food && (!b.eats() || e.Kind != Item) {
		return fmt.Errorf("invalid food %q", id)
	}
	if e.AteBy != 0 && (!b.eats() || e.Kind != Actor || e.AteBy < 0) {
		return fmt.Errorf("invalid meal for %q", id)
	}
	return nil
}

// sawEaten checks a sighting of someone eating: the thing eaten was food,
// and is gone.
func (b *Town) sawEaten(e NotebookEntry) bool {
	food := b.Entities[e.Target]
	return b.eats() && food.Kind == Item && food.Food && food.Gone
}
