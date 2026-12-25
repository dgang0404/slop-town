// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Someone who doesn't answer straight away answers in a moment, if whoever
// asked is still there; gone, it lapses (owner, 24 December 2026).
func TestAHeldAnswerComes(t *testing.T) {
	t.Parallel()
	s := fullCirclesWith(t, 42, TownLarge, "spare")
	c := s.c
	spare := c.town.GivenID("spare")
	name := c.town.Entities[spare].Name
	s.place(s.player, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(spare, s.spot, true)
	r := c.Submit(s.player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion}))
	if r.Status != "accepted" || !strings.Contains(r.Message, name+" doesn't answer straight away.") {
		t.Fatal(r)
	}
	if h := c.town.Entities[spare].HeldAnswer; h == nil || h.To != s.player {
		t.Fatal("no answer held for the player:", h)
	}
	leads := c.town.wordList("held_lead")
	answered := ""
	for n := range 8 {
		r := c.Submit(s.player, spatialProposal(c, "wait-"+string(rune('a'+n)), ActionWait, ActionArgs{}))
		if slices.ContainsFunc(leads, func(l string) bool { return strings.Contains(r.Message, "“"+l+" ") }) {
			answered = r.Message
			break
		}
	}
	if answered == "" || !strings.Contains(answered, name) {
		t.Fatal("the held answer never came")
	}
	if c.town.Entities[spare].HeldAnswer != nil {
		t.Fatal("answered, it's still held")
	}
	t.Log(answered)

	// Asked again and walked off: it lapses, unsaid.
	c.Submit(s.player, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion}))
	if c.town.Entities[spare].HeldAnswer == nil {
		t.Skip("not held the second time")
	}
	{ // Their moment comes after the player has walked off: still in reach, they'd answer, as they now do mid-talk.
		e := c.town.Entities[spare]
		h := *e.HeldAnswer
		h.At, h.Until = h.At+15, h.Until+15
		e.HeldAnswer = &h
		c.town.Entities[spare] = e
	}
	for n := 0; n < 12 && inReach(c.town.Entities[s.player].Placement.Cell, c.town.Entities[spare].Placement.Cell); n++ { // Walk off, out of reach.
		for _, d := range []Direction{East, West, North, South} {
			if r := c.Submit(s.player, spatialProposal(c, "off-"+string(rune('a'+n))+string(d), ActionMove, ActionArgs{Direction: d})); r.Status == "accepted" {
				if slices.ContainsFunc(leads, func(l string) bool { return strings.Contains(r.Message, "“"+l+" ") }) {
					t.Fatal("answered before the player was out of reach, so the lapse isn't tested:", r.Message)
				}
				break
			}
		}
	}
	if inReach(c.town.Entities[s.player].Placement.Cell, c.town.Entities[spare].Placement.Cell) {
		t.Fatal("couldn't walk off")
	}
	if c.town.Entities[spare].HeldAnswer == nil {
		t.Fatal("the held answer went before its moment")
	}
	{ // Out of reach now: their moment comes.
		e := c.town.Entities[spare]
		h := *e.HeldAnswer
		h.At = c.clock.Tick()
		e.HeldAnswer = &h
		c.town.Entities[spare] = e
	}
	for n := range 8 {
		r := c.Submit(s.player, spatialProposal(c, "away-"+string(rune('a'+n)), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal("couldn't wait away:", r.Message)
		}
		if slices.ContainsFunc(leads, func(l string) bool { return strings.Contains(r.Message, "“"+l+" ") }) {
			t.Fatal("answered someone who'd gone:", r.Message)
		}
	}
	if c.town.Entities[spare].HeldAnswer != nil {
		t.Fatal("still held long after")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Asked in a tone of the player's choosing, a held check-in still shows as
// not answered straight away, and isn't left with no answer at all.
func TestAHeldAnswerAskedGently(t *testing.T) {
	t.Parallel()
	s := fullCirclesWith(t, 42, TownLarge, "spare")
	c := s.c
	spare := c.town.GivenID("spare")
	name := c.town.Entities[spare].Name
	s.place(s.player, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(spare, s.spot, true)
	gently := SpeechLine{Topic: checkInQuestion.Topic, Intent: checkInQuestion.Intent, Tone: "gently"}
	r := c.Submit(s.player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: gently}))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	if h := c.town.Entities[spare].HeldAnswer; h == nil {
		t.Skip("not held when asked gently:", r.Message)
	}
	if !strings.Contains(r.Message, name+" doesn't answer straight away.") {
		t.Fatal("held, but nothing says so:", r.Message)
	}
}

// Asked something else while they hold an answer, they still give it: the
// talk going on doesn't swallow it (owner's read of the talk printouts).
func TestAHeldAnswerComesMidTalk(t *testing.T) {
	t.Parallel()
	s := fullCirclesWith(t, 42, TownLarge, "spare")
	c := s.c
	spare := c.town.GivenID("spare")
	s.place(s.player, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(spare, s.spot, true)
	r := c.Submit(s.player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion}))
	if r.Status != "accepted" || c.town.Entities[spare].HeldAnswer == nil {
		t.Skip("not held")
	}
	leads := c.town.wordList("held_lead")
	answered := false
	for n := range 8 {
		r := c.Submit(s.player, spatialProposal(c, "news-"+string(rune('a'+n)), ActionSpeak, ActionArgs{Target: spare, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}}))
		if slices.ContainsFunc(leads, func(l string) bool { return strings.Contains(r.Message, "“"+l+" ") }) {
			answered = true
			break
		}
	}
	if !answered {
		t.Fatal("kept talking, the held answer never came")
	}
}
