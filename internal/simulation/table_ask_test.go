// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func TestAskTheTableWhoeverKnowsAnswers(t *testing.T) {
	const player, clerk = "bakery/player", "bakery/clerk"
	c := secondTableTown(t, true)
	ask := func(id string, line SpeechLine) Result {
		return c.Submit(player, spatialProposal(c, id, ActionAskTable, ActionArgs{Speech: line}))
	}
	conversation := tableQuestions[0].Line
	hearsay := tableQuestions[2].Line
	// From the start the table is out of reach.
	if choices, err := c.TableChoices(player); err != nil || choices != nil {
		t.Fatal(choices, err)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "far", ActionAskTable, ActionArgs{Speech: conversation})); r.Message != "There is no table you can talk to here." {
		t.Fatal(r)
	}
	for i, d := range []Direction{South, South} {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	for c.clock.Tick() < 8 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if choices, err := c.TableChoices(player); err != nil || len(choices) != len(tableQuestions) {
		t.Fatal(choices, err)
	}
	// Seed 42 makes the clerk a little more outgoing than the guest.
	if g, k := c.bakery.Entities["bakery/guest"].Outgoing, c.bakery.Entities[clerk].Outgoing; g != 6 || k != 7 {
		t.Fatal(g, k)
	}
	// Both remember the table talk. The more outgoing one answers.
	if r := ask("conversation", conversation); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You ask the table, “Have you had a chance to talk with anyone lately?”\nThe clerk replies, “The guest asked me whether we should come back after closing.”") {
		t.Fatal(r)
	}
	// Nobody has been told anything yet, so the more outgoing one says so.
	if r := ask("nobody-knows", hearsay); r.Status != "accepted" || !strings.Contains(r.Message, "The clerk replies, “"+c.bakery.noMemoryReply("hearsay")+"”") {
		t.Fatal(r)
	}
	// Tell the clerk something firsthand. Now only the clerk knows.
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
			c.Submit(player, spatialProposal(c, fmt.Sprint("watch-", c.clock.Tick()), ActionWait, ActionArgs{}))
		}
	}
	if share.Words == "" {
		t.Fatal("nothing to tell the clerk")
	}
	if r := c.Submit(player, spatialProposal(c, "tell-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: share.Line})); r.Status != "accepted" {
		t.Fatal(r)
	}
	r := ask("clerk-knows", hearsay)
	told := strings.TrimSuffix(strings.Replace(share.Words, "I saw", "you saw", 1), ".")
	if r.Status != "accepted" || !strings.Contains(r.Message, "The clerk replies, “You told me "+told) {
		t.Fatal(r, told)
	}
	// An introverted clerk who alone knows lets the guest answer for the table, but
	// still tells the story when asked by name.
	introvert := c.bakery.Entities[clerk]
	introvert.Outgoing = introvertedLevel
	c.bakery.Entities[clerk] = introvert
	if r := ask("introvert-clerk", hearsay); r.Status != "accepted" || !strings.Contains(r.Message, "The guest replies, “"+c.bakery.noMemoryReply("hearsay")+"”") {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "ask-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: hearsay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The clerk replies, “You told me "+told) {
		t.Fatal(r)
	}
	// When both know, a introvert guest lets the outgoing clerk speak, and a introvert clerk lets the guest.
	if r := ask("introvert-clerk-both", conversation); r.Status != "accepted" || !strings.Contains(r.Message, "The guest replies,") {
		t.Fatal(r)
	}
	introvert.Outgoing = 7
	c.bakery.Entities[clerk] = introvert
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	last := pages[len(pages)-1].Conversation
	if !last.ToTable || last.With != "guest" {
		t.Fatal(last)
	}
	// Only the open questions can go to the table.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "greeting", ActionAskTable, ActionArgs{Speech: SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}})); r.Status != "rejected" {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	// A version 34 town keeps its fixed order: the guest is asked first. Who
	// opened the table's talk depends on the town's own version, so either
	// retelling can follow.
	c.bakery.ContentVersion = secondTableVersion
	if r := ask("before-outgoing", conversation); r.Status != "accepted" || !strings.Contains(r.Message, "The guest replies, “") {
		t.Fatal(r)
	}
}

func TestNoTableInAnOrdinaryTown(t *testing.T) {
	c := secondTableTown(t, false)
	if choices, err := c.TableChoices("bakery/player"); err != nil || choices != nil {
		t.Fatal(choices, err)
	}
}
