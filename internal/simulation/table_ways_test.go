// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func intents(choices []DialogueChoice) map[string]int {
	got := map[string]int{}
	for _, c := range choices {
		got[c.Line.Intent]++
	}
	return got
}

// The player starts in the middle of the scale, where the table offers its
// ordinary questions. Older towns keep a player without a level.
func TestThePlayerStartsMidScale(t *testing.T) {
	const player = "bakery/player"
	c := feelingsTown(t, 42)
	b := c.bakery
	if b.ContentVersion != latestTableVersion || b.Entities[player].Confidence != middleConfidence {
		t.Fatal(b.ContentVersion, b.Entities[player].Confidence)
	}
	walkTo(t, c, South, South)
	choices, err := c.TableChoices(player)
	if err != nil || len(choices) != len(tableQuestions) || intents(choices)["ask"] != 4 {
		t.Fatal(choices, err)
	}
	b = c.bakery // Each turn commits a new state.
	// Among the two strangers at the table, the player is at 4: the middle.
	if got := b.readinessIn(player, append(b.tableMembers(mustObserve(t, b, player)), player)); got != middleConfidence-1 {
		t.Fatal(got)
	}
	me := b.Entities[player]
	me.Confidence = middleConfidence + 1
	b.Entities[player] = me
	if restores(t, b, c) {
		t.Fatal("restored a player who did not start mid-scale")
	}
	plain := secondTableTown(t, false)
	if plain.bakery.Entities[player].Confidence != 0 {
		t.Fatal("an ordinary town gave the player a level")
	}
}

func mustObserve(t *testing.T, b *Bakery, id string) Observation {
	t.Helper()
	view, err := b.Observe(Scope{"bakery", "main"}, id)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// An introverted moment trades asking a table of strangers for a quiet word
// with one person, who answers just the player. Nobody else answers first and
// there is no silence to be embarrassed by.
func TestAnIntrovertedMomentAsksQuietly(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := feelingsTown(t, 1)
	walkTo(t, c, South, South)
	sounds := tableQuestions[3].Line
	if r := c.Submit(player, spatialProposal(c, "ask", ActionAskTable, ActionArgs{Speech: sounds})); !strings.Contains(r.Message, "Nobody at the table answers.") {
		t.Fatal(r)
	}
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	if got := intents(choices); got["ask"] != 0 || got[askQuietlyIntent] != 8 {
		t.Fatal(got)
	}
	quiet := choices[7]
	if quiet.Line.To != clerk || quiet.Words != "Quietly ask the clerk: “What sounds have you heard lately?”" {
		t.Fatal(quiet)
	}
	r := c.Submit(player, spatialProposal(c, "quiet", ActionAskTable, ActionArgs{Speech: quiet.Line}))
	if r.Status != "accepted" || r.Message != "You quietly ask the clerk, “What sounds have you heard lately?”\nThe clerk answers quietly, “Nothing comes to mind.”" {
		t.Fatal(r)
	}
	if me := c.bakery.Entities[player]; me.Embarrassed != 1 {
		t.Fatal("a quiet answer changed the embarrassment", me.Embarrassed)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if last := pages[len(pages)-1].Conversation; !last.Quietly || last.With != "clerk" || last.Reply != "Nothing comes to mind." {
		t.Fatal(last)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	// A line for someone not at the table, or an outgoing line, is refused.
	stray := quiet.Line
	stray.To = "bakery/baker"
	draw := quiet.Line
	draw.Intent = drawInIntent
	for _, line := range []SpeechLine{stray, draw} {
		if r := submitUnchanged(t, c, player, spatialProposal(c, "bad", ActionAskTable, ActionArgs{Speech: line})); r.Code != "line_unavailable" {
			t.Fatal(line, r)
		}
	}
	// Introverted among people they know, the player keeps the whole-table questions too.
	for _, who := range []string{guest, clerk} {
		c.bakery.Notebooks[player] = append(c.bakery.Notebooks[player], NotebookEntry{Action: ActionIntroduce, Subject: who, Target: player})
	}
	me := c.bakery.Entities[player]
	me.Embarrassed, me.EmbarrassedFade = 3, 30
	c.bakery.Entities[player] = me
	if got := intents(c.bakery.tableWays(player, c.bakery.tableMembers(mustObserve(t, c.bakery, player)))); got["ask"] != 4 || got[askQuietlyIntent] != 8 {
		t.Fatal(got)
	}
}

// An outgoing moment keeps the whole-table questions and adds drawing the
// quietest person in by name. They answer for themselves and are pleased to
// be included.
func TestAnOutgoingMomentDrawsSomeoneIn(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c := feelingsTown(t, 42)
	walkTo(t, c, South, South)
	me := c.bakery.Entities[player]
	me.Pleased, me.PleasedFade = 3, 60
	c.bakery.Entities[player] = me
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	if got := intents(choices); got["ask"] != 4 || got[drawInIntent] != 4 || got[askQuietlyIntent] != 0 {
		t.Fatal(got)
	}
	// The guest (6) is quieter than the clerk (7).
	draw := choices[4+1]
	if draw.Line.To != guest || draw.Words != "Draw in the guest: “What have you seen around here?”" {
		t.Fatal(draw)
	}
	r := c.Submit(player, spatialProposal(c, "draw", ActionAskTable, ActionArgs{Speech: draw.Line}))
	if r.Status != "accepted" || !strings.HasPrefix(r.Message, "You turn to the guest. “Guest, what have you seen around here?”\nThe guest replies, “") {
		t.Fatal(r)
	}
	if g := c.bakery.Entities[guest]; g.Pleased != 1 || g.PleasedFade != 60 {
		t.Fatal(g.Pleased, g.PleasedFade)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if last := pages[len(pages)-1].Conversation; !last.DrewIn || last.With != "guest" {
		t.Fatal(last)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	// A version 41 town offers only the ordinary questions.
	c.bakery.ContentVersion = companyShiftVersion
	if got := intents(c.bakery.tableWays(player, c.bakery.tableMembers(mustObserve(t, c.bakery, player)))); got["ask"] != 4 || len(got) != 1 {
		t.Fatal(got)
	}
}
