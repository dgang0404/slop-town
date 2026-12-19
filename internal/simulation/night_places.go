// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Night places belong to a pack that switches on the theme. A cabaret, a
// club or an inn is a place like any other, with a keeper, hours and a
// table. Townsfolk choose one for an evening by their nature. Being there
// is not consent to anything. A child is left out. The same for the player
// and the townsfolk.

const ThemeNightPlaces = "night-places"

func (b *Town) nightPlaces() bool { return b.allows(ThemeNightPlaces) && b.closeCompany() }

func nightKind(kind string) bool {
	return kind == "cabaret" || kind == "club" || kind == "inn"
}

func (b *Town) wantsNight(id string) bool {
	return b.nightPlaces() && b.drinkGrown(id) && b.rangeFor("night/want/"+id, 0, 10) >= 6
}

// nightPlace is an evening place this grown-up may choose, if the town has one.
func (b *Town) nightPlace(id string, day int64) (string, bool) {
	if !b.wantsNight(id) || b.gameOf(id) != "" {
		return "", false
	}
	var places []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if nightKind(bz.Kind) && !bz.Shut {
			places = append(places, bz.FloorID)
		}
	}
	if len(places) == 0 {
		return "", false
	}
	return places[seededSample(b.Seed, "night/place/"+id, uint64(day))%uint64(len(places))], true
}
