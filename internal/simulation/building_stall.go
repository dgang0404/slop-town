// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A build that stops stands as a site (docs/plans/mods.md, "A building and
// construction pack", part 4; the owner, 24 December 2026). The half wall stays
// on the map and in the look of the street. Bad weather takes a little of it
// back now and then, never the footings. Left long enough, or once whoever
// asked for it has died, anybody at it can pick it up where it was left, flaws
// and all, and the council leaves it theirs.
const (
	siteTakeOver = "take over"

	weatherTakesIn = 3 // One bad day in so many costs an idle site a go.
	idleTwice      = 2 // Anybody's, after this many times as long as it takes to look idle.
)

var siteStandsIdle = seededNumber{"days before a site looks left", 6, 10}

var siteLeftIDs = []string{"build-idle", "build-idle-open", "build-taken-over", "fail-build-take"}

// idleFor is how many days a site's gone without anybody working on it.
func (b *Town) idleFor(x *Build) int64 {
	return townDay(b.now) - max(x.Last, x.Given)
}

func (b *Town) siteIdle(x *Build) bool {
	return x.Given > 0 && !x.finished() && b.idleFor(x) >= b.minutes(siteStandsIdle)
}

// siteOpenToAll reports whether anybody could carry a site on.
func (b *Town) siteOpenToAll(x *Build) bool {
	return b.siteIdle(x) && (b.Entities[x.Asker].Dead || b.idleFor(x) >= idleTwice*b.minutes(siteStandsIdle))
}

// siteToTake is somebody else's site that someone standing at it could carry on.
func (b *Town) siteToTake(id string) *Build {
	at := b.Entities[id].Placement
	if !b.builds() || b.Council == nil || at.HolderID != "" || !b.outdoors(at.Cell) || b.isChild(id) {
		return nil
	}
	if x := b.buildOf(id); x != nil && x.Refused == 0 && !x.finished() {
		return nil // One at a time.
	}
	for i := range b.Council.Builds {
		if x := &b.Council.Builds[i]; x.Asker != id && inReach(at.Cell, x.Door) && b.siteOpenToAll(x) {
			return x
		}
	}
	return nil
}

func (b *Town) planTakeOver(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	x := b.siteToTake(id)
	if x == nil {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase("fail-build-take", "For that you'd need to be at a site that's been left a good while, with no house of your own on the go.")}
	}
	c, was := b.Council.clone(), x.Asker
	c.Builds = slices.DeleteFunc(c.Builds, func(y Build) bool { return y.Asker == id }) // An old one, finished or refused.
	y := &c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == was })]
	y.Asker, y.Last, y.Asking, y.Day, y.Coming, y.Worked = id, townDay(b.now), 0, 0, nil, nil
	return spatialEffect{kind: siteAsked, payload: EventPayload{Council: c}, entityID: id, entity: actor,
		message: b.phrase("build-taken-over", "You pull the weeds out of the footings and stack what's lying about. Somebody began this. You'll finish it.")}, nil
}

// weatherOnSites is what a bad day does to those nobody's working on.
func (b *Town) weatherOnSites(c *Council, today int64) {
	if b.buildWeather() == 0 {
		return
	}
	for i := range c.Builds {
		x := &c.Builds[i]
		if !b.siteIdle(x) || b.stageAt(x.Plan, x.Goes).id == "ground" || !b.chance("build/weather/"+x.Door.FloorID+x.Asker, uint64(today), weatherTakesIn, 1) {
			continue
		}
		if back := x.Goes - 1; b.stageAt(x.Plan, back).id != "ground" {
			x.Goes, x.Flaws = back, min(x.Flaws, back)
		}
	}
}

// siteLeft is what an idle site adds to the look of it.
func (b *Town) siteLeft(x *Build) string {
	switch {
	case b.siteOpenToAll(x):
		return b.phrase("build-idle-open", "Grass has come up through it. Whoever it was isn't coming back to it, and nobody would mind if somebody else did.")
	case b.siteIdle(x):
		return b.phrase("build-idle", "Nobody's touched it for days.")
	}
	return ""
}
