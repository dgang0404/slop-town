// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Homes for the street cast (docs/plans/food-and-sleep.md, step 7; the
// owner's decision of 10 December 2026: “give them homes”). In a town the player
// sized, the workplace's staff and
// the guest and the clerk at the second table each have a flat on the
// street, like the townsfolk, past the last of the townsfolk's plots. By
// the same rules as anyone:
//   - They have breakfast at home by their own habit, or supper if they
//     haven't eaten since waking (meals.go, hunger.go).
//   - They go home and to bed at their own time and wake by their own
//     habit (night.go). The staff wake in time to walk to work, and never
//     turn in before their shift ends.
//   - Their day. The staff go into the workplace, where their job takes over
//     (resident.go). The guest and the clerk walk back to their table and
//     sit down.

// castIDs are the street cast: the workplace's staff and the second table.
func (b *Town) castIDs() []string {
	var ids []string
	for _, id := range b.residentIDs() {
		if !b.isTownsfolk(id) || b.isStaffMember(id) { // The workplace's staff are hired townsfolk.
			ids = append(ids, id)
		}
	}
	return ids
}

// castHome reports whether this home is a flat built for one of the street
// cast. The workplace's staff are townsfolk, in their households' homes.
func (b *Town) castHome(h *Home) bool {
	return !b.isTownsfolk(h.Owner) && slices.Contains(b.castIDs(), h.Owner)
}

// newApartment is a flat for this person, its door not yet on the street.
func newApartment(id string, street CellPosition) Home {
	home := Home{Kind: apartmentHome, Owner: id, FloorID: id + "-home", Outside: street, Cells: newCells(roomHeight)}
	for y, line := range homeStyles[apartmentHome].plan {
		for x, tile := range line {
			home.Cells[y][x] = TownCell{SpaceID: home.FloorID, Wall: tile == '#'}
			if tile == 'e' {
				home.Entry = CellPosition{FloorID: home.FloorID, X: x, Y: y}
			}
		}
	}
	return home
}

// addCastHomes gives the street cast their flats, in a new town: the street
// runs on past the plots it had, and the seed decides who lives at which of
// the new numbers. The guest and the clerk keep their seats at the table as
// the place they spend the day.
func (b *Town) addCastHomes() {
	if b.streetRows() == 0 {
		return
	}
	used := map[CellPosition]bool{} // The doorways already taken.
	for _, h := range b.Homes {
		used[b.Entities[h.Door].Placement.Cell] = true
	}
	for _, bz := range b.Businesses {
		used[b.Entities[bz.Door].Placement.Cell] = true
	}
	if b.homePlot != nil {
		used[b.homePlot.door] = true // The player's (home.go).
	}
	first := len(b.Homes)
	for _, id := range b.castIDs() {
		if b.isStaffMember(id) {
			continue // They live at home, with their household (staff.go).
		}
		home := newApartment(id, b.Entities[id].Placement.Cell)
		if !b.isStaffMember(id) {
			home.Post = b.Entities[id].Placement.Cell
		}
		b.Homes = append(b.Homes, home)
	}
	b.growStreet(b.streetRows()) // street_plan.go
	var free []plot
	for _, p := range b.allPlots() {
		if !used[p.door] {
			free = append(free, p)
		}
	}
	shuffle(b.Seed, "street/cast-plots", free)
	for i := first; i < len(b.Homes); i++ {
		home := &b.Homes[i]
		p := free[i-first]
		b.openDoorway(p)
		home.Door, home.Number = home.Owner+"-door", p.number
		home.Outside = b.outsideOf(p)
		b.Entities[home.Door] = SpatialEntity{Name: b.doorName(home), Kind: Door, Placement: Placement{Cell: p.door}}
	}
}

// validCastHome checks a cast member's flat: one each, only in a sized
// town, with the guest and the clerk keeping a seat.
func (b *Town) validCastHome(h *Home) error {
	if len(h.Members) > 0 {
		if len(h.Members) != 2 || h.Members[0] != h.Owner || h.Vacant {
			return fmt.Errorf("invalid shared home for %q", h.Owner)
		}
		if err := b.validHousehold(h.Members); err != nil {
			return err
		}
	}
	if h.Kind != apartmentHome || (h.Post != CellPosition{}) == b.isStaffMember(h.Owner) {
		return fmt.Errorf("invalid home for %q", h.Owner)
	}
	if (h.Post != CellPosition{}) && (!b.isFloorCell(h.Post) || b.cellAt(h.Post).SpaceID != b.StreetID) {
		return fmt.Errorf("invalid seat for %q", h.Owner)
	}
	return nil
}

