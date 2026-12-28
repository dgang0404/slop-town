// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Roofs and chimneys, with the building pack (docs/plans/mods.md, "Water,
// drains and chimneys are felt" and "Weather and seasons"; the owner, 24
// December 2026). They're parts of a building like its door (building_parts.go),
// too high for a blow. Only the weather gets at them, a step at a time.
//
// A hole in the roof lets the rain in on whoever's under it. With the chimney
// down there's no lighting the stove. The yard sees to them, and so can anybody
// with the stuff, though it's worse work in bad weather.
var weatherTakes = seededNumber{"bad days it takes, more or less, for the weather to get at a roof or a chimney", 120, 240}

const oldHurts = 2 // How many times likelier, once it's worn.

var roofIDs = []string{"fail-part-high", "roof-leaks", "roof-chimney", "part-fault-roof", "part-fault-chimney"}

// weatherRounds is a bad day at every building that's looked after. Empty ones
// go by building_neglect.go.
func (b *Town) weatherRounds(today int64) {
	if !b.builds() || b.buildWeather() == 0 {
		return
	}
	for _, door := range b.frontDoors() {
		if b.ruined(door) || b.unlookedAfter(door) {
			continue
		}
		for _, p := range buildingParts {
			was := b.partOf(door, p.id)
			if !p.high || was.Condition == conditionBroken {
				continue
			}
			outOf := b.minutesOf(door+"/"+p.id, weatherTakes)
			if was.Condition != conditionWhole {
				outOf /= oldHurts
			}
			if b.chance("roof/"+door+"/"+p.id, uint64(today), uint64(outOf), 1) {
				was.Condition++
				was.By, was.Tick = "", b.now
				b.keepPart(door, p.id, was)
			}
		}
	}
}

// upThere is what bad weather takes from mending something high up.
func (b *Town) upThere(p *buildingPart) int {
	if p.high {
		return b.buildWeather()
	}
	return 0
}

// leaking reports whether it's raining in on a home.
func (b *Town) leaking(h *Home, tick int64) bool {
	return b.builds() && h != nil && h.Door != "" && b.partDown(h.Door, "roof") && b.hasSky() && b.weatherAt(tick) == "rain"
}

// noFire reports whether a home has no stove, or no chimney for it.
func (b *Town) noFire(h *Home) bool {
	return b.homeLacks(h, fitStove) || b.builds() && h != nil && h.Door != "" && b.partDown(h.Door, "chimney")
}

// roofLook is what somebody indoors at a home can't help noticing of them.
func (b *Town) roofLook(id string, tick int64) string {
	if len(b.Parts) == 0 {
		return ""
	}
	h := b.homeAt(b.Entities[id].Placement.Cell)
	switch {
	case b.leaking(h, tick):
		return b.phrase("roof-leaks", "It's raining, and some of it's raining in here. There's a hole in the roof.")
	case h != nil && h.Door != "" && b.partDown(h.Door, "chimney") && b.coldHome(id, tick):
		return b.phrase("roof-chimney", "The chimney's down, so there's no lighting the stove.")
	}
	return ""
}
