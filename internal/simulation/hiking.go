// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Hiking (owner, 24 December 2026; travel.md, "Hiking"). A hike is a walk out
// along the trail to the town's edge (trail.go), taken minute by minute like
// any trip. The trail's squares tire and train a walker as the street's do,
// and the going is heavier in rain, snow and frost: mud and ice take more out
// of the legs. Someone worn out stops where they are to get their breath, and
// can rest and go on, or turn for home. The same for townsfolk.

// ActionHike walks out along the trail to its end.
const ActionHike ActionKind = "hike"

var hikePhraseIDs = []string{"hike-head", "hike-on", "hike-arrive", "hike-spent", "fail-hike-none", "fail-hike-there", "fail-hike-tired",
	"hike-lost", "hike-searching", "hike-found",
	"trail-weather-clear", "trail-weather-cloud", "trail-weather-rain", "trail-weather-wind", "trail-weather-fog", "trail-weather-snow", "trail-weather-frost"}

// hikeOffered reports whether someone could set out on a hike now.
func (b *Town) hikeOffered(id string) bool {
	t := b.Trail
	e := b.Entities[id]
	return t != nil && b.footballFree(id, b.now) && e.Placement.Cell != t.far() && e.Fatigue < fatigueLimit && !b.exhausted(e)
}

// planHike takes one step of a hike: out of doors first, then along the
// street to the trail and on to its end.
func (b *Town) planHike(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	t := b.Trail
	switch {
	case t == nil:
		return spatialEffect{}, b.invalidRequest("fail-hike-none", "There's no path out of town to walk.")
	case actor.Placement.Cell == t.far():
		return spatialEffect{}, b.invalidRequest("fail-hike-there", "You're already at the end of the path.")
	case actor.Fatigue >= fatigueLimit || b.exhausted(actor):
		return spatialEffect{}, b.actionUnavailable("fail-hike-tired", "You haven't a hike in you. Rest first.")
	}
	if bz := b.businessAt(actor.Placement.Cell); b.atHome(actor.Placement.Cell) || bz != nil && bz.FloorID != b.FloorID {
		return b.goOut(id, actor) // Out to the street first, then along it.
	}
	end := t.far()
	arrived := func(c CellPosition) bool { return c == end }
	next, dir, ok := b.routeStep(actor.Placement.Cell, arrived)
	if !ok {
		return spatialEffect{}, b.invalidRequest("fail-hike-none", "There's no path out of town to walk.")
	}
	vars := map[string]string{"trail": b.trailName(), "edge": b.townEdge()}
	if actor.LostUntil > b.now {
		return spatialEffect{kind: "actor_waited", message: b.fillPhrase("hike-searching", "You still can't see the path. You pick your way about, looking for it.", vars), entityID: id, entity: actor}, nil
	}
	found := actor.LostUntil != 0
	actor.LostUntil = 0
	if !found && b.losesThePath(id, actor, next) {
		actor.LostUntil = b.now + int64(b.number(lostFor))
		return spatialEffect{kind: "actor_waited", message: b.fillPhrase("hike-lost", "Somewhere back there you've wandered off the path. You stop and look about you.", vars), entityID: id, entity: actor}, nil
	}
	walking := b.fillPhrase("hike-head", "You head for {trail}.", vars)
	if b.onTrail(actor.Placement.Cell) {
		walking = b.fillPhrase("hike-on", "You walk on along {trail}.", vars)
	}
	if found {
		walking = b.fillPhrase("hike-found", "There it is: you find the path again, and go on.", vars)
	}
	arriving := b.fillPhrase("hike-arrive", "You reach the end of {trail}.", vars)
	effect, failure := b.walkTowards(id, actor, next, dir, walking, arriving, arrived(next))
	if failure == nil && effect.entityID == id && effect.entity.Placement.Cell == end {
		effect.entity.Hikes = min(effect.entity.Hikes+1, hikesKnown) // They know the way a little better.
	}
	return effect, failure
}

// Getting lost (owner, 24 December 2026): in fog, or on hard and above, a
// hiker can lose the path for a while. Each new stretch of the trail is a
// check: a twenty-sided die with their perception, their carefulness and how
// well they know the way, against a number to beat that fog and the harder
// levels raise. Lost, they look for it for a seeded few minutes, then find it
// again and go on.
const (
	hikesKnown    = 5 // Hikes that each help to know the way, up to +2 (docs/plans/fixed-numbers.md).
	lostFog       = 9 // To beat in fog, on easy or medium.
	lostHard      = 5 // To beat on hard, in clear weather; each harder level adds 2, and fog adds lostFog-lostHard.
	lostLevelStep = 2
)

var lostFor = seededNumber{"lost for", 3, 8} // Minutes spent looking for the path.

