// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Where a town's restaurant is (docs/plans/town-places.md, "Where a
// restaurant can be"; owner, 16 and 24 December 2026: "both ways", the seed
// picking whichever the town's buildings allow). Many big towns have one in a
// building of its own, from the street's draw. The others have a dining room:
//   - In a manor, a grand room with a door on the street (dining_room.sql).
//   - In a park pavilion, only where the street goes round a green or a
//     square. It's open to the air: in rain or snow nobody is served.
//   - In a workplace big enough, the one with the most people working in it
//     that sells no food of its own: a table, and its own people serving.
//
// The menu (planned in phase-6.md, "a restaurant supplied by the town"). A
// dining room, and a restaurant, cooks a few standing dishes and what the
// town's farms have for it: each crop in season or in store is a dish
// (crop_dish), and each morning the seed picks which go on the board. When
// the day's delivery never comes, the fresh ones are rubbed out, and only
// what keeps is still cooked.
//
// A dining room sells meals like any shop's wares, so anyone in town eats
// there by the rules they always had: lunch out, an evening's outing, company
// at the table. It's added like the allotments, so no town loses another
// place to it, and it's never the player's starting workplace.

const (
	restaurantKind = "restaurant"
	manorKind      = "dining-room"
	pavilionKind   = "park-pavilion"
	hostedDining   = "hosted" // In a workplace, not a kind of its own.
)

var diningPhraseIDs = []string{"dining-hosted", "dining-wet", "dining-dry", "dining-short"}

const diningStaff = 3 // The fewest who can keep a workplace and its dining room.

var menuDishes = seededNumber{"menu dishes", 2, 4} // On a dining room's board in a day, besides its standing ones.

// diningRoomKind is whether a kind of place is a dining room on its own door.
func diningRoomKind(kind string) bool { return kind == manorKind || kind == pavilionKind }

// diningChoice is the seed's pick of where a big town with no restaurant has
// its dining room, from what the town has; "" for a town with a restaurant.
func (b *Town) diningChoice(kinds []BusinessKind) string {
	if !b.sized() || !b.bigTown() || !b.hasMoney() || b.InteriorKind == restaurantKind ||
		slices.ContainsFunc(b.Businesses, func(z Business) bool { return z.Kind == restaurantKind }) {
		return ""
	}
	has := func(kind string) bool {
		return slices.ContainsFunc(kinds, func(k BusinessKind) bool { return k.ID == kind })
	}
	var options []string
	if has(manorKind) {
		options = append(options, manorKind, hostedDining) // In no setting, or a pack's own street, neither.
	}
	if has(pavilionKind) && b.drawStreetShape().roundOpen() { // The street isn't laid out yet.
		options = append(options, pavilionKind)
	}
	if len(options) == 0 {
		return ""
	}
	return options[b.rangeFor("town/dining-room", 0, len(options)-1)]
}

// hostDining puts the dining room in the town's biggest workplace that sells
// no food, once everyone is hired.
func (b *Town) hostDining() {
	best := -1
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || b.trailSite(bz) || addedApart(bz.Kind) || bz.Kind == arcadeKind || b.plantTrade(bz) != "" ||
			slices.ContainsFunc(b.waresOf(bz), func(w catalog.Ware) bool { return w.Food }) {
			continue
		}
		if best < 0 || len(bz.Helpers) > len(b.Businesses[best].Helpers) {
			best = i
		}
	}
	if best < 0 {
		return
	}
	host := &b.Businesses[best]
	b.DiningHost = host.FloorID
	for _, i := range b.spareGrownUps("town/dining-staff") {
		if len(staffOf(host)) >= diningStaff {
			break
		}
		host.Helpers = append(host.Helpers, b.TownsfolkID(i)) // Too few there to keep a kitchen as well.
	}
}

// hostsDining is whether this workplace has the town's dining room in it.
func (b *Town) hostsDining(bz *Business) bool {
	return bz != nil && b.DiningHost != "" && bz.FloorID == b.DiningHost
}

// diningTable is whether a place has a table people eat and sit at.
func (b *Town) diningTable(bz *Business) bool {
	return slices.Contains(tableKinds, bz.Kind) || b.hostsDining(bz) || b.nightTable(bz)
}

