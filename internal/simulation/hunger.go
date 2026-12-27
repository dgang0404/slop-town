// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Hunger (docs/plans/food-and-sleep.md, step 6; the owner's decisions of 9
// December 2026). In a sized town, everyone eats once a day, and a day is
// counted from waking, not from midnight:
//   - Waking without having eaten since last waking, or a whole day awake
//     without a meal, brings on the hungry ailment.
//   - Hungry, someone tires sooner (each step on the street counts twice
//     toward being tired) and is weaker for the day (what they can lift and
//     carry is one less). Eating anything puts it right.
//   - Supper. A townsperson who hasn't eaten since waking eats at home in the
//     evening, each at their own time: those who skip breakfast, and anyone
//     who missed it.
//   - The player feels it: “You're hungry.” Nobody else can see it.
//
// The base game has no starving: hunger is an ailment, never worse. The
// same rules hold for the player and the townsfolk.
// Hungry is the felt ailment.
const Hungry PerceptionKind = "hungry"

func (b *Town) hungerOn() bool { return b.nightOn() }

// woke marks someone waking: hungry if they haven't eaten since they last woke.
func (b *Town) woke(id string, e *SpatialEntity, tick int64) {
	b.drinkMorning(id, e, tick) // heavy_drink.go
	if !b.hungerOn() {
		return
	}
	e.Hungry = e.Hungry || e.AteBy <= e.WokeAt && tick > 0 // Someone up already as the town starts had supper like anyone.
	countUnfed(e)                                          // Days without food (famished.go).
	from := awakeFrom(*e)
	e.WokeAt = tick
	b.wokeFromNight(e, from, tick) // sleep_length.go
	b.sleptOff(id, e)              // sleep_quality.go
	b.markDay(e)                   // practice_counts.go
	b.innMorning(id, e, tick)      // inn.go
	b.toiletAfterWaking(id, e, tick)
}

// hungerTurn makes anyone a whole day awake without a meal hungry.
func (b *Town) hungerTurn(tick int64) {
	if !b.hungerOn() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind == Actor && !e.Dead && !e.Asleep && !e.Hungry && tick-e.WokeAt >= minutesPerDay && e.AteBy <= e.WokeAt {
			e.Hungry = true
			b.Entities[id] = e
		}
	}
}

// strengthNow is what someone can lift today: one less while hungry, and one
// less while putting off the toilet (toilet.go).
func (b *Town) strengthNow(e SpatialEntity) int {
	strength := e.Strength
	if e.Hungry && b.hungerOn() {
		strength--
	}
	if e.holdingOn(b.now) {
		strength--
	}
	if strength < e.Strength {
		return max(strength, 1)
	}
	return strength
}

// supperMinute is when this person sits down to supper, if they need one.
func (b *Town) supperMinute(id string, day int64) int64 {
	return 18*60 + int64(seededSample(b.Seed, "supper/"+id, uint64(day))%150)
}

// supper is an evening meal at home for someone who hasn't eaten since waking.
func (b *Town) supper(id string, e SpatialEntity, tick int64, larder string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	store := b.Entities[larder]
	near := inReach(e.Placement.Cell, store.Placement.Cell)
	if e.AteBy > e.WokeAt {
		if near && store.Open && tick+1-e.AteBy <= 2 {
			return act(Proposal{Action: ActionClose, Args: ActionArgs{Target: larder}}), true // Tidy, after eating.
		}
		return spatialEffect{}, false
	}
	if minute := b.ClockMinute(tick); minute < b.supperMinute(id, townDay(tick)) && (minute >= 12*60) {
		return spatialEffect{}, false // Not yet: in the evening, or home late after midnight (cast_homes.go).
	}
	var food []string
	for fid, f := range b.Entities {
		if f.Placement.HolderID == larder && f.Food && !f.Gone {
			food = append(food, fid)
		}
	}
	if len(food) == 0 {
		return spatialEffect{}, false
	}
	switch {
	case !near:
		return b.homeWalk(e.Placement.Cell, store.Placement.Cell, act), true // By heart, as for breakfast: it may be out of sight.
	case !store.Open:
		return act(Proposal{Action: ActionOpen, Args: ActionArgs{Target: larder}}), true
	}
	slices.Sort(food)
	return act(Proposal{Action: ActionEat, Args: ActionArgs{Target: food[0]}}), true
}

var hungerPhraseIDs = []string{"scene-hungry"}

// validHunger checks the hunger marks: only in a sized town, only people.
func (b *Town) validHunger(id string, e SpatialEntity) error {
	if !e.Hungry && e.WokeAt == 0 {
		return nil
	}
	if !b.hungerOn() || e.Kind != Actor || e.WokeAt < 0 {
		return fmt.Errorf("invalid hunger for %q", id)
	}
	return nil
}
