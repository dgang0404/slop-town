// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

const player, guest, clerk = "town/player", "town/guest", "town/clerk"

// say has the player, beside them, say a line to someone.
func say(t *testing.T, c *Coordinator, request, to string, line SpeechLine) Result {
	t.Helper()
	moveTo(c.town, player, Placement{Cell: c.town.Entities[to].Placement.Cell})
	return c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: to, Speech: line}))
}

// offered reports whether the player is offered these words with someone.
func offered(c *Coordinator, to, words string) bool {
	moveTo(c.town, player, Placement{Cell: c.town.Entities[to].Placement.Cell})
	choices, _ := c.town.DialogueChoices(c.scope, player, to)
	return slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Words == words })
}

// A warm person can console someone whose embarrassment shows: it eases a
// step, and the one consoled warms to them. Without warmth, or with nothing
// showing, the line isn't there.
func TestConsoling(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = traitMiddle })
	withTraits(b, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 2, 30 })
	if offered(c, guest, b.consoleWords()) {
		t.Fatal("someone of middling warmth was offered it")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 8 })
	if !offered(c, guest, b.consoleWords()) {
		t.Fatal("a warm player wasn't offered it")
	}
	r := say(t, c, "console", guest, ConsoleLine)
	g := c.town.Entities[guest]
	if r.Status != "accepted" || !strings.Contains(r.Message, b.consoleReply()) || g.Embarrassed != 1 || g.Affection[player] < 1 {
		t.Fatal(r, g.Embarrassed, g.Affection)
	}
	withTraits(c.town, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 0, 0 })
	if offered(c, guest, b.consoleWords()) {
		t.Fatal("offered with nothing to console")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// At the bakery table, a warm resident consoles the other when their feeling shows.
func TestATableConsoles(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, clerk, func(e *SpatialEntity) { e.Warm, e.Irritated = 8, 0 })
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm, e.Embarrassed, e.EmbarrassedFade, e.Irritated = 5, 2, 30, 0 })
	moveTo(b, clerk, Placement{Cell: b.Entities[guest].Placement.Cell})
	effect := b.tableTalk(Event{ActorID: player, Tick: 100})
	if effect.entityID != clerk || effect.payload.Target != guest || !effect.payload.Dialogue.Consoled || effect.payload.Dialogue.Words != b.consoleWords() {
		t.Fatal("the warm clerk didn't console the guest", effect)
	}
}

// Someone curious can draw a person out: asked what else they've noticed,
// they tell the next thing after the one they'd tell first.
func TestDrawingSomeoneOut(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	if offered(c, guest, b.moreNewsWords()) {
		t.Fatal("a player of middling curiosity was offered it")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Curious = 8 })
	if !offered(c, guest, b.moreNewsWords()) {
		t.Fatal("a curious player wasn't offered it")
	}
	if r := say(t, c, "nothing", guest, MoreNewsLine); !strings.Contains(r.Message, "Nothing else comes to mind.") && !strings.Contains(r.Message, "I saw") {
		t.Fatal(r)
	}
	// The guest watches the porter sit down twice: news is of others, not of
	// what the asker did themselves (talk_pause.go).
	streetWorker := b.firstStreetWorker()
	for i, request := range []string{"sit-1", "sit-2"} {
		moveTo(c.town, streetWorker, Placement{Cell: c.town.Entities[guest].Placement.Cell})
		withTraits(c.town, streetWorker, func(e *SpatialEntity) { e.Seated, e.Fatigue = false, 0 })
		if r := c.Submit(streetWorker, spatialProposal(c, request, ActionRest, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r)
		}
		for minute := range 20 { // Until the rest is over.
			c.Submit(streetWorker, spatialProposal(c, request+"-wait-"+string(rune('a'+minute)), ActionWait, ActionArgs{}))
		}
		b = c.town
	}
	// Asked, and then drawn out, the guest tells the first thing and then the next.
	view, _ := c.town.Observe(c.scope, guest)
	first := c.town.answer(player, view, DialogueChoice{Line: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}, Words: b.newsQuestionWords()}).ReplySource
	more := c.town.answer(player, view, DialogueChoice{Line: MoreNewsLine, Words: b.moreNewsWords()}).ReplySource
	if first == 0 || more == 0 || first == more {
		t.Fatal("drawn out, the guest told the same thing", first, more)
	}
}

// Someone prickly speaks plainly, and a careful listener trusts them for it.
func TestSpeakingPlainly(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	if got := b.plainly(player, "I saw the porter sit down."); got != "I saw the porter sit down." {
		t.Fatal("a player of middling warmth spoke plainly:", got)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 2 })
	if got := b.plainly(player, "I saw the porter sit down."); got != "To be plain with you, I saw the porter sit down." {
		t.Fatal(got)
	}
	share := Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: guest, Dialogue: Exchange{Statement: SpeechLine{Intent: "share"}}}}
	withTraits(b, guest, func(e *SpatialEntity) { e.Careful = 5 })
	b.plainTrust(share)
	if b.Entities[guest].Trust[player] != 0 {
		t.Fatal("a listener of middling care trusted them for it")
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Careful = 8 })
	b.plainTrust(share)
	if b.Entities[guest].Trust[player] != 1 {
		t.Fatal("a careful listener didn't trust a plain speaker", b.Entities[guest].Trust)
	}
}

// An introvert can keep it short, and it costs the listener nothing.
func TestKeepingItShort(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	if offered(c, guest, b.shortWords()) {
		t.Fatal("a player of middling outgoingness was offered it")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Outgoing = 2 })
	if !offered(c, guest, b.shortWords()) {
		t.Fatal("an introverted player wasn't offered it")
	}
	before := b.Entities[guest].SocialWear
	if r := say(t, c, "short", guest, ShortLine); r.Status != "accepted" || !strings.Contains(r.Message, b.shortReply()) {
		t.Fatal(r)
	}
	if c.town.Entities[guest].SocialWear > before {
		t.Fatal("keeping it short wore on the listener")
	}
	say(t, c, "hello", guest, SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"})
	if c.town.Entities[guest].SocialWear <= before {
		t.Fatal("this check needs an ordinary line to wear on the listener")
	}
}

// Towns from before it have none of these.
func TestWaysOnlyInNewTowns(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	withTraits(c.town, player, func(e *SpatialEntity) { e.Warm, e.Curious, e.Outgoing = 8, 8, 2 })
	withTraits(c.town, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 2, 3 })
	for _, words := range []string{c.town.consoleWords(), c.town.moreNewsWords(), c.town.shortWords()} {
		if offered(c, guest, words) {
			t.Fatal("an older town offered", words)
		}
	}
	if got := c.town.plainly(player, "I saw it."); got != "I saw it." {
		t.Fatal(got)
	}
}
