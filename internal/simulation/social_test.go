// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestSocialSamples(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, key := range socialIDs {
		body := b.Phrases[key]
		if body == "" {
			t.Fatal(key)
		}
		s := b.lineAt(key, "", map[string]string{"who": "Robin", "words": "I was hoping to see you.", "place": "the café", "where": "outside the café", "name": "Robin", "subject": "they", "one": "Robin", "other": "Alex", "weather": "rain", "thing": "the work"}, wordMoment{person: b.playerID(), tick: b.now})
		if strings.Contains(s, "{") || s == "" {
			t.Error(key, s)
		}
		t.Log(key, s)
	}
}

func TestPersonalGreeting(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	for _, p := range [][2]string{{id, other}, {other, id}} {
		a, z := p[0], p[1]
		remember(b, a, NotebookEntry{Subject: z, Action: ActionIntroduce, SourceSequence: 1})
		for _, c := range b.socialChoices(a, z) {
			x := b.personalExchange(a, z, c).payload.Dialogue
			theirs := z == b.playerID() && b.Entities[z].Thread != nil // Left for the player to answer (threads.go, feel_back.go).
			if x.Words != c.Words || x.Reply == "" && !theirs {
				t.Fatal(c, x)
			}
		}
	}
}

func TestPersonalGreetingWithoutAnIntroduction(t *testing.T) {
	b := villageAt(t, Hard, 42).town
	a, z := b.playerID(), firstUnattached(b)
	if b.knowsGreeting(z, a) {
		t.Fatal("started familiar")
	}
	b.beginWalkingOut(a, z, 1)
	if b.introducedTo(z, a) || !b.knowsGreeting(z, a) || !b.knowsGreeting(a, z) {
		t.Fatal("partners need an introduction")
	}
}
