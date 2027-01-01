// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Exercise the real menu, proposal, event and restore path. Find a receptive
// moment across small towns, without replacing the listener's decision.
func TestRelationshipTurns(t *testing.T) {
	for _, human := range []bool{false, true} {
		for _, topic := range []string{"flirt", "date", "move", "quarrel", "split", "mend"} {
			found := false
			for seed := int64(1); seed <= 32 && !found; seed++ {
				c := villageAt(t, Easy, seed)
				b := c.town
				a, z := b.playerID(), firstUnattached(b)
				if !human {
					a = ""
					for _, id := range b.sortedActors() {
						if id != z && b.isTownsfolk(id) && b.courtshipFree(id) {
							a = id
							break
						}
					}
				}
				if a == "" || z == "" {
					continue
				}
				for _, id := range []string{a, z} {
					moveTo(b, id, b.Entities[b.playerID()].Placement)
					withTraits(b, id, func(e *SpatialEntity) { e.WakeAt = 0; e.Asleep = false; e.Seated = false; e.Attraction = "any" })
				}
				if topic == "flirt" {
					withTraits(b, a, func(e *SpatialEntity) { e.DrawnTo = map[string]int{z: 1} })
				} else {
					b.beginWalkingOut(a, z, 1)
					for _, p := range [][2]string{{a, z}, {z, a}} {
						b.changeBond(p[0], p[1], func(r *Bond) { r.Outings = 1; r.AtOdds = topic == "mend" })
					}
				}
				if topic == "date" {
					c.clock.tick = tickAt(1, tripLatest)
				}
				choices, err := c.DialogueChoices(a, z)
				if err != nil {
					t.Fatal(err)
				}
				pick := slices.IndexFunc(choices, func(d DialogueChoice) bool {
					return d.Line.Intent == "bond" && (d.Line.Topic == topic || topic == "flirt" && flirting(d.Line.Topic))
				})
				if pick < 0 {
					continue
				}
				r := c.Submit(a, spatialProposal(c, "talk", ActionSpeak, ActionArgs{Target: z, Speech: choices[pick].Line}))
				if r.Status != "accepted" {
					t.Fatal(human, seed, topic, r.Message)
				}
				next := c.town
				switch topic {
				case "flirt":
					found = next.Entities[z].Bonds[a].LastTalk == 1
				case "date":
					found = next.Entities[z].OutTogether != nil
				case "quarrel":
					found = next.Entities[z].Bonds[a].AtOdds
				case "split":
					found = next.Entities[z].Partner == ""
				case "mend":
					found = !next.Entities[a].Bonds[z].AtOdds
				case "move":
					found = next.homeOf(a) == next.homeOf(z)
				}
				if found {
					data, err := next.Snapshot()
					if err != nil {
						t.Fatal(err)
					}
					restored, err := RestoreTown(data, b.WorldID, c.clock)
					if err != nil {
						t.Fatal(human, topic, seed, err)
					}
					if restored.Entities[a].Bonds[z] != next.Entities[a].Bonds[z] {
						t.Fatal("lost bond")
					}
				}
			}
			if !found {
				t.Errorf("human=%v no %s", human, topic)
			}
		}
	}
}

func TestRelationshipOfferAndNo(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.now = 1
	b.beginWalkingOut(a, z, 1)
	b.applyBond(Event{Tick: 1, ActorID: z, Payload: b.offer(z, a, b.invitation(z, a, "date")).payload})
	if b.Entities[a].OutTogether != nil {
		t.Fatal("silence counted as acceptance")
	}
	choices := b.answerOffers(a, z)
	if len(choices) == 0 {
		t.Fatal("no reply")
	}
	no := choices[len(choices)-1]
	effect := b.answerOffer(a, z, no)
	b.applyBond(Event{ActorID: a, Tick: 2, Payload: effect.payload})
	if b.Entities[a].OutTogether != nil || len(b.answerOffers(a, z)) > 0 {
		t.Fatal("no ignored")
	}
}

func TestRelationshipRejectsImpossibleSaves(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	b.changeBond(a, z, func(r *Bond) { r.Rank = 2 })
	if b.Validate() == nil {
		t.Fatal("accepted one-sided close friendship")
	}
	b.changeBond(z, a, func(r *Bond) { r.Rank = 2 })
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Attraction = "none"; e.DrawnTo = map[string]int{a: 1} })
	if b.Validate() == nil {
		t.Fatal("accepted attraction outside orientation")
	}
}

