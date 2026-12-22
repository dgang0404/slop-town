// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"testing"
)

// The developer profile lists affection and trust in a stable order.
func TestProfileListsAffection(t *testing.T) {
	var out bytes.Buffer
	writeLevels(&out, "Affection", map[string]int{"town/player": 3, "town/clerk": 1})
	writeLevels(&out, "Trust", map[string]int{"town/guest": 2})
	const want = "Affection for town/clerk: 1 of 10.\nAffection for town/player: 3 of 10.\nTrust for town/guest: 2 of 10.\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
}
