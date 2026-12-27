// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The swimming baths (docs/plans/pastimes.md, "Swimming baths"): an indoor
// pool with an attendant, in a big town, added like the allotments so no
// other place is lost to it (swimming_baths.sql). Going in is free, as it's
// the town's own. Anyone there can swim lengths, which practises swimming
// and grows the same fitness walking does; dive, which goes well or doesn't;
// or race somebody, once a day with each person. The same rules for
// townsfolk, who take to the water or don't by the seed.

const (
	bathsKind                = "baths"
	ActionSwim    ActionKind = "swim" // Lengths, or a dive.
	ActionRace    ActionKind = "race"
	swamKind                 = "swam"
	racedKind                = "raced"
	diveBody                 = "dive"
	diveGoesAt               = 11 // To go in cleanly.
	raceAgreeAt              = 8  // To say yes to a race.
	swimmingSkill            = "swimming"
)

// Seeded: each draws its own (seeded_number.go).
var (
	swimRegular = seededNumber{"swim regular", 15, 35} // Out of a hundred: how many townsfolk take to the water.
	swimErrand  = seededNumber{"swim errand", 14, 18}  // A swimmer beats this on a check to make a day's outing of it.
	swimOneIn   = seededNumber{"swim one in", 4, 9}    // An idle minute there: a one-in-this chance of going in.
	swimMinutes = seededNumber{"swim minutes", 15, 30} // How long someone's lengths take them.
	diveMinutes = seededNumber{"dive minutes", 2, 4}
	raceMinutes = seededNumber{"race minutes", 3, 6}
)

var swimIDs = []string{"words-swim_lengths", "words-swim_dive_well", "words-swim_dive_badly", "words-race_won", "words-race_lost", "words-race_no",
	"words-swim_seen", "words-dive_seen", "words-dive_seen_badly", "words-race_seen", "fail-swim", "fail-race", "fail-race-again", "fail-race-far"}

func init() {
	longActionMinutes[ActionSwim], longActionVerb[ActionSwim] = int64(swimMinutes.most), "swimming"
	longActionMinutes[ActionRace], longActionVerb[ActionRace] = int64(raceMinutes.most), "racing"
}

// bathsHere is the open baths someone is standing in, or nil.
func (b *Town) bathsHere(id string) *Business {
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz == nil || at.FloorID != bz.FloorID || bz.Kind != bathsKind || !b.shopOpen(bz, b.now) {
		return nil
	}
	return bz
}

// maySwim reports whether someone's at the baths and free to go in.
func (b *Town) maySwim(id string) bool {
	return b.bathsHere(id) != nil && !b.Entities[id].down() && b.footballFree(id, b.now)
}

// racedToday reports whether these two have raced, or been asked to, today.
func (b *Town) racedToday(id, other string) bool {
	e := b.Entities[id]
	return e.RaceDay == townDay(b.now) && slices.Contains(e.RacedWith, other)
}

func (b *Town) canRace(id, other string) bool {
	return id != other && b.maySwim(id) && b.maySwim(other) && b.isChild(id) == b.isChild(other) && !b.racedToday(id, other) &&
		inReach(b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell)
}

// swimStrength is what somebody brings to a race.
func (b *Town) swimStrength(id string) int {
	e := b.Entities[id]
	return modifier(e.Strength) + e.fitness() + b.skillOf(id, swimmingSkill)
}

