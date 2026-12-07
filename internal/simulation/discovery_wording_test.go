// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestTownLocatedDiscoveryUsesCatalogLabels(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < discoveryWordingVersion {
		t.Fatal("content version", b.ContentVersion)
	}
	target := ObservedTarget{Ref: "town/object-1", Name: "crate"}
	open := b.locatedDiscovery(target, "You see the open crate to the southeast.", "")
	if open.Location != LocationBearing || open.Label != "open crate" || open.Bearing != "southeast" {
		t.Fatal("open crate discovery", open)
	}
	carry := b.locatedDiscovery(ObservedTarget{Ref: "town/key", Name: "key"}, b.sceneCarryLine("key"), "")
	if carry.Location != LocationInventory {
		t.Fatal("carry discovery", carry)
	}
}
