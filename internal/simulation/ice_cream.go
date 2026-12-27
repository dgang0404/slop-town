// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// The ice-cream parlour (docs/plans/pastimes.md, "Ice-cream parlour"). A big
// town has one, open from spring to autumn and shut all winter, unless the
// town's hot the whole year round. Everyone has a flavour they like best, by
// the seed, and a townsperson there buys it if it's on the counter. Nobody's
// told anyone's favourite: it shows in what they buy, and in how they take it
// when somebody gives them one.

const iceParlourKind = "ice-cream-parlour"

// iceFlavours are the parlour's wares, as its shelf names them (ice_cream.sql).
var iceFlavours = []string{"vanilla ice", "strawberry ice", "chocolate ice", "lemon ice", "mint ice"}

// Seeded: each draws its own (seeded_number.go).
var (
	iceSummer = seededNumber{"ice in summer", 10, 30} // Out of a hundred, how likely someone is to go for one on a fine summer's day,
	iceAnyDay = seededNumber{"ice any day", 2, 8}     // and on any other day it's open.
)

var iceIDs = []string{"words-ice_best", "words-ice_given_best", "ice-shut", "ice-summer", "ice-open"}

func isIce(ware string) bool { return slices.Contains(iceFlavours, ware) }

// favouriteIce is the flavour someone likes best.
func (b *Town) favouriteIce(id string) string {
	return iceFlavours[seededSample(b.Seed, "ice/best/"+id, 0)%uint64(len(iceFlavours))]
}

// iceShut reports whether this is the parlour in winter.
func (b *Town) iceShut(bz *Business, tick int64) bool {
	return bz.Kind == iceParlourKind && b.MinuteClock && calendarDay(townDay(tick)-1).Season == "winter" && b.climate() != climateHot
}

// iceLine is how the parlour looks to someone in it.
func (b *Town) iceLine(bz *Business, tick int64) string {
	switch {
	case bz == nil || bz.Kind != iceParlourKind:
		return ""
	case b.iceShut(bz, tick):
		return b.phrase("ice-shut", "The chairs are up on the tables, and a card by the till says: back in the spring.")
	case calendarDay(townDay(tick)-1).Season == "summer":
		return b.phrase("ice-summer", "There's a queue, and everyone in it is reading the flavours aloud.")
	}
	return b.phrase("ice-open", "The flavours are chalked up behind the counter, and there's no queue to speak of.")
}

// eatIce is what's added when someone eats the one they like best.
func (b *Town) eatIce(id string, item SpatialEntity) string {
	if item.wareName() != b.favouriteIce(id) {
		return ""
	}
	return " " + b.pickWord("ice_best", id+"/"+item.Name)
}

// ateIce lifts whoever ate the one they like best.
func (b *Town) ateIce(id string, eater *SpatialEntity, item SpatialEntity) {
	if item.wareName() == b.favouriteIce(id) {
		b.gladden(id, eater)
	}
}

// giveIceLine is how somebody takes an ice they like best.
func (b *Town) giveIceLine(giver, to string, item SpatialEntity) string {
	if item.wareName() != b.favouriteIce(to) {
		return ""
	}
	name := b.theName(to)
	return "\n" + fillVars(b.pickWord("ice_given_best", giver+"/"+to), map[string]string{"name": name, "Name": capitalize(name)})
}

// iceGiven warms somebody to whoever gave them the ice they like best, once a
// day.
func (b *Town) iceGiven(event Event) {
	to, today := event.Payload.HolderID, townDay(event.Tick)
	item, e := b.Entities[event.Payload.Target], b.Entities[to]
	if event.Payload.Body != "" || e.Kind != Actor || item.wareName() != b.favouriteIce(to) || e.IceDay == today {
		return
	}
	e.IceDay = today
	b.gladden(to, &e)
	b.Entities[to] = e
	b.warmTo(to, event.ActorID)
}

// buyIce is a townsperson in the parlour having an ice there, the one they
// like best if it's left. It reports whether they had one.
func (b *Town) buyIce(id string, e *SpatialEntity, bz *Business, stock map[string][]string, tick int64) bool {
	if bz.Kind != iceParlourKind {
		return false
	}
	have := slices.DeleteFunc(slices.Clone(iceFlavours), func(f string) bool { return len(stock[f]) == 0 })
	if len(have) == 0 {
		return false
	}
	name, day := b.favouriteIce(id), townDay(tick)
	if !slices.Contains(have, name) {
		name = have[seededSample(b.Seed, "ice/instead/"+id, uint64(day))%uint64(len(have))]
	}
	price := b.priceFor(id, bz, name, day)
	if e.Money-price < b.moneyKeptBack(id) {
		return false
	}
	eaten := stock[name][0]
	stock[name] = stock[name][1:]
	e.Money -= price
	b.takeSale(bz, price) // taxes.go
	item := b.Entities[eaten]
	item.ForSale = ""
	b.Entities[eaten] = item
	b.makeGone(eaten)
	e.AteBy, e.Hungry, e.DaysUnfed = tick+1, false, 0
	b.toiletAfterMeal(id, e, item.Drink, tick) // toilet.go
	b.ateIce(id, e, item)
	b.Entities[id] = *e
	b.keepPokerPurse(id, -price)
	return true
}

// iceErrand is somebody's day out for an ice, or nowhere: likelier on a fine
// summer's day.
func (b *Town) iceErrand(id string, tick int64) string {
	odds := iceAnyDay
	if weather := b.weatherAt(tick); calendarDay(townDay(tick)-1).Season == "summer" && (weather == "clear" || weather == "cloud") {
		odds = iceSummer
	}
	if !b.chance("ice/errand/"+id, uint64(townDay(tick)), 100, int64(b.numberOf(id, odds))) {
		return ""
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind == iceParlourKind && b.shopOpen(bz, tick) && !b.employedAt(bz, id) && !b.barred(id, bz, tick) && b.ShoppedDay[id] != townDay(tick)+1 {
			return bz.FloorID
		}
	}
	return ""
}
