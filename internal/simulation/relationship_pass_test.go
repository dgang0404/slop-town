// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A death in a pack town can come between two people who were dating. The one
// left doesn't know yet, so they keep the appointment, and the save still loads.
func TestDeathLeavesACasualDateWaiting(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	a, z := b.TownsfolkID(1), ""
	for _, id := range b.sortedActors() {
		if b.courtshipFree(id) && id != b.playerID() {
			if z == "" {
				a, z = id, id
			} else if b.adults(a, id) {
				z = id
				break
			}
		}
	}
	if a == z {
		t.Fatal("need two single adults")
	}
	b.now = 1
	b.arrangeTrip(a, z, "casual", b.now)
	b.finishTrip(a, z, true)
	b.arrangeTrip(a, z, "casual", b.now)
	if err := b.validSocial(a, b.Entities[a]); err != nil {
		t.Fatal(err)
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Dead = true })
	for _, id := range []string{a, z} {
		if err := b.validSocial(id, b.Entities[id]); err != nil {
			t.Fatal(err)
		}
	}
	trip := b.Entities[a].OutTogether
	if trip == nil || b.readyToWalkOut(a, z) {
		t.Fatal("the living date knew too much")
	}
	b.stopDating(a, z)
	if b.Entities[a].Bonds[z].LastDate != 0 {
		t.Fatal("still dating")
	}
}

// Giving up a shared home gives each their own door again.
func TestSplitCoupleGoBackToTheirOwnHomes(t *testing.T) {
	for _, ending := range []string{"split", "apart"} {
		b := villageAt(t, Easy, 42).town
		a, z := b.playerID(), firstUnattached(b)
		mine, theirs := b.homeOf(a).FloorID, b.homeOf(z).FloorID
		b.beginWalkingOut(a, z, 1)
		b.moveTogether(a, z)
		if b.homeOf(a) != b.homeOf(z) {
			t.Fatal("never moved in")
		}
		earlier := b.Homes
		if ending == "apart" {
			for _, id := range []string{a, z} {
				withTraits(b, id, func(e *SpatialEntity) { e.Married = true })
			}
			b.separate(a, z, 2)
		} else {
			b.endTie(a, z, "split", 2)
		}
		if b.homeOf(a).FloorID != mine || b.homeOf(z).FloorID != theirs {
			t.Fatal(ending, "left someone in the wrong home")
		}
		if !slices.ContainsFunc(earlier, func(h Home) bool { return h.Vacant }) {
			t.Fatal("changed the town it came from")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(ending, err)
		}
	}
}

func TestWeddingNewsIsToldOnceWhileItIsNews(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	b.now = 1
	guest, friend := b.playerID(), b.TownsfolkID(1)
	withTraits(b, guest, func(e *SpatialEntity) {
		e.WitnessedWedding = &WeddingNotice{A: b.TownsfolkID(2), Z: b.TownsfolkID(3), Tick: 1}
	})
	if b.weddingToTell(guest, friend) == nil || b.weddingToTell(guest, b.TownsfolkID(2)) != nil {
		t.Fatal("wrong audience")
	}
	b.applyBond(Event{ActorID: guest, Tick: 1, Payload: EventPayload{Target: friend, Dialogue: Exchange{Statement: SpeechLine{Intent: "personal", Topic: "wed-news"}}}})
	if b.weddingToTell(guest, friend) != nil || b.weddingToTell(guest, b.TownsfolkID(4)) == nil {
		t.Fatal("told twice, or not at all")
	}
	b.now = tickAt(int64(maxOutgoing)+3, 300)
	if b.weddingToTell(guest, b.TownsfolkID(4)) != nil {
		t.Fatal("still news weeks later")
	}
}

func TestQuarrelAnswersTheComplaint(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.now = 1
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest = 1
	b.Shadow.Triggered = 1
	heard := map[string]bool{}
	for tick := int64(1); tick < 400; tick++ {
		b.now = tick
		r, ok := b.spokenLean(a, z)
		if !ok {
			continue
		}
		x := b.bondExchange(a, z, b.socialChoice(a, z, "quarrel", "bond")).payload.Dialogue
		if x.Reply != b.socialLine(z, a, r.Name+"-back") {
			t.Fatal(r.Name, x.Reply)
		}
		heard[r.Name] = true
	}
	if len(heard) < 2 {
		t.Fatal("too few complaints", heard)
	}
}

func TestDateNewsAboutTheListenersPartner(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	b.now = 1
	a, z := b.playerID(), firstUnattached(b)
	b.beginWalkingOut(a, z, 1)
	other, teller := b.TownsfolkID(2), b.TownsfolkID(3)
	d := DateEvidence{A: z, Z: other, Tick: 1, Saw: true}
	withTraits(b, teller, func(e *SpatialEntity) { e.DateEvidence = &d })
	c := DialogueChoice{Line: SpeechLine{Intent: "bond", Topic: "tell-date"}, Words: "news"}
	if x := b.bondExchange(teller, a, c).payload.Dialogue; x.Reply != b.socialLine(a, teller, "partner-told") {
		t.Fatal(x.Reply)
	}
	if b.heardOfDate(a, &d) {
		t.Fatal("heard already")
	}
	b.hearDate(a, DateEvidence{A: z, Z: other, Tick: 1})
	if !b.heardOfDate(a, &d) {
		t.Fatal("would hear it twice")
	}
}

func TestChildrenKeepFamilyAndJokesGentle(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		b := villageAt(t, Easy, seed).town
		for _, id := range b.sortedActors() {
			if !b.isChild(id) {
				continue
			}
			parent := b.Entities[id].Parents[0]
			for day := int64(1); day < 20; day++ {
				b.now = tickAt(day, 300)
				for _, c := range append(b.jokeChoices(id, parent), b.bondChoices(parent, id)...) {
					if c.Line.Topic == "dark" || c.Line.Topic == "silence" {
						t.Fatal(c)
					}
				}
			}
			return
		}
	}
	t.Fatal("no child")
}
