// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The preview tells the town, a few things from its past, some of its people
// and the player's own pull, in the narrator's words and with no numbers but
// the town's size and addresses. Regenerating draws a fixed next seed.
func TestThePreview(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.bakery
	lines := c.Preview()
	if len(lines) != 1+previewPast+previewPeople+1 {
		t.Fatal(len(lines), lines)
	}
	if !strings.HasPrefix(lines[0], "A village of 10 people on ") || !strings.HasSuffix(lines[0], " and a greengrocer's.") {
		t.Fatal(lines[0])
	}
	past := strings.Join(b.Past(), "\n")
	for _, l := range lines[1 : 1+previewPast] {
		if !strings.Contains(past, l) {
			t.Fatal("not from the past:", l)
		}
	}
	g, _ := b.hoping(player)
	if !strings.HasPrefix(lines[len(lines)-1], "You've just arrived in town") || !strings.HasSuffix(lines[len(lines)-1], g.Pull) {
		t.Fatal(lines[len(lines)-1])
	}
	all := strings.Join(lines, "\n")
	for _, hidden := range []string{"trust", "affection", "goal", "value", "out of", "seed"} {
		if strings.Contains(strings.ToLower(all), hidden) {
			t.Fatal("the preview gives away", hidden)
		}
	}
	if NextSeed(42) == 42 || NextSeed(42) != NextSeed(42) || NextSeed(42) < 0 {
		t.Fatal(NextSeed(42))
	}
	if again := townWith(t, 42, TownVillage, 0, -1, nil); strings.Join(again.Preview(), "\n") != all {
		t.Fatal("the same seed previewed another town")
	}
	if plain := feelingsTown(t, 42); plain.Preview() != nil {
		t.Fatal("a town the player didn't size has a preview")
	}
}
