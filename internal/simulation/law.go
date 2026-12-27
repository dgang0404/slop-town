// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The town's law (version 262, docs/plans/law-and-combat.md, step 1). Every
// sized town has a station on its street, kept by officers drawn from the
// townsfolk: two in a village or a town, one more for every hundred people.
// What the law is called comes from the catalog, which a pack can replace;
// the base game's present-day town has a police station and its police
// constables. The one who keeps the station minds its desk and phone; the
// others walk the streets on their shifts, from one door to the next. Anyone
// can ring the station's number from a phone: an officer at the desk
// answers, if one is there.
const (
	fewestOnDuty = 2
)

// Seeded: each draws its own (seeded_number.go).
var (
	patrolLeg = seededNumber{"patrol leg", 15, 30} // Minutes an officer spends on each leg of a patrol.
)

// baseLawOffice is the law of a town made without the catalog.
var baseLawOffice = catalog.LawOffice{ID: "police-station", Name: "police station", Job: "police constable", Number: "999", Opens: 8, Closes: 18}

// lawOffice is the law the seed picks from the catalog's list.
func (setup TownSetup) lawOffice(seed int64) (catalog.LawOffice, error) {
	list := []catalog.LawOffice{baseLawOffice}
	if setup.Content != nil && len(setup.Content.Laws) > 0 {
		list = setup.Content.Laws // A pack's own (content.go).
	} else if setup.LawOffices != nil {
		var err error
		if list, err = setup.LawOffices(); err != nil {
			return catalog.LawOffice{}, err
		}
	}
	if len(list) == 0 {
		return catalog.LawOffice{}, fmt.Errorf("missing law offices")
	}
	office := list[seededSample(seed, "town/law", 0)%uint64(len(list))]
	if !validLawOffice(office) {
		return catalog.LawOffice{}, fmt.Errorf("invalid law office %q", office.ID)
	}
	return office, nil
}

func validLawOffice(o catalog.LawOffice) bool {
	return validID(o.ID) && validBusinessKind(BusinessKind{ID: o.ID, Name: o.Name, Job: o.Job, Opens: o.Opens, Closes: o.Closes}) && plainText(o.Number, 6) && len(o.Number) >= 2
}

// lawKind is the station's kind of business.
func (b *Town) lawKind() BusinessKind {
	o := b.Law
	return BusinessKind{ID: o.ID, Name: o.Name, Job: o.Job, Opens: o.Opens, Closes: o.Closes}
}

// station is the law's station, or nil.
func (b *Town) station() *Business {
	if b.Law == nil {
		return nil
	}
	for i := range b.Businesses {
		if b.Businesses[i].Kind == b.Law.ID {
			return &b.Businesses[i]
		}
	}
	return nil
}

func (b *Town) isStation(bz *Business) bool { return b.Law != nil && bz.Kind == b.Law.ID }

// officersWanted is how many officers a town of this size has: two, and
// one more for every hundred people, but in a small village no more than one
// in four grown-ups, and always one left over to keep a shop.
func (b *Town) officersWanted() int {
	grownUps := 0
	for i := 1; i <= b.townsfolkCount(); i++ {
		if !b.isChild(b.TownsfolkID(i)) {
			grownUps++
		}
	}
	return min(fewestOnDuty+b.Population/100, max(1, grownUps/4), grownUps-1)
}

// stationPhoneID is the phone on the station's desk.
func (b *Town) stationPhoneID() string { return url.PathEscape(b.WorldID) + "/station-phone" }

// pickOfficers picks the law's officers, the first grown-ups the seed
// picks, before the shops take on theirs. Only a town with a single grown-up
// has no law of its own.
func (b *Town) pickOfficers() []int {
	spare := b.spareGrownUps("town/law")
	// The workplace's posts are filled first, so a small town's law takes
	// only the grown-ups those leave over (staff.go).
	return spare[:max(0, min(b.officersWanted(), len(spare)-len(b.staffPosts())))]
}

// addLaw opens the station, kept by the officers picked for it.
func (b *Town) addLaw(office catalog.LawOffice) {
	officers := b.lawOfficers
	b.lawOfficers = nil
	if len(officers) == 0 {
		return
	}
	b.Law = &office
	bz := Business{Kind: office.ID, FloorID: b.shopFloorID(len(b.Businesses), office.ID), Worker: b.TownsfolkID(officers[0])}
	for _, i := range officers[1:] {
		bz.Helpers = append(bz.Helpers, b.TownsfolkID(i))
	}
	bz.Cells = newCells(roomHeight)
	for y, line := range splitPlan(shopFloorPlan) {
		for x, tile := range line {
			bz.Cells[y][x] = TownCell{SpaceID: bz.FloorID, Wall: tile == '#'}
			if tile == 'e' {
				bz.Entry = CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			}
		}
	}
	b.Businesses = append(b.Businesses, bz)
	b.Entities[b.stationPhoneID()] = SpatialEntity{Name: "station phone", Kind: Telephone, Placement: Placement{Cell: bz.Entry}}
}

