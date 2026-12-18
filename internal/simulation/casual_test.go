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
