// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The developer profile lists affection and trust in a stable order.
func TestProfileListsAffection(t *testing.T) {
	var out bytes.Buffer
	writeLevels(&out, "Affection", map[string]int{"bakery/player": 3, "bakery/clerk": 1})
	writeLevels(&out, "Trust", map[string]int{"bakery/guest": 2})
	const want = "Affection for bakery/clerk: 1 of 10.\nAffection for bakery/player: 3 of 10.\nTrust for bakery/guest: 2 of 10.\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
}

func TestJournalRemembersComplaining(t *testing.T) {
	entries := []simulation.JournalEntry{
		{Conversation: simulation.JournalSpeech{With: "guest", IStarted: true, Complained: true,
			Words: "Someone talked right over me earlier. It's still bothering me.", Reply: "That sounds hard."}},
		{Conversation: simulation.JournalSpeech{With: "clerk", IStarted: true, HeardOut: true,
			Words: "That sounds hard. What happened?", Reply: "Thanks for listening."},
			Felt: "The complaining started to wear on me."},
	}
	var out bytes.Buffer
	if err := writeJournal(&out, entries); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"I complained to the guest, “Someone talked right over me earlier. It's still bothering me.” The guest replied, “That sounds hard.”",
		"I heard the clerk out. “That sounds hard. What happened?” They told me about it and said, “Thanks for listening.” The complaining started to wear on me.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in\n%s", want, out.String())
		}
	}
}
