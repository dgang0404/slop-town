// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Roles at each place (docs/plans/workplaces-and-economy.md, step 2). The
// owner, 14 December 2026: "all these places will need multiple workers".
// A large town's place has its keeper, who does the place's job, and
// helpers. Each helper now has a role from the catalog: a nurse and a
// receptionist at the doctor's surgery, a cellar hand and a dray driver at
// the brewery. The seed picks how many of each role, between the catalog's
// least and most, and the helpers take them in order. Any more take the
// first role again.

// assignRoles gives every helper a role, once the town is hired.
func (b *Town) assignRoles() {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		roles := b.PlaceRoles[bz.Kind]
		if len(roles) == 0 || len(bz.Helpers) == 0 {
			continue
		}
		var order []string
		for j, r := range roles {
			if bz.Kind == "builders-yard" && !b.yardTrade(r.Role) {
				continue
			}
			n := r.Least + int(seededSample(b.Seed, "town/roles/"+bz.FloorID, uint64(j))%uint64(r.Most-r.Least+1))
			for range n {
				order = append(order, r.Role)
			}
		}
		bz.Roles = nil
		for j := range bz.Helpers {
			if j < len(order) {
				bz.Roles = append(bz.Roles, order[j])
			} else {
				bz.Roles = append(bz.Roles, roles[0].Role)
			}
		}
	}
}

// roleName is what a role at a kind of place is called in the town's
// setting: a colony's nurses are med techs (owner, 23 December 2026). Only
// the name changes; the role underneath does the same work.
func (b *Town) roleName(kind, role string) string {
	if name := b.RoleNames[kind][role]; name != "" {
		return name
	}
	return role
}

// roleOf is a helper's role at a place, or "" for its keeper and anyone
// hired before there were roles.
func roleOf(bz *Business, id string) string {
	if i := slices.Index(bz.Helpers, id); i >= 0 && i < len(bz.Roles) {
		return bz.Roles[i]
	}
	return ""
}

func (b *Town) validRoles() error {
	for kind, names := range b.RoleNames {
		for role, name := range names {
			if kind == "" || role == "" || !plainText(name, 40) {
				return fmt.Errorf("invalid name %q for the %s's %q", name, kind, role)
			}
		}
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if len(bz.Roles) == 0 {
			continue
		}
		if len(bz.Roles) != len(bz.Helpers) {
			return fmt.Errorf("%s has %d roles for %d helpers", bz.FloorID, len(bz.Roles), len(bz.Helpers))
		}
		for _, r := range bz.Roles {
			if !plainText(r, 60) {
				return fmt.Errorf("%s has a bad role %q", bz.FloorID, r)
			}
		}
	}
	return nil
}
