// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// The village hall (docs/plans/workplaces-and-economy.md, "Places a town is
// still missing"): a room for everybody, with a keeper who sets it out and
// locks it up (village_hall.sql). A big town has one, added like the
// allotments so no other place is lost to it. The weekly bingo is held there
// when it's open that evening, and in the pub when it isn't or there's none.
const villageHallKind = "village-hall"

// hallOn is the village hall if it's open at this tick, or nil.
func (b *Town) hallOn(tick int64) *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == villageHallKind && !bz.Shut && b.openAt(bz, tick) {
			return bz
		}
	}
	return nil
}
