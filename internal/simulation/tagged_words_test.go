// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestRoleSlotsAndPackWords(t *testing.T) {
	packs := []Pack{
		{Ref: PackRef{"path", 1}, Words: []TaggedWord{{Role: "verb-ing", List: "walk", Word: "ambling", Tags: map[string]string{"place": "street"}}}},
		{Ref: PackRef{"voice", 1}, Words: []TaggedWord{{Role: "exclamation", Word: "Goodness"}}},
	}
	content, err := ComposeContent(packs)
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, 0, content).town
	if err = CheckWordLists(lexicon.Pattern, content); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for id, body := range b.Phrases {
		for _, slot := range roleSlot.FindAllString(body, -1) {
			used[slot] = true
			if slot == "{phrase}" {
				continue
			} // Supplied observations use the bare fact slot.
			if len(b.Words[slot]) < 2 {
				t.Errorf("%s has no alternatives for %s", id, slot)
			}
		}
	}
	for slot := range b.Words {
		if !used[slot] {
			t.Errorf("no live phrase for %s", slot)
		}
	}
	seen := map[string]bool{}
	for seed := range int64(80) {
		b.Seed = seed
		for _, place := range []string{"street", "home"} {
			m := wordMoment{person: b.playerID(), place: place}
			body := "{exclamation}! {verb:walk} {verb-ing:walk} {verb-past:walk} {adjective} {noun}."
			line := b.wordsAt(body, "sample", nil, m)
			if line != b.wordsAt(body, "sample", nil, m) || strings.Contains(line, "{") {
				t.Fatal(line)
			}
			for _, v := range []string{"Goodness", "ambling"} {
				if strings.Contains(" "+line, " "+v) {
					seen[v] = true
					if v == "ambling" && place != "street" {
						t.Fatal(line)
					}
				}
			}
		}
	}
	if len(seen) != 2 {
		t.Fatal(seen)
	}
	if got := b.fillPhrase("task", "{verb} {thing}", map[string]string{"verb": "carry", "thing": "clay"}); got != "carry clay" {
		t.Fatal(got)
	}
	for _, bad := range []TaggedWord{{Role: "unknown", Word: "a"}, {Role: "noun", Word: "{verb}"}, {Role: "noun", Word: "x", Tags: map[string]string{"mood": "rain"}}, {Role: "noun", Word: "x", List: "no-list"}} {
		if err := CheckWordLists(lexicon.Pattern, &TownContent{Words: []TaggedWord{bad}}); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestArticlesFollowThePick(t *testing.T) {
	for word, want := range map[string]string{"owl": "an ", "wren": "a ", "hour": "an ", "one-legged stool": "a ", "uniform": "a ", "uninvited guest": "an ", "umbrella": "an "} {
		if got := agree("a ", word); got != want {
			t.Errorf("%q%s", got, word)
		}
	}
	if agree("A ", "acorn") != "An " || agree("", "acorn") != "" {
		t.Error("lost the capital, or added an article")
	}
	b := villageAt(t, Easy, 42).town
	b.Words["{noun:emblem}"] = []TaggedWord{{Role: "noun", List: "emblem", Word: "owl"}}
	if line := b.wordsAt("A {noun:emblem} and a {noun:emblem}.", "sample", nil, wordMoment{}); line != "An owl and an owl." {
		t.Error(line)
	}
}
