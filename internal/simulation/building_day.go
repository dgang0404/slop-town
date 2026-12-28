// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Building days: neighbours come and help put a house up (docs/plans/mods.md,
// "A building and construction pack", part 4; the owner, 24 December 2026).
// Whoever's building pins up a note for one of the next few days. On the day,
// those who know them, and like them or are good-natured, and aren't at work
// come for the middle of it. Nobody's made to, and it can be a thin turnout.
//
// They're the same goes as anybody's: each by their own hand, skill and luck, so
// a clumsy friend leaves flaws like anyone. The council sends a load for each.
// An hour side by side, and both think a little more of each other for it. If the
// builder hands food round, once a day, they think a little more again.
const (
	dayOpens      = 10 // The hours people come for.
	dayCloses     = 14
	daysAhead     = 3  // As far off as a building day can be.
	siteHandsMost = 8  // More would get in each other's way.
	comesAt       = 12 // To beat, to give up the morning for it.
	handsSeen     = 3  // Names said before it's “and others”.

	siteLunch = "lunch"

	siteUndone = 0 // How a go went, in the event's Value.
	siteFlawed = 1
	siteSound  = 2
	siteFirst  = 4 // Added for a helper's first.
)

var buildDayIDs = []string{"build-day-set", "build-day-tomorrow", "build-day-two", "build-day-three", "build-day-hands", "build-day-more", "build-day-alone", "build-heard-sound", "build-heard-flawed", "build-heard-undone", "fail-build-day", "build-lunch", "build-lunch-short", "fail-build-lunch"}

// dayOptions are the days a builder could ask people for.
func (b *Town) dayOptions(id string) []string {
	x := b.buildOf(id)
	if x == nil || x.Given == 0 || x.finished() || x.Day >= townDay(b.now) || !b.nightOn() {
		return nil
	}
	return []string{"day 1", "day 2", "day 3"}
}

// planDay is pinning a note up for one of them.
func (b *Town) planDay(id, body string) (spatialEffect, *actionFailure) {
	n := slices.Index(b.dayOptions(id), body) + 1
	if n == 0 {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase("fail-build-day", "One building day at a time, and no more than three days off: “build day 1” is tomorrow.")}
	}
	c := b.Council.clone()
	x := &c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == id })]
	x.Day, x.Coming, x.Worked = townDay(b.now)+int64(n), nil, nil
	when := b.phrase("build-day-tomorrow", "tomorrow")
	switch n {
	case 2:
		when = b.phrase("build-day-two", "the day after tomorrow")
	case daysAhead:
		when = b.phrase("build-day-three", "in three days")
	}
	return spatialEffect{kind: siteAsked, payload: EventPayload{Council: c}, entityID: id, entity: b.Entities[id],
		message: b.fillPhrase("build-day-set", "You pin a note to the post: building here {when}, from ten, all hands welcome. Now it's up to them.", map[string]string{"when": when})}, nil
}

// handsFor is who comes on the day: people who know the builder, with those who
// like them most first when there are more than there's room for.
func (b *Town) handsFor(x *Build, day int64) (out []string) {
	people := slices.Clone(b.grownTownsfolk())
	shuffle(b.Seed, "build/hands/"+x.Asker, people)
	slices.SortStableFunc(people, func(a, z string) int { return b.Entities[z].Affection[x.Asker] - b.Entities[a].Affection[x.Asker] })
	for _, id := range people {
		e := b.Entities[id]
		if len(out) == siteHandsMost {
			break
		}
		if _, _, _, _, works := b.workShiftOf(id); id == x.Asker || id == b.playerID() || e.Dead || e.HeldUntil > 0 || works && !b.offWork(id, day) || b.distrusts(id, x.Asker) || e.Affection[x.Asker] <= 0 && !b.knowsForTalk(id, x.Asker) {
			continue
		}
		family := 0
		if b.isFamily(id, x.Asker) {
			family = 4
		}
		if b.check("build/comes/"+id+"/"+x.Asker, uint64(day), comesAt, modifier(e.Warm), modifier(e.Outgoing), e.Affection[x.Asker]/2, family) {
			out = append(out, id)
		}
	}
	return out
}

// helpingAt is the site somebody's come to help at today, or nil.
func (b *Town) helpingAt(id string) *Build {
	if !b.builds() || b.Council == nil {
		return nil
	}
	for i := range b.Council.Builds {
		if x := &b.Council.Builds[i]; x.Day == townDay(b.now) && slices.Contains(x.Coming, id) {
			return x
		}
	}
	return nil
}

