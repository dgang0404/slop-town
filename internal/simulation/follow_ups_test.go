// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A question the listener couldn't answer stays with the asker: on a later
// day, asked again, it's worded as a question come back to; the listener,
// having learned something since, comes back with it unasked, it passes on
// as hearsay and the question is settled. Past either one's pace it fades.
func TestFollowUps(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		t.Skip("too few townsfolk")
	}
	listener, kai := others[0], others[1]
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[listener] = nil
	b.now = 100
	asked := Exchange{Statement: SpeechLine{Intent: AskAboutIntent, Topic: kai}}
	asked.Reply, asked.ReplySource = b.answerAbout(listener, player, kai)
	if asked.ReplySource != 0 || !strings.Contains(asked.Reply, "know") {
		t.Fatal("knowing nothing, they told:", asked.Reply)
	}
	p := b.Entities[player]
	b.keepFollowUp(&p, player, listener, kai, asked)
	b.Entities[player] = p
	if fs := b.Entities[player].FollowUps; len(fs) != 1 || fs[0].Kind != followUnknown || fs[0].With != listener {
		t.Fatalf("%+v", fs)
	}
	if b.followUp(player, listener, kai) != nil {
		t.Fatal("a question asked today is already one to come back to")
	}

	// The next day: asked again, in other words.
	day := b.now
	for townDay(day) == townDay(b.now) {
		day++
	}
	b.now = day + 60
	mine := []NotebookEntry{{Tick: 1, SourceSequence: 1, Subject: kai, Action: SightFace}}
	asks := b.askAboutLines(mine, player, listener)
	if len(asks) != 1 || strings.Contains(asks[0].Words, "What do you know") || !strings.Contains(asks[0].Words, b.Entities[kai].Name) {
		t.Fatalf("%+v", asks)
	}

	// They've seen something of Kai since, and come back with it.
	b.Notebooks[listener] = []NotebookEntry{{Tick: b.now - 5, SourceSequence: 9, Subject: kai, Action: SightExpression, Expression: "winking"}}
	here := b.Entities[player].Placement
	putAt(c, listener, here, false)
	l := b.Entities[listener]
	l.Outgoing, l.HeldUntil, l.PausedUntil, l.Asleep = 10, 0, 0, false
	b.Entities[listener] = l
	var back spatialEffect
	for tick := b.now; tick < b.now+3*24*60 && back.kind == ""; tick += 60 {
		if townDay(tick)-townDay(100) > int64(min(b.numberOf(player, followUpDays), b.numberOf(listener, followUpDays))) {
			break
		}
		b.now = tick
		back = b.followBackTurn(listener, tick, spatialEffect{})
	}
	if back.kind == "" {
		t.Fatal("never came back with it")
	}
	x := back.payload.Dialogue
	if back.payload.Target != player || x.SpeakerSource == 0 || !strings.Contains(x.Words, b.Entities[kai].Name) {
		t.Fatalf("%+v", x)
	}
	b.settleFollowUps(Event{Kind: "actors_conversed", ActorID: listener, Payload: back.payload})
	if fs := b.Entities[player].FollowUps; len(fs) != 0 {
		t.Fatalf("told, the question is still kept: %+v", fs)
	}

	// Asked again and kept back again, it ends badly: no longer kept.
	p = b.Entities[player]
	p.FollowUps = []FollowUp{{With: listener, About: kai, Kind: followKept, Since: 100}}
	b.Entities[player] = p
	b.now = day + 60
	if b.followUp(player, listener, kai) == nil {
		t.Fatal("no question to come back to")
	}
	p = b.Entities[player]
	b.keepFollowUp(&p, player, listener, kai, Exchange{Statement: asked.Statement, Reply: "I'd rather not say."})
	if len(p.FollowUps) != 0 {
		t.Fatalf("kept back twice, still kept: %+v", p.FollowUps)
	}

	// Long past, it fades.
	p.FollowUps = []FollowUp{{With: listener, About: kai, Kind: followUnknown, Since: 100}}
	b.Entities[player] = p
	b.now = 100 + 10*24*60
	if b.followUp(player, listener, kai) != nil {
		t.Fatal("ten days on, still in mind")
	}
}

// A meeting missed: the one who waited keeps it in mind; on a later day a
// townsperson brings it up to the one who didn't come, and the player can
// ask; said, it's settled.
func TestAMissedMeetingComesUp(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var other string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("no townsfolk")
	}
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range []string{player, other} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = street, false, 0, 0, 0
		b.Entities[id] = e
	}
	b.now = 20 * 60 // Evenings, off shift.
	b.keepMissed(player, other, b.now)
	b.keepMissed(other, player, b.now)
	if len(b.missedLines(player, other)) != 0 {
		t.Fatal("brought up the same day")
	}
	b.now += 24 * 60
	lines := b.missedLines(player, other)
	if len(lines) != 1 || b.actOf(lines[0].Line).key != "ask" || strings.Contains(lines[0].Words, "{") {
		t.Fatalf("%+v", lines)
	}
	if b.followUp(player, other, other) != nil {
		t.Fatal("a missed meeting worded as a question about someone")
	}
	said := b.missedTurn(other, b.now, spatialEffect{})
	if said.payload.Target != player || said.payload.Dialogue.Words == "" {
		t.Fatalf("%+v", said.payload)
	}
	b.noteMissed(Event{Kind: "actors_conversed", ActorID: other, Payload: said.payload})
	b.noteMissed(Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: other, Dialogue: Exchange{Statement: lines[0].Line}}})
	if b.missedWith(other, player) || b.missedWith(player, other) {
		t.Fatal("brought up, but still in mind")
	}
}
