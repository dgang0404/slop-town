// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"

// say has the player, beside them, say a line to someone.
func say(t *testing.T, c *Coordinator, request, to string, line SpeechLine) Result {
	t.Helper()
	moveTo(c.bakery, player, Placement{Cell: c.bakery.Entities[to].Placement.Cell})
	return c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: to, Speech: line}))
}

// offered reports whether the player is offered these words with someone.
func offered(c *Coordinator, to, words string) bool {
	moveTo(c.bakery, player, Placement{Cell: c.bakery.Entities[to].Placement.Cell})
	choices, _ := c.bakery.DialogueChoices(c.scope, player, to)
	return slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Words == words })
}

// A warm person can console someone whose embarrassment shows: it eases a
// step, and the one consoled warms to them. Without warmth, or with nothing
// showing, the line isn't there.
func TestConsoling(t *testing.T) {
	c := townWith(t, 1, TownTown, 0, -1, nil)
	withTraits(c.bakery, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 2, 30 })
	if offered(c, guest, consoleWords) {
		t.Fatal("someone of middling warmth was offered it")
	}
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Warm = 8 })
	if !offered(c, guest, consoleWords) {
		t.Fatal("a warm player wasn't offered it")
	}
	r := say(t, c, "console", guest, ConsoleLine)
	g := c.bakery.Entities[guest]
	if r.Status != "accepted" || !strings.Contains(r.Message, consoleReply) || g.Embarrassed != 1 || g.Affection[player] < 1 {
		t.Fatal(r, g.Embarrassed, g.Affection)
	}
	withTraits(c.bakery, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 0, 0 })
	if offered(c, guest, consoleWords) {
		t.Fatal("offered with nothing to console")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal(c.bakery.Validate())
	}
}

// At the bakery table, a warm resident consoles the other when their feeling shows.
func TestATableConsoles(t *testing.T) {
	b := townWith(t, 1, TownTown, 0, -1, nil).bakery
	withTraits(b, clerk, func(e *SpatialEntity) { e.Warm, e.Irritated = 8, 0 })
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm, e.Embarrassed, e.EmbarrassedFade, e.Irritated = 5, 2, 30, 0 })
	moveTo(b, clerk, Placement{Cell: b.Entities[guest].Placement.Cell})
	effect := b.tableTalk(Event{ActorID: player, Tick: 100})
	if effect.entityID != clerk || effect.payload.Target != guest || !effect.payload.Dialogue.Consoled || effect.payload.Dialogue.Words != consoleWords {
		t.Fatal("the warm clerk didn't console the guest", effect)
	}
}

// Someone curious can draw a person out: asked what else they've noticed,
// they tell the next thing after the one they'd tell first.
func TestDrawingSomeoneOut(t *testing.T) {
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.bakery
	if offered(c, guest, moreNewsWords) {
		t.Fatal("a player of middling curiosity was offered it")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Curious = 8 })
	if !offered(c, guest, moreNewsWords) {
		t.Fatal("a curious player wasn't offered it")
	}
	if r := say(t, c, "nothing", guest, MoreNewsLine); !strings.Contains(r.Message, "Nothing else comes to mind.") && !strings.Contains(r.Message, "I saw") {
		t.Fatal(r)
	}
	// The guest watches the player sit down twice.
	for i, request := range []string{"sit-1", "sit-2"} {
		moveTo(b, player, Placement{Cell: b.Entities[guest].Placement.Cell})
		withTraits(c.bakery, player, func(e *SpatialEntity) { e.Seated = false })
		if r := c.Submit(player, spatialProposal(c, request, ActionRest, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r)
		}
		for minute := range 20 { // Until the rest is over.
			c.Submit(player, spatialProposal(c, request+"-wait-"+string(rune('a'+minute)), ActionWait, ActionArgs{}))
		}
		b = c.bakery
	}
	var news []NotebookEntry
	for _, e := range b.Notebooks[guest] {
		if e.Reported == 0 && !e.rumorNote() && !e.Aside && !e.Joined && !e.Bridged && !e.Fragment && !e.Murmur && e.Action != ActionListen && e.isObservation() {
			news = append(news, e)
		}
	}
	if len(news) < 2 {
		t.Fatal("the guest didn't see the player sit down twice", b.Notebooks[guest])
	}
	say(t, c, "first", guest, SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"})
	history := c.History()
	first := history[len(history)-1].Payload.Dialogue.ReplySource
	say(t, c, "more", guest, MoreNewsLine)
	history = c.History()
	more := history[len(history)-1].Payload.Dialogue.ReplySource
	if first == 0 || more == 0 || first == more {
		t.Fatal("drawn out, the guest told the same thing", first, more)
	}
}

// Someone prickly speaks plainly, and a careful listener trusts them for it.
func TestSpeakingPlainly(t *testing.T) {
	b := townWith(t, 1, TownTown, 0, -1, nil).bakery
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
	c := townWith(t, 1, TownTown, 0, -1, nil)
	if offered(c, guest, shortWords) {
		t.Fatal("a player of middling outgoingness was offered it")
	}
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Outgoing = 2 })
	if !offered(c, guest, shortWords) {
		t.Fatal("an introverted player wasn't offered it")
	}
	before := c.bakery.Entities[guest].SocialWear
	if r := say(t, c, "short", guest, ShortLine); r.Status != "accepted" || !strings.Contains(r.Message, shortReply) {
		t.Fatal(r)
	}
	if c.bakery.Entities[guest].SocialWear > before {
		t.Fatal("keeping it short wore on the listener")
	}
	say(t, c, "hello", guest, SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"})
	if c.bakery.Entities[guest].SocialWear <= before {
		t.Fatal("this check needs an ordinary line to wear on the listener")
	}
}

// Towns from before it have none of these.
func TestWaysOnlyInNewTowns(t *testing.T) {
	c := feelingsTown(t, 42)
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Warm, e.Curious, e.Outgoing = 8, 8, 2 })
	withTraits(c.bakery, guest, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 2, 3 })
	for _, words := range []string{consoleWords, moreNewsWords, shortWords} {
		if offered(c, guest, words) {
			t.Fatal("an older town offered", words)
		}
	}
	if got := c.bakery.plainly(player, "I saw it."); got != "I saw it." {
		t.Fatal(got)
	}
}
