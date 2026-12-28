// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
)

// Townsfolk build on their own (the owner, 24 December 2026; docs/plans/mods.md,
// "Townsfolk build on their own"): by need and nature, and by the player's own
// rules. Every week or two, when there are plots to spare, somebody who could do
// with a better home, or has the hands for it, makes up their mind. They go to
// the hall and ask. If the council says yes they work at it in their own time,
// ask people for a building day, put in the stove, the water and the drain, and
// move in. One of them builds at a time, so there's ground left for the player.
var (
	ownAsks    = seededNumber{"days between townsfolk making up their minds to build", 7, 14}
	ownDays    = seededNumber{"days between the building days somebody asks for", 5, 8}
	ownAgain   = seededNumber{"days before somebody who was told no asks again", 8, 15}
	ownAskHour = seededNumber{"when somebody sets off to ask for a plot", 10 * 60, 14 * 60}
)

const (
	wantsAt     = 14 // To beat, to make up their mind to build.
	needsBetter = 5  // What sleeping at the shelter or lodging at the inn adds,
	fullHouse   = 3  // and a home with children in it.
)

var ownBuildIDs = []string{"build-note-day", "build-note-today"}

// ownRounds is the morning somebody makes up their mind.
func (b *Town) ownRounds(today int64) {
	if !b.builds() || b.Council == nil || b.hall() == nil {
		return
	}
	if want := b.Council.Wants; want != "" && !b.couldBuild(want, today) {
		c := b.Council.clone()
		c.Wants = ""
		b.Council = c
	}
	if b.Council.Wants != "" || today%b.minutesOf("town", ownAsks) != 0 || len(b.freePlots()) <= plotsKept {
		return
	}
	for _, x := range b.Council.Builds {
		if x.Asker != b.playerID() && x.Refused == 0 && !b.Entities[x.Asker].Dead && (!x.finished() || b.builtBy(x.Asker) != nil && b.builtBy(x.Asker).Vacant) {
			return // One at a time.
		}
	}
	lodgers := b.lodgers()
	people := slices.Clone(b.grownTownsfolk())
	shuffle(b.Seed, fmt.Sprint("build/wants/", today), people)
	who, best := "", 0
	for _, id := range people {
		if !b.couldBuild(id, today) {
			continue
		}
		need := 1
		if slices.Contains(lodgers, id) || b.shelterGuest(id) {
			need += needsBetter
		}
		if len(b.homeOf(id).household()) > 2 {
			need += fullHouse
		}
		need += max(b.skillOf(id, craftSkill("carpenter")), b.skillOf(id, craftSkill("mason"))) / 2
		if need > best && b.check("build/wants/"+id, uint64(today), wantsAt, need, modifier(b.Entities[id].Curious)) {
			who, best = id, need
		}
	}
	if who != "" {
		c := b.Council.clone()
		c.Wants = who
		b.Council = c
	}
}

// couldBuild reports whether a townsperson is in a position to.
func (b *Town) couldBuild(id string, today int64) bool {
	e, h, x := b.Entities[id], b.homeOf(id), b.buildOf(id)
	switch {
	case !b.isTownsfolk(id) || e.Dead || e.HeldUntil != 0 || b.isChild(id) || h == nil || h.built() || b.castHome(h):
		return false
	case b.Home != nil && b.Home.Host != "" && h.livesIn(b.Home.Host):
		return false // Somebody lives in their basement.
	case x != nil:
		return x.Refused > 0 && today >= x.Refused+b.minutesOf(id, ownAgain)
	}
	return true
}

// freeToBuild reports whether somebody's time is their own.
func (b *Town) freeToBuild(id string, tick int64) bool {
	return !b.worksShifts(id) || b.offWork(id, townDay(tick)) || b.workDone(id, tick)
}

