// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Everyone can be written to at home: a number and a street, or the flat
// over a shop, never one address for two homes (post_round.go).
func TestEveryoneHasAnAddressAtHome(t *testing.T) {
	for _, seed := range []int64{4, 42} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		byAddress, without := map[string]*Home{}, 0
		for _, id := range b.sortedActors() {
			address := b.addressOf(id)
			if address == "" || strings.Contains(address, "Town Post") {
				without++
				t.Log(seed, b.theName(id), "has no address at home:", address)
				continue
			}
			h := b.homeOf(id)
			if h.Host != "" && h.Host != id {
				continue // At their host's address.
			}
			if other, ok := byAddress[address]; ok && other != h {
				t.Fatal(seed, "two homes share", address)
			}
			byAddress[address] = h
		}
		if without > 0 {
			t.Fatal(seed, without, "without an address at home")
		}
		t.Log(seed, len(byAddress), "addresses, e.g.", b.addressOf(b.playerID()))
	}
}
