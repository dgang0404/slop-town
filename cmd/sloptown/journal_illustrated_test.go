// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestIllustratedJournalKeepsQuotedWordsAsText(t *testing.T) {
	entries := []simulation.JournalEntry{{
		Conversation: simulation.JournalSpeech{With: "baker", Words: "I heard about a wooden spoon.", Reply: "Ask Kit & <Jo>."},
		FirstSeen: []simulation.Discovery{
			{Target: simulation.ObservedTarget{Ref: "town/other", Name: "wooden spoon"}, Label: "wooden spoon", Location: simulation.LocationHere},
			{Target: simulation.ObservedTarget{Ref: "town/workplace-1/tool", Name: "wooden spoon rack"}, Label: "wooden spoon rack", Location: simulation.LocationHere},
		},
	}}
	var out bytes.Buffer
	if err := writeIllustratedJournal(&out, entries, nil); err != nil {
		t.Fatal(err)
	}
	book := out.String()
	if !strings.Contains(book, "I heard about a wooden spoon.") || !strings.Contains(book, "Kit &amp; &lt;Jo&gt;") ||
		strings.Contains(book, "<figure>") {
		t.Fatal("names alone cannot reconstruct a missing observation grid")
	}
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	if err := writeIllustratedJournal(w, entries, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestJournalHearsAboutSpoonBeforeSeeingIt(t *testing.T) {
	entries := []simulation.JournalEntry{{
		Conversation: simulation.JournalSpeech{With: "baker", Words: "I heard about a wooden spoon."},
	}, {
		Action:        simulation.ActionWait,
		DiscoveryGrid: "@ c*",
		FirstSeen: []simulation.Discovery{{
			Target: simulation.ObservedTarget{Ref: "town/workplace-1/tool", Name: "wooden spoon"},
			Label:  "wooden spoon", Location: simulation.LocationContainer, Container: "blue crate",
		}},
	}}
	var book bytes.Buffer
	if err := writeIllustratedJournal(&book, entries[:1], nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(book.String(), "I heard about a wooden spoon.") || strings.Contains(book.String(), "<figure>") || strings.Contains(book.String(), "I saw the wooden spoon") {
		t.Fatal("the account should contain only the words heard")
	}
	book.Reset()
	if err := writeIllustratedJournal(&book, entries, nil); err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(book.String(), "<p>I saw the wooden spoon in the blue crate.</p>")
	if !ok || strings.Count(book.String(), "<figure>") != 1 || !strings.Contains(after, "<pre>@ c*</pre>") {
		t.Fatal("expected the recorded view at the firsthand discovery during the wait")
	}
}
