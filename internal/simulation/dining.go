// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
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

var diningPhraseIDs = []string{"dining-hosted", "dining-wet", "dining-dry"}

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
	if best >= 0 {
		b.DiningHost = b.Businesses[best].FloorID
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
