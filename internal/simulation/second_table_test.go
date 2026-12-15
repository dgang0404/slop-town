// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

const tableHeard = "I heard the guest speak from the other table."

func secondTableTown(t *testing.T, table bool) *Coordinator {
	t.Helper()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, SecondTable: table, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSecondTableIsGeneratedAroundTheCorner(t *testing.T) {
	t.Parallel()
	c := secondTableTown(t, true)
	b := c.town
	guest, clerk := b.Entities["town/guest"], b.Entities["town/clerk"]
	at := guest.Placement.Cell
	if b.ContentVersion != latestTableVersion || guest.Kind != Actor || clerk.Kind != Actor || !guest.Seated || !clerk.Seated ||
		clerk.Placement != guest.Placement || b.Cells[at.Y][at.X].SpaceID != b.StreetID {
		t.Fatal(guest, clerk, b.ContentVersion)
	}
	// The baker at the inside station cannot see the table, even with the door open.
	door := b.Entities["town/door"]
	door.Open = true
	b.Entities["town/door"] = door
	baker := b.Entities["town/baker"]
	baker.Placement.Cell = door.Placement.Cell
	baker.Placement.Cell.X++
	b.Entities["town/baker"] = baker
	if view, err := b.Observe(c.scope, "town/baker"); err != nil || view.hasTarget("town/guest") || view.hasTarget("town/clerk") {
		t.Fatal(view.Targets, err)
	}
	if _, err := (TownSetup{PreviousPracticeStaff: true, SecondTable: true, Generated: true}).NewCoordinator(Scope{"town", "main"}, 42); err == nil {
		t.Fatal("the second table joined a furnished bakery")
	}
	if plain := secondTableTown(t, false); plain.town.ContentVersion != groupConversationVersion || plain.town.Entities["town/guest"].Kind != "" {
		t.Fatal("an ordinary practice town changed")
	}
	if b.InteriorID != "town/workplace-1" || b.InteriorKind == "" || b.SupplyHolder != "town/object-1" {
		t.Fatal("second-table practice should use the catalog starting room", b.InteriorID, b.InteriorKind, b.SupplyHolder)
	}
}

// Both circles speak during the same turn. What each person keeps depends on where they are.
func TestSecondTableTalksDuringTheCheckIn(t *testing.T) {
	t.Parallel()
	const player, baker, porter = "town/player", "town/baker", "town/porter"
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
		if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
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
	for _, e := range between.town.Notebooks[player] {
		if e.Overheard && e.Subject == baker {
			checkIns++
			for _, a := range between.town.Notebooks[player] {
				if a.Aside && a.Tick == e.Tick {
					both++
				}
			}
		}
		if e.Aside {
			asides++
			// Either person may open the table's talk (version 38).
			pair := (e.Subject == "town/guest" && e.Target == "town/clerk") || (e.Subject == "town/clerk" && e.Target == "town/guest")
			if e.Missed || e.Yielded || !pair {
				t.Fatal("a scheduled table neither overlaps nor yields", e)
			}
		}
	}
	if checkIns == 0 || asides < 2 || both == 0 {
		t.Fatal(checkIns, asides, both, between.town.Notebooks[player])
	}
	// From around the corner the workers still catch only a fragment. Walking closer, they can hear who spoke.
	if text := speech(between, baker); !strings.Contains(text, "I heard “after closing.” I don't know who spoke.") {
		t.Fatal(text)
	}
	for _, id := range []string{baker, porter} {
		var fragment bool
		for _, e := range between.town.Notebooks[id] {
			fragment = fragment || e.Fragment
		}
		if !fragment {
			t.Fatal(id, between.town.Notebooks[id])
		}
	}
	// From the starting square the table is in view but out of earshot.
	away := run(true)
	for _, e := range away.town.Notebooks[player] {
		if e.Aside || e.Fragment || e.Murmur {
			t.Fatal("heard the table from out of earshot", e)
		}
	}
	// The extra table leaves the workers' routine alone.
	plain := run(false, South)
	for _, id := range []string{baker, porter} {
		if plain.town.Entities[id].Placement != between.town.Entities[id].Placement {
			t.Fatal(id, plain.town.Entities[id].Placement, between.town.Entities[id].Placement)
		}
	}
	var plainCheckIns int
	for _, e := range plain.town.Notebooks[player] {
		if e.Overheard && e.Subject == baker {
			plainCheckIns++
		}
	}
	if plainCheckIns != checkIns {
		t.Fatal(plainCheckIns, checkIns)
	}
}

func TestSecondTableSaveNeedsItsPeople(t *testing.T) {
	t.Parallel()
	c := secondTableTown(t, true)
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	bold := c.town.Entities["town/guest"]
	bold.Outgoing = maxOutgoing
	c.town.Entities["town/guest"] = bold
	if data, err = c.town.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err == nil {
		t.Fatal("restored an outgoing level that the seed did not draw")
	}
	delete(c.town.Entities, "town/clerk")
	data, err = c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err == nil {
		t.Fatal("restored a second table without its clerk")
	}
}

// The people at the table remember their own exchange and retell it when asked.
func TestSecondTableRetellsItsOwnExchange(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := secondTableTown(t, true)
	for c.clock.Tick() < 8 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	var joined int
	for _, id := range []string{guest, clerk} {
		for _, e := range c.town.Notebooks[id] {
			if e.Joined {
				joined++
			}
		}
	}
	if joined == 0 {
		t.Fatal(c.town.Notebooks[guest], c.town.Notebooks[clerk])
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	recent := SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}
	at := c.town.Entities[guest].Placement
	me := c.town.Entities[player]
	me.Placement = at
	c.town.Entities[player] = me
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
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	// A table memory needs a version 34 town.
	c.town.ContentVersion = answerFirstVersion
	if err := c.town.validateNotebooks(c.clock.Tick()); err == nil {
		t.Fatal("accepted a table memory in an older town")
	}
}

// Sitting with the guest and the clerk makes the player part of their exchange.
func TestJoiningTheSecondTable(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := secondTableTown(t, true)
	for i, d := range []Direction{South, South, West} {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Entities[player].Placement != c.town.Entities[guest].Placement {
		t.Fatal("the player did not reach the table")
	}
	for c.clock.Tick() < 9 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	var joined bool
	for _, e := range c.town.Notebooks[player] {
		if e.Aside {
			t.Fatal("the player overheard their own table", e)
		}
		joined = joined || (e.Joined && e.Subject == guest && e.Target == clerk)
	}
	if !joined {
		t.Fatal(c.town.Notebooks[player])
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
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}