func TestRelationshipTableRegularKeepsRoutine(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, id := range b.castIDs() {
		if b.isStaffMember(id) || !b.keepsTable(id) {
			continue
		}
		if !b.courtshipFree(id) {
			t.Fatal("excluded by routine")
		}
		post := b.tablePost(id)
		b.beginWalkingOut(id, b.playerID(), 1)
		b.moveTogether(id, b.playerID())
		if b.tablePost(id) != post || b.homeOf(id) != b.Home {
			t.Fatal("lost post or address")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("no regular")
}

func TestBondPrivateDateNeedsWitness(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	partner, a := b.playerID(), firstUnattached(b)
	b.now = 1
	b.beginWalkingOut(a, partner, 1)
	z := firstUnattached(b)
	if z == "" {
		t.Fatal("missing third adult")
	}
	for _, id := range []string{a, z, partner} {
		moveTo(b, id, b.Entities[partner].Placement)
		withTraits(b, id, func(e *SpatialEntity) { e.WakeAt = 0; e.Asleep = id == partner; e.Perception = maxPerception })
	}
	b.arrangeTrip(a, z, "secret", b.now)
	say := func(a, z, topic, answer string) Event {
		return Event{Tick: b.now, Scope: c.scope, ActorID: a, Sequence: 1, Payload: EventPayload{Target: z, Dialogue: Exchange{Statement: SpeechLine{Intent: "bond", Topic: topic}, Delivery: answer}}}
	}
	outing := say(a, z, "outing", "yes")
	b.seeDate(outing)
	if p := b.Entities[partner]; p.DateEvidence != nil || p.Bonds[a].Jealous {
		t.Fatal("asleep partner knew about the outing")
	}
	withTraits(b, partner, func(e *SpatialEntity) { e.Asleep = false })
	b.seeDate(outing)
	if p := b.Entities[partner]; p.DateEvidence == nil || !p.DateEvidence.Saw || !p.Bonds[a].Jealous {
		t.Fatal("witness missed both people")
	}
	b.applyDisclosure(say(partner, a, "challenge", "no"))
	if !b.Entities[a].Bonds[partner].Denied {
		t.Fatal("forgot the denial")
	}
	choices := b.privateChoices(a, partner)
	if len(choices) == 0 || choices[0].Words != b.socialLine(a, partner, "retract") {
		t.Fatal(choices)
	}
	b.applyDisclosure(say(a, partner, "confess", "yes"))
	if r := b.Entities[a].Bonds[partner]; r.Secret || r.Denied {
		t.Fatal("kept a disclosed secret")
	}
}

func TestRelationshipHelpCountsForTheRecipient(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, z := b.playerID(), firstUnattached(b)
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.Rank = 1 })
	}
	b.trustHelper(Event{Kind: "work_done", ActorID: a, Payload: EventPayload{WorkHelped: z}})
	if b.Entities[z].Bonds[a].Support != 1 || b.Entities[a].Bonds[z].Support != 0 {
		t.Fatal("misattributed help")
	}
}

func TestBondWeddingAndSharedJokeStayWithWitnesses(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	a, z := b.playerID(), firstUnattached(b)
	b.now = 1
	b.beginWalkingOut(a, z, 1)
	guest := firstUnattached(b)
	sleeper := ""
	for _, id := range b.sortedActors() {
		if id != a && id != z && id != guest {
			sleeper = id
			break
		}
	}
	if guest == "" || sleeper == "" {
		t.Fatal("need two bystanders")
	}
	for _, id := range []string{a, z, guest, sleeper} {
		moveTo(b, id, b.Entities[a].Placement)
		withTraits(b, id, func(e *SpatialEntity) {
			e.WakeAt = 0
			e.Asleep = id == sleeper
			e.Mood = maxMood
			e.Charm = maxOutgoing
		})
	}
	promise := Event{Tick: b.now, Scope: c.scope, ActorID: a, Sequence: 1, Payload: EventPayload{Target: z, Dialogue: Exchange{Statement: SpeechLine{Intent: "bond", Topic: "propose"}, Delivery: "yes"}}}
	b.applyBond(promise)
	if !b.Entities[z].Bonds[a].Engaged || b.Entities[z].Married {
		t.Fatal("proposal skipped engagement")
	}
	promise.Payload.Dialogue.Statement.Topic = "wedding"
	promise.Sequence++
	b.applyBond(promise)
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		if !e.Married || e.Bonds[e.Partner].Engaged || !slices.ContainsFunc(e.Kept, func(m KeptMemory) bool { return m.Kind == memoryWed && m.About == e.Partner }) {
			t.Fatal("missing wedding", id)
		}
	}
	if b.Entities[guest].WitnessedWedding == nil || b.Entities[sleeper].WitnessedWedding != nil {
		t.Fatal("wrong wedding witnesses")
	}
	for tick := int64(2); tick < 50; tick++ {
		b.now = tick
		b.comicWitnesses(Event{ActorID: a, Scope: c.scope, Sequence: uint64(tick) + 1, Tick: tick, Payload: EventPayload{Euchre: &EuchreTable{Phase: "over", Score: [2]int{10, 0}}}})
		g, p := b.Entities[guest].Comic, b.Entities[z].Comic
		if b.Entities[sleeper].Comic != nil {
			t.Fatal("slept through the game but remembers the joke")
		}
		if g != nil && p != nil && g.Sequence == p.Sequence {
			b.now++
			if !slices.ContainsFunc(b.jokeChoices(guest, z), func(c DialogueChoice) bool { return c.Line.Topic == "zero" }) {
				t.Fatal("no shared joke")
			}
			return
		}
	}
	t.Fatal("no shared memory")
}

