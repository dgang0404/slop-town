// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Hiking (owner, 24 December 2026; travel.md, "Hiking"). A hike is a walk out
// along the trail to the town's edge (trail.go), taken minute by minute like
// any trip. The trail's squares tire and train a walker as the street's do,
// and the going is heavier in rain, snow and frost: mud and ice take more out
// of the legs. Someone worn out stops where they are to get their breath, and
// can rest and go on, or turn for home. The same for townsfolk.

// ActionHike walks out along the trail to its end.
const ActionHike ActionKind = "hike"

var hikePhraseIDs = []string{"hike-head", "hike-on", "hike-arrive", "hike-spent", "fail-hike-none", "fail-hike-there", "fail-hike-tired",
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
	walking := b.fillPhrase("hike-head", "You head for {trail}.", vars)
	if b.onTrail(actor.Placement.Cell) {
		walking = b.fillPhrase("hike-on", "You walk on along {trail}.", vars)
	}
	arriving := b.fillPhrase("hike-arrive", "You reach the end of {trail}.", vars)
	return b.walkTowards(id, actor, next, dir, walking, arriving, arrived(next))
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
