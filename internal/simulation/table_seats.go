// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
)

// At the table (docs/plans/depth.md, later play notes). In a sized town
// someone sitting at a table shows as “sitting at the table”, not just
// “sitting”, so a group talking together can be found from the scene.
// Within reach of two or more of them, “talk to the table” is offered as
// before. Someone sitting alone elsewhere is still just sitting.
var tableSeatPhraseIDs = []string{"visible-label-at-table", "visible-state-at-table"}

// tableKinds are the places with a table inside: anyone sitting down in one
// is at its table (docs/plans/full-town-cleanup.md, step 3, part 2c). Part 5
// moves fixtures like this into each place kind's data.
var tableKinds = []string{"cafe", "tea-room", "pub", "restaurant", "cookhouse"}

// table is one table in town: the street's, at a seat in the open, or a
// café's or a pub's, the room itself.
type table struct {
	street bool
	spot   Placement // The street's table: where it stands.
	floor  string    // A café's or a pub's: its floor.
}

// tableSpot is where the street's table stands: the seat the guest keeps
// there, whoever is sitting at it now (docs/plans/full-town-cleanup.md,
// step 3, part 2). A town without that seat has the table wherever the guest
// sits.
func (b *Town) tableSpot() (Placement, bool) {
	guest := url.PathEscape(b.WorldID) + "/guest"
	if post := b.tablePost(guest); post != (CellPosition{}) {
		return Placement{Cell: post}, true
	}
	e := b.Entities[guest]
	return e.Placement, e.Kind == Actor && e.Seated
}

// tables are the town's tables: the street's first, then each café's and
// pub's in street order.
func (b *Town) tables() []table {
	var all []table
	if spot, ok := b.tableSpot(); ok {
		all = append(all, table{street: true, spot: spot})
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; slices.Contains(tableKinds, bz.Kind) || b.nightTable(bz) {
			all = append(all, table{floor: bz.FloorID})
		}
	}
	return all
}

// seatedAt reports whether this person is sitting at this table.
func (t table) seatedAt(e SpatialEntity) bool {
	if e.Kind != Actor || !e.Seated {
		return false
	}
	if t.street {
		return e.Placement == t.spot
	}
	return e.Placement.Cell.FloorID == t.floor
}

// near reports whether someone at this square can speak to the table.
func (t table) near(at CellPosition) bool {
	if t.street {
		return inReach(at, t.spot.Cell)
	}
	return at.FloorID == t.floor
}

// tableOf is the table this person is sitting at.
func (b *Town) tableOf(e SpatialEntity) (table, bool) {
	for _, t := range b.tables() {
		if t.seatedAt(e) {
			return t, true
		}
	}
	return table{}, false
}

// atTheTable reports whether this person is sitting at one of the tables.
func (b *Town) atTheTable(e SpatialEntity) bool {
	_, ok := b.tableOf(e)
	return ok
}

// circleAt is everyone sitting at this table.
func (b *Town) circleAt(t table) []string {
	var circle []string
	for _, id := range b.idsOfKind(Actor) { // Only people sit, in ID order (observation.go).
		if t.seatedAt(b.Entities[id]) {
			circle = append(circle, id)
		}
	}
	return circle
}

// circleOf is everyone sitting at the table this person sits at, or else
// the one they stand beside, the street's first; or none.
func (b *Town) circleOf(id string) []string {
	e := b.Entities[id]
	if t, ok := b.tableOf(e); ok {
		return b.circleAt(t)
	}
	for _, t := range b.tables() {
		if t.near(e.Placement.Cell) {
			return b.circleAt(t)
		}
	}
	return nil
}

// hasTable reports whether this place has a table inside.
func (b *Town) hasTable(place string) bool {
	bz := b.businessOn(place)
	return bz != nil && place == bz.FloorID && (slices.Contains(tableKinds, bz.Kind) || b.nightTable(bz))
}