// workShift is when a member of the workplace's staff starts and ends work,
// in minutes after midnight, and how far their flat is from the workplace.
func (b *Town) workShift(id string) (start, end, walk int64, ok bool) {
	home := b.homeOf(id)
	if !b.isStaffMember(id) || home == nil {
		return 0, 0, 0, false
	}
	start, end = openingMinute, closingMinute
	job := b.WorkJobs[b.role(id)]
	start, end = job.Start, job.End
	door := b.workplaceDoorstep()
	walk = int64(manhattanDistance(home.Outside, door) + 2)
	return start, end, walk, true
}

// setsOffForWork is the minute a member of the staff leaves home for work.
func (b *Town) setsOffForWork(id string) (int64, bool) {
	start, _, walk, ok := b.workShift(id)
	return start - walk - 5, ok
}

// readyToGo reports whether someone of the cast at home is done there for
// the morning: breakfast eaten, or skipped, or no time for it.
func (b *Town) readyToGo(id string, e SpatialEntity, tick int64) bool {
	minute := b.ClockMinute(tick)
	if leave, ok := b.setsOffForWork(id); ok && minute >= leave {
		return true
	}
	if minute < 5*60 {
		return false // Still the night.
	}
	return b.skipsBreakfast(id) || e.AteBy > e.WokeAt || minute >= breakfastLatest || b.larderOn(b.homeOf(id).FloorID) == ""
}

// Someone who keeps a table leaves it at a time of their own each day, some
// time in the afternoon (docs/plans/full-town-cleanup.md, step 3, part 2).
const (
	tableLeavesFrom  = 13 * 60
	tableLeavesRange = 5 * 60
)

// keepsTable reports whether someone spends their mornings at a table: one
// of the street cast with a seat, not a member of the staff.
func (b *Town) keepsTable(id string) bool {
	return b.tablePost(id) != (CellPosition{}) && !b.isStaffMember(id)
}

// tableLeaves is the minute someone who keeps a table leaves it on this town
// day. The seed picks it, for each of them and each day.
func (b *Town) tableLeaves(id string, day int64) int64 {
	return tableLeavesFrom + int64(seededSample(b.Seed, "table/leaves/"+id, uint64(day-1))%tableLeavesRange)
}

// tableDayOver reports whether someone who spends their day at a table has
// left it for today.
func (b *Town) tableDayOver(id string, tick int64) bool {
	if b.isStaffMember(id) {
		return false
	}
	return b.ClockMinute(tick) >= b.tableLeaves(id, townDay(tick))
}

// shiftOver reports whether a member of the workplace's staff has finished
// today's shift, or has the day off (docs/plans/full-town-cleanup.md, step
// 3, part 3).
func (b *Town) shiftOver(id string, tick int64) bool {
	_, end, _, ok := b.workShift(id)
	return ok && (b.ClockMinute(tick) >= end || b.offWork(id, townDay(tick)))
}

// goesOutAfter reports whether someone of the street cast goes out after
// their table or their shift, so may have an outing of their own.
func (b *Town) goesOutAfter(id string) bool {
	_, _, _, works := b.workShift(id)
	return b.keepsTable(id) || works
}

// dayDone reports whether someone of the street cast is done with their
// table or their shift for today.
func (b *Town) dayDone(id string, tick int64) bool {
	return b.keepsTable(id) && b.tableDayOver(id, tick) || b.shiftOver(id, tick)
}

// afterTable is the move of someone who has left their table, or finished
// their shift, for the day. Like a townsperson setting off, they choose where
// to go by what presses most, from the minute they stand up: a shop or the
// workplace for company, a walk to the street's end, someone they're fond of,
// or home (outings.go).
func (b *Town) afterTable(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) spatialEffect {
	if day := townDay(tick); e.OutingDay != day {
		e.Outing, e.OutingDay = b.chooseOuting(id, tick), day
		b.Entities[id] = e
	}
	if e.Outing == outingHome {
		return act(Proposal{Action: ActionGoHome})
	}
	return b.neededOuting(scope, id, e, tick, act)
}

