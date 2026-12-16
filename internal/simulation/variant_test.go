// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A phrase's variants are all said in time, each one from the catalog, and a
// pick always gives the same one (variant.go).
func TestVariantsAreSeededPicks(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for _, feeling := range []string{"pleased", "irritated", "low", "embarrassed"} {
		seen := map[string]bool{}
		for pick := range uint64(40) {
			felt, after := b.RecapFelt(feeling, pick), b.RecapFeltAfter(feeling, pick)
			if felt == "" || after == "" || felt != b.RecapFelt(feeling, pick) || !strings.Contains(strings.ToLower(felt), "{who}") {
				t.Fatalf("%s pick %d: %q %q", feeling, pick, felt, after)
			}
			seen[felt], seen[after] = true, true
		}
		if len(seen) != 8 {
			t.Errorf("%s: %d of 8 lines said", feeling, len(seen))
		}
	}
	// A phrase with no variants is itself whatever the pick.
	if got := b.recapVariant("recap-frame-journal", 7); got != b.Phrases["recap-frame-journal"] {
		t.Fatal(got)
	}
	// A pack's own variant joins the rest.
	b.Phrases["recap-felt-low-5"] = "{Who} cast a shadow over my day."
	found := false
	for pick := range uint64(5) {
		found = found || b.RecapFelt("low", pick) == "{Who} cast a shadow over my day."
	}
	if !found {
		t.Fatal("a pack's variant was never said")
	}
}

// saysAny reports whether a message says one of a reply's wordings, in any
// voice (everyday_voice.go, reply_variants.go).
func saysAny(b *Town, message, id string) bool {
	for key, words := range b.Phrases {
		base, _, _ := strings.Cut(key, "~")
		if base != id && !(strings.HasPrefix(base, id+"-") && strings.Trim(base[len(id)+1:], "0123456789") == "") {
			continue
		}
		if words != "" && strings.Contains(message, words) {
			return true
		}
	}
	return false
}
