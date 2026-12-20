// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var herbIDs = []string{"herb-crops", "garden-mint", "garden-chamomile", "garden-lavender", "garden-nettle"}

func (b *Town) herbs() []string { return strings.Fields(b.phraseBody("herb-crops", "")) }
func (b *Town) herbKind(name string) string {
	if name != "" {
		for _, crop := range b.herbs() {
			if _, item, ok := strings.Cut(b.phraseBody("garden-"+crop, ""), "|"); ok && item == name {
				return crop
			}
		}
	}
	return ""
}
func (b *Town) planted(name string) bool {
	return b.flowerKind(name) != "" || b.herbKind(name) != "" || b.remedy(name) != ""
}

// A trade can be the starting workplace or a shop along the street.
func (b *Town) plantTrade(shop *Business) string {
	if shop == nil {
		return ""
	}
	kind := shop.Kind
	if b.isWorkplace(shop) {
		kind = b.InteriorKind
	}
	if kind == "florist" && b.Phrases["flower-crops"] != "" || kind == "herb-shop" && b.Phrases["herb-crops"] != "" {
		return kind
	}
	return ""
}
func (b *Town) herbBorder(at CellPosition) bool {
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.plantTrade(z) == "herb-shop" && inReach(at, z.Outside) {
			return true
		}
	}
	return false
}
