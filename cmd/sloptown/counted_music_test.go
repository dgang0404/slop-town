// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A rack of music is told as so many, not a title at a time; one alone keeps its title.
func TestMusicIsCountedTogether(t *testing.T) {
	for line, want := range map[string]string{
		"You see the score of Prelude: Op. 28, No. 4 ('Suffocation') to the northeast.": "score",
		"You see a record of The Swan beside you.":                                      "record",
		"You see the CD of The Swan to the south.":                                      "CD",
		"You see the bag of apples to the north.":                                       "bag of apples",
		"You see the bag of Bramley apples to the north.":                               "",
	} {
		m := sighting(line)
		if got := append(m, "", "", "")[2]; got != want {
			t.Errorf("%q: %q", line, got)
		}
	}
	for _, kind := range simulation.HobbyKinds() {
		for _, c := range selfChoices(nil) {
			if c.word == "hobby" && slices.ContainsFunc(c.options, func(o newGameOption) bool {
				return o.value == kind && (o.label == "" || o.label[0] == 'Y' || o.label[len(o.label)-1] == '.')
			}) {
				t.Error("hobby", kind, c.options)
			}
		}
	}
}
