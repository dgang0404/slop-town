// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Told someone's view of a person, you can agree or say otherwise, the same
// day, once; agreeing warms them to you.
func TestAgreeingOrNotWithAView(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	baker := workerID(t, b, 0)
	other := workerID(t, b, 1)
	b.now = tickAt(1, 600)
	if got := b.viewLines(player, baker); len(got) != 0 {
		t.Fatalf("no view given, offered %q", got[0].Words)
	}
	ask := DialogueChoice{Line: SpeechLine{Topic: other, Intent: likeIntent, Tone: "curious"}}
	view := Observation{ObserverID: baker, Scope: Scope{"town", "main"}}
	x := b.answer(player, view, ask)
	if x.Delivery == "" {
		t.Fatalf("their view %q kept no kind", x.Reply)
	}
	b.noteView(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: x}})
	got := b.viewLines(player, baker)
	if len(got) == 0 {
		t.Fatalf("after %q, nothing to agree with", x.Reply)
	}
	acts := map[string]bool{}
	for _, c := range got {
		acts[b.actOf(c.Line).key] = true
		if c.Words == "" {
			t.Fatalf("an empty line under %q", b.actOf(c.Line).label)
		}
	}
	if !acts["agree"] || x.Delivery != "unsure" && !acts["disagree"] {
		t.Fatalf("after a %s view, offered %v", x.Delivery, acts)
	}
	before := b.Entities[baker].Affection[player]
	y := b.answer(player, view, got[0])
	if y.Reply == "" || y.Statement.Intent != agreeViewIntent {
		t.Fatalf("agreed with, they answered %q", y.Reply)
	}
	b.noteView(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: y}})
	if after := b.Entities[baker].Affection[player]; after < before {
		t.Fatalf("agreed with, they liked the player less (%d to %d)", before, after)
	}
	if again := b.viewLines(player, baker); len(again) != 0 {
		t.Fatalf("agreed once, still offered %q", again[0].Words)
	}
	b.noteView(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: x}})
	b.now = tickAt(2, 600)
	if later := b.viewLines(player, baker); len(later) != 0 {
		t.Fatal("yesterday's view still offered")
	}
}

// Told what someone knows of a person, you can ask what they make of them.
func TestToldAboutSomeoneYouCanAskTheirView(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	baker := workerID(t, b, 0)
	other := workerID(t, b, 1)
	b.now = tickAt(1, 600)
	x := Exchange{Statement: SpeechLine{Topic: other, Intent: AskAboutIntent, Tone: "curious"}, Reply: "They keep bees.", ReplySource: 77}
	b.noteMention(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: x}})
	line, words := b.followUpLine(player, baker)
	if line.Intent != likeIntent || line.Topic != other || words == "" {
		t.Fatalf("told about them, the follow-up was %q (%+v)", words, line)
	}
	x.ReplySource = 0
	b.Entities[player] = func(e SpatialEntity) SpatialEntity { e.HeardOf, e.HeardFrom, e.HeardDay = "", "", 0; return e }(b.Entities[player])
	b.noteMention(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: x}})
	if _, words := b.followUpLine(player, baker); words != "" {
		t.Fatalf("told nothing, still offered %q", words)
	}
}

// Asked what they know of someone they've only seen sit down, they know
// them by sight; a fall is worth telling.
func TestOnlySeenSittingIsNothingToTell(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	baker := workerID(t, b, 0)
	other := workerID(t, b, 1)
	b.now = tickAt(1, 600)
	sat := NotebookEntry{Tick: b.now - 30, SourceSequence: 60, Subject: other, Action: ActionRest}
	b.Notebooks = map[string][]NotebookEntry{baker: {sat}}
	if words, source, worth := b.toldOfWorth(baker, player, other, -1); words == "" || source == 0 || worth {
		t.Fatalf("only seen sitting, told %q (source %d, worth %v)", words, source, worth)
	}
	words, source, _ := b.answerAboutOrDeny(baker, player, other)
	if source != 0 || strings.Contains(words, "sit") {
		t.Fatalf("asked about someone only seen sitting, said %q (source %d)", words, source)
	}
	fell := NotebookEntry{Tick: b.now - 20, SourceSequence: 70, Subject: other, Action: SightFall}
	b.Notebooks = map[string][]NotebookEntry{baker: {sat, fell}}
	if _, source, worth := b.toldOfWorth(baker, player, other, -1); source != fell.SourceSequence || !worth {
		t.Fatalf("seen falling, told source %d, worth %v", source, worth)
	}
}

// Asked about their own parent with nothing to tell, someone says who they
// are to them, never that they hardly know them.
func TestAskedAboutFamily(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	child, parent := workerID(t, b, 0), workerID(t, b, 1)
	e := b.Entities[child]
	e.Parents = []string{parent}
	b.Entities[child] = e
	b.now = tickAt(1, 600)
	b.Notebooks = map[string][]NotebookEntry{}
	words, source, _ := b.answerAboutOrDeny(child, player, parent)
	if source != 0 || words == "" || strings.Contains(words, "know much") {
		t.Fatalf("asked about their own parent, said %q", words)
	}
	if got := b.familyAnswer(player, parent); got != "" && !b.isFamily(player, parent) {
		t.Fatalf("someone not family answered as family: %q", got)
	}
	want := map[string]string{"he": "father", "she": "mother"}[b.pronounSubject(parent)]
	if want != "" && !strings.Contains(words, want) {
		t.Fatalf("asked about their %s, said %q", want, words)
	}
}

// Townsfolk agree with a view, or not, and thank for news, as the player
// does: the same lines among their social ones, answered the same way.
func TestTownsfolkAgreeAndThankToo(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	a, z := workerID(t, b, 0), workerID(t, b, 1)
	b.now = tickAt(1, 600)
	b.changeBond(a, z, func(r *Bond) { r.ViewOf, r.ViewKind, r.ViewDay = viewTown, "town-good", townDay(b.now) })
	var agree DialogueChoice
	for _, c := range b.socialChoices(a, z) {
		if c.Line.Intent == agreeViewIntent {
			agree = c
		}
	}
	if agree.Words == "" {
		t.Fatal("a townsperson given a view has nothing to agree with")
	}
	if x := b.personalExchange(a, z, agree).payload.Dialogue; x.Reply == "" || x.Statement.Intent != agreeViewIntent {
		t.Fatalf("a townsperson agreeing: %+v", x)
	}
	for _, c := range b.socialChoices(b.playerID(), z) {
		if c.Line.Intent == agreeViewIntent || c.Line.Intent == thankIntent {
			t.Fatal("the player's agreeing or thanks doubled among social lines")
		}
	}
}