// ownBuildTurn is what they do about it.
func (b *Town) ownBuildTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.builds() || b.Council == nil {
		return spatialEffect{}, false
	}
	minute, x := b.ClockMinute(tick), b.buildOf(id)
	wants := b.Council.Wants == id
	if !wants && (x == nil || x.Given == 0) || !b.freeToBuild(id, tick) {
		return spatialEffect{}, false
	}
	did := func(p Proposal) (spatialEffect, bool) {
		effect := act(p)
		return effect, effect.kind != ""
	}
	if wants {
		z := b.hall()
		if minute < b.minutesOf(id, ownAskHour) || !b.openAt(z, tick) || b.residentBusy(id, tick) {
			return spatialEffect{}, false
		}
		if !b.atHallToAsk(id) {
			return did(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: z.FloorID}})
		}
		if h := b.homeOf(id); len(h.household()) > 2 && slices.Contains(b.roomOptions(id), extraRoom+" "+roomBedroom) {
			return did(Proposal{Action: ActionCouncil, Args: ActionArgs{Body: extraRoom + " " + roomBedroom}}) // A growing family builds on (building_room.go).
		}
		n := 1 + b.rangeFor(fmt.Sprint("build/design/", id), 0, max(0, len(b.designs())-1))
		return did(Proposal{Action: ActionCouncil, Args: ActionArgs{Body: "plot " + strconv.Itoa(n)}})
	}
	h := b.builtBy(id)
	settled := h != nil && !h.Vacant && len(x.lacks()) == 0
	if settled || minute < dayOpens*60 || minute >= siteCloses*60-60 {
		return spatialEffect{}, false
	}
	today := townDay(tick)
	day := x.Day == today && minute < dayCloses*60
	if x.Loads == 0 && !day && (h == nil || !h.Vacant) {
		return spatialEffect{}, false // Nothing to build with till the morning.
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	at := e.Placement.Cell
	if h != nil {
		if b.canMoveIn(id) && h.Vacant {
			return did(Proposal{Action: ActionMoveIn})
		}
		if work := b.fitWork(id); len(work) > 0 {
			return did(Proposal{Action: ActionBuild, Args: ActionArgs{Body: work[0]}})
		}
	}
	if !b.outdoors(at) {
		return did(Proposal{Action: ActionGoOut})
	}
	there := func(c CellPosition) bool { return inReach(c, x.Door) && b.outdoors(c) }
	if there(at) {
		if x.finished() {
			return spatialEffect{}, false
		}
		if home := b.homeOf(id); x.Goes == 0 && x.Plan.Taller == 0 && home != nil && len(home.household()) > 2 && b.rangeFor("build/taller/"+id, 0, 1) == 1 && slices.Contains(b.buildOptions(id), "plan taller") {
			return did(Proposal{Action: ActionCouncil, Args: ActionArgs{Body: "plan taller"}}) // Room for everybody (building_tall.go).
		}
		if ask := b.asksForHands(id, x, today); ask != "" {
			return did(Proposal{Action: ActionBuild, Args: ActionArgs{Body: ask}})
		}
		if b.canFeed(id, x) {
			return did(Proposal{Action: ActionBuild, Args: ActionArgs{Body: siteLunch}})
		}
		if x.Loads > 0 {
			return did(Proposal{Action: ActionBuild, Args: ActionArgs{Body: siteAuto}})
		}
		return spatialEffect{}, true // Their own building day, and nothing left but the talk.
	}
	next, dir, ok := b.routeStep(at, there)
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// asksForHands is the building day they'd ask for now, or "". The outgoing ask
// more readily.
func (b *Town) asksForHands(id string, x *Build, today int64) string {
	days := b.dayOptions(id)
	if len(days) == 0 || x.Day > 0 && today < x.Day+b.minutesOf(id, ownDays) || !b.check("build/day/ask/"+id, uint64(today), comesAt, modifier(b.Entities[id].Outgoing)) {
		return ""
	}
	return days[b.rangeFor(fmt.Sprintf("build/day/when/%s/%d", id, today), 0, len(days)-1)]
}

// openDayAt is somebody else's building day going on where this person stands:
// all hands are welcome, asked or not.
func (b *Town) openDayAt(id string) *Build {
	at := b.Entities[id].Placement
	if !b.builds() || b.Council == nil || at.HolderID != "" || !b.outdoors(at.Cell) || b.isChild(id) {
		return nil
	}
	if m := b.ClockMinute(b.now); m < dayOpens*60 || m >= dayCloses*60 {
		return nil
	}
	for i := range b.Council.Builds {
		if x := &b.Council.Builds[i]; x.Given > 0 && !x.finished() && x.Asker != id && x.Day == townDay(b.now) && inReach(at.Cell, x.Door) && !b.distrusts(x.Asker, id) {
			return x
		}
	}
	return nil
}

// noteOfDay is the note on the post at a site, for a day to come.
func (b *Town) noteOfDay(x *Build, viewer string) string {
	today := townDay(b.now)
	if x.Day < today || x.Asker == viewer || x.finished() {
		return ""
	}
	when := map[int64]string{0: b.phrase("build-note-today", "today"), 1: b.phrase("build-day-tomorrow", "tomorrow"), 2: b.phrase("build-day-two", "the day after tomorrow"), daysAhead: b.phrase("build-day-three", "in three days")}[x.Day-today]
	if when == "" {
		return ""
	}
	return b.fillPhrase("build-note-day", "There's a note on the post: building here {when}, from ten, all hands welcome.", map[string]string{"when": when})
}
