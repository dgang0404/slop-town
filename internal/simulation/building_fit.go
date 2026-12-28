// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// What makes a finished house fit to live in: a stove, water and a drain
// (docs/plans/mods.md, "Water, drains and chimneys are felt"; the owner, 24
// December 2026). Each is a job of its own once the house stands, an hour and a
// load of materials, settled by a check like any other go. Until then it's felt:
//
//   - with no stove, a winter's night there is a cold one;
//   - with no water, there's no washing at home;
//   - with no drain, there's no toilet, and it's the public one or nothing.
const (
	fitStove = "stove"
	fitWater = "water"
	fitDrain = "drain"

	siteFitting = "fitting " // In an event's Body, before the craft.
)

var fittings = []string{fitStove, fitWater, fitDrain}

var fitIDs = []string{"fit-stove-done", "fit-water-done", "fit-drain-done", "fit-not-yet", "fit-lost", "fit-lacks", "fit-lacks-stove", "fit-lacks-water", "fit-lacks-drain", "fit-cold",
	"fail-fit-there", "fail-fit-done", "fail-fit-loads", "fail-wash-dry"}

func (x *Build) lacks() (out []string) {
	for _, f := range fittings {
		if !slices.Contains(x.Fitted, f) {
			out = append(out, f)
		}
	}
	return out
}

// homeLacks reports whether a home is somebody's new house, still without this.
// Every other home in town has always had all three.
func (b *Town) homeLacks(h *Home, what string) bool {
	if h == nil || !h.built() {
		return false
	}
	x := b.buildOf(h.Owner)
	return x != nil && !slices.Contains(x.Fitted, what)
}

// floorLacks is homeLacks by the floor (room_comforts.go).
func (b *Town) floorLacks(floor, what string) bool {
	i := slices.IndexFunc(b.Homes, func(h Home) bool { return h.FloorID == floor })
	return i >= 0 && b.homeLacks(&b.Homes[i], what)
}

// coldHome reports whether somebody's in a house with no stove, in winter.
func (b *Town) coldHome(id string, tick int64) bool {
	day, _ := minuteClockDay(tick)
	return b.hasSky() && b.climate() != climateHot && calendarDay(day).Season == "winter" && b.homeLacks(b.homeAt(b.Entities[id].Placement.Cell), fitStove)
}

// fitLook is what a new house is plainly without, to somebody in it.
func (b *Town) fitLook(id string, tick int64) string {
	h := b.homeAt(b.Entities[id].Placement.Cell)
	var without []string
	for _, f := range []struct{ what, line, words string }{
		{fitStove, "fit-lacks-stove", "no stove"}, {fitWater, "fit-lacks-water", "no water laid on"}, {fitDrain, "fit-lacks-drain", "no drain"},
	} {
		if b.homeLacks(h, f.what) {
			without = append(without, b.phrase(f.line, f.words))
		}
	}
	if len(without) == 0 {
		return ""
	}
	line := b.fillPhrase("fit-lacks", "There's {things} here yet.", map[string]string{"things": joinAnd(without)})
	if b.coldHome(id, tick) {
		line += " " + b.phrase("fit-cold", "You can see your breath, indoors.")
	}
	return line
}

// fitAt is somebody's own finished house, if they're in it or at its door.
func (b *Town) fitAt(id string) *Build {
	h, at := b.builtBy(id), b.Entities[id].Placement
	if !b.builds() || h == nil || at.HolderID != "" || !h.onFloor(at.Cell.FloorID) && !inReach(at.Cell, h.Outside) {
		return nil
	}
	return b.buildOf(id)
}

// fitWork is what they could put in now.
func (b *Town) fitWork(id string) []string {
	if x := b.fitAt(id); x != nil && !b.siteDark(b.now) && (x.Loads > 0 || b.siteThing(id, "") != "") {
		return x.lacks()
	}
	return nil
}

// planFit is an hour at one of them, with a load from the council or something
// they've brought themselves.
func (b *Town) planFit(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase(line, fallback)}
	}
	x := b.fitAt(id)
	switch {
	case x == nil:
		return no("fail-fit-there", "You'd need to be at a house you've built yourself, with the roof on and the door hung.")
	case slices.Contains(x.Fitted, what):
		return no("fail-fit-done", "It's got that already.")
	case x.Loads == 0 && b.siteThing(id, "") == "":
		return no("fail-fit-loads", "There's nothing to make it from. The council sends a load of a morning, or you could bring something of your own.")
	case b.siteDark(b.now):
		return no("fail-build-dark", "It's too dark to see what you're doing.")
	}
	c := b.Council.clone()
	x = &c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == id })]
	craft, stat := "mason", b.strengthNow(actor)
	if what == fitWater {
		craft, stat = "smithy", actor.Coordination
	}
	mods := []int{modifier(stat), b.skillOf(id, craftSkill(craft)) / 2, b.BodyModifier(id, b.now)}
	if b.siteTool(id, craft) != "" {
		mods = append(mods, siteToolFor)
	}
	p := EventPayload{Body: siteFitting + craft, Target: id, Council: c}
	use := func() {
		if x.Loads > 0 {
			x.Loads--
		} else {
			p.ItemID = b.siteThing(id, "")
		}
	}
	line, key := "", "build/fit/"+what+"/"+id
	switch {
	case b.check(key, uint64(b.now), buildAt, mods...):
		use()
		x.Fitted = append(slices.Clip(x.Fitted), what)
		line = b.fitDone(what)
	case b.check(key, uint64(b.now), buildBadAt, mods...):
		line = b.phrase("fit-not-yet", "You get it half in, see what's wrong with it, and take it out again. Nothing's lost but the hour.")
	default:
		use()
		line = b.phrase("fit-lost", "It splits as you're setting it, and that's a load gone.")
	}
	actor.BusyWith, actor.BusyUntil = ActionBuild, b.now+b.minutesOf(id, buildTakes)-1
	return spatialEffect{kind: siteWorked, payload: p, entityID: id, entity: actor, message: line}, nil
}

func (b *Town) fitDone(what string) string {
	switch what {
	case fitStove:
		return b.phrase("fit-stove-done", "You light the stove. The smoke goes up and out, and the whole room comes round to it.")
	case fitWater:
		return b.phrase("fit-water-done", "It spits, coughs up something brown, and then runs clear. You've got water.")
	}
	return b.fillPhrase("fit-drain-done", "You pour a bucket down it and listen to it go. You've got a {toilet} of your own.", map[string]string{"toilet": b.toiletWord()})
}

// drainlessTurn is a townsperson whose new house has no drain, going out to the
// public conveniences once they're putting it off.
func (b *Town) drainlessTurn(id string, theirs CellPosition) (spatialEffect, bool) {
	e := b.Entities[id]
	if !b.homeLacks(b.homeOf(id), fitDrain) {
		return spatialEffect{}, false
	}
	if b.atOwnHome(id) != nil {
		effect, no := b.goOut(id, e)
		return effect, no == nil
	}
	if !b.outdoors(e.Placement.Cell) {
		return spatialEffect{}, false // At work or in a shop, there's one there.
	}
	return b.walkUpTo(id, e, theirs)
}
