// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Nobody keeps two places, whichever of the added ones a town's setting
// leaves out, so every town that's made can be saved and loaded.
func TestNobodyKeepsTwoPlaces(t *testing.T) {
	t.Parallel()
	bad, towns := 0, 0
	for _, setting := range []string{"", "present-day", "twenties", "fifties", "colony", "after-the-floods", "garden-town"} {
		size := []string{TownTown, TownLarge}[towns%2]
		for seed := int64(1); seed <= 9; seed++ {
			size = map[string]string{TownTown: TownLarge, TownLarge: TownTown}[size]
			c, err := townCatalog(TownSetup{Town: size, Setting: setting, Businesses: -1}).NewCoordinator(Scope{"town", "main"}, seed)
			if err != nil {
				t.Fatal(setting, size, seed, err)
			}
			towns++
			if err := c.town.validBusinesses(); err != nil {
				bad++
				t.Errorf("%s %s, seed %d: %v", setting, size, seed, err)
			}
			keeps := map[string]string{}
			for _, bz := range c.town.Businesses {
				if bz.Worker != "" && keeps[bz.Worker] != "" {
					t.Errorf("%s %s, seed %d: %s keeps the %s and the %s", setting, size, seed, bz.Worker, keeps[bz.Worker], bz.Kind)
				}
				keeps[bz.Worker] = bz.Kind
			}
		}
	}
	t.Log(bad, "bad of", towns)
}
