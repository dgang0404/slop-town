// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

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
func TestGreetingOnceATalk(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	me, other := b.playerID(), b.townsfolkIDs()[0]
	b.now = 10 * 60
	hello := Event{ActorID: me, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: SpeechLine{Topic: "hello", Intent: "greet"}}}}
	b.noteGreeted(hello)
	if !b.greetedNow(me, other) {
		t.Fatal("greeted, and Greet… still offered")
	}
	bye := hello
	bye.Payload.Dialogue = Exchange{Statement: SpeechLine{Topic: endTalkTopic, Intent: "personal"}}
	b.noteGreeted(bye)
	if b.greetedNow(me, other) {
		t.Fatal("after goodbye, no greeting")
	}
	b.noteGreeted(hello)
	b.now += endTalkRecent + 1
	if b.greetedNow(me, other) {
		t.Fatal("half an hour on, still greeted")
	}
}
