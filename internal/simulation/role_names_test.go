// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Roles are named for the setting (owner, 23 December 2026): a colony's med
// bay is kept by a medic, and its nurses are med techs. The role underneath,
// and so its work, stays the same, and the names are kept with the save.
func TestRolesAreNamedForTheSetting(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed < 40; seed++ {
		c, err := townCatalog(TownSetup{Difficulty: Hard, Town: TownLarge, Setting: "colony", Businesses: -1}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		if b.Setting != "colony" {
			t.Fatal("not a colony:", b.Setting)
		}
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if bz.Kind != "surgery" {
				continue
			}
			for _, id := range bz.Helpers {
				if roleOf(bz, id) != "nurse" {
					continue
				}
				if career := b.Career(id); career != "med tech at the med bay" {
					t.Fatal("a colony nurse's career:", career)
				}
				if task, ok := b.roleTask(bz, id); !ok || !slices.Contains(task.Roles, "nurse") {
					t.Fatal("a med tech hasn't a nurse's work")
				}
				raw, err := json.Marshal(b)
				if err != nil {
					t.Fatal(err)
				}
				var back Town
				if err := json.Unmarshal(raw, &back); err != nil || back.RoleNames["surgery"]["nurse"] != "med tech" {
					t.Fatal("the role names aren't kept with the save", err)
				}
				if err := b.Validate(); err != nil {
					t.Fatal(err)
				}
				b.RoleNames["surgery"]["nurse"] = " "
				if err := b.Validate(); err == nil || !strings.Contains(err.Error(), "invalid name") {
					t.Fatal("a bad role name is let through:", err)
				}
				return
			}
		}
	}
	t.Fatal("no colony town with a nurse in 40 seeds")
}
