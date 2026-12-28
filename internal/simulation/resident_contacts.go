// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

// residentIDs follows the saved roster order, including residents who have died.
func (b *Town) residentIDs() []string {
	prefix := url.PathEscape(b.WorldID) + "/"
	var ids []string
	for _, post := range b.staffPosts() {
		id := prefix + post.LocalID()
		if b.Entities[id].Kind == Actor {
			ids = append(ids, id)
		}
	}
	for _, role := range tableRoles {
		id := prefix + role
		if b.Entities[id].Kind == Actor {
			ids = append(ids, id)
		}
	}
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isStaffMember(id) { // Listed above.
			ids = append(ids, id)
		}
	}
	return ids
}

func (b *Town) supplyContact(id string) bool {

	return b.isStaffMember(id) && b.makesGoods(id)
}

// A new keepsake weighs one. A resident already committed to fetching an
// object also needs enough room to carry that object on their round.
func (b *Town) canKeepReward(id string) bool {
	weight := 1
	if m := b.Mystery; m != nil && id == m.Culprit {
		weight += b.weightOf(m.Weapon, b.Entities[m.Weapon])
	}
	return b.canCarry(id, SpatialEntity{Kind: Item, Weight: weight}, false) == nil
}
