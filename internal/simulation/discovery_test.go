// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestDiscoveryReadsOnlyTheRecordedLocation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text string
		location   DiscoveryLocation
		label      string
		bearing    string
		container  string
	}{
		{"crate", "You see the open crate to the southeast.", LocationBearing, "open crate", "southeast", ""},
		{"baker", "You see the baker sitting here.", LocationHere, "baker sitting", "", ""},
		{"key in the lock", "You see the key in the lock in the box in the corner.", LocationContainer, "key in the lock", "", "box in the corner"},
		{"key", "You carry the key.", LocationInventory, "key", "", ""},
		{"key", "You see the key beside a shelf.", LocationUnspecified, "key", "", ""},
	} {
		target := ObservedTarget{Ref: "town/object", Name: tc.name}
		d := locatedDiscovery(target, tc.text, "")
		if d.Target != target || d.Text != tc.text || d.Location != tc.location || d.Label != tc.label || d.Bearing != tc.bearing || d.Container != tc.container {
			t.Errorf("%q: %+v", tc.text, d)
		}
	}
}

func TestUnpairedDescriptionsLeaveLocationsUnspecified(t *testing.T) {
	t.Parallel()
	memory := journalMemory{latest: make(map[string]recordedSighting)}
	view := Observation{
		Targets: []ObservedTarget{{Ref: "town/one", Name: "spoon"}, {Ref: "town/two", Name: "spoon"}},
		Text:    "You are on the street.\nYou see the spoon in the box.",
	}
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	_, _, discoveries := memory.observe(b, view, 0)
	if len(discoveries) != len(view.Targets) {
		t.Fatal(discoveries)
	}
	for i, d := range discoveries {
		if d.Target != view.Targets[i] || d.Location != LocationUnspecified || d.Container != "" || d.Text != "" {
			t.Fatal(d)
		}
	}
}
