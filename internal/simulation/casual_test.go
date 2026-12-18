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

// A date that fell through stays on one record after the other person makes new
// plans. Becoming a couple clears it from both.
func TestBecomingACoupleClearsAStaleDate(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	other := ""
	for _, id := range b.sortedActors() {
		if id != z && id != a && b.courtshipFree(id) && b.adults(a, id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Fatal("missing other single adult")
	}
	b.now = 1
	b.arrangeTrip(a, other, "casual", 1)
	b.now = b.Entities[a].OutTogether.Until
	b.arrangeTrip(a, z, "casual", b.now)
	if b.Entities[other].OutTogether == nil {
		t.Fatal("the old plan is gone already")
	}
	b.beginWalkingOut(a, z, b.now)
	if b.Entities[other].OutTogether != nil {
		t.Fatal("a stale date with someone now in a couple was kept")
	}
	if err := b.validSocial(other, b.Entities[other]); err != nil {
		t.Fatal(err)
	}
}

// Someone can say yes to one casual date with a person they hardly know, if
// they could come to fancy them; asking still takes being drawn to them, and
// somebody they couldn't fancy is always refused.
func TestAFirstDateIsToGetToKnowSomeone(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		withTraits(b, pair[0], func(e *SpatialEntity) {
			e.Attraction, e.DrawnTo = "any", nil
			e.Affection = nil
		})
		if b.openToDate(pair[0], pair[1], 1) || !b.openToAsked(pair[0], pair[1], 1) || b.willing(pair[0], pair[1], 1) {
			t.Fatal("hardly knowing someone is enough to accept a date, and neither to ask nor to commit")
		}
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Attraction = "none" })
	if b.openToAsked(z, a, 1) {
		t.Fatal("they said yes to someone they couldn't fancy")
	}
}

// An answer is a check with modifiers: the same person says yes far more
// often to someone they like and are drawn to than to someone they only
// just like, and never to someone they couldn't fancy.
func TestFeelingsTipTheAnswer(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	yes := func(liking, drawn int, attraction string) (n int) {
		withTraits(b, z, func(e *SpatialEntity) {
			e.Attraction, e.DrawnTo = attraction, nil
			if drawn > 0 {
				e.DrawnTo = map[string]int{a: drawn}
			}
			e.Affection = map[string]int{a: liking}
		})
		for day := int64(1); day <= 400; day++ {
			if b.saysYesToDate(z, a, day) {
				n++
			}
		}
		return n
	}
	hardly, just := yes(0, 0, "any"), yes(likedLevel, 0, "any")
	fond, never := yes(likedLevel+3, 4, "any"), yes(likedLevel, 0, "none")
	if never != 0 || hardly == 0 || hardly >= just || just >= fond || fond == 400 {
		t.Fatal("of 400 askings: hardly known", hardly, "just liked", just, "fond and drawn", fond, "could never fancy them", never)
	}
	t.Log(hardly, just, fond)
}

// A check weighs its modifiers, and a 1 and a 20 are always what they are.
func TestAChecksModifiers(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	count := func(target int, modifiers ...int) (n int) {
		for i := range uint64(2000) {
			if b.check("test/check", i, target, modifiers...) {
				n++
			}
		}
		return n
	}
	plain, helped := count(15), count(15, 3, 2)
	if plain < 500 || plain > 700 || helped < 1000 || helped > 1200 { // 6 in 20, and 11 in 20.
		t.Fatal(plain, helped)
	}
	if sure, hopeless := count(5, 40), count(40); sure == 2000 || sure < 1800 || hopeless == 0 || hopeless > 200 {
		t.Fatal("a 1 and a 20", sure, hopeless)
	}
}
