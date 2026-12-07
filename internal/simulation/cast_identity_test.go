// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestCastIdentityIsItsOwnDraw(t *testing.T) {
	labels := map[string]bool{}
	attractions := map[string]bool{}
	var transPronouns, theyNotNonbinary bool
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	if b.ContentVersion != latestContentVersion {
		t.Fatal(b.ContentVersion)
	}
	for seed := int64(1); seed <= 30; seed++ {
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
			if strings.HasPrefix(e.Identity, "trans ") && (e.PronounSubject == "she" || e.PronounSubject == "he") {
				transPronouns = true
			}
			if e.PronounSubject == "they" && e.Identity != "nonbinary person" {
				theyNotNonbinary = true
			}
		}
		player := town.Entities[town.playerID()]
		intro := town.playerIntroLine()
		if !strings.Contains(intro, player.IdentityName) || !strings.Contains(intro, "You are "+player.IdentityPhrase+".") {
			t.Fatal(intro)
		}
		for _, line := range town.preview() {
			if line == intro {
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
	for _, label := range []string{"woman", "man", "nonbinary person", "trans woman", "trans man"} {
		if !labels[label] {
			t.Fatal("a village run never saved", label)
		}
	}
	for _, attraction := range []string{"women", "men", "nonbinary people", "people of any gender", "no one"} {
		if !attractions[attraction] {
			t.Fatal("a village run never saved attraction to", attraction)
		}
	}
	if !transPronouns || !theyNotNonbinary {
		t.Fatal("pronouns followed identity", transPronouns, theyNotNonbinary)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	id := b.playerID()
	if again.Entities[id].Identity != b.Entities[id].Identity || again.Entities[id].Attraction != b.Entities[id].Attraction {
		t.Fatal("identity did not survive the save", again.Entities[id].Identity, b.Entities[id].Identity)
	}
	b.ContentVersion = narrationPronounVersion
	if b.validateCastIdentity() != nil || b.identitySentence(id) != "" {
		t.Fatal("an older town grew an identity")
	}
}
