// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A business in trouble (owner, 24 December 2026, by the question tool: "one
// that runs low cuts hours, asks the council for help, or closes for a
// while, and its staff go to the job centre"). Each morning, as a shop
// opens, its keeper looks at what's in the till against what the staff are
// owed:
//   - Short time. Down to a few days' wages, it closes an hour early and
//     pays three quarters of a wage, for townsfolk and the player alike.
//   - Asking the council. Still short a few days on, its keeper asks the
//     council for help: a matter at the next meeting. Carried, the council's
//     budget makes up the shortfall; in a town with no council, or lost, it
//     closes for a while.
//   - Closed for a while. A card in the window; nobody works or is paid
//     there, and its helpers look for work, at the job centre or wherever
//     there's a post. After a seeded few days it opens again, the keeper
//     putting in what of their own they can spare.
// Back to twice a few days' wages, it's out of trouble. Money still only
// goes round.

const (
	troubleShort  = 1 // On short time.
	troubleAsked  = 2 // The council has been asked.
	troubleClosed = 3 // Closed for a while.

	troubleShareOf = 4 // On short time, a wage is three in four of what it was.
)

var (
	troubleDays  = seededNumber{"trouble days", 2, 4}  // Days of wages in the till below which a business is in trouble.
	troubleWait  = seededNumber{"trouble wait", 2, 4}  // Days on short time before the council is asked.
	troubleShut  = seededNumber{"trouble shut", 3, 7}  // Days closed for a while.
	troubleEarly = seededNumber{"trouble early", 1, 2} // Hours early a business on short time closes.
)

var troublePhraseIDs = []string{"trouble-short-sign", "trouble-closed-sign", "council-matter-help"}

// wageBill is a day's wages for a business's staff.
func (b *Town) wageBill(bz *Business) int64 {
	var n int64
	for _, id := range append([]string{bz.Worker}, bz.Helpers...) {
		if id != "" && !b.Entities[id].Dead {
			n += b.wageOf(bz.FloorID, id)
		}
	}
	return max(1, n)
}

// troubleWatched reports whether a business can fall into trouble: a shop
// of the town's, not one the town keeps, nor the workplace.
func (b *Town) troubleWatched(bz *Business) bool {
	return b.hasMoney() && !b.notShop(bz) && !bz.Shut
}

// checkTrouble is the keeper's look at the till as the business opens.
func (b *Town) checkTrouble(bz *Business, day int64) {
	if !b.troubleWatched(bz) {
		return
	}
	low := int64(b.numberOf(bz.FloorID, troubleDays)) * b.wageBill(bz)
	switch {
	case bz.Trouble == troubleClosed:
		if day >= bz.TroubleDay {
			b.reopenFromTrouble(bz, low)
		}
	case bz.Money >= 2*low:
		b.setTrouble(bz, 0, 0)
	case bz.Trouble == 0 && bz.Money < low:
		b.setTrouble(bz, troubleShort, day)
	case bz.Trouble == troubleShort && bz.Money < low && day-bz.TroubleDay >= int64(b.numberOf(bz.FloorID, troubleWait)):
		if b.Council == nil || b.budget() == nil {
			b.closeForAWhile(bz, day)
		} else {
			b.setTrouble(bz, troubleAsked, day)
		}
	}
}

// setTrouble moves a business to a stage, and the card in its window.
func (b *Town) setTrouble(bz *Business, stage int, day int64) {
	if bz.Trouble == stage && bz.TroubleDay == day {
		return
	}
	bz.Trouble, bz.TroubleDay = stage, day
	door, ok := b.Entities[bz.Door]
	if !ok {
		return
	}
	switch stage {
	case troubleShort, troubleAsked:
		door.CloseDetail = b.phrase("trouble-short-sign", "A card in the window says it closes early, for now.")
	case troubleClosed:
		door.CloseDetail = b.phrase("trouble-closed-sign", "A card in the window says it's closed for a few days.")
	default:
		door.CloseDetail = ""
	}
	b.Entities[bz.Door] = door
}

// closeForAWhile shuts a business in trouble for a seeded few days.
func (b *Town) closeForAWhile(bz *Business, day int64) {
	b.setTrouble(bz, troubleClosed, day+int64(b.numberOf(bz.FloorID, troubleShut)))
}

// reopenFromTrouble opens a business closed for a while, its keeper
// putting in what they can spare of their own.
func (b *Town) reopenFromTrouble(bz *Business, low int64) {
	if k, ok := b.Entities[bz.Worker]; ok && !k.Dead {
		in := min(low, max(0, k.Money-b.moneyKeptBack(bz.Worker)))
		k.Money -= in
		bz.Money += in
		b.Entities[bz.Worker] = k
		b.keepPokerPurse(bz.Worker, -in)
	}
	b.setTrouble(bz, 0, 0)
}

// closedForAWhile reports whether a business is closed for a while.
func (b *Town) closedForAWhile(bz *Business) bool {
	return bz != nil && bz.Trouble == troubleClosed || b.shopDown(bz) // Or it's down (building_ruin.go).
}

// shortTime reports whether a business is on short time.
func (b *Town) shortTime(bz *Business) bool {
	return bz != nil && (bz.Trouble == troubleShort || bz.Trouble == troubleAsked)
}

// troubleWage is a wage as a business in trouble pays it.
func (b *Town) troubleWage(bz *Business, wage int64) int64 {
	switch {
	case b.closedForAWhile(bz):
		return 0
	case b.shortTime(bz):
		return max(1, wage*(troubleShareOf-1)/troubleShareOf)
	}
	return wage
}

// troubleCloses is the hour a business closes, an hour or two early on
// short time.
func (b *Town) troubleCloses(bz *Business, closes int) int {
	if b.shortTime(bz) {
		return max(b.kindOf(bz).Opens+1, closes-b.numberOf(bz.FloorID, troubleEarly))
	}
	return closes
}

// helpMatter is a meeting's matter of help for a business that has asked.
func (b *Town) helpMatter() (CouncilMatter, bool) {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Trouble == troubleAsked && b.troubleWatched(bz) {
			return CouncilMatter{Kind: "help", Subject: bz.FloorID}, true
		}
	}
	return CouncilMatter{}, false
}

// helpDecided settles a business's ask: carried, the council's budget makes
// up the shortfall; lost, it closes for a while.
func (b *Town) helpDecided(floor string, passed bool, day int64) {
	j := slices.IndexFunc(b.Businesses, func(bz Business) bool { return bz.FloorID == floor })
	if j < 0 || b.Businesses[j].Trouble != troubleAsked {
		return
	}
	b.Businesses = slices.Clone(b.Businesses)
	bz := &b.Businesses[j]
	budget := b.budget()
	if !passed || budget == nil {
		b.closeForAWhile(bz, day)
		return
	}
	grant := min(*budget, 2*int64(b.numberOf(bz.FloorID, troubleDays))*b.wageBill(bz)-bz.Money)
	if grant > 0 {
		*budget -= grant
		bz.Money += grant
	}
	b.setTrouble(bz, 0, 0)
}

// helpLean is how a councillor leans on helping a business: the warm for,
// the careful against.
func helpLean(e SpatialEntity) int {
	return 1 + (e.Warm-e.Careful)/2
}

func (b *Town) validTrouble() bool {
	for _, bz := range b.Businesses {
		if bz.Trouble < 0 || bz.Trouble > troubleClosed {
			return false
		}
	}
	return true
}
