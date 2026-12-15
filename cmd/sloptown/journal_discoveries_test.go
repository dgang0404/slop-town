// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestDiscoveryLookupDoesNotSearchDialogue(t *testing.T) {
	entries := []simulation.JournalEntry{{Conversation: simulation.JournalSpeech{With: "baker", Words: "I heard about a wooden spoon."}}}
	var out bytes.Buffer
	if err := writeSightingIndex(&out, entries, "spoon", false, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "My first sightings\nI haven’t recorded a first sighting by that name.\n" {
		t.Fatal(got)
	}
	out.Reset()
	if err := writeSightingIndex(&out, entries, "spoon", true, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "My last recorded sightings\nI haven’t recorded a sighting by that name.\n" {
		t.Fatal(got)
	}
}
