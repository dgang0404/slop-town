// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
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
// In a full town the player's outgoing level starts where the seed put it
// (role nudges included), and a save that moved it is refused.
func TestThePlayerStartsWhereTheSeedPutThem(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullFeelingsTown(t, 42)
	b := c.town
	me := b.Entities[player]
	if me.OutgoingStart == 0 || me.Outgoing != me.OutgoingStart+me.Grown {
		t.Fatal(me.Outgoing, me.OutgoingStart, me.Grown)
	}
	walkToTable(t, c)
	choices, err := c.TableChoices(player)
	if err != nil || intents(choices)["ask"] != len(tableQuestions) {
		t.Fatal(choices, err)
	}
	b = c.town // Each turn commits a new state.
	// Among two strangers at the table, the player is a step less ready than their level.
	me = b.Entities[player]
	if got := b.readinessIn(player, append(b.tableMembers(mustObserve(t, b, player)), player)); got != min(max(me.Outgoing-1, 1), maxOutgoing) {
		t.Fatal(got, me.Outgoing)
	}
	me.Outgoing = me.Outgoing%maxOutgoing + 1
	b.Entities[player] = me
	if restores(t, b, c) {
		t.Fatal("restored a player whose starting level moved")
	}
}

func mustObserve(t *testing.T, b *Town, id string) Observation {
	t.Helper()
	view, err := b.Observe(Scope{"town", "main"}, id)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// An introverted moment trades asking a table of strangers for a quiet word
// with one person, who answers just the player. Nobody else answers first and
// there is no silence to be embarrassed by.
func TestAnIntrovertedMomentAsksQuietly(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	// A seed where nobody at the table answers the player's first question.
	var c *Coordinator
	sounds := tableQuestions[3].Line
	for seed := int64(1); c == nil; seed++ {
		if seed > 80 {
			t.Fatal("no table kept quiet")
		}
		try := fullFeelingsTown(t, seed)
		midPlayer(try)
		walkToTable(t, try)
		if r := try.Submit(player, spatialProposal(try, "ask", ActionAskTable, ActionArgs{Speech: sounds})); strings.Contains(r.Message, "Nobody at the table answers.") {
			c = try
		}
	}
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	if got := intents(choices); got["ask"] != 0 || got[askQuietlyIntent] != 8 {
		t.Fatal(got)
	}
	quiet := choices[7]
	if quiet.Line.To != clerk || quiet.Words != named(c.town, "Quietly ask the clerk: “What sounds have you heard lately?”") {
		t.Fatal(quiet)
	}
	r := c.Submit(player, spatialProposal(c, "quiet", ActionAskTable, ActionArgs{Speech: quiet.Line}))
	if r.Status != "accepted" || r.Message != named(c.town, "You quietly ask the clerk, “What sounds have you heard lately?”\nThe clerk answers quietly, “Nothing comes to mind.”") {
		t.Fatal(r)
	}
	if me := c.town.Entities[player]; me.Embarrassed != 1 {
		t.Fatal("a quiet answer changed the embarrassment", me.Embarrassed)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if last := pages[len(pages)-1].Conversation; !last.Quietly || last.With != c.town.Entities[clerk].Name || last.Reply != "Nothing comes to mind." {
		t.Fatal(last)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	// A line for someone not at the table, or an outgoing line, is refused.
	stray := quiet.Line
	stray.To = "town/nobody"
	draw := quiet.Line
	draw.Intent = drawInIntent
	for _, line := range []SpeechLine{stray, draw} {
		if r := submitUnchanged(t, c, player, spatialProposal(c, "bad", ActionAskTable, ActionArgs{Speech: line})); r.Code != "line_unavailable" {
			t.Fatal(line, r)
		}
	}
	// Introverted among people they know, the player keeps the whole-table questions too.
	for _, who := range []string{guest, clerk} {
		c.town.Notebooks[player] = append(c.town.Notebooks[player], NotebookEntry{Action: ActionIntroduce, Subject: who, Target: player})
	}
	me := c.town.Entities[player]
	me.Embarrassed, me.EmbarrassedFade = 3, 30
	c.town.Entities[player] = me
	if got := intents(c.town.tableWays(player, c.town.tableMembers(mustObserve(t, c.town, player)))); got["ask"] != 4 || got[askQuietlyIntent] != 8 {
		t.Fatal(got)
	}
}

// An outgoing moment keeps the whole-table questions and adds drawing the
// quietest person in by name. They answer for themselves and are pleased to
// be included.
func TestAnOutgoingMomentDrawsSomeoneIn(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	midPlayer(c)
	walkToTable(t, c)
	quietTable(t, c)
	me := c.town.Entities[player]
	me.Pleased, me.PleasedFade = 3, 60
	c.town.Entities[player] = me
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	if got := intents(choices); got["ask"] != 4 || got[drawInIntent] != 4 || got[askQuietlyIntent] != 0 {
		t.Fatal(got)
	}
	// The guest (6) is quieter than the clerk (7).
	draw := choices[4+1]
	if draw.Line.To != guest || draw.Words != named(c.town, "Draw in the guest: “What have you seen around here?”") {
		t.Fatal(draw)
	}
	r := c.Submit(player, spatialProposal(c, "draw", ActionAskTable, ActionArgs{Speech: draw.Line}))
	if r.Status != "accepted" || !strings.HasPrefix(r.Message, named(c.town, "You turn to the guest. “")+c.town.Entities[guest].Name+named(c.town, ", what have you seen around here?”\nThe guest replies, “")) {
		t.Fatal(r)
	}
	if g := c.town.Entities[guest]; g.Pleased != 1 || g.PleasedFade != c.town.pleasedStepFor(guest) {
		t.Fatal(g.Pleased, g.PleasedFade)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if last := pages[len(pages)-1].Conversation; !last.DrewIn || last.With != c.town.Entities[guest].Name {
		t.Fatal(last)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
}

// quietTable waits until nobody at the table spoke on the last turn, so no
// cut-in is on offer (cut_in.go).
func quietTable(t *testing.T, c *Coordinator) {
	t.Helper()
	for range 30 {
		choices, err := c.TableChoices("town/player")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent }) {
			return
		}
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	t.Fatal("the table never fell quiet")
}
