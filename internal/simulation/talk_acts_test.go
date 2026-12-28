// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Refuse…, Change the subject… and End the talk… are acts of their own: the
// noes sit under Refuse, a loop's subject can be changed and is taken by how
// it was going, and a goodbye ends the talk, said by townsfolk only to
// someone they've just been talking with.
func TestRefuseChangeTheSubjectAndEndTheTalk(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	other := workerID(t, b, 0)
	b.now = tickAt(1, 600)

	for _, line := range []SpeechLine{WalkNoLine, {Intent: "answer_bond", Topic: "date", Tone: "no"}, {Intent: hobbyNoIntent}, {Topic: loopTopic + "sorry-no", Intent: "personal"}} {
		if act := b.actOf(line); act.key != "refuse" {
			t.Fatalf("the no %+v sits under %q, not Refuse…", line, act.label)
		}
	}
	if act := b.actOf(SpeechLine{Intent: "answer_bond", Topic: "date", Tone: "yes"}); act.key != "answer" {
		t.Fatalf("a yes sits under %q", act.label)
	}

	// A loop under way: its subject can be changed.
	e := b.Entities[player]
	e.Loop = &TalkLoop{With: other, Kind: "tale", Key: b.loopKey("tale", player, other), Keep: b.loopKeep("tale", player, other), Turn: 1, Bad: 1, At: b.now}
	b.Entities[player] = e
	var change DialogueChoice
	for _, c := range b.loopChoices(player, other) {
		if changesSubject(c.Line) {
			change = c
		}
	}
	if change.Words == "" {
		t.Fatal("no Change the subject in a loop under way")
	}
	if act := b.actOf(change.Line); act.key != "change" {
		t.Fatalf("changing the subject sits under %q", act.label)
	}
	effect := b.loopTalk(player, other, change)
	if effect.payload.Dialogue.Reply == "" || effect.entity.Loop != nil {
		t.Fatalf("changing the subject: reply %q, loop still %v", effect.payload.Dialogue.Reply, effect.entity.Loop)
	}
	going := TalkLoop{Kind: "tale", Key: "k", Good: 0, Bad: 2}
	if glad := b.changeReply(other, &going); !inList(b, "change_subject_glad", glad) {
		t.Fatalf("a tale going badly, the subject changed: %q, not glad of it", glad)
	}
	bye := TalkLoop{Kind: "bye", Key: "k"}
	if _, ok := b.changeChoice(player, &bye); ok {
		t.Fatal("a goodbye's subject can be changed")
	}

	// A goodbye.
	end, ok := b.endTalkChoice(player, other)
	if !ok || !EndsTalk(end.Line) || b.actOf(end.Line).key != "end" {
		t.Fatalf("the player's goodbye: %+v", end)
	}
	if x := b.endTalk(player, other, end).payload.Dialogue; x.Reply == "" {
		t.Fatal("a goodbye went unanswered")
	}
	if _, ok := b.endTalkChoice(other, player); ok {
		t.Fatal("a townsperson said goodbye to someone they hadn't been talking with")
	}
	o := b.Entities[other]
	o.SmallTalked = setDay(o.SmallTalked, player, b.now-5)
	b.Entities[other] = o
	if _, ok := b.endTalkChoice(other, player); !ok {
		t.Fatal("a townsperson couldn't say goodbye after a word")
	}
}

// inList reports whether words are one of a list's.
func inList(b *Town, list, words string) bool {
	for _, w := range b.wordList(list) {
		if b.fillSlots(w, "") == words || w == words {
			return true
		}
	}
	return false
}

// A long goodbye cut short by the other's goodbye ends the talk; one still
// going doesn't (talk_acts.go, TalkOver).
func TestAGoodbyeCutShortEndsTheTalk(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	open := SpeechLine{Topic: loopTopic + "bye/open", Intent: "personal"}
	if !b.TalkOver(open) {
		t.Fatal("a goodbye answered with theirs left the talk going")
	}
	p := b.Entities[b.playerID()]
	p.Loop = &TalkLoop{Kind: "bye"}
	b.Entities[b.playerID()] = p
	if b.TalkOver(open) {
		t.Fatal("a long goodbye still going ended the talk")
	}
	if !b.TalkOver(SpeechLine{Topic: endTalkTopic}) || b.TalkOver(SpeechLine{Topic: "news", Intent: "ask"}) {
		t.Fatal("ending the talk, or asking for news")
	}
}

