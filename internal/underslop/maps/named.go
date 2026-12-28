// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// Names are the places that can be asked for by name.
var Names = []string{"underslop", "street", "room"}

// Named is one of those places, or false. Only the Underslop goes by the seed.
// "room Behemoth" is the test room with a slop of that name in it, or several
// with commas between them.
func Named(name string, seed int64) (underslop.Land, bool) {
	if who, ok := strings.CutPrefix(name, "room "); ok {
		m := underslop.TestRoom()
		m.Lairs[0].Slops = strings.Split(who, ",")
		for _, slop := range m.Lairs[0].Slops {
			if underslop.BreedNamed(slop) < 0 {
				return nil, false
			}
		}
		return underslop.Only(m), true
	}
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
