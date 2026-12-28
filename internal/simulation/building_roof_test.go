// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Only the weather gets at a roof or a chimney; both are felt indoors, and
// both can be mended.
func TestRoofsAndChimneys(t *testing.T) {
	t.Parallel()
	c, b, h := buildingTown(t, 42)
	id := h.Owner
	b.now = tickAt(3, 10*60)
	withTraits(b, id, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt, e.Coordination = Placement{Cell: h.Outside}, false, 0, maxStat
	})
	for _, part := range []string{"roof", "chimney"} {
		if _, no := b.planBreakPart(id, b.Entities[id], part); no == nil {
			t.Fatal("a blow reached the", part)
		} else if part == "roof" {
			t.Log(no.message)
		}
	}
	// A year of days: fine ones do nothing.
	bad, went := 0, 0
	for day := int64(2); day < 400; day++ {
		b.now = tickAt(day, 0)
		was := len(b.Parts)
		b.weatherRounds(day)
		if b.buildWeather() != 0 {
			bad++
		} else if len(b.Parts) != was {
			t.Fatal("a fine day took a roof")
		}
	}
	for key, p := range b.Parts {
		if _, part, _ := strings.Cut(key, "#"); !partNamed(part).high {
			t.Fatal("the weather took a", part)
		}
		if p.Condition == conditionBroken {
			went++
		}
	}
	t.Log(bad, "bad days", len(b.Parts), "worn", went, "gone, of", len(b.frontDoors()), "buildings")
	if len(b.Parts) == 0 || went == 0 || len(b.Parts) > len(b.frontDoors()) {
		t.Fatal("none worn in a year, or most of the town")
	}

	// A hole lets the rain in, and only the rain.
	b.Parts = nil
	b.keepPart(h.Door, "roof", BrokenPart{Condition: conditionBroken})
	b.keepPart(h.Door, "chimney", BrokenPart{Condition: conditionBroken})
	withTraits(b, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Entry} })
	wet, dry := false, false
	for day := int64(2); day < 400 && !(wet && dry); day++ {
		b.now = tickAt(day, 12*60)
		rain := b.weatherAt(b.now) == "rain"
		if b.leaking(&h, b.now) != rain || rain && (!b.draughty(id) || b.roofLook(id, b.now) == "") {
			t.Fatal("leaks when it's", b.weatherAt(b.now))
		}
		wet, dry = wet || rain, dry || !rain
	}
	if !wet || !dry || !b.noFire(&h) {
		t.Fatal("no rain or no fine day to try, or a fire with no chimney", wet, dry)
	}
	// Both mended.
	b.leaveStuff(&h)
	for day := int64(3); len(b.Parts) > 0; day++ {
		if day > 90 {
			t.Fatal("never mended", b.Parts)
		}
		b.now = tickAt(day, 10*60)
		for _, part := range b.canMendParts(id) {
			effect, no := b.planMendPart(id, b.Entities[id], part)
			if no != nil {
				t.Fatal(no)
			}
			e := effect.entity
			e.BusyWith, e.BusyUntil = "", 0
			b.buildingChanged(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload}, &e)
			b.Entities[id] = e
			if b.partOf(h.Door, part).Condition == conditionWhole {
				b.keepPart(h.Door, part, BrokenPart{})
			}
		}
	}
	if b.noFire(&h) || !restores(t, b, c) {
		t.Fatal("still no fire, or the save lost it")
	}
}
