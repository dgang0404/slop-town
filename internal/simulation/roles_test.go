// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A large town's helpers each have a role from the catalog, and say so when
// asked what they do (roles.go).
func TestPlaceRoles(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	roles, helpers := map[string]int{}, 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isStation(bz) || b.isWorkplace(bz) || b.isHall(bz) || bz.Kind == shelterKind {
			continue // The law's own (law.go), the workplace's staff (staff.go), the hall's clerk (council.go) and the shelter's warden (shelter.go).
		}
		list := b.PlaceRoles[bz.Kind]
		if len(list) == 0 || len(bz.Roles) != len(bz.Helpers) {
			t.Fatal(bz.Kind, list, bz.Roles, bz.Helpers)
		}
		for j, id := range bz.Helpers {
			r := bz.Roles[j]
			if !slices.ContainsFunc(list, func(p catalog.PlaceRole) bool { return p.Role == r }) {
				t.Fatal(bz.Kind, "has a", r)
			}
			// In the town's own word: a carter is a driver in some.
			if career := b.Career(id); !strings.HasPrefix(career, b.roleName(bz.Kind, r)+" at the ") {
				t.Fatal(career)
			}
			roles[r]++
			helpers++
		}
		if !strings.HasPrefix(b.Career(bz.Worker), b.kindOf(bz).Job+" at the ") {
			t.Fatal("keeper", b.Career(bz.Worker))
		}
	}
	if helpers == 0 || len(roles) < 6 {
		t.Fatal(helpers, roles)
	}
	if !restores(t, b, c) {
		t.Fatal("roles don't restore")
	}
	b.Businesses[0].Roles = append(b.Businesses[0].Roles, "spare")
	if b.validRoles() == nil {
		t.Fatal("more roles than helpers")
	}
	t.Log(helpers, "helpers:", roles)
}
