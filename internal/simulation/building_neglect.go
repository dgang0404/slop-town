// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// A building nobody lives in or works in goes downhill (the owner, 24 December
// 2026; docs/plans/mods.md, "Neglect wears a building"): a pane goes, the door
// swells, the wall lets the damp in, sooner in bad weather. The yard sees to
// places with people in them first and never gets to these.
//
// The council lets somebody have an empty home who'll look after it. Those who
// need one most are found one (building_given.go), and anybody else can move in
// from its door. Whatever's wrong with it, the council leaves the stuff to mend
// it with inside, and townsfolk see to their own.
var emptyWears = seededNumber{"days between one thing going at an empty building and the next", 4, 7}

const badWeatherWears = 2 // How many times sooner in rain, wind, snow or frost.

var neglectIDs = []string{"empty-look", "empty-look-council", "moved-in-empty", "moved-in-empty-worn", "fail-move-in-room", "fail-move-in-back"}

// unlookedAfter reports whether nobody lives or works behind a door.
func (b *Town) unlookedAfter(door string) bool {
	if door == "" || b.ruined(door) {
		return false
	}
	if h, ok := b.homeBehind(door); ok {
		return h.Vacant && h.Host == "" && (h.Left > 0 || !h.built()) // One just put up is waiting for its people.
	}
	return slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Door == door && bz.Shut && standsAlone(&bz) })
}

// neglectRounds is a day going by at each of them.
func (b *Town) neglectRounds(today int64) {
	if !b.builds() {
		return
	}
	for _, door := range b.frontDoors() {
		if !b.unlookedAfter(door) {
			continue
		}
		every := b.minutesOf(door, emptyWears)
		if b.buildWeather() != 0 {
			every = max(1, every/badWeatherWears)
		}
		if !b.chance("empty/wears/"+door, uint64(today), uint64(every), 1) {
			continue
		}
		var left []string
		for _, p := range buildingParts {
			if !b.partDown(door, p.id) {
				left = append(left, p.id)
			}
		}
		if len(left) == 0 {
			continue
		}
		part := left[b.rangeFor(fmt.Sprintf("empty/part/%s/%d", door, today), 0, len(left)-1)]
		was := b.partOf(door, part)
		was.Condition++
		if part == "window" {
			was.Condition = conditionBroken // Glass goes in one, whatever did it.
		}
		was.By, was.Tick = "", b.now
		b.keepPart(door, part, was)
	}
}

// emptyLook is what the street sees of one.
func (b *Town) emptyLook(door string) string {
	if !b.builds() || !b.unlookedAfter(door) {
		return ""
	}
	if h, ok := b.homeBehind(door); ok && h.Left > 0 {
		return b.phrase("empty-look-council", "It's standing empty. The council would sooner somebody moved in.")
	}
	return b.phrase("empty-look", "Nobody's looked after it for a while.")
}

// emptyHomeAt is a home the council has empty that somebody's at the door of,
// or in, and where it is in the town's list: -1 is the player's own old one.
func (b *Town) emptyHomeAt(id string) (h *Home, i int) {
	at := b.Entities[id].Placement
	if !b.builds() || at.HolderID != "" {
		return nil, 0
	}
	open := func(h *Home) bool {
		return h != nil && h.Left > 0 && h.Vacant && h.Door != "" && h.Host == "" && !b.ruined(h.Door) && (h.onFloor(at.Cell.FloorID) || at.Cell == h.Outside)
	}
	if open(b.Home) {
		return b.Home, -1
	}
	if i := slices.IndexFunc(b.Homes, func(h Home) bool { return open(&h) }); i >= 0 {
		return &b.Homes[i], i
	}
	return nil, 0
}

// emptyFits is what stands in the way of a household moving into it: a phrase
// and its plain words, or "".
func (b *Town) emptyFits(id string, h *Home) (line, fallback string) {
	household := b.homeOf(id).household()
	switch {
	case slices.Contains(household, h.Owner):
		return "fail-move-in-back", "You've lived there already, and given it up."
	case len(household) > 2 && h.Kind != houseHome && h.Room != roomBedroom && len(h.Above) == 0:
		return "fail-move-in-room", "There isn't the room there for all of you."
	}
	return "", ""
}

// leaveStuff puts what a home needs mending with inside its door.
func (b *Town) leaveStuff(h *Home) {
	for _, p := range buildingParts {
		if b.partOf(h.Door, p.id).Condition == conditionWhole {
			continue
		}
		b.RawMade++
		b.Entities[fmt.Sprintf("%s/raw-%d", url.PathEscape(b.WorldID), b.RawMade)] = SpatialEntity{Kind: Item, Name: p.stuff, Portable: true, Gathered: true, Placement: Placement{Cell: h.Entry}}
	}
}

// worstParts are the parts of a building that aren't whole.
func (b *Town) worstParts(door string) (out []string) {
	for _, p := range buildingParts {
		if b.partOf(door, p.id).Condition != conditionWhole {
			out = append(out, p.id)
		}
	}
	return out
}

// mendStuff is what somebody would mend a part of a building with: something
// they have on them, or something lying in the building they're in.
func (b *Town) mendStuff(id, door, want string) string {
	if parts, missing := b.partsFor(id, &Recipe{Parts: []string{want}}); missing == "" {
		return parts[0]
	}
	h, ok := b.homeBehind(door)
	if !ok || !h.livesIn(id) || !h.onFloor(b.Entities[id].Placement.Cell.FloorID) {
		return ""
	}
	found := ""
	for item, e := range b.Entities {
		if e.Kind == Item && e.Gathered && !e.Gone && e.Name == want && e.Placement.HolderID == "" && h.onFloor(e.Placement.Cell.FloorID) && e.Condition < conditionBroken && (found == "" || item < found) {
			found = item
		}
	}
	return found
}

// ownMendTurn is a householder at home on a day of their own, seeing to what's
// wrong with the place. The careful get to it sooner.
func (b *Town) ownMendTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if minute := b.ClockMinute(tick); !b.builds() || len(b.Parts) == 0 || minute < siteOpens*60 || minute >= siteCloses*60 || b.isChild(id) || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	h, day := b.homeOf(id), townDay(tick)
	if h == nil || !h.onFloor(e.Placement.Cell.FloorID) || b.worksShifts(id) && !b.offWork(id, day) {
		return spatialEffect{}, false
	}
	parts := b.canMendParts(id)
	if len(parts) == 0 || !b.check("part/own/"+id, uint64(day), unaskedAt, modifier(e.Careful)) {
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionMendPart, Args: ActionArgs{Body: parts[0]}})
	return effect, effect.kind == partMended
}