// losesThePath reports whether someone stepping onto a new stretch of the
// trail loses the path there.
func (b *Town) losesThePath(id string, actor SpatialEntity, next CellPosition) bool {
	at := actor.Placement.Cell
	if !b.onTrail(at) || !b.onTrail(next) || next == b.Trail.far() || (at.X+at.Y)/trailStretch == (next.X+next.Y)/trailStretch {
		return false
	}
	target := b.lostTarget()
	if target == 0 {
		return false
	}
	return !b.check("hike/lost/"+id, uint64(b.now), target, modifier(actor.Perception), modifier(actor.Careful), actor.Hikes*2/hikesKnown)
}

// lostTarget is the number to beat to keep the path now, or 0 where nobody
// loses it: in clear weather on easy and medium.
func (b *Town) lostTarget() int {
	fog := b.hasSky() && b.weatherAt(b.now) == "fog"
	harder := slices.Index(Difficulties, b.difficulty()) - slices.Index(Difficulties, Hard)
	switch {
	case harder < 0 && !fog:
		return 0
	case harder < 0:
		return lostFog
	}
	target := lostHard + harder*lostLevelStep
	if fog {
		target += lostFog - lostHard
	}
	return target
}

// hikeOver reports whether a hike has ended: at the trail's end, or with the
// hiker's legs done.
func (b *Town) hikeOver(id string) bool {
	e := b.Entities[id]
	return b.Trail == nil || e.Placement.Cell == b.Trail.far() || e.Fatigue >= fatigueLimit || b.exhausted(e)
}

// hikeSpent is told when a hike stops short, the hiker worn out.
func (b *Town) hikeSpent(id string) string {
	if b.Trail == nil || b.Entities[id].Placement.Cell == b.Trail.far() {
		return ""
	}
	return b.phrase("hike-spent", "Your legs have had enough. You stop to get your breath back.")
}

// heavyGoing reports whether the trail is hard underfoot now: mud after rain,
// snow, or frost.
func (b *Town) heavyGoing(tick int64) bool {
	if !b.hasSky() {
		return false
	}
	switch b.weatherAt(tick) {
	case "rain", "snow", "frost":
		return true
	}
	return false
}

// trailWeather is the weather as it is on the trail: the same for an hour.
func (b *Town) trailWeather(at CellPosition, tick int64) string {
	if !b.hasSky() || !b.onTrail(at) {
		return ""
	}
	day, minute := minuteClockDay(tick)
	weather := b.weatherAt(tick)
	return b.lineAt("trail-weather-"+weather, "", nil, wordMoment{tick: tick, place: PlaceStreet, key: fmt.Sprint("trail/weather/", day, "/", minute/60, "/", weather)})
}

// Townsfolk hike on their days off (owner, 24 December 2026): the active and
// outdoorsy, by a seeded leaning helped by strength, curiosity and fitness,
// on some of their free days, and seldom in heavy going unless they're very
// keen. They walk it as the player does, by the same hike, and sit down for
// a rest when their legs are done before going on.

// hiker is someone who likes a hike.
func (b *Town) hiker(id string) bool {
	e := b.Entities[id]
	return b.hikeKeenness(id) >= hikerAt && !b.isChild(id) && e.Kind == Actor
}

func (b *Town) hikeKeenness(id string) int {
	e := b.Entities[id]
	return b.rangeFor("hike/keen/"+id, 1, 10) + modifier(e.Strength) + modifier(e.Curious) + e.EnduranceBouts
}

const (
	hikerAt     = 9  // How keen a hiker is (docs/plans/fixed-numbers.md).
	hikeDiehard = 12 // So keen they go in mud and frost.
)

var hikeOften = seededNumber{"hike often", 20, 60} // A hiker's chance in a hundred of a hike on a free day.

// hikeOuting reports whether a townsperson takes today's outing as a hike.
func (b *Town) hikeOuting(id string, tick int64) bool {
	day := townDay(tick)
	if b.Trail == nil || id == b.playerID() || !b.dayOff(id, day) || !b.hiker(id) || !b.hikeOffered(id) {
		return false
	}
	if (b.heavyGoing(tick) || b.hasSky() && b.weatherAt(tick) == "fog") && b.hikeKeenness(id) < hikeDiehard {
		return false
	}
	return b.chance("hike/today/"+id, uint64(day), 100, int64(b.numberOf(id, hikeOften)))
}

// hikeStep is a townsperson's next minute of a hike: on along the trail, or a
// rest where their legs gave out.
func (b *Town) hikeStep(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if e.Fatigue >= fatigueLimit || b.exhausted(e) {
		return act(Proposal{Action: ActionRest}), true
	}
	effect := act(Proposal{Action: ActionHike})
	return effect, effect.kind != ""
}
