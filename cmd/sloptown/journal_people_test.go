// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestPeopleBookKeepsNamesakesAndQuotesSeparate(t *testing.T) {
	a := simulation.ObservedTarget{Ref: "town/1", Name: "porter"}
	b := simulation.ObservedTarget{Ref: "town/2", Name: "porter"}
	entries := []simulation.JournalEntry{
		{IntroducedTo: a, ExaminedRef: b.Ref, ExaminedDetail: "a patched coat"},
		{Witnessed: []simulation.WitnessedAction{{Action: simulation.ActionIntroduce, Actor: b}}},
		{Conversation: simulation.JournalSpeech{WithRef: a.Ref, IStarted: true, Words: "What happened?", Reply: "I heard footsteps."}},
		{Conversation: simulation.JournalSpeech{WithRef: b.Ref, Words: "I saw a crate."}},
		{IntroducedTo: a},
	}
	var buf bytes.Buffer
	if err := writePeople(&buf, entries, nil, "", "porter", nil); err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(buf.String(), "The porter\n")
	if len(rows) != 3 || !strings.Contains(rows[1], "I heard footsteps.") || strings.Contains(rows[1], "patched coat") ||
		!strings.Contains(rows[2], "I saw a crate.") || !strings.Contains(rows[2], "patched coat") || strings.Contains(buf.String(), "What happened?") {
		t.Fatal(buf.String())
	}
}
