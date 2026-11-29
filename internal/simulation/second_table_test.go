// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

const tableHeard = "I heard the guest speak from the other table."

func secondTableTown(t *testing.T, table bool) *Coordinator {
	t.Helper()
	c, err := (BakerySetup{Practice: true, SecondTable: table}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSecondTableIsGeneratedAroundTheCorner(t *testing.T) {
	c := secondTableTown(t, true)
	b := c.bakery
	guest, clerk := b.Entities["bakery/guest"], b.Entities["bakery/clerk"]
	at := guest.Placement.Cell
	if b.ContentVersion != companyShiftVersion || guest.Kind != Actor || clerk.Kind != Actor || !guest.Seated || !clerk.Seated ||
		clerk.Placement != guest.Placement || b.Cells[at.Y][at.X].SpaceID != b.StreetID {
		t.Fatal(guest, clerk, b.ContentVersion)
	}
	// The baker at the inside station cannot see the table, even with the door open.
	door := b.Entities["bakery/door"]
	door.Open = true
	b.Entities["bakery/door"] = door
	baker := b.Entities["bakery/baker"]
	baker.Placement.Cell = door.Placement.Cell
	baker.Placement.Cell.X++
	b.Entities["bakery/baker"] = baker
	if view, err := b.Observe(c.scope, "bakery/baker"); err != nil || view.hasTarget("bakery/guest") || view.hasTarget("bakery/clerk") {
		t.Fatal(view.Targets, err)
	}
	if _, err := (BakerySetup{SecondTable: true, Generated: true}).NewCoordinator(Scope{"bakery", "main"}, 42); err == nil {
		t.Fatal("the second table joined a furnished bakery")
	}
	if plain := secondTableTown(t, false); plain.bakery.ContentVersion != groupConversationVersion || plain.bakery.Entities["bakery/guest"].Kind != "" {
		t.Fatal("an ordinary practice town changed")
	}
}

// Both circles speak during the same turn. What each person keeps depends on where they are.
func TestSecondTableTalksDuringTheCheckIn(t *testing.T) {
	const player, baker, porter = "bakery/player", "bakery/baker", "bakery/porter"
	run := func(table bool, start ...Direction) *Coordinator {
		c := secondTableTown(t, table)
		for i, d := range start {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("start-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		for c.clock.Tick() < 16 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
			t.Fatal(err)
		}
		return c
	}
	speech := func(c *Coordinator, id string) string {
		pages, err := c.Journal(id)
		if err != nil {
			t.Fatal(err)
		}
		return journalSpeech(pages)
	}
	between := run(true, South)
	var checkIns, asides, both int
	for _, e := range between.bakery.Notebooks[player] {
		if e.Overheard && e.Subject == baker {
			checkIns++
			for _, a := range between.bakery.Notebooks[player] {
				if a.Aside && a.Tick == e.Tick {
					both++
				}
			}
		}
		if e.Aside {
			asides++
			// Either person may open the table's talk (version 38).
			pair := (e.Subject == "bakery/guest" && e.Target == "bakery/clerk") || (e.Subject == "bakery/clerk" && e.Target == "bakery/guest")
			if e.Missed || e.Yielded || !pair {
				t.Fatal("a scheduled table neither overlaps nor yields", e)
			}
		}
	}
	if checkIns == 0 || asides < 2 || both == 0 {
		t.Fatal(checkIns, asides, both, between.bakery.Notebooks[player])
	}
	// The workers only catch “after closing” from around the corner.
	if text := speech(between, baker); !strings.Contains(text, "I heard “after closing.” I don't know who spoke.") || strings.Contains(text, tableHeard) {
		t.Fatal(text)
	}
	for _, id := range []string{baker, porter} {
		var fragment bool
		for _, e := range between.bakery.Notebooks[id] {
			fragment = fragment || e.Fragment
			if e.Aside {
				t.Fatal(id, "followed the table from around the corner")
			}
		}
		if !fragment {
			t.Fatal(id, between.bakery.Notebooks[id])
		}
	}
	// From the starting square the table is in view but out of earshot.
	away := run(true)
	for _, e := range away.bakery.Notebooks[player] {
		if e.Aside || e.Fragment || e.Murmur {
			t.Fatal("heard the table from out of earshot", e)
		}
	}
	// The extra table leaves the workers' routine alone.
	plain := run(false, South)
	for _, id := range []string{baker, porter} {
		if plain.bakery.Entities[id].Placement != between.bakery.Entities[id].Placement {
			t.Fatal(id, plain.bakery.Entities[id].Placement, between.bakery.Entities[id].Placement)
		}
	}
	var plainCheckIns int
	for _, e := range plain.bakery.Notebooks[player] {
		if e.Overheard && e.Subject == baker {
			plainCheckIns++
		}
	}
	if plainCheckIns != checkIns {
		t.Fatal(plainCheckIns, checkIns)
	}
}

func TestSecondTableSaveNeedsItsPeople(t *testing.T) {
	c := secondTableTown(t, true)
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
		t.Fatal(err)
	}
	bold := c.bakery.Entities["bakery/guest"]
	bold.Confidence = maxConfidence
	c.bakery.Entities["bakery/guest"] = bold
	if data, err = c.bakery.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err == nil {
		t.Fatal("restored a confidence level that the seed did not draw")
	}
	delete(c.bakery.Entities, "bakery/clerk")
	data, err = c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err == nil {
		t.Fatal("restored a second table without its clerk")
	}
}

// The people at the table remember their own exchange and retell it when asked.
func TestSecondTableRetellsItsOwnExchange(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := secondTableTown(t, true)
	for c.clock.Tick() < 8 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	var joined int
	for _, id := range []string{guest, clerk} {
		for _, e := range c.bakery.Notebooks[id] {
			if e.Joined {
				joined++
			}
		}
	}
	if joined == 0 {
		t.Fatal(c.bakery.Notebooks[guest], c.bakery.Notebooks[clerk])
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	recent := SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}
	at := c.bakery.Entities[guest].Placement
	me := c.bakery.Entities[player]
	me.Placement = at
	c.bakery.Entities[player] = me
	for _, tc := range []struct{ asker, listener, words string }{
		{player, guest, "I asked the clerk whether we should come back after closing."},
		{player, clerk, "The guest asked me whether we should come back after closing."},
		{clerk, guest, "I asked you whether we should come back after closing."},
		{guest, clerk, "You asked me whether we should come back after closing."},
	} {
		r := c.Submit(tc.asker, spatialProposal(c, tc.asker+"-"+tc.listener, ActionSpeak, ActionArgs{Target: tc.listener, Speech: recent}))
		if r.Status != "accepted" || !strings.Contains(r.Message, tc.words) {
			t.Fatal(tc, r)
		}
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
		t.Fatal(err)
	}
	// A table memory needs a version 34 town.
	c.bakery.ContentVersion = answerFirstVersion
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err == nil {
		t.Fatal("accepted a table memory in an older town")
	}
}

// Sitting with the guest and the clerk makes the player part of their exchange.
func TestJoiningTheSecondTable(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := secondTableTown(t, true)
	for i, d := range []Direction{South, South, West} {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.bakery.Entities[player].Placement != c.bakery.Entities[guest].Placement {
		t.Fatal("the player did not reach the table")
	}
	for c.clock.Tick() < 9 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	var joined bool
	for _, e := range c.bakery.Notebooks[player] {
		if e.Aside {
			t.Fatal("the player overheard their own table", e)
		}
		joined = joined || (e.Joined && e.Subject == guest && e.Target == clerk)
	}
	if !joined {
		t.Fatal(c.bakery.Notebooks[player])
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if text := journalSpeech(pages); !strings.Contains(text, "At the table, the guest asked the clerk whether we should come back after closing.") || strings.Contains(text, tableHeard) {
		t.Fatal(text)
	}
	// The table is a conversation to be asked about, not news to volunteer.
	choices, err := c.DialogueChoices(player, clerk)
	if err != nil {
		t.Fatal(err)
	}
	for _, choice := range choices {
		if strings.Contains(choice.Words, "speak") || strings.Contains(choice.Words, "after closing") {
			t.Fatal(choices)
		}
	}
	recent := SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}
	if r := c.Submit(clerk, spatialProposal(c, "clerk-asks", ActionSpeak, ActionArgs{Target: player, Speech: recent})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "At the table, the guest asked you whether we should come back after closing.") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}