func TestRelationshipPlayerOwnsAnswerThroughSubmission(t *testing.T) {
	for _, answer := range []string{"yes", "no"} {
		c := villageAt(t, Easy, 42)
		b := c.town
		a, z := b.playerID(), firstUnattached(b)
		b.beginWalkingOut(a, z, 1)
		for _, id := range []string{a, z} {
			moveTo(b, id, b.Entities[a].Placement)
			withTraits(b, id, func(e *SpatialEntity) { e.WakeAt = 0; e.Asleep = false; e.Seated = false })
		}
		b.changeBond(z, a, func(r *Bond) { r.Outings = 1 })
		submit := func(actor, other, intent, topic, tone string) {
			choices, err := c.DialogueChoices(actor, other)
			if err != nil {
				t.Fatal(err)
			}
			for _, choice := range choices {
				line := choice.Line
				if line.Intent == intent && line.Topic == topic && line.Tone == tone {
					r := c.Submit(actor, spatialProposal(c, intent, ActionSpeak, ActionArgs{Target: other, Speech: line}))
					if r.Status != "accepted" {
						t.Fatal(intent, r.Message)
					}
					return
				}
			}
			t.Fatal("missing reply", intent, topic, tone, c.town.Entities[actor].Bonds[other])
		}
		submit(z, a, "bond", "move", "plain")
		if c.town.homeOf(a) == c.town.homeOf(z) {
			t.Fatal("moved without a reply")
		}
		submit(a, z, "answer_bond", "move", answer)
		if (c.town.homeOf(a) == c.town.homeOf(z)) != (answer == "yes") {
			t.Fatal("ignored reply", answer)
		}
	}
}

func TestBondConfidenceRequiresHearingTheBreach(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	a, z, other := b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)
	for _, id := range []string{z, other} {
		moveTo(b, id, b.Entities[a].Placement)
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false; e.WakeAt = 0 })
	}
	b.changeBond(a, z, func(r *Bond) { r.Rank = 1 })
	b.changeBond(z, a, func(r *Bond) { r.Rank = 1 })
	b.hearDate(a, DateEvidence{A: b.TownsfolkID(3), Z: b.TownsfolkID(4), Tick: 1, Saw: true})
	tell := func(id, target, key string) {
		b.applyDisclosure(Event{Scope: c.scope, ActorID: id, Sequence: 2, Tick: 2, Payload: EventPayload{Target: target, Dialogue: Exchange{Statement: SpeechLine{Topic: key}}}})
	}
	tell(a, z, "tell-date")
	if b.Entities[z].DateEvidence.InConfidence != a {
		t.Fatal("lost the promise")
	}
	before := b.Entities[a].Trust[z]
	withTraits(b, a, func(e *SpatialEntity) { e.Asleep = true })
	tell(z, other, "rumour-date")
	if b.Entities[a].Trust[z] != before {
		t.Fatal("unheard betrayal")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Asleep = false; e.WakeAt = 0 })
	tell(z, other, "rumour-date")
	if b.Entities[a].Trust[z] >= before {
		t.Fatal("no consequence for breaking a promise")
	}
}

func TestFriendlyFlirtAnswers(t *testing.T) {
	for _, topic := range []string{"flirt", "look", "banter"} {
		b := villageAt(t, Hard, 42).town
		a, z := b.playerID(), firstUnattached(b)
		b.now = 1
		withTraits(b, a, func(e *SpatialEntity) { e.Attraction = "none" })
		b.applyBond(Event{Tick: 1, ActorID: z, Payload: b.offer(z, a, b.socialChoice(z, a, topic, "bond")).payload})
		answers := b.answerOffers(a, z)
		if len(answers) != 2 || answers[0].Line.Tone != "friendly" || !refuses(answers[1].Line) {
			t.Fatalf("%s without attraction: %+v", topic, answers)
		}
		for _, choice := range answers {
			x := b.answerOffer(a, z, choice).payload.Dialogue
			if choice.Words == "" || x.Words != choice.Words || x.Reply == "" || x.Delivery != choice.Line.Tone {
				t.Fatalf("wrong exchange: %+v", x)
			}
		}
		no := Event{Tick: 2, ActorID: a, Payload: b.answerOffer(a, z, answers[1]).payload}
		if got := b.bondReactions(no); len(got) != 1 || got[0].who != z || got[0].ownLine {
			t.Fatal("the person declining was treated as the one turned down", got)
		}
		before := b.Entities[z].DrawnTo[a]
		event := Event{Tick: 2, ActorID: a, Payload: b.answerOffer(a, z, answers[0]).payload}
		b.applyBond(event)
		if len(b.answerOffers(a, z)) > 0 || b.Entities[z].DrawnTo[a] != before || b.Entities[a].DrawnTo[z] != 0 ||
			b.Entities[a].Bonds[z].RefusedUntil != 0 || b.Entities[z].Bonds[a].RefusedUntil != 0 || len(b.bondReactions(event)) != 0 {
			t.Fatal(topic, "friendly words counted as encouragement or rejection")
		}
	}
}
