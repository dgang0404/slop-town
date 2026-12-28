// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The council's shelter (docs/plans/council-and-care.md, "Still to build";
// roadmap step 12): beds, and the free kitchen's meals, for anyone who has
// lost a home or their money, or who just likes living that way. It's a
// public place of its own, named for its setting, open day and night, and
// the council's budget pays its warden (public_pay.go). Nobody is turned
// away, whatever they've done elsewhere, and nobody is asked to pay.
//
// Anyone grown can sleep there with "sleep", as at home; when every bed is
// taken a mat is unrolled. Townsfolk who live alone go for the night when
// they're out of work and short of money, and a few by their nature live
// there and spend their days at the arcade.

const (
	shelterKind = "shelter"
	// shelterPlan has a row of beds along its far wall, and room to eat.
	shelterPlan = "#######/#e....#/#.....#/#b.b.b#/#######"
)

var (
	shelterOpens   = seededNumber{"shelter warden starts", 13, 14} // The warden's hours; the door is never locked.
	shelterCloses  = seededNumber{"shelter warden ends", 21, 22}
	shelterRegular = seededNumber{"shelter regulars", 2, 6} // Out of a hundred who live alone: how many live at the shelter by nature.
)

var shelterIDs = []string{"shelter-names", "shelter-role", "shelter-desk", "shelter-work", "shelter-rough", "shelter-good", "shelter-look", "shelter-mat", "fail-sleep-or-shelter"}

// publicPlan is a public place's floor: the shelter's own, or the small
// room the others share.
func publicPlan(kind string) string {
	if kind == shelterKind {
		return shelterPlan
	}
	return shopFloorPlan
}

// addShelter opens the shelter. Its warden's work is a keeper's, in its own words.
func (b *Town) addShelter(row catalog.StreetBusiness, reserved int) {
	i := slices.IndexFunc(row.Work, func(t catalog.PlaceTask) bool { return t.Duty.Action == "keep" })
	if i < 0 {
		return
	}
	t := row.Work[i]
	t.Roles = []string{""}
	t.Words.Moments = nil
	t.Words.Verb, t.Words.Doing, t.Words.Done = "make up", "making up", "made up"
	t.Words.Thing = b.phrase("shelter-work", "the beds")
	t.Words.Rough = b.phrase("shelter-rough", "You make up the beds, but come out a blanket short.")
	t.Words.Good = b.phrase("shelter-good", "You make up the beds with clean sheets, corners tucked.")
	b.addService(BusinessKind{shelterKind, b.serviceName(shelterKind), b.phrase("shelter-role", "warden"), b.number(shelterOpens), b.number(shelterCloses), t.Duty.Equipment},
		[]catalog.PlaceTask{t}, nil, b.phrase("shelter-desk", "front desk"), max(1, reserved)+1) // The hall comes after, and gets its clerk first (council.go).
	z := b.publicPlace(shelterKind)
	if z == nil {
		return
	}
	n := 0
	for y, line := range splitPlan(shelterPlan) {
		for x, tile := range line {
			if tile == 'b' {
				n++
				b.Entities[shelterBedID(z, n)] = SpatialEntity{Name: "bed", Kind: Bed, Placement: Placement{Cell: CellPosition{FloorID: z.FloorID, X: x, Y: y}}}
			}
		}
	}
}

func shelterBedID(z *Business, n int) string { return z.FloorID + "/bed-" + strconv.Itoa(n) }

func (b *Town) atShelter(id string) bool {
	z := b.publicPlace(shelterKind)
	return z != nil && b.Entities[id].Placement.Cell.FloorID == z.FloorID
}

// atKitchen reports whether someone is where the free kitchen's meals are
// served: the hall, or the shelter.
func (b *Town) atKitchen(id string) bool { return b.atHall(id) || b.atShelter(id) }

// shelterSpot is where someone lies down at the shelter: the first bed
// nobody is asleep in, or, with every bed taken, the mat where they stand.
func (b *Town) shelterSpot(id string) (at CellPosition, bed bool) {
	z := b.publicPlace(shelterKind)
	for n := 1; ; n++ {
		e, ok := b.Entities[shelterBedID(z, n)]
		if !ok {
			return b.Entities[id].Placement.Cell, false
		}
		if !slices.ContainsFunc(b.peopleOn(z.FloorID), func(other string) bool {
			o := b.Entities[other]
			return other != id && o.Asleep && o.Placement.Cell == e.Placement.Cell
		}) {
			return e.Placement.Cell, true
		}
	}
}

// shelterRegularOf reports whether someone lives at the shelter by nature: a
// few of those who live alone.
func (b *Town) shelterRegularOf(id string) bool {
	return b.livesAlone(id) && !b.rehomed(id) && !b.worksShifts(id) && b.chance("shelter/regular/"+id, 0, 100, int64(b.number(shelterRegular)))
}

func (b *Town) livesAlone(id string) bool {
	home := b.homeOf(id)
	return home != nil && len(home.household()) <= 1
}

// shelterGuest reports whether a townsperson sleeps at the shelter tonight:
// one who lives there, or who lives alone, out of work and short of money.
func (b *Town) shelterGuest(id string) bool {
	if b.homeRuined(id) && b.publicPlace(shelterKind) != nil {
		return true // building_ruin.go
	}
	if b.publicPlace(shelterKind) == nil || !b.isTownsfolk(id) || b.isChild(id) || !b.livesAlone(id) || b.worksShifts(id) {
		return false
	}
	return b.shelterRegularOf(id) || b.hasMoney() && b.Entities[id].Money < b.moneyKeptBack(id)
}

// shelterBedtime is a guest's step to bed at the shelter, once it's their
// bedtime (night.go).
func (b *Town) shelterBedtime(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.shelterGuest(id) {
		return spatialEffect{}, false
	}
	z := b.publicPlace(shelterKind)
	at := e.Placement.Cell
	if at.FloorID != z.FloorID {
		if effect := act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: z.FloorID}}); effect.kind != "" {
			return effect, true
		}
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return spatialEffect{}, false // No way there: home, as anyone.
	}
	if spot, _ := b.shelterSpot(id); at != spot {
		if next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == spot }); ok {
			effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
			return effect, failure == nil
		}
	}
	day := b.eveningOf(tick)
	b.lieDown(id, &e, tick) // sleep_quality.go
	e.Asleep, e.WakeAt, e.SleptNight = true, b.wakeTick(id, day), day
	return spatialEffect{kind: "actor_slept", entityID: id, entity: e}, true
}

// shelterLine is what the shelter's scene says of its beds and meals.
func (b *Town) shelterLine() string {
	return b.phrase("shelter-look", "A bed here is free to anyone, and so is a hot meal at midday and in the evening. Nobody asks why you've come.")
}
