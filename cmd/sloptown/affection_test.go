// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"testing"
)

// The developer profile lists affection in a stable order.
func TestProfileListsAffection(t *testing.T) {
	var out bytes.Buffer
	writeAffection(&out, map[string]int{"bakery/player": 3, "bakery/clerk": 1})
	const want = "Affection for bakery/clerk: 1 of 10.\nAffection for bakery/player: 3 of 10.\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
}