// buildDayTurn is a helper's: there, a go at a time, and home.
func (b *Town) buildDayTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	x, minute := b.helpingAt(id), b.ClockMinute(tick)
	if x == nil || minute < dayOpens*60 || minute >= dayCloses*60+60 || b.onShift(id) {
		return spatialEffect{}, false
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	at := e.Placement.Cell
	if minute >= dayCloses*60 || x.finished() {
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if !b.outdoors(at) {
		return act(Proposal{Action: ActionGoOut}), true
	}
	there := func(c CellPosition) bool { return inReach(c, x.Door) && b.outdoors(c) }
	if there(at) {
		if x.Loads > 0 {
			return act(Proposal{Action: ActionBuild}), true
		}
		return spatialEffect{}, true // Nothing left to build with, and good company.
	}
	next, dir, ok := b.routeStep(at, there)
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// siteHelpers is everybody who's come and is there now.
func (b *Town) siteHelpers(x *Build) (out []string) {
	if x.Day != townDay(b.now) {
		return nil
	}
	for _, id := range x.Coming {
		if e := b.Entities[id]; e.aware() && e.Placement.HolderID == "" && b.outdoors(e.Placement.Cell) && inReach(e.Placement.Cell, x.Door) {
			out = append(out, id)
		}
	}
	return out
}

// siteFood is what somebody has on them to hand round.
func (b *Town) siteFood(id string) (out []string) {
	for _, item := range b.sortedHeld(id) {
		if b.Entities[item].Food {
			out = append(out, item)
		}
	}
	return out
}

func (b *Town) canFeed(id string, x *Build) bool {
	return x.Asker == id && x.Fed != townDay(b.now) && len(b.siteFood(id)) > 0 && len(b.siteHelpers(x)) > 0
}

// planLunch is handing food round to those who've come, one each as far as it goes.
func (b *Town) planLunch(id string, actor SpatialEntity, x *Build) (spatialEffect, *actionFailure) {
	if !b.canFeed(id, x) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase("fail-build-lunch", "For that you'd want food on you, and somebody here helping who hasn't had any.")}
	}
	c := b.Council.clone()
	c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == id })].Fed = townDay(b.now)
	line, fallback := "build-lunch", "You hand the food round. For a while there's only the sound of eating, and somebody laughs with their mouth full."
	if len(b.siteFood(id)) < len(b.siteHelpers(x)) {
		line, fallback = "build-lunch-short", "You hand round what you've got. It doesn't stretch to everybody, and those who have some pretend not to notice."
	}
	return spatialEffect{kind: siteFed, payload: EventPayload{Council: c, Target: id}, entityID: id, entity: actor, message: b.phrase(line, fallback)}, nil
}

// fedOnSite is what lunch does: they've eaten, in company, and like the builder for it.
func (b *Town) fedOnSite(event Event, e *SpatialEntity) {
	x := b.buildOf(event.ActorID)
	if x == nil {
		return
	}
	food := b.siteFood(event.ActorID)
	for i, id := range b.siteHelpers(x) {
		if i == len(food) {
			break
		}
		b.makeGone(food[i])
		eater := b.Entities[id]
		eater.AteBy, eater.Hungry, eater.DaysUnfed = event.Tick+1, false, 0
		b.Entities[id] = eater
		b.mealWith(id, []string{event.ActorID}, event.Tick)
		b.warmTo(id, event.ActorID)
	}
	*e = b.Entities[event.ActorID]
}

// siteHands says who's there helping, for a look at the site.
func (b *Town) siteHands(x *Build, viewer string) string {
	minute := b.ClockMinute(b.now)
	if x.Day != townDay(b.now) || x.finished() || minute < dayOpens*60 || minute >= dayCloses*60 {
		return ""
	}
	var names []string
	for _, id := range b.siteHelpers(x) {
		if id != viewer {
			names = append(names, b.theName(id))
		}
	}
	switch {
	case len(names) == 0 && viewer == x.Asker:
		return b.phrase("build-day-alone", "Nobody's come, so far.")
	case len(names) == 0:
		return ""
	case len(names) > handsSeen:
		return b.fillPhrase("build-day-more", "{Names} and others have their sleeves rolled up.", map[string]string{"Names": capitalize(strings.Join(names[:handsSeen], ", "))})
	}
	verb := map[bool]string{true: "has", false: "have"}[len(names) == 1]
	return b.fillPhrase("build-day-hands", "{Names} {have} come to help.", map[string]string{"Names": capitalize(both(names)), "have": verb})
}

// both joins up to three names: “Ada, Bo and Cy”.
func both(names []string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// siteHeard is somebody else's go, as anyone at the site sees it.
func (b *Town) siteHeard(viewer string, e Event) string {
	if e.Kind != siteWorked || e.ActorID == viewer || e.Payload.ItemID != "" {
		return ""
	}
	x, at := b.buildOf(e.Payload.Target), b.Entities[viewer].Placement
	if x == nil || at.HolderID != "" || !b.outdoors(at.Cell) || !inReach(at.Cell, x.Door) {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID))}
	switch e.Payload.Value % siteFirst {
	case siteUndone:
		return b.fillPhrase("build-heard-undone", "{Name} steps back just in time, and a whole load comes down where they'd been standing.", vars)
	case siteFlawed:
		return b.fillPhrase("build-heard-flawed", "{Name} gets another piece in, and gives it a doubtful sort of pat.", vars)
	}
	return b.fillPhrase("build-heard-sound", "{Name} gets another piece in, straight and solid.", vars)
}

// workedTogether is what an hour side by side does.
func (b *Town) workedTogether(helper, asker string) {
	b.warmTo(helper, asker)
	b.warmTo(asker, helper)
	b.trustMore(asker, helper)
}
