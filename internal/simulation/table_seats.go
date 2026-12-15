// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

// At the table (docs/plans/depth.md, later play notes). In a sized town
// someone sitting at the second table shows as “sitting at the table”, not
// just “sitting”, so a group talking together can be found from the scene.
// Within reach of two or more of them, “talk to the table” is offered as
// before. Someone sitting alone elsewhere is still just sitting.
var tableSeatPhraseIDs = []string{"visible-label-at-table", "visible-state-at-table"}

// atTheTable reports whether this person is sitting at the second table.
func (b *Town) atTheTable(e SpatialEntity) bool {
	if !e.Seated || e.Kind != Actor {
		return false
	}
	// The table is where the guest's seat is, whether or not they're in it
	// (cast_homes.go): they leave it in the afternoon.
	if h := b.homeOf(url.PathEscape(b.WorldID) + "/guest"); h != nil && h.Post != (CellPosition{}) {
		return e.Placement == Placement{Cell: h.Post}
	}
	guest := b.Entities[url.PathEscape(b.WorldID)+"/guest"]
	return guest.Kind == Actor && guest.Seated && e.Placement == guest.Placement
}
