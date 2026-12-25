// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestSpeechUsesSavedPronouns(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	b.ContentVersion = latestContentVersion
	const clerk, guest = "town/clerk", "town/guest"
	baker := workerID(t, b, 0)
	set := func(id, subject, object, possessive string) {
		t.Helper()
		e := b.Entities[id]
		e.PronounSubject, e.PronounObject, e.PronounPossessive = subject, object, possessive
		b.Entities[id] = e
	}
	set(baker, "she", "her", "her")
	if got := b.rumorWords(baker, guest); got != named(c.town, "The first worker told me she saw you"+b.rumorAct(guest, baker)+".") {
		t.Fatal(got)
	}
	if got := b.rumorReplyFor(baker); got != "Oh? Did she?" {
		t.Fatal(got)
	}
	set(clerk, "he", "him", "his")
	fact := NotebookEntry{Joined: true, Subject: baker, Target: guest, Witness: baker, About: clerk}
	if got := b.rumorTableWords(fact, guest, ""); got != named(c.town, "I told the clerk that the first worker saw him"+b.rumorAct(clerk, baker)+".") {
		t.Fatal(got)
	}
	if got := b.saidOfThemselves(baker, "felt fine"); got != "She said she felt fine" {
		t.Fatal(got)
	}
	set(baker, "", "", "")
	if got := b.rumorWords(baker, guest); got != named(c.town, "The first worker told me they saw you"+b.rumorAct(guest, baker)+".") {
		t.Fatal(got)
	}
}

func TestASizedTownSpeaksInItsSavedPronouns(t *testing.T) {
	t.Parallel()
	c := townWith(t, stockedSeed(t), TownVillage, 0, -1, nil)
	b := c.town
	baker := b.firstMaker()
	person := b.Entities[baker]
	if person.PronounSubject == "" {
		t.Fatal("the baker has no pronouns")
	}
	want := person.Name + " told me " + person.PronounSubject + " saw you" + b.rumorAct(b.playerID(), baker) + "."
	if got := b.rumorWords(baker, b.playerID()); got != want {
		t.Fatal(got)
	}
	if got := b.rumorReplyFor(baker); got != "Oh? Did "+person.PronounSubject+"?" {
		t.Fatal(got)
	}
}

func TestNarrationUsesSavedPronouns(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	baker, porter := workerID(t, b, 0), workerID(t, b, 1)
	set := func(id, subject, object, possessive string) {
		t.Helper()
		e := b.Entities[id]
		e.PronounSubject, e.PronounObject, e.PronounPossessive = subject, object, possessive
		b.Entities[id] = e
	}
	set(baker, "she", "her", "her")
	set(porter, "he", "him", "his")
	b.ContentVersion = latestContentVersion
	asked := NotebookEntry{Asked: true, Condition: doingFine, Subject: baker}
	if got := b.checkInAccount(asked, porter, false); got != named(c.town, "I checked in on the first worker. She said she felt fine.") {
		t.Fatal(got)
	}
	if got := b.checkInAccount(asked, baker, false); got != "I checked in on you. You said you felt fine." {
		t.Fatal(got)
	}
	heard := NotebookEntry{Condition: doingFine, Subject: baker}
	if got := b.checkInAccount(heard, porter, false); got != named(b, "The first worker checked in on me. I told her I felt fine.") {
		t.Fatal(got)
	}
	open := NotebookEntry{Open: true, Subject: baker, Target: porter}
	if got := b.overheardCheckIn(open); got != named(b, "I heard the first worker ask the second worker how he was holding up.") {
		t.Fatal(got)
	}
	intro := NotebookEntry{Action: ActionIntroduce, Subject: baker}
	if got := b.sightingWords(intro, porter, false); got != named(b, "The first worker introduced herself to me.") {
		t.Fatal(got)
	}
	if got := b.sightingWords(intro, porter, true); got != named(b, "So the first worker introduced herself to you?") {
		t.Fatal(got)
	}
	aside := NotebookEntry{Aside: true, Yielded: true, Subject: baker, Target: porter}
	if got := b.asideWords(aside); got != named(b, "I heard the first worker speak from the other table. The second worker let her go first.") {
		t.Fatal(got)
	}
	if got := b.notBreathing(baker); got != "She isn't breathing" || b.notBreathing(porter) != "He isn't breathing" {
		t.Fatal(b.notBreathing(baker), b.notBreathing(porter))
	}
	fall := NotebookEntry{Action: SightFall, Subject: baker, Target: porter}
	if got := b.observedAct(fall, "", ""); !strings.HasSuffix(got, "beside her") {
		t.Fatal(got)
	}
	set(baker, "", "", "")
	if got := b.checkInAccount(asked, porter, false); got != named(b, "I checked in on the first worker. They said they felt fine.") {
		t.Fatal(got)
	}
}