// castTurn is one turn of the street cast's own day, around their work or
// their table.
func (b *Town) castTurn(scope Scope, id string, tick int64) spatialEffect {
	e := b.Entities[id]
	home := b.homeOf(id)
	post := b.tablePost(id)
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	if e.aware() {
		if effect, ok := b.nightRoomTurn(id, e, tick, act); ok {
			return effect // A room at the inn, as the townsfolk do (night_rooms.go).
		}
	}
	if !b.nightOn() || home == nil || post == (CellPosition{}) || !e.aware() {
		return spatialEffect{} // The staff have the townsfolk's day (outings.go).
	}
	if effect, ok := b.settleAtHome(id, e, tick, act); ok {
		return effect // Down from the bedroom, or up to the flat (upstairs.go).
	}
	if effect, ok := b.breakfast(id, e, tick, act); ok {
		return effect // Breakfast, or supper, at home first (meals.go).
	}
	if effect, ok := b.doseTurn(id, e, act); ok {
		return effect // A pack dose, by the same rules (heavy_drink.go).
	}
	if effect, ok := b.showTurn(id, e, act); ok {
		return effect // A stage show, by the same rules (stage_show.go).
	}
	if effect, ok := b.bedtime(id, e, tick, act); ok {
		return effect // Home to bed, at their own time (night.go).
	}
	if effect, ok := b.walkTurn(scope, id, e, tick, act); ok {
		return effect // walk_together.go
	}
	if effect, ok := b.sharedTripTurn(id, e, tick, act); ok {
		return effect
	}
	if effect, ok := b.heartTurn(scope, id, e, tick, act); ok {
		return effect // To see someone they're drawn to (heart_call.go).
	}
	e = b.Entities[id]
	if effect, ok := b.eveningCompany(id, e, tick, act); ok {
		return effect
	}
	at := e.Placement.Cell
	if b.dayDone(id, tick) && b.homeAt(at) != home {
		return b.afterTable(scope, id, e, tick, act) // Out somewhere, then home.
	}
	switch {
	case b.homeAt(at) == home:
		if !b.readyToGo(id, e, tick) || b.dayDone(id, tick) {
			return spatialEffect{}
		}
		return act(Proposal{Action: ActionGoOut})
	case b.homeAt(at) != nil || b.businessAt(at) != nil:
		return act(Proposal{Action: ActionGoOut})
	case at == post:
		if !e.Seated {
			return act(Proposal{Action: ActionRest}) // Back at the table: they sit down.
		}
		return spatialEffect{}
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == post })
	if !ok {
		return spatialEffect{}
	}
	effect, _ := b.walkTowards(id, e, next, dir, "", "", false)
	return effect
}

// castAway reports whether a member of the staff is away from work, or
// leaving it for bed: their job doesn't take their turn.
func (b *Town) castAway(id string, tick int64) bool {
	e := b.Entities[id]
	if m := b.Mystery; m != nil && id == m.Culprit && (m.OwningUp || e.HeldUntil > 0) {
		return true // Off to own up, or in the cell: the post waits (mystery_law.go).
	}
	if b.Mystery != nil && b.isStaffMember(id) && b.callOn(id, tick) != "" {
		return true // Calling on the bereaved, as any worker may (grief.go).
	}
	home := b.homeOf(id)
	if !b.nightOn() || home == nil || !b.castHome(home) && !b.isStaffMember(id) {
		return false
	}
	return e.Asleep || !b.atWork(e.Placement.Cell) && !b.inShift(id, tick) || b.bedDue(id, e, tick) || b.shiftOver(id, tick)
}

// inShift is whether it's someone's working hours today: a worker stepped
// out onto the street in their shift is still at work, not away for the
// night (full-town-cleanup.md: the two-circle scene meets on the street).
func (b *Town) inShift(id string, tick int64) bool {
	start, end, _, ok := b.workShift(id)
	minute := b.ClockMinute(tick)
	return ok && minute >= start && minute < end && !b.offWork(id, townDay(tick))
}

// atWork reports whether a square is the workplace or its shopfront: the
// town's corner, before the street of homes begins.
func (b *Town) atWork(at CellPosition) bool { return at.FloorID == b.InteriorID }

// A regular's seat belongs to their routine even after giving up the flat.
func (b *Town) tablePost(id string) CellPosition {
	if h := b.homeOn(id + "-home"); h != nil && h.Owner == id {
		return h.Post
	}
	return CellPosition{}
}
