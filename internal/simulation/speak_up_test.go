// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// tellClerk walks seed 42's player to the second table and tells the clerk
// something the guest does not know.
func tellClerk(t *testing.T, c *Coordinator) {
	t.Helper()
	const player, clerk = "bakery/player", "bakery/clerk"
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
}

// From version 37 outgoing level is a chance. The same seeded roll decides each
// time, so the clerk usually answers first but sometimes lets the guest speak.
func TestSpeakingUpIsASeededChance(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := secondTableTown(t, true)
	if c.bakery.ContentVersion != latestTableVersion || c.bakery.Entities[clerk].Outgoing != 7 {
		t.Fatal(c.bakery.ContentVersion, c.bakery.Entities[clerk].Outgoing)
	}
	tellClerk(t, c)
	hearsay := tableQuestions[2].Line
	outcomes := map[bool]int{}
	for i := 0; i < 12; i++ {
		tick := c.clock.Tick() + 1
		want := int(speakUpRoll(c.bakery.Seed, clerk, tick)) < c.bakery.Entities[clerk].Outgoing
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("ask-", i), ActionSpeak, ActionArgs{Target: guest, Speech: hearsay}))
		got := strings.Contains(r.Message, "The clerk answers first")
		if r.Status != "accepted" || got != want {
			t.Fatal(i, tick, want, r)
		}
		if !got && !strings.Contains(r.Message, "The guest replies, “"+c.bakery.noMemoryReply("hearsay")+"”") {
			t.Fatal(r)
		}
		outcomes[got]++
	}
	if outcomes[true] == 0 || outcomes[false] == 0 || outcomes[true] < outcomes[false] {
		t.Fatal(outcomes)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	// An introverted clerk never answers for the guest, whatever the roll.
	introvert := c.bakery.Entities[clerk]
	introvert.Outgoing = introvertedLevel
	c.bakery.Entities[clerk] = introvert
	for i := 0; i < 6; i++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("introverted-", i), ActionSpeak, ActionArgs{Target: guest, Speech: hearsay})); strings.Contains(r.Message, "answers first") {
			t.Fatal(r)
		}
	}
	// The most outgoing clerk always does.
	introvert.Outgoing = maxOutgoing
	c.bakery.Entities[clerk] = introvert
	for i := 0; i < 6; i++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("bold-", i), ActionSpeak, ActionArgs{Target: guest, Speech: hearsay})); !strings.Contains(r.Message, "answers first") {
			t.Fatal(r)
		}
	}
}

// Two towns from the same seed that take the same steps hear the same answers.
func TestSpeakingUpIsTheSameForTheSameHistory(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	run := func() []string {
		c := secondTableTown(t, true)
		tellClerk(t, c)
		var messages []string
		for i := 0; i < 8; i++ {
			messages = append(messages, c.Submit(player, spatialProposal(c, fmt.Sprint("ask-", i), ActionSpeak,
				ActionArgs{Target: guest, Speech: tableQuestions[2].Line})).Message)
		}
		return messages
	}
	if a, b := run(), run(); fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatal(a, b)
	}
}
