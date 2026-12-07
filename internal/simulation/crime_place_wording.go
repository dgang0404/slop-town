// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var crimePlacePhraseIDs = []string{
	"crime-place-home", "crime-place-street-far-end", "crime-place-outside-home",
	"crime-place-outside-shop", "crime-place-far-end", "crime-place-street",
}

func (b *Town) crimePlaceAtHome(possessive, address string) string {
	return b.fillPhrase("crime-place-home", possessive+" home at "+address, map[string]string{
		"possessive": possessive, "address": address,
	})
}

func (b *Town) crimePlaceStreetFarEnd(street string) string {
	return b.fillPhrase("crime-place-street-far-end", "the street at the far end of "+street, map[string]string{"street": street})
}

func (b *Town) crimePlaceOutsideHome(number, street string) string {
	return b.fillPhrase("crime-place-outside-home", "the street outside "+number+" "+street, map[string]string{
		"number": number, "street": street,
	})
}

func (b *Town) crimePlaceOutsideShop(shop string) string {
	return b.fillPhrase("crime-place-outside-shop", "the street outside the "+shop, map[string]string{"shop": shop})
}

func (b *Town) crimePlaceFarEnd(street string) string {
	return b.fillPhrase("crime-place-far-end", "the far end of "+street, map[string]string{"street": street})
}

func (b *Town) crimePlaceOnStreet(street string) string {
	return b.phrase("crime-place-street", street)
}
