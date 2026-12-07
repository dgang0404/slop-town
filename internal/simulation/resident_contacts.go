// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const residentContactVersion = 124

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
		ids = append(ids, b.TownsfolkID(n))
	}
	return ids
}

func (b *Town) supplyContact(id string) bool {
	if b.hasPracticeRoster() {
		return b.isStaffMember(id) && b.startsWithBaking(b.role(id))
	}
	if b.ContentVersion >= residentContactVersion {
		return b.isStaffMember(id) && b.isBaker(id)
	}
	return id == b.firstWorker("baker")
}

// A new keepsake weighs one. A resident already committed to fetching an
// object also needs enough room to carry that object on their round.
func (b *Town) canKeepReward(id string) bool {
	if b.ContentVersion < residentContactVersion {
		return true
	}
	weight := 1
	if m := b.Mystery; m != nil && id == m.Culprit {
		weight += b.weightOf(b.Entities[m.Weapon])
	}
	return b.canCarry(id, SpatialEntity{Kind: Item, Weight: weight}, false) == nil
}