// rainedOff is whether a pavilion can't serve just now.
func (b *Town) rainedOff(bz *Business, tick int64) bool {
	return bz.Kind == pavilionKind && b.hasSky() && slices.Contains([]string{"rain", "snow"}, b.weatherAt(tick))
}

// diningLine is how a dining room looks to someone in it, but for the food.
func (b *Town) diningLine(bz *Business, tick int64) string {
	if bz != nil && b.servesMeals(bz) && !b.rainedOff(bz, tick) {
		if goods := b.neverCame(bz, townDay(tick)); goods != "" {
			return b.fillPhrase("dining-short", "Half the board by the kitchen is rubbed out. The {goods} never came, so they're cooking from what keeps.", map[string]string{"goods": goods})
		}
	}
	switch {
	case b.hostsDining(bz):
		return b.phrase("dining-hosted", "There's a dining room at the back, open to anyone, with a long table laid for lunch.")
	case bz == nil || bz.Kind != pavilionKind:
		return ""
	case b.rainedOff(bz, tick):
		return b.phrase("dining-wet", "The chairs are stacked in the middle, out of the wet, and nobody is served until it clears.")
	}
	return b.phrase("dining-dry", "The sides are open to the air, and every table has a view of the grass.")
}

// servesMeals is whether a place cooks from a menu.
func (b *Town) servesMeals(bz *Business) bool {
	return !b.isWorkplace(bz) && (bz.Kind == restaurantKind || diningRoomKind(bz.Kind)) || b.hostsDining(bz)
}

// dishesAt are the dishes a place could cook from the town's crops, whatever
// the season, as wares.
func (b *Town) dishesAt(bz *Business) []catalog.Ware {
	if !b.servesMeals(bz) {
		return nil
	}
	var dishes []catalog.Ware
	for _, c := range b.Crops {
		if d := c.Dish; d.Name != "" {
			dishes = append(dishes, catalog.Ware{Kind: bz.Kind, Name: d.Name, Least: d.Least, Most: d.Most, Food: true, Use: "treat"})
		}
	}
	return dishes
}

// menuOf are the crops cooked at a place on a town day (from 1).
func (b *Town) menuOf(bz *Business, day int64) []TownCrop {
	season, without := calendarDay(day-1).Season, b.neverCame(bz, day) != ""
	var ready []TownCrop
	for _, c := range b.Crops {
		if c.Dish.Name != "" && cropInStore(c, season) {
			ready = append(ready, c)
		}
	}
	shuffle(b.Seed, fmt.Sprintf("dining/menu/%s/%d", bz.FloorID, day), ready)
	ready = ready[:min(len(ready), b.number(menuDishes))]
	if without {
		ready = slices.DeleteFunc(ready, func(c TownCrop) bool { return c.Keeps < cropKeepsThrough })
	}
	return ready
}

// onMenu is whether a ware is put out today: a dish made from a crop only
// when it's on the board.
func (b *Town) onMenu(bz *Business, w catalog.Ware, day int64) bool {
	if bz.Kind == villageHallKind {
		return b.jumbleHas(w, day) // hall_jumble.go
	}
	if bz.Kind == marketKind {
		return b.marketHas(bz, w, day) // market.go
	}
	if !b.servesMeals(bz) || !slices.ContainsFunc(b.Crops, func(c TownCrop) bool { return c.Dish.Name == w.Name }) {
		return true
	}
	return slices.ContainsFunc(b.menuOf(bz, day), func(c TownCrop) bool { return c.Dish.Name == w.Name })
}

// wipeMenu clears away the dishes that aren't on today's board: yesterday's
// at opening, and the fresh ones when the day's delivery never came.
func (b *Town) wipeMenu(bz *Business, day int64) {
	if !b.servesMeals(bz) {
		return
	}
	stock := b.stockOf(bz)
	for _, w := range b.dishesAt(bz) {
		if b.onMenu(bz, w, day) {
			continue
		}
		for _, id := range stock[w.Name] {
			e := b.Entities[id]
			e.ForSale = ""
			b.Entities[id] = e
			b.makeGone(id)
		}
	}
}

// neverCame is what never came for a place on a day, or "".
func (b *Town) neverCame(bz *Business, day int64) string {
	for _, s := range b.Shortages {
		if s.Floor == bz.FloorID && s.Day == day && !s.Short {
			return s.Goods
		}
	}
	return ""
}
