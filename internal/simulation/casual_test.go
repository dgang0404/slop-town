// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCasualDateIsNotCommitment(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	a, z := b.playerID(), firstUnattached(b)
	b.now = tickAt(1, tripLatest)
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		id, other := pair[0], pair[1]
		withTraits(b, id, func(e *SpatialEntity) {
			e.Attraction = "any"
			e.DrawnTo = map[string]int{other: maxDrawn}
			e.Asleep = false
			e.WakeAt = 0
		})
	}
	if !b.openToDate(a, z, 1) || b.readyToWalkOut(a, z) {
		t.Fatal("first invitation skipped a date")
	}
	b.arrangeTrip(a, z, "casual", b.now)
	if b.readyToWalkOut(a, z) {
		t.Fatal("an invitation is not an outing")
	}
	b.applyBond(Event{ActorID: a, Scope: c.scope, Tick: b.now, Sequence: 1, Payload: EventPayload{Target: z, Dialogue: Exchange{Statement: SpeechLine{Intent: "bond", Topic: "outing"}, Delivery: "yes"}}})
	if b.reached(a, goalLove) || b.reached(z, goalLove) || !b.readyToWalkOut(a, z) || !b.readyToWalkOut(z, a) {
		t.Fatal("casual outing should leave both people single")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, id := range b.sortedActors() {
		if b.Entities[id].DateEvidence != nil {
			t.Fatal("casual date counted as cheating")
		}
	}
	offer := b.offer(z, a, DialogueChoice{Line: SpeechLine{Topic: walkOutIntent}, Words: b.socialLine(z, a, "exclusive")})
	b.applyBond(Event{ActorID: z, Tick: b.now, Payload: offer.payload})
	replies := b.answerOffers(a, z)
	if len(replies) != 2 || b.reached(a, goalLove) {
		t.Fatal("player did not get to choose", replies)
	}
	accept := b.answerOffer(a, z, replies[0])
	if accept.kind != "walked_out" {
		t.Fatal(accept.kind)
	}
	b.beginWalkingOut(a, z, townDay(b.now))
	if !b.reached(a, goalLove) || !b.reached(z, goalLove) || b.Entities[z].Bonds[a].LastDate != 0 {
		t.Fatal("missed commitment")
	}
}

func TestCasualExclusivityBelongsToTheListener(t *testing.T) {
	for _, answer := range []string{"no", "yes"} {
		c := villageAt(t, Easy, 42)
		b := c.town
		a, z := b.playerID(), firstUnattached(b)
		b.now = 1
		for _, pair := range [][2]string{{a, z}, {z, a}} {
			id, other := pair[0], pair[1]
			moveTo(b, id, b.Entities[a].Placement)
			withTraits(b, id, func(e *SpatialEntity) {
				e.Attraction = "any"
				e.DrawnTo = map[string]int{other: maxDrawn}
				e.Asleep = false
				e.WakeAt = 0
				e.Seated = false
			})
		}
		b.arrangeTrip(a, z, "casual", 1)
		b.finishTrip(a, z, true)
		r := c.Submit(z, spatialProposal(c, "exclusive", ActionWalkOut, ActionArgs{Target: a}))
		if r.Status != "accepted" || c.town.reached(a, goalLove) || c.town.Entities[a].Bonds[z].Offer != walkOutIntent {
			t.Fatal("missing invitation", r.Message)
		}
		choices, err := c.DialogueChoices(a, z)
		if err != nil {
			t.Fatal(err)
		}
		answered := false
		for _, choice := range choices {
			if choice.Line.Intent != "answer_bond" || choice.Line.Topic != walkOutIntent || choice.Line.Tone != answer {
				continue
			}
			result := c.Submit(a, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: z, Speech: choice.Line}))
			if result.Status != "accepted" {
				t.Fatal(result.Message)
			}
			answered = true
			break
		}
		if !answered || c.town.reached(a, goalLove) != (answer == "yes") || c.town.reached(z, goalLove) != (answer == "yes") {
			t.Fatal("did not honour", answer)
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCasualDatesCanOverlapWithoutBetrayal(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.now = 1
	other := ""
	for _, id := range b.sortedActors() {
		if id != z && b.courtshipFree(id) && b.adults(a, id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Fatal("missing other single adult")
	}
	for _, id := range []string{z, other} {
		b.arrangeTrip(a, id, "casual", 1)
		b.finishTrip(a, id, true)
	}
	for _, id := range []string{z, other} {
		if r := b.Entities[id].Bonds[a]; r.LastDate == 0 || r.Jealous || r.Secret {
			t.Fatal("casual dates were treated as exclusive")
		}
	}
	b.arrangeTrip(a, other, "casual", 1)
	b.beginWalkingOut(a, z, 1)
	if b.Entities[other].Bonds[a].LastDate != 0 || b.Entities[other].OutTogether != nil || b.Entities[a].OutTogether != nil || b.Entities[a].Bonds[z].Secret {
		t.Fatal("prior plans turned into a secret")
	}
}
