// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Farms and the mill, the second piece: the places (docs/plans/growing.md;
// owner, 25 December 2026, by the question tool: "farms on the trail, plots
// in town"). The farm, the orchard, the mill and the press stand along the
// trail out of town like the wood and the quarry (trail_sites.go), each with
// its keeper and hands, shifts, moments and job games (farms.sql). Which a
// big town has comes from its crops (crops.go):
//   - the farm's fields, for grain, roots and vegetables;
//   - the mill, for the grain;
//   - the orchard, for fruit trees, the vine, soft fruit and nuts;
//   - the press, for apples, pears or grapes.
// They open in that order, after the wood and the rest and by a draw of their
// own, so no town's other places change. Like the sites, they leave at least
// half of the grown townsfolk still free with nothing to do.

const (
	farmKind    = "farm"
	orchardKind = "orchard"
	millKind    = "mill"
	pressKind   = "press"
)

// farmKindsFor are the growing places a town's crops call for, in order.
func (b *Town) farmKindsFor() []string {
	has := func(test func(TownCrop) bool) bool { return slices.ContainsFunc(b.Crops, test) }
	var out []string
	if has(func(c TownCrop) bool { return slices.Contains([]string{"grain", "root", "vegetable"}, c.Kind) }) {
		out = append(out, farmKind)
	}
	if len(b.cropsGoingTo(millKind)) > 0 {
		out = append(out, millKind)
	}
	if has(func(c TownCrop) bool {
		return slices.Contains([]string{"orchard", "vine", "soft-fruit", "nut"}, c.Kind)
	}) {
		out = append(out, orchardKind)
	}
	if len(b.cropsGoingTo(pressKind)) > 0 {
		out = append(out, pressKind)
	}
	return out
}

// addFarms opens the growing places the town's crops call for, with no one
// yet: they're staffed after the shops have hired (staffFarms), so no
// town's shops change.
func (b *Town) addFarms() error {
	if !b.sized() || !b.bigTown() {
		return nil // A big town's, like the sites.
	}
	var kinds []BusinessKind
	for _, id := range b.farmKindsFor() {
		if i := slices.IndexFunc(b.businessList(), func(k BusinessKind) bool { return k.ID == id }); i >= 0 {
			kinds = append(kinds, b.businessList()[i])
		}
	}
	return b.openTrailSites(kinds, make([]string, len(kinds)))
}

// farmPlace reports whether a place is one of the growing places.
func farmPlace(bz *Business) bool {
	return bz.Service == nil && slices.Contains([]string{farmKind, orchardKind, millKind, pressKind}, bz.Kind)
}

// staffFarms gives each growing place its keeper and a seeded one or two
// hands from the spare grown-ups, before the shops hire from the rest, so
// they count toward the two in three who work (staff.go). Together they
// take no more than a third of the spare. A place nobody is left to keep
// closes again. It returns the spare still unhired.
func (b *Town) staffFarms(spare []int) []int {
	room := len(spare) / 3
	kept := b.Businesses[:0]
	for _, bz := range b.Businesses {
		if !farmPlace(&bz) || bz.Worker != "" {
			kept = append(kept, bz)
			continue
		}
		if room == 0 {
			continue
		}
		bz.Worker, spare, room = b.TownsfolkID(spare[0]), spare[1:], room-1
		most := 2
		if roles := b.PlaceRoles[bz.Kind]; len(roles) > 0 {
			most = min(most, roles[0].Most)
		}
		for n := b.rangeFor("farms/hands/"+bz.Kind, 1, max(1, most)); n > 0 && room > 0; n-- {
			bz.Helpers, spare, room = append(bz.Helpers, b.TownsfolkID(spare[0])), spare[1:], room-1
		}
		kept = append(kept, bz)
	}
	b.Businesses = kept
	return spare
}
