// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Era words (owner, 21 December 2026): every tagged slot has a word for every
// era and setting, so no town is left saying a list's name, and an era's words
// stay in their own era.
func TestEveryEraFillsEverySlot(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	settings := map[string]string{"twenties": eraHistorical, "fifties": eraHistorical, "present-day": eraPresent,
		"colony": eraFuture, "garden-town": eraFuture, "after-the-floods": eraFuture}
	for setting, era := range settings {
		town := *b
		town.Era, town.Setting = era, setting
		for i, climate := range Climates() {
			town.Climate, town.Region = climate, Regions()[i%len(Regions())]
			for slot, words := range town.Words {
				fits := 0
				for _, w := range words {
					if w.Tags["register"] == "" && town.fitsWord(w, wordMoment{tick: 1}) {
						fits++
					}
					if e := w.Tags["era"]; e != "" && e != era && town.fitsWord(w, wordMoment{tick: 1}) {
						t.Fatal(setting, "a word from another era fits:", slot, w.Word)
					}
					if r := w.Tags["region"]; r != "" && r != town.region() && town.fitsWord(w, wordMoment{tick: 1}) {
						t.Fatal(town.region(), "a word from another region fits:", slot, w.Word)
					}
				}
				if fits == 0 && !strings.Contains(slot, "scenery") && !hasOnlyTaggedFor(words, "mood", "nature", "place", "season", "weather") {
					t.Errorf("%s, %s, %s: nothing fits %s", setting, climate, town.region(), slot)
				}
			}
		}
	}
	night := b.lineAt("sky-cold-night-carries", "", map[string]string{"street": "Mill Lane"}, wordMoment{tick: 1})
	if strings.Contains(night, "{") {
		t.Fatal(night)
	}
}

// hasOnlyTaggedFor is a list whose words all wait for a moment, a person or a
// place, which the test's empty moment doesn't give.
func hasOnlyTaggedFor(words []TaggedWord, tags ...string) bool {
	for _, w := range words {
		moment := false
		for _, tag := range tags {
			if w.Tags[tag] != "" {
				moment = true
			}
		}
		if !moment {
			return false
		}
	}
	return true
}
