// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

func (b *Town) shopFloorID(index int, kind string) string {
	prefix := url.PathEscape(b.WorldID) + "/"
	if !b.sized() {
		return prefix + kind
	}
	return fmt.Sprintf("%slocation/shop-%d", prefix, index+1)
}

func (b *Town) shopName(shop *Business) string {
	if b.isWorkplace(shop) {
		return b.Workplace() // By its own name, "tailor's" (workplace_name.go).
	}
	name := b.kindOf(shop).Name
	if b.sized() {
		for _, other := range b.Businesses {
			if other.FloorID != shop.FloorID && b.kindOf(&other).Name == name {
				return fmt.Sprintf("%s at number %d", name, shop.Number)
			}
		}
	}
	return name
}
