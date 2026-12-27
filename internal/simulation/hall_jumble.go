// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "github.com/dgang0404/slop-town/internal/simulation/catalog"

// The jumble sale at the village hall (docs/plans/workplaces-and-economy.md,
// "Places a town is still missing"). One morning a week the tables are set
// out with whatever people have cleared out: some of the hall's second-hand
// wares (village_hall.sql), a different lot each time and cheap. It's bought
// like anything in a shop (shops.go), and what nobody wanted is gone when the
// sale ends. Anyone can hand something of their own in for the tables, and it
// goes on sale there at a jumble price; the money is the hall's, and the
// keeper thinks the better of whoever brought it.

const (
	ActionDonate ActionKind = "donate"
	donatedKind             = "item_donated"
	jumbleTill              = 13 * 60
	jumbleShare             = 3 // A jumble price is one part in this of the price new.
)

// Seeded: each draws its own (seeded_number.go).
var jumbleTurnsUp = seededNumber{"jumble turns up", 35, 60} // Out of a hundred: how likely each thing is to be there, each sale.

var jumbleIDs = []string{"words-jumble_given", "hall-notice", "hall-notice-sale", "fail-jumble", "fail-jumble-yours", "fail-jumble-food", "fail-jumble-full"}

func (b *Town) jumbleWeekday() int64 {
	return int64(seededSample(b.Seed, "jumble/day", 0) % 7)
}

// jumbleOn reports whether the sale is on at this hall now.
func (b *Town) jumbleOn(bz *Business, tick int64) bool {
	return bz != nil && bz.Kind == villageHallKind && b.MinuteClock && (townDay(tick)-1)%7 == b.jumbleWeekday() &&
		b.ClockMinute(tick) < jumbleTill && b.openAt(bz, tick)
}

// jumbleHas reports whether one of the hall's wares has turned up this time.
func (b *Town) jumbleHas(w catalog.Ware, day int64) bool {
	return b.chance("jumble/has/"+w.Name, uint64(day), 100, int64(b.number(jumbleTurnsUp)))
}

// jumblePrice is what something handed in goes for: a share of its price new
// if the town's shops sell it, or a coin.
func (b *Town) jumblePrice(name string) int64 {
	for _, w := range b.CatalogWares {
		if w.Name == name {
			return max(1, b.coinsBetween("jumble/price/"+name, 0, w.Least, w.Most)/jumbleShare)
		}
	}
	return max(1, b.coins(1))
}

// clearJumble takes what nobody bought off the tables when the sale ends, and
// again at opening, in case the hall shut early on the day.
func (b *Town) clearJumble(bz *Business, minute int64) {
	if bz.Kind != villageHallKind || minute != jumbleTill && minute != int64(b.kindOf(bz).Opens*60) {
		return
	}
	for _, ids := range b.stockOf(bz) {
		for _, id := range ids {
			item := b.Entities[id]
			item.ForSale = ""
			b.Entities[id] = item
			b.makeGone(id)
		}
	}
}

func (b *Town) canDonate(id, item string) bool {
	bz, thing := b.businessOn(b.Entities[id].Placement.Cell.FloorID), b.Entities[item]
	return b.jumbleOn(bz, b.now) && b.hasMoney() && b.staffedNow(bz) && !worksAt(bz, id) && thing.Kind == Item && thing.Portable && !thing.Gone && thing.Placement.HolderID == id &&
		!thing.Food && !thing.Drink && thing.Hot == "" && len(b.stockOf(bz)[thing.wareName()]) < shelfMost
}

// planDonate is handing something in for the tables.
func (b *Town) planDonate(id string, itemID string) (spatialEffect, *actionFailure) {
	bz, item := b.businessOn(b.Entities[id].Placement.Cell.FloorID), b.Entities[itemID]
	vars := map[string]string{"item": item.Name}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case !b.jumbleOn(bz, b.now) || !b.hasMoney() || !b.staffedNow(bz) || worksAt(bz, id):
		return no("fail-jumble", "There's no jumble sale here to give it to.")
	case item.Kind != Item || item.Placement.HolderID != id || item.Gone || !item.Portable || item.Hot != "":
		return no("fail-jumble-yours", "That isn't yours to give.")
	case item.Food || item.Drink:
		return no("fail-jumble-food", "They can't take food or drink for the tables.")
	case !b.canDonate(id, itemID):
		return no("fail-jumble-full", "They've enough of those on the tables already.")
	}
	item.ForSale, item.Placement = bz.FloorID, Placement{Cell: b.counterOf(bz)}
	vars["price"], vars["Name"] = b.amount(b.jumblePrice(item.wareName())), capitalize(b.theName(b.jumbleKeeper(bz)))
	message := fillVars(b.pickWord("jumble_given", id+"/"+itemID), vars)
	return spatialEffect{kind: donatedKind, payload: EventPayload{Target: itemID, Destination: item.Placement.Cell, Shop: bz.FloorID}, message: message, entityID: itemID, entity: item}, nil
}

// jumbleKeeper is whoever's taking things in.
func (b *Town) jumbleKeeper(bz *Business) string {
	for _, who := range staffOf(bz) {
		if b.serves(bz, who, b.now) {
			return who
		}
	}
	return bz.Worker
}

func (b *Town) donated(event Event) {
	if event.Kind != donatedKind {
		return
	}
	if bz := b.businessOn(event.Payload.Shop); bz != nil {
		b.warmTo(b.jumbleKeeper(bz), event.ActorID)
	}
}

// hallNotice is what's pinned up by the hall's door: when each thing is next
// on. The town doesn't name its weekdays, so it's by how far off it is.
func (b *Town) hallNotice(bz *Business) string {
	if bz == nil || bz.Kind != villageHallKind || bz.Shut || !b.MinuteClock {
		return ""
	}
	closes := int64(b.kindOf(bz).Closes * 60)
	line := b.fillPhrase("hall-notice", "Pinned up by the door: bingo, {bingo}; dancing, {dance}, from half past seven.",
		map[string]string{"bingo": b.nextOn(b.bingoWeekday(), closes), "dance": b.nextOn(b.danceWeekday(), closes)})
	if b.hasMoney() {
		line += " " + b.fillPhrase("hall-notice-sale", "Jumble sale, {sale}, till one o'clock. Things for the tables gladly taken.", map[string]string{"sale": b.nextOn(b.jumbleWeekday(), jumbleTill)})
	}
	line += " " + b.fillPhrase("hall-notice-class", "Evening class, {class}, at seven: {subject}. All welcome, nothing to pay.",
		map[string]string{"class": b.nextOn(b.classWeekday(), classJoinTill), "subject": b.classSubject(b.nextClassDay())})
	return line
}

// nextOn is how far off a weekday's thing is, which is over by a minute of
// the day.
func (b *Town) nextOn(weekday, till int64) string {
	days := (weekday - (townDay(b.now)-1)%7 + 7) % 7
	if days == 0 && b.ClockMinute(b.now) >= till {
		days = 7
	}
	switch days {
	case 0:
		return "today"
	case 1:
		return "tomorrow"
	}
	return "in " + numberWord(int(days)) + " days"
}