// validLaw checks the law: only in a sized town, one station with its phone,
// its officers grown-up townsfolk, no more than the town has.
func (b *Town) validLaw(workers map[string]bool) error {
	if b.Law == nil {
		return nil
	}
	bz := b.station()
	if b.Town == "" || !validLawOffice(*b.Law) || bz == nil || len(staffOf(bz)) > b.officersWanted() ||
		b.Entities[b.stationPhoneID()].Kind != Telephone || b.Entities[b.stationPhoneID()].Placement.Cell != bz.Entry {
		return fmt.Errorf("invalid law")
	}
	for i := range b.Businesses {
		if &b.Businesses[i] != bz && b.Businesses[i].Kind == bz.Kind {
			return fmt.Errorf("two stations")
		}
	}
	for _, id := range bz.Helpers {
		if !b.townsperson(id) || workers[id] || b.isChild(id) {
			return fmt.Errorf("invalid officer %q", id)
		}
		workers[id] = true
	}
	return nil
}

// patrol is an officer's step on their beat: out of the station, then from
// door to door around the streets, a new door every patrolLeg minutes, until
// their shift ends. The keeper stays at the desk.
func (b *Town) patrol(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bz := b.station()
	if bz == nil || !slices.Contains(bz.Helpers, id) || e.VisitedDay != townDay(tick) || tick >= e.VisitUntil {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	goal := b.beat(id, tick)
	if at == goal {
		return spatialEffect{}, true // Looking about.
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == goal })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// beat is the door an officer is walking to now: the seed picks one from
// every front on the streets for each leg.
func (b *Town) beat(id string, tick int64) CellPosition {
	var fronts []CellPosition
	for i := range b.Homes {
		fronts = append(fronts, b.Homes[i].Outside)
	}
	for i := range b.Businesses {
		fronts = append(fronts, b.Businesses[i].Outside)
	}
	return fronts[seededSample(b.Seed, "law/beat/"+id, uint64(tick/b.minutesOf(id, patrolLeg)))%uint64(len(fronts))]
}

// lawContact is the station's number, which everyone knows.
func (b *Town) lawContact(book *ContactBook) {
	if b.Law == nil {
		return
	}
	if book.Details == nil {
		book.Details = make(map[string]string)
	}
	ref := b.stationPhoneID()
	book.People = append(book.People, ObservedTarget{Ref: ref, Name: b.Law.Name})
	book.Details[ref] = b.Law.Number
}

// callStation rings the station: an officer within reach of its phone
// answers.
func (b *Town) callStation(view Observation) (spatialEffect, *actionFailure) {
	caller, ref := view.ObserverID, b.stationPhoneID()
	from := b.outgoingPhone(view, ref)
	if from == "" {
		if b.canUsePhone(view, ref) {
			return spatialEffect{}, b.actionFail("same_phone", "fail-same-phone", "That number rings here. Use another phone to call it.")
		}
		return spatialEffect{}, b.actionFail("phone_unavailable", "fail-phone-unreachable", "You need a working phone within reach.")
	}
	payload := EventPayload{Call: DialedLine{From: from, To: ref, Number: b.Law.Number}}
	effect := spatialEffect{kind: "station_unanswered", entityID: caller, entity: b.Entities[caller], payload: payload,
		message: b.fillPhrase("law-call-unanswered", "The "+b.Law.Name+"'s phone rings and rings. Nobody answers.", map[string]string{"place": b.Law.Name})}
	phone := b.Entities[ref].Placement.Cell
	for _, id := range staffOf(b.station()) {
		if o := b.Entities[id]; o.aware() && o.Placement.Cell.FloorID == phone.FloorID && inReach(o.Placement.Cell, phone) {
			effect.kind, effect.payload.Target = "station_answered", id
			name := b.theName(id)
			if offender, _, _ := b.started(b.Entities[caller].Placement.Cell, b.now); offender != "" {
				effect.payload.Verdict = "fight" // The law is fetched when the call goes through (arrest.go).
				effect.message = b.fillPhrase("law-call-fight", "“"+capitalize(b.Law.Name)+", "+name+" speaking. What's the trouble?” You tell them about the fight. “We're on our way,” "+name+" says.",
					map[string]string{"place": capitalize(b.Law.Name), "name": name})
				break
			}
			effect.message = b.fillPhrase("law-call-answered", "“"+capitalize(b.Law.Name)+", "+name+" speaking. What's the trouble?” You tell them it's nothing. “Right you are,” "+name+" says, and rings off.",
				map[string]string{"place": capitalize(b.Law.Name), "name": name})
			break
		}
	}
	if effect.kind == "station_unanswered" && b.publicCompany() && b.publicNight() {
		if id := b.publicLawTakes(); id != "" {
			effect.kind, effect.payload.Target = "station_answered", id
			name := b.theName(id)
			effect.message = b.fillPhrase("law-call-answered", "“"+capitalize(b.Law.Name)+", "+name+" speaking. What's the trouble?” You tell them it's nothing. “Right you are,” "+name+" says, and rings off.",
				map[string]string{"place": capitalize(b.Law.Name), "name": name})
		}
	}
	return effect, nil
}
