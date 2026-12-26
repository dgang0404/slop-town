// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Asked what they make of the town or of tonight's council matter, people
// give their own view, and it can be agreed with or not; so can a rumour.
func TestAgreeingAboutMattersAndRumours(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	other := workerID(t, b, 0)
	b.now = tickAt(1, 600)
	for _, pair := range [][2]string{{player, other}, {other, player}} {
		e := b.Entities[pair[0]]
		e.Affection = setTo(e.Affection, pair[1], 6)
		b.Entities[pair[0]] = e
	}
	asks := func() map[string]DialogueChoice {
		out := map[string]DialogueChoice{}
		for _, c := range b.opinionAsks(player, other) {
			out[c.Line.Topic] = c
		}
		return out
	}
	town, ok := asks()[opinionAskTopic+"town"]
	if !ok || b.actOf(town.Line).key != "ask" {
		t.Fatalf("no asking what they make of the town: %v", asks())
	}
	x := b.opinionAsked(player, other, town).payload.Dialogue
	if x.Reply == "" || (x.Delivery != "good" && x.Delivery != "bad") {
		t.Fatalf("asked about the town: %q (%q)", x.Reply, x.Delivery)
	}
	b.noteOpinion(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
	if _, again := asks()[opinionAskTopic+"town"]; again {
		t.Fatal("asked twice in a day")
	}
	lines := b.viewLines(player, other)
	if len(lines) != 2 || lines[0].Line.Intent != agreeViewIntent || lines[1].Line.Intent != disagreeViewIntent || lines[0].Words == "" {
		t.Fatalf("their view of the town, to agree with or not: %+v", lines)
	}
	agreed := b.answer(player, Observation{ObserverID: other, Scope: Scope{"town", "main"}}, lines[0])
	if agreed.Reply == "" {
		t.Fatal("agreed with, no answer")
	}
	b.noteView(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: agreed}})
	if len(b.viewLines(player, other)) != 0 {
		t.Fatal("agreed once, still offered")
	}

	// Tonight's council matter, on a meeting day.
	for day := int64(1); day <= 21; day++ {
		b.now = tickAt(day, 600)
		if _, ok := b.councilTonight(); ok {
			break
		}
	}
	if m, ok := b.councilTonight(); ok {
		council, ok := asks()[opinionAskTopic+"council"]
		if !ok {
			t.Fatal("no asking about tonight's matter")
		}
		x := b.opinionAsked(player, other, council).payload.Dialogue
		if x.Delivery != b.councilLeaning(other, m) || x.Reply == "" {
			t.Fatalf("asked about %s: %q (%q)", m.Kind, x.Reply, x.Delivery)
		}
		b.noteOpinion(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
		if got := b.viewLines(player, other); len(got) == 0 || got[0].Line.Intent != agreeViewIntent {
			t.Fatalf("their view of the matter, nothing to agree with: %+v", got)
		}
	}

	// A rumour told.
	about := workerID(t, b, 1)
	told := Exchange{Statement: SpeechLine{Intent: passRumorIntent}, RumorAbout: about, RumorWitness: other}
	b.noteOpinion(Event{Kind: "actors_conversed", ActorID: other, Tick: b.now, Payload: EventPayload{Target: player, Dialogue: told}})
	lines = b.viewLines(player, other)
	if len(lines) != 2 || lines[1].Line.Topic != about {
		t.Fatalf("a rumour, nothing to agree or disagree with: %+v", lines)
	}
	if firm := b.viewReply(other, player, lines[1].Line); firm == "" {
		t.Fatal("a rumour disbelieved, no answer")
	}
}
