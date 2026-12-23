// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"strings"
	"testing"
)

// Someone who saw a face can ask what's wrong; the answer comes from the
// real cause if they're willing, and the question is asked once a day
// (owner, 23 December 2026).
func TestAskingWhatsWrong(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		t.Skip("too few townsfolk the player knows")
	}
	listener, kai := others[0], others[1]
	b.now = 20 * 60
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	l := b.Entities[listener]
	l.Placement, l.Asleep, l.WakeAt, l.HeldUntil, l.PausedUntil, l.BusyUntil = street, false, 0, 0, 0, 0
	b.Entities[listener] = l
	if len(b.wrongLines(player, listener)) != 0 {
		t.Fatal("asked with no face seen")
	}
	for _, id := range wrongIDs {
		if !b.hasWordList(strings.TrimPrefix(id, wordListPrefix)) {
			t.Fatal("word list not loaded:", id)
		}
	}
	l = b.Entities[listener]
	l.Irritated, l.IrritatedFade = 2, 30
	l.Kept = append(l.Kept[:0:0], KeptMemory{Sequence: 1, Tick: b.now - 30, Kind: memoryQuarel, About: kai, Feeling: feelIrritated, Strength: 5})
	l.Warm, l.Outgoing = 10, 10
	l.Affection, l.Trust = maps.Clone(l.Affection), map[string]int{player: 8}
	if l.Affection == nil {
		l.Affection = map[string]int{}
	}
	l.Affection[player] = 10
	b.Entities[listener] = l
	b.Notebooks = maps.Clone(b.Notebooks)
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[player] = append(b.Notebooks[player][:len(b.Notebooks[player]):len(b.Notebooks[player])],
		NotebookEntry{Tick: b.now - 10, SourceSequence: 1, Subject: listener, Action: SightExpression, Expression: setJaw})
	lines := b.wrongLines(player, listener)
	if len(lines) != 1 || b.actOf(lines[0].Line).key != "ask" {
		t.Fatalf("%+v", lines)
	}
	told := 0
	for i := range 40 {
		b.now = 20*60 + int64(i)
		if got := b.wrongReply(listener, player); strings.Contains(got, b.Entities[kai].Name) {
			told++
		}
	}
	if told < 30 {
		t.Fatal("a warm, fond friend seldom told the cause", told)
	}
	// Distrusted, they keep it back.
	l = b.Entities[listener]
	l.Trust = map[string]int{player: -5}
	b.Entities[listener] = l
	if got := b.wrongReply(listener, player); strings.Contains(got, b.Entities[kai].Name) {
		t.Fatal("told someone they distrust", got)
	}
	// A smile is asked about differently.
	l.Irritated, l.IrritatedFade, l.Pleased, l.PleasedFade = 0, 0, 1, b.pleasedStepFor(listener)
	b.Entities[listener] = l
	b.now = 20 * 60
	if b.wrongAsk(player, listener) == b.wrongAsk(player, listener) && strings.Contains(b.wrongAsk(player, listener), "wrong") {
		t.Fatal("a smile asked about as if something's wrong")
	}
	// Asked once a day.
	b.noteAskedWrong(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: listener, Dialogue: Exchange{Statement: lines[0].Line}}})
	if len(b.wrongLines(player, listener)) != 0 {
		t.Fatal("asked twice in a day")
	}
	if err := validActedOn(b, player, b.Entities[player]); err != nil {
		t.Fatal(err)
	}
}

// A face now and then glances at the person behind the feeling, when they're
// close by and in sight (owner, 23 December 2026).
func TestAFaceGlancesAtItsCause(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		t.Skip("too few townsfolk the player knows")
	}
	sore, kai := others[0], others[1]
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	p := b.Entities[player]
	p.Placement = street
	b.Entities[player] = p
	for _, id := range []string{sore, kai} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.WakeAt, e.HeldUntil, e.PausedUntil, e.BusyUntil = street, false, 0, 0, 0, 0
		b.Entities[id] = e
	}
	b.now = 20 * 60
	e := b.Entities[sore]
	e.Irritated, e.IrritatedFade = 2, 30
	e.Kept = append(e.Kept[:0:0], KeptMemory{Sequence: 1, Tick: b.now - 30, Kind: memoryQuarel, About: kai, Feeling: feelIrritated, Strength: 5})
	b.Entities[sore] = e
	glanced := 0
	for hour := range 12 {
		b.now = 20*60 + int64(hour)*60
		e := b.Entities[sore]
		e.Kept[0].Tick = b.now - 30
		b.Entities[sore] = e
		face := sceneOf(t, c, player).Details[sore].Expression
		if b.sceneExpression(sore, b.Entities[sore]) == "" {
			t.Skip("this person hides irritation")
		}
		if strings.Contains(face, b.Entities[kai].Name) {
			glanced++
		}
	}
	if glanced == 0 || glanced == 12 {
		t.Fatal("the glance should come now and then", glanced)
	}
}