// Once greeted, Greet… waits until the talk is over: a goodbye, or half an
// hour without a word (talk_acts.go).
func TestHelloAgainOnlyOnceApart(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	me, other := b.playerID(), b.townsfolkIDs()[0]
	b.now = 10 * 60
	hello := Event{Kind: "actors_conversed", ActorID: me, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: greetingLine}}}
	b.noteGreeted(hello)
	if !b.greetedNow(me, other) || !b.greetedNow(other, me) {
		t.Fatal("a hello answered, and either may still greet the other")
	}
	bye := hello
	bye.Payload.Dialogue = Exchange{Statement: SpeechLine{Topic: endTalkTopic, Intent: "personal"}}
	b.noteGreeted(bye)
	if !b.greetedNow(me, other) {
		t.Fatal("a goodbye brought hello back without their being apart")
	}
	// Still in each other's sight: still greeted, however long.
	o := b.Entities[other]
	o.Placement = b.Entities[me].Placement
	b.Entities[other] = o
	apart := max(b.minutesOf(me, greetApart), b.minutesOf(other, greetApart))
	for b.now += greetLook - b.now%greetLook; b.now <= 10*60+apart+greetLook; b.now += greetLook {
		b.keepGreetings(b.now)
	}
	if !b.greetedNow(me, other) {
		t.Fatal("together the whole while, and hello came back")
	}
	view, err := b.Observe(Scope{b.WorldID, "watch"}, me)
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := b.greet(view, other); failure == nil || failure.code != "greeted" {
		t.Fatalf("a typed greet said hello again: %+v", failure)
	}
	// Apart: out of sight, and after their own while, hello again.
	o.Placement.Cell.X += greetSight + 1
	b.Entities[other] = o
	until := b.now + apart
	for ; b.now <= until; b.now += greetLook {
		b.keepGreetings(b.now)
	}
	if b.greetedNow(me, other) || b.greetedNow(other, me) {
		t.Fatal("apart a while, and still no hello")
	}
}

// A handshake is a hello, so there's one to a meeting (owner, 28 December 2026).
func TestAHandshakeIsAHello(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	me, other := b.playerID(), b.townsfolkIDs()[0]
	b.now = 10 * 60
	shakes := func(id, with string) bool {
		return slices.ContainsFunc(b.socialChoices(id, with), func(c DialogueChoice) bool { return greeting(c.Line) })
	}
	if !shakes(me, other) || !shakes(other, me) {
		t.Fatal("nobody can offer a hand")
	}
	b.noteGreeted(Event{Kind: "actors_conversed", ActorID: me, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: SpeechLine{Topic: "shake", Intent: "personal"}}}})
	if !b.greetedNow(me, other) || shakes(me, other) || shakes(other, me) {
		t.Fatal("shaken hands, and it's offered again")
	}
}

// A hello said in play is kept: Greet goes from the menu and the actions
// offered, and a second typed greet is refused plainly.
func TestAHelloSaidHidesGreet(t *testing.T) {
	c, me, other := walkers(t)
	if !inReach(c.town.Entities[me].Placement.Cell, c.town.Entities[other].Placement.Cell) {
		moveTo(c.town, other, Placement{Cell: c.town.Entities[me].Placement.Cell})
	}
	if r := walkTurnOf(t, c, me, 1, ActionGreet, ActionArgs{Target: other}); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	choices, err := c.DialogueChoices(me, other)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range choices {
		if c.town.actOf(x.Line).key == "greet" {
			t.Fatal("greeted, and Greet… still offers", x.Words)
		}
	}
	if r := walkTurnOf(t, c, me, 2, ActionGreet, ActionArgs{Target: other}); r.Status == "accepted" || !strings.Contains(r.Message, "already said hello") {
		t.Fatal("a second hello:", r.Status, r.Message)
	}
}
