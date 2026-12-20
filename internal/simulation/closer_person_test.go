// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A closer look says what someone looks like, the same on any day and
// whoever they are, and people differ.
func TestACloserLookSaysWhatSomeoneLooksLike(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	build := func(id string) string {
		return b.lineAt("closer-build", "", nil, wordMoment{person: id, key: id, tick: b.now, stable: true})
	}
	seen := map[string]bool{}
	for _, id := range b.grownTownsfolk() {
		now, look := b.now, build(id)
		b.now += 3 * 24 * 60
		later := build(id)
		b.now = now
		withTraits(b, id, func(e *SpatialEntity) { e.Identity, e.IdentityPhrase = "nonbinary", "a nonbinary person" })
		if look == "" || later != look || build(id) != look {
			t.Fatalf("%s: %q, later %q, as someone else %q", id, look, later, build(id))
		}
		seen[look] = true
	}
	if len(seen) < 3 {
		t.Fatal("everyone looks alike:", seen)
	}
}
