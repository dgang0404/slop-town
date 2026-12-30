// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestCastIdentityIsItsOwnDraw(t *testing.T) {
	t.Parallel()
	labels := map[string]bool{}
	attractions := map[string]bool{}
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	if b.ContentVersion != latestContentVersion {
		t.Fatal(b.ContentVersion)
	}
	for seed := int64(1); seed <= 60; seed++ {
		town := townWith(t, seed, TownVillage, 0, -1, nil).town
		for id, e := range town.Entities {
			grown := e.Kind == Actor && !e.Dead && !town.isChild(id)
			if !grown {
				if e.Identity != "" || e.Attraction != "" {
					t.Fatal("identity on", id)
				}
				continue
			}
			if e.Identity == "" || e.IdentityPhrase == "" || e.Attraction == "" || !strings.HasPrefix(e.IdentityPhrase, "a ") {
				t.Fatal(id, e.Identity, e.IdentityPhrase, e.Attraction)
			}
			labels[e.Identity] = true
			attractions[e.Attraction] = true
			want := "they"
			switch e.Identity {
			case "woman", "trans woman":
				want = "she"
			case "man", "trans man":
				want = "he"
			}
			if got := [3]string{e.PronounSubject, e.PronounObject, e.PronounPossessive}; got != givenPronouns[want] {
				t.Fatal(id, e.Identity, got, want)
			}
		}
		player := town.Entities[town.playerID()]
		intro := town.playerIntroLine()
		if !strings.Contains(intro, player.IdentityName) || !strings.Contains(intro, "You are "+player.IdentityPhrase+".") {
			t.Fatal(intro)
		}
		for _, line := range town.preview() {
			if line == intro || line == intro+" "+town.attractionLine() { // The player's own.
				continue
			}
			// A line that already names a partner may follow the name with
			// their saved identity. The phrase on its own is still out.
			shown := line
			for _, person := range town.Entities {
				if person.IdentityPhrase == "" || person.Name == "" {
					continue
				}
				shown = strings.ReplaceAll(shown, person.Name+", "+person.IdentityPhrase, person.Name)
			}
			if strings.Contains(shown, "trans ") || strings.Contains(shown, "nonbinary") || strings.Contains(shown, "Attracted") {
				t.Fatal("someone else's identity in the preview:", line)
			}
		}
	}
	for _, label := range []string{"woman", "man", "nonbinary person", "trans woman", "trans man", "trans nonbinary person", "gender fluid person"} {
		if !labels[label] {
			t.Fatal("a village run never saved", label)
		}
	}
	for _, attraction := range []string{"women", "men", "nonbinary people", "people of any gender", "no one"} {
		if !attractions[attraction] {
			t.Fatal("a village run never saved attraction to", attraction)
		}
	}
	// A previously saved set may differ from a new town's default.
	id := b.playerID()
	person := b.Entities[id]
	set := givenPronouns["he"]
	if person.PronounSubject == "he" {
		set = givenPronouns["they"]
	}
	person.PronounSubject, person.PronounObject, person.PronounPossessive = set[0], set[1], set[2]
	b.Entities[id] = person
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	restored := again.Entities[id]
	if [3]string{restored.PronounSubject, restored.PronounObject, restored.PronounPossessive} != set {
		t.Fatal("restore replaced saved pronouns")
	}
	if again.Entities[id].Identity != b.Entities[id].Identity || again.Entities[id].Attraction != b.Entities[id].Attraction {
		t.Fatal("identity did not survive the save", again.Entities[id].Identity, b.Entities[id].Identity)
	}

}
