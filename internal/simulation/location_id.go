// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

const locationIDVersion = 115

func (b *Bakery) shopFloorID(index int, kind string) string {
	prefix := url.PathEscape(b.WorldID) + "/"
	if b.ContentVersion < locationIDVersion {
		return prefix + kind
	}
	return fmt.Sprintf("%slocation/shop-%d", prefix, index+1)
}

func (b *Bakery) shopName(shop *Business) string {
	name := b.kindOf(shop).Name
	if b.ContentVersion >= locationIDVersion {
		for _, other := range b.Businesses {
			if other.FloorID != shop.FloorID && b.kindOf(&other).Name == name {
				return fmt.Sprintf("%s at number %d", name, shop.Number)
			}
		}
	}
	return name
}
