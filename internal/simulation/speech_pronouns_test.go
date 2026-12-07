// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestSpeechUsesSavedPronouns(t *testing.T) {
	c := feelingsTown(t, 42)
	b := c.town
	b.ContentVersion = speechPronounVersion
	const baker, clerk, guest = "town/baker", "town/clerk", "town/guest"
	set := func(id, subject, object, possessive string) {
		t.Helper()
		e := b.Entities[id]
		e.PronounSubject, e.PronounObject, e.PronounPossessive = subject, object, possessive
		b.Entities[id] = e
	}
	set(baker, "she", "her", "her")
	if got := b.rumorWords(baker); got != "The baker told me she saw you sit down." {
		t.Fatal(got)
	}
	if got := b.rumorReplyFor(baker); got != "Oh? Did she?" {
		t.Fatal(got)
	}
	set(clerk, "he", "him", "his")
	fact := NotebookEntry{Joined: true, Subject: baker, Target: guest, Witness: baker, About: clerk}
	if got := b.rumorTableWords(fact, guest, ""); got != "I told the clerk that the baker saw him sit down." {
		t.Fatal(got)
	}
	if got := b.saidOfThemselves(baker, "felt fine"); got != "She said she felt fine" {
		t.Fatal(got)
	}
	// A town from before this version keeps the generic words.
	b.ContentVersion = castPronounVersion
	if got := b.rumorWords(baker); got != "The baker told me they saw you sit down." || b.rumorReplyFor(baker) != "Oh? Did they?" {
		t.Fatal(b.rumorWords(baker), b.rumorReplyFor(baker))
	}
	b.ContentVersion = speechPronounVersion
	set(baker, "", "", "")
	if got := b.rumorWords(baker); got != "The baker told me they saw you sit down." {
		t.Fatal(got)
	}
}

func TestASizedTownSpeaksInItsSavedPronouns(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	baker := b.firstBakingWorker()
	person := b.Entities[baker]
	if person.PronounSubject == "" {
		t.Fatal("the baker has no pronouns")
	}
	want := "The " + person.Name + " told me " + person.PronounSubject + " saw you sit down."
	if got := b.rumorWords(baker); got != want {
		t.Fatal(got)
	}
	if got := b.rumorReplyFor(baker); got != "Oh? Did "+person.PronounSubject+"?" {
		t.Fatal(got)
	}
}

func TestNarrationUsesSavedPronouns(t *testing.T) {
	c := feelingsTown(t, 42)
	b := c.town
	const baker, porter = "town/baker", "town/porter"
	set := func(id, subject, object, possessive string) {
		t.Helper()
		e := b.Entities[id]
		e.PronounSubject, e.PronounObject, e.PronounPossessive = subject, object, possessive
		b.Entities[id] = e
	}
	set(baker, "she", "her", "her")
	set(porter, "he", "him", "his")
	b.ContentVersion = narrationPronounVersion
	asked := NotebookEntry{Asked: true, Condition: doingFine, Subject: baker}
	if got := b.checkInAccount(asked, porter, false); got != "I checked in on the baker. She said she felt fine." {
		t.Fatal(got)
	}
	if got := b.checkInAccount(asked, baker, false); got != "I checked in on you. You said you felt fine." {
		t.Fatal(got)
	}
	heard := NotebookEntry{Condition: doingFine, Subject: baker}
	if got := b.checkInAccount(heard, porter, false); got != "The baker checked in on me. I told her I felt fine." {
		t.Fatal(got)
	}
	open := NotebookEntry{Open: true, Subject: baker, Target: porter}
	if got := b.overheardCheckIn(open); got != "I heard the baker ask the porter how he was holding up." {
		t.Fatal(got)
	}
	intro := NotebookEntry{Action: ActionIntroduce, Subject: baker}
	if got := b.sightingWords(intro, porter, false); got != "The baker introduced herself to me." {
		t.Fatal(got)
	}
	if got := b.sightingWords(intro, porter, true); got != "So the baker introduced herself to you?" {
		t.Fatal(got)
	}
	aside := NotebookEntry{Aside: true, Yielded: true, Subject: baker, Target: porter}
	if got := b.asideWords(aside); got != "I heard the baker speak from the other table. The porter let her go first." {
		t.Fatal(got)
	}
	if got := b.notBreathing(baker); got != "She isn't breathing" || b.notBreathing(porter) != "He isn't breathing" {
		t.Fatal(b.notBreathing(baker), b.notBreathing(porter))
	}
	fall := NotebookEntry{Action: SightFall, Subject: baker, Target: porter}
	if got := b.observedAct(fall, "", ""); !strings.HasSuffix(got, "beside her") {
		t.Fatal(got)
	}
	// Rumors already changed at 134. These sentences wait until 135.
	b.ContentVersion = speechPronounVersion
	if got := b.checkInAccount(asked, porter, false); got != "I checked in on the baker. They said they felt fine." {
		t.Fatal(got)
	}
	if got := b.notBreathing(baker); got != "They aren't breathing" || b.reflexiveFrom(narrationPronounVersion, baker) != "themselves" {
		t.Fatal(b.notBreathing(baker), b.reflexiveFrom(narrationPronounVersion, baker))
	}
	b.ContentVersion = narrationPronounVersion
	set(baker, "", "", "")
	if got := b.checkInAccount(asked, porter, false); got != "I checked in on the baker. They said they felt fine." {
		t.Fatal(got)
	}
}