func (b *Town) planSwim(id string, actor SpatialEntity, how string) (spatialEffect, *actionFailure) {
	if !b.maySwim(id) || how != "" && how != diveBody {
		return spatialEffect{}, b.actionUnavailable("fail-swim", "There's nowhere to swim here just now.")
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	line, minutes, verdict := "swim_lengths", swimMinutes, ""
	if how == diveBody {
		line, minutes, verdict = "swim_dive_badly", diveMinutes, "badly"
		if b.check("dive/"+id, uint64(b.now), diveGoesAt, modifier(actor.Coordination), b.skillOf(id, swimmingSkill)) {
			line, verdict = "swim_dive_well", "well"
		}
	}
	actor.BusyWith, actor.BusyUntil = ActionSwim, b.now+b.minutes(minutes)-1
	return spatialEffect{kind: swamKind, entityID: id, entity: actor, payload: EventPayload{Body: how, Verdict: verdict},
		message: b.pickWord(line, fmt.Sprintf("%s/%d", id, b.now))}, nil
}

func (b *Town) planRace(id string, actor SpatialEntity, other string) (spatialEffect, *actionFailure) {
	vars := map[string]string{"name": b.theName(other), "Name": capitalize(b.theName(other))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case !b.maySwim(id):
		return no("fail-race", "There's nowhere to race here just now.")
	case b.racedToday(id, other):
		return no("fail-race-again", "You've asked {name} once today. Leave it till tomorrow.")
	case !b.canRace(id, other):
		return no("fail-race-far", "{Name} can't race you just now.")
	}
	effect := spatialEffect{kind: racedKind, payload: EventPayload{Target: other, Verdict: "no"}, entityID: id, entity: actor}
	line := "race_no"
	if !b.distrusts(other, id) && !b.Entities[other].Bonds[id].Estranged &&
		b.check("race/yes/"+other+"/"+id, uint64(townDay(b.now)), raceAgreeAt, modifier(b.outgoingNow(other)), b.Entities[other].Affection[id]) {
		// Each rolls, and a tie goes to the one who was asked.
		die := func(who string) int { return 1 + int(seededSample(b.Seed, "race/"+who, uint64(b.now))%20) }
		line, effect.payload.Verdict = "race_lost", "lost"
		if die(id)+b.swimStrength(id) > die(other)+b.swimStrength(other) {
			line, effect.payload.Verdict = "race_won", "won"
		}
		b.finishStudy(id, &actor, b.now)
		actor.BusyWith, actor.BusyUntil = ActionRace, b.now+b.minutes(raceMinutes)-1
		effect.entity = actor
	}
	effect.message = fillVars(b.pickWord(line, id+"/"+other), vars)
	return effect, nil
}

// swimPractice is what time in the water does for somebody.
func (b *Town) swimPractice(id string, tick int64) {
	b.practiseSkill(id, swimmingSkill, tick, maxStat, false)
	if e := b.Entities[id]; e.Walking > 0 {
		b.practiseAbility(&e.Walking, &e.WalkingPractice, &e.WalkingTick, maxWalking, tick) // walking_level.go
		b.Entities[id] = e
	}
}

// swam is what comes of a swim, a dive or a race.
func (b *Town) swam(event Event) {
	id, other := event.ActorID, event.Payload.Target
	switch event.Kind {
	case swamKind:
		e := b.Entities[id]
		if event.Payload.Verdict == "badly" {
			b.embarrass(&e, id, b.embarrassSteps(id, event.Sequence))
		} else {
			b.gladden(id, &e)
		}
		b.Entities[id] = e
		if event.Payload.Body == "" {
			b.swimPractice(id, event.Tick)
		}
	case racedKind:
		day, raced := townDay(event.Tick), event.Payload.Verdict != "no"
		for _, p := range [][2]string{{id, other}, {other, id}} {
			e := b.Entities[p[0]]
			if e.RaceDay != day {
				e.RaceDay, e.RacedWith = day, nil
			}
			e.RacedWith = append(slices.Clone(e.RacedWith), p[1])
			if raced && p[0] == other {
				b.finishStudy(other, &e, event.Tick)
				e.BusyWith, e.BusyUntil = ActionRace, b.Entities[id].BusyUntil
			}
			if raced && (event.Payload.Verdict == "won") == (p[0] == id) {
				b.gladden(p[0], &e)
			}
			b.Entities[p[0]] = e
		}
		if raced {
			b.warmTo(id, other)
			b.warmTo(other, id)
			b.swimPractice(id, event.Tick)
			b.swimPractice(other, event.Tick)
		}
	}
}

// takesToWater reports whether this townsperson is a swimmer.
func (b *Town) takesToWater(id string) bool {
	return b.chance("swim/regular/"+id, 0, 100, int64(b.number(swimRegular)))
}

// swimErrandFor is a swimmer's day out at the baths, or nowhere.
func (b *Town) swimErrandFor(id string, tick int64) string {
	if !b.takesToWater(id) || !b.check("swim/errand/"+id, uint64(townDay(tick)), b.numberOf(id, swimErrand), modifier(b.Entities[id].Walking), b.BodyModifier(id, tick)) {
		return ""
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind == bathsKind && !bz.Shut && b.shopOpen(bz, tick) && !b.employedAt(bz, id) && !b.barred(id, bz, tick) {
			return bz.FloorID
		}
	}
	return ""
}

// swimTurn is a townsperson at the baths going in: a race with somebody they
// like who's there, a dive if they're good at it, or lengths.
func (b *Town) swimTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) || !b.maySwim(id) || !b.takesToWater(id) || slices.Contains(staffOf(b.bathsHere(id)), id) ||
		!b.chance("swim/go/"+id, uint64(tick), uint64(b.numberOf(id, swimOneIn)), 1) {
		return planned
	}
	actor := b.Entities[id]
	for _, other := range b.peopleOn(actor.Placement.Cell.FloorID) {
		if other != b.playerID() && b.likes(id, other) && b.takesToWater(other) && b.canRace(id, other) { // The player's asked by nobody, and can ask anyone.
			if effect, no := b.planRace(id, actor, other); no == nil {
				return effect
			}
		}
	}
	how := ""
	if b.check("swim/how/"+id, uint64(tick), diveGoesAt, modifier(actor.Coordination)) {
		how = diveBody
	}
	if effect, no := b.planSwim(id, actor, how); no == nil {
		return effect
	}
	return planned
}

// swimSeen is somebody else in the water, to someone there to see it.
func (b *Town) swimSeen(viewer string, e Event) string {
	if e.Kind != swamKind && e.Kind != racedKind || e.Payload.Verdict == "no" || viewer == e.ActorID || viewer == e.Payload.Target {
		return ""
	}
	view, err := b.sightOf(e.Scope, viewer)
	if err != nil || !view.hasTarget(e.ActorID) || e.Kind == racedKind && !view.hasTarget(e.Payload.Target) {
		return ""
	}
	first, second, line := e.ActorID, e.Payload.Target, "swim_seen"
	switch {
	case e.Kind == racedKind:
		line = "race_seen"
		if e.Payload.Verdict == "lost" {
			first, second = second, first // The winner's named first.
		}
	case e.Payload.Verdict == "well":
		line = "dive_seen"
	case e.Payload.Verdict == "badly":
		line = "dive_seen_badly"
	}
	vars := map[string]string{"One": capitalize(b.theName(first))}
	if second != "" {
		vars["other"] = b.theName(second)
	}
	return fillVars(b.pickWord(line, e.ActorID+"/"+e.Payload.Target), vars)
}

func (b *Town) validRaces(e SpatialEntity) bool {
	return e.RaceDay >= 0 && (len(e.RacedWith) == 0 || e.Kind == Actor && e.RaceDay > 0)
}
