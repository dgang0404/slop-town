// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import "github.com/dgang0404/slop-town/internal/underslop"

// Names are the places that can be asked for by name.
var Names = []string{"underslop", "street", "room"}

// Named is one of those places, or false. Only the Underslop goes by the seed.
func Named(name string, seed int64) (underslop.Land, bool) {
	switch name {
	case "underslop":
		return NewUnderslop(seed), true
	case "street":
		return underslop.Only(Street()), true
	case "room":
		return underslop.Only(underslop.TestRoom()), true
	}
	return nil, false
}
