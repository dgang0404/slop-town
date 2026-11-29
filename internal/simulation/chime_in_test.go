// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A confident person at the table answers when the person asked has nothing to say.
func TestConfidentNeighborAnswersFirst(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := secondTableTown(t, true)
	if c.bakery.ContentVersion != groupFeelingsVersion {
		t.Fatal(c.bakery.ContentVersion)
	}
	// This test covers the threshold rule of version 36.
	c.bakery.ContentVersion = chimeInVersion
	for i, d := range []Direction{South, South} {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	var share DialogueChoice
	for share.Words == "" && c.clock.Tick() < 24 {
		choices, err := c.DialogueChoices(player, clerk)
		if err != nil {
			t.Fatal(err)
		}
		for _, choice := range choices {
			if choice.Line.Intent == "share" {
				share = choice
				break
			}
		}
		if share.Words == "" {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
		}
	}
	if share.Words == "" {
		t.Fatal("nothing to tell the clerk")
	}
	if r := c.Submit(player, spatialProposal(c, "tell-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: share.Line})); r.Status != "accepted" {
		t.Fatal(r)
	}
	hearsay := tableQuestions[2].Line
	askGuest := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: guest, Speech: hearsay}))
	}
	told := strings.TrimSuffix(strings.Replace(share.Words, "I saw", "you saw", 1), ".")
	// The clerk (confidence 7) knows and the guest does not, so the clerk answers first.
	r := askGuest("ask-guest")
	if r.Status != "accepted" || !strings.Contains(r.Message, "You ask the guest, “What have you heard from other people?”\nThe clerk answers first, “You told me "+told) {
		t.Fatal(r)
	}
	last := c.History()[len(c.History())-1]
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.AskedFor == guest {
			last = e
		}
	}
	if last.ActorID != player || last.Payload.Target != clerk || last.Payload.Dialogue.AskedFor != guest {
		t.Fatal(last)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, page := range pages {
		found = found || (page.Conversation.AskedFor == "guest" && page.Conversation.With == "clerk")
	}
	if !found {
		t.Fatal("the journal lost who answered first")
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	// A clerk below the confident level lets the guest answer for themselves.
	modest := c.bakery.Entities[clerk]
	modest.Confidence = confidentLevel - 1
	c.bakery.Entities[clerk] = modest
	if r := askGuest("modest-clerk"); r.Status != "accepted" || !strings.Contains(r.Message, "The guest replies, “"+c.bakery.noMemoryReply("hearsay")+"”") {
		t.Fatal(r)
	}
	// Asking the clerk directly is unchanged.
	modest.Confidence = confidentLevel
	c.bakery.Entities[clerk] = modest
	if r := c.Submit(player, spatialProposal(c, "ask-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: hearsay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The clerk replies, “You told me "+told) || strings.Contains(r.Message, "answers first") {
		t.Fatal(r)
	}
	// A version 35 town keeps people answering for themselves.
	c.bakery.ContentVersion = confidenceVersion
	if r := askGuest("before-chime-in"); r.Status != "accepted" || strings.Contains(r.Message, "answers first") {
		t.Fatal(r)
	}
}
