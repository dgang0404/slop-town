// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A number from the map's name tags stands for its person after a word that
// takes one, and nowhere else.
func TestCommandsByMapTag(t *testing.T) {
	scene := simulation.Scene{}
	scene.People = []simulation.MapTag{{Tag: "1", Ref: "town/clerk", Name: "clerk"}, {Tag: "2", Ref: "town/person-3", Name: "Mira Osei"}}
	s := townSession{observe: func() (simulation.Scene, error) { return scene, nil }}
	for line, want := range map[string]string{"examine 1": "examine clerk", "talk to 2": "talk to mira osei", "walk to 2": "walk to mira osei", "give bread to 1": "give bread to clerk"} {
		if got, ok := s.byMapTag(line); !ok || got != want {
			t.Fatal(line, got, ok)
		}
	}
	for _, line := range []string{"wait 2", "nap 2", "call 999", "1", "examine 3", "examine 12", "sleep 10", "travel to 2", "fast travel to 1"} {
		if got, ok := s.byMapTag(line); ok {
			t.Fatal(line, "became", got)
		}
	}
}
