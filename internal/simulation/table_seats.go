// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

// At the table (docs/plans/depth.md, later play notes). In a sized town
// someone sitting at the second table shows as “sitting at the table”, not
// just “sitting”, so a group talking together can be found from the scene.
// Within reach of two or more of them, “talk to the table” is offered as
// before. Someone sitting alone elsewhere is still just sitting.
var tableSeatPhraseIDs = []string{"visible-label-at-table", "visible-state-at-table"}

// tableSpot is where the street's table stands: the seat the guest keeps
// there, whoever is sitting at it now (docs/plans/full-town-cleanup.md,
// step 3, part 2). A town without that seat has the table wherever the guest
// sits.
func (b *Town) tableSpot() (Placement, bool) {
	guest := url.PathEscape(b.WorldID) + "/guest"
	if h := b.homeOf(guest); h != nil && h.Post != (CellPosition{}) {
		return Placement{Cell: h.Post}, true
	}
	e := b.Entities[guest]
	return e.Placement, e.Kind == Actor && e.Seated
}

// atTheTable reports whether this person is sitting at the street's table.
func (b *Town) atTheTable(e SpatialEntity) bool {
	spot, ok := b.tableSpot()
	return ok && e.Seated && e.Kind == Actor && e.Placement == spot
}
