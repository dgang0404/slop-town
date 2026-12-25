// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Two who were on the floor for tonight's show may talk it over, and the
// answer follows how it went, once; the one who took the stage isn't asked,
// and nobody is asked anywhere else.
func TestTonightsShowIsTalkedOver(t *testing.T) {
	b := showTown(t, 5)
	grown := b.closeGrown()
	performer, other := grown[1], grown[2]
	player := b.playerID()
	if _, ok := b.showTalkChoice(player, other); ok {
		t.Fatal("asked about a show before there was one")
	}
	if !takeStage(t, b, performer) {
		t.Fatal("no stage")
	}
	if _, ok := b.showTalkChoice(player, other); ok {
		t.Fatal("asked about the show away from it")
	}
	for _, id := range []string{player, other} {
		e := b.Entities[id]
		e.Asleep, e.Placement = false, Placement{Cell: b.stagePlace().Entry}
		b.Entities[id] = e
	}
	c, ok := b.showTalkChoice(player, other)
	if !ok || c.Words == "" {
		t.Fatal("no word about tonight's show")
	}
	if _, ok := b.showTalkChoice(player, performer); ok {
		t.Fatal("the performer asked what they made of their own show")
	}
	list := "show_talk_badly"
	if b.StageWell {
		list = "show_talk_well"
	}
	x := b.showTalk(player, other, c).payload.Dialogue
	name := b.shortName(performer)
	if !slices.ContainsFunc(b.wordList(list), func(w string) bool { return fillVars(w, map[string]string{"name": name}) == x.Reply }) {
		t.Fatalf("an answer not of %s: %q", list, x.Reply)
	}
	b.noteShowTalk(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
	if _, ok := b.showTalkChoice(player, other); ok {
		t.Fatal("tonight's show talked over, and asked about again")
	}
	if _, ok := b.showTalkChoice(other, player); ok {
		t.Fatal("tonight's show talked over, and the other asked about it again")
	}
}
