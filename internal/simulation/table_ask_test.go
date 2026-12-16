// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestAskTheTableWhoeverKnowsAnswers(t *testing.T) {
	t.Parallel()
	const player, clerk = "town/player", "town/clerk"
	c := fullTownCoordinator(t, 42)
	ask := func(id string, line SpeechLine) Result {
		return c.Submit(player, spatialProposal(c, id, ActionAskTable, ActionArgs{Speech: line}))
	}
	conversation := tableQuestions[0].Line
	hearsay := tableQuestions[2].Line
	// From the start the table is out of reach.
	if choices, err := c.TableChoices(player); err != nil || choices != nil {
		t.Fatal(choices, err)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "far", ActionAskTable, ActionArgs{Speech: conversation})); r.Message != "Nobody's sitting at a table near you." {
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
	// The open questions come first; drawing in a quiet guest may follow (ways.go).
	if choices, err := c.TableChoices(player); err != nil || len(choices) < len(tableQuestions) || !slices.EqualFunc(choices[:len(tableQuestions)], tableQuestions, func(a, b DialogueChoice) bool { return a.Line == b.Line }) {
		t.Fatal(choices, err)
	}
	// The clerk a little more outgoing than the guest.
	withTraits(c.town, "town/guest", func(e *SpatialEntity) { e.Outgoing = 6 })
	withTraits(c.town, clerk, func(e *SpatialEntity) { e.Outgoing = 7 })
	// Both remember the table talk. The more outgoing one answers.
	// Whoever opened the table's talk, it's told from the clerk's side.
	if r := ask("conversation", conversation); r.Status != "accepted" ||
		!strings.Contains(r.Message, named(c.town, "You ask the table, “Have you had a chance to talk with anyone lately?”\nThe clerk replies, “The guest asked me whether we should come back after closing.”")) &&
			!strings.Contains(r.Message, named(c.town, "You ask the table, “Have you had a chance to talk with anyone lately?”\nThe clerk replies, “I asked the guest whether we should come back after closing.”")) {
		t.Fatal(r)
	}
	// Nobody has been told anything yet, so the more outgoing one says so.
	if r := ask("nobody-knows", hearsay); r.Status != "accepted" || !strings.Contains(r.Message, named(c.town, "The clerk replies, “")+c.town.noMemoryReply("hearsay")+"”") {
		t.Fatal(r)
	}
	// Tell the clerk something firsthand. Now only the clerk knows.
	porterSitsBy(t, c)
	var share DialogueChoice
	for share.Words == "" && c.clock.Tick() < 30 {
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
		t.Fatal(named(c.town, "nothing to tell the clerk"))
	}
	if r := c.Submit(player, spatialProposal(c, "tell-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: share.Line})); r.Status != "accepted" {
		t.Fatal(r)
	}
	r := ask("clerk-knows", hearsay)
	told := strings.TrimSuffix(strings.Replace(share.Words, "I saw", "you saw", 1), ".")
	if r.Status != "accepted" || !strings.Contains(r.Message, named(c.town, "The clerk replies, “You told me ")+told) {
		t.Fatal(r, told)
	}
	// An introverted clerk who alone knows lets the guest answer for the table, but
	// still tells the story when asked by name.
	introvert := c.town.Entities[clerk]
	introvert.Outgoing = introvertedLevel
	c.town.Entities[clerk] = introvert
	if r := ask("introvert-clerk", hearsay); r.Status != "accepted" || !strings.Contains(r.Message, named(c.town, "The guest replies, “")+c.town.noMemoryReply("hearsay")+"”") {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "ask-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: hearsay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, named(c.town, "The clerk replies, “You told me ")+told) {
		t.Fatal(r)
	}
	// When both know, a introvert guest lets the outgoing clerk speak, and a introvert clerk lets the guest.
	if r := ask("introvert-clerk-both", conversation); r.Status != "accepted" || !strings.Contains(r.Message, named(c.town, "The guest replies,")) {
		t.Fatal(r)
	}
	introvert.Outgoing = 7
	c.town.Entities[clerk] = introvert
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	last := pages[len(pages)-1].Conversation
	if !last.ToTable || last.With != c.town.Entities["town/guest"].Name {
		t.Fatal(last)
	}
	// Only the open questions can go to the table.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "greeting", ActionAskTable, ActionArgs{Speech: SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}})); r.Status != "rejected" {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}
