// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestDialogueKnowledgeAndAttribution(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// In this test "baker" is the worker who heard the introduction and
	// "porter" the one who gave it: on the drawn floor the first worker
	// introduces themselves to the second in the first minute.
	porter, baker := workerID(t, c.town, 0), workerID(t, c.town, 1)
	moveTo(c.town, player, Placement{Cell: c.town.frontCell()}) // In at the shopfront with them (workplace_floor.go).
	for i := range 3 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint(i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}

	// One worker introduced themselves to the other, in their own pronouns.
	lines := func(from, to string) []DialogueChoice {
		t.Helper()
		choices, err := c.DialogueChoices(from, to)
		if err != nil {
			t.Fatal(err)
		}
		return choices
	}
	find := func(choices []DialogueChoice, words string) SpeechLine {
		t.Helper()
		for _, choice := range choices {
			if choice.Words == words {
				return choice.Line
			}
		}
		t.Fatalf("missing %q in %v", words, choices)
		return SpeechLine{}
	}
	report := named(c.town, "The baker introduced ") + c.town.pronounReflexive(porter) + " to me." // In their own pronouns.
	known := find(lines(baker, player), c.town.plainly(baker, report))                             // Bluntly, if the baker is prickly (ways.go).
	if known.Source == 0 {
		t.Fatal(known)
	}
	for _, attempted := range []SpeechLine{known, {Topic: porter, Intent: "confirm", Tone: "careful", Source: known.Source},
		{Topic: "greeting", Intent: "greet", Tone: "hostile"}} {
		bad := spatialProposal(c, "private", ActionSpeak, ActionArgs{Target: baker, Speech: attempted})
		if r := submitUnchanged(t, c, player, bad); r.Code != "line_unavailable" {
			t.Fatal(r)
		}
	}
	// A resident can choose to tell a player using the same speech action.
	say := spatialProposal(c, "tell", ActionSpeak, ActionArgs{Target: player, Speech: known})
	if r := c.Submit(baker, say); r.Status != "accepted" || !strings.Contains(r.Message, report) {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, baker, say); r.Status != "accepted" {
		t.Fatal(r)
	}
	for _, tc := range []struct {
		actor          string
		started, heard bool
	}{{baker, true, true}, {player, false, true}, {porter, false, false}} {
		book, err := c.Journal(tc.actor)
		if err != nil {
			t.Fatal(err)
		}
		var exchanges []JournalSpeech
		other := player // The telling, between the player and the baker; the workers talk among themselves too.
		if tc.actor == player {
			other = baker
		}
		for _, page := range book {
			if page.Conversation.With != "" && page.Conversation.WithRef == other {
				exchanges = append(exchanges, page.Conversation)
			}
		}
		if (len(exchanges) == 1) != tc.heard || (tc.heard && (exchanges[0].IStarted != tc.started || exchanges[0].Words != c.town.plainly(baker, report))) {
			t.Fatal(tc, exchanges)
		}
	}
	// The follow-up the player can ask the baker. In a full town newer
	// memories (the baker smiling as they told it) can crowd it off the
	// eleven-line menu, so its words and source are checked directly.
	var confirm SpeechLine
	for _, e := range c.town.Notebooks[player] {
		if e.Action == ActionSpeak && e.Subject == baker && e.Reported != 0 {
			line, words := c.town.memoryLine(e, player, baker)
			if words != named(c.town, "So the baker introduced ")+c.town.pronounReflexive(porter)+" to you?" {
				t.Fatal(words)
			}
			confirm = line
		}
	}
	if confirm.Intent != "confirm" || confirm.Source != known.Source {
		t.Fatal(confirm)
	}
	bad := spatialProposal(c, "wrong-source", ActionSpeak, ActionArgs{Target: porter, Speech: confirm})
	if r := submitUnchanged(t, c, player, bad); r.Code != "line_unavailable" {
		t.Fatal(r)
	}

	// A changed save cannot point a report back to the exchange that created it.
	for i, entry := range c.town.Notebooks[player] {
		if entry.Action == ActionSpeak {
			c.town.Notebooks[player][i].Reported = entry.SourceSequence
			raw, err := c.town.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := RestoreTown(raw, c.scope.WorldID, c.clock); err == nil {
				t.Fatal("restored circular report")
			}
			return
		}
	}
	t.Fatal("listener did not retain the report")
}

func TestDialogueVisibleChoicesAndStaleSelection(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := workerID(t, c.town, 1)
	moveTo(c.town, player, Placement{Cell: c.town.frontCell()}) // In at the shopfront with them (workplace_floor.go).
	wait := spatialProposal(c, "wait", ActionWait, ActionArgs{})
	if r := c.Submit(player, wait); r.Status != "accepted" {
		t.Fatal(r)
	}
	for i := range 14 {
		e := SpatialEntity{Name: fmt.Sprintf("parcel %02d", i), Kind: Item, Placement: c.town.Entities[player].Placement, Portable: true}
		c.town.Entities["town/"+e.Name] = e
	}
	choices, err := c.DialogueChoices(player, porter)
	// Eleven lines, then the few that always come after the limit
	// (lending a hand, the odd egg) so they never renumber the rest.
	capped := slices.IndexFunc(choices, func(c DialogueChoice) bool { return c.Line.Intent == "ask_work" || c.Line.Intent == "ask_eggs" })
	if err != nil || capped != 11 {
		t.Fatal(capped, choices, err)
	}
	again, err := c.DialogueChoices(player, porter)
	if err != nil || !slices.Equal(choices, again) {
		t.Fatal(again, err)
	}
	seen := map[string]bool{}
	for _, c := range choices {
		if seen[c.Words] || strings.Contains(c.Words, "spoon") {
			t.Fatal(c)
		}
		seen[c.Words] = true
	}
	// Asking about a parcel the menu didn't offer (a full town's eleven lines
	// fill before "Can you see…?" comes) is refused like a stale choice.
	p := spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "town/parcel 00", Intent: "notice", Tone: "curious"}})
	if r := submitUnchanged(t, c, player, p); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	worker := c.town.Entities[porter]
	worker.Placement.Cell.X, worker.Placement.Cell.Y = 0, 3
	c.town.Entities[porter] = worker
	p.Args.Speech = choices[0].Line
	if r := submitUnchanged(t, c, player, p); r.Code != "target_unavailable" {
		t.Fatal(r)
	}
}

func TestDialogueAnswersFromListenersOwnView(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter, spoon := workerID(t, c.town, 1), c.town.startingUtensilID()
	b := c.town
	worker := b.Entities[porter]
	worker.Placement = b.Entities[player].Placement
	worker.SeekingRestSpot = true
	b.Entities[porter] = worker
	item := b.Entities[spoon]
	item.Placement = Placement{HolderID: player}
	b.Entities[spoon] = item
	// The reply comes from the porter's own view.
	ask := func(line SpeechLine, want string) {
		t.Helper()
		p := spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: line})
		effect, failure := b.resolveSpatial(player, p)
		if got := effect.payload.Dialogue.Reply; failure != nil || got != want && !(want == "Nothing comes to mind." && isAny(b, got, "reply-no-news")) { // Seeded wordings (variant.go).
			t.Fatal(failure, effect)
		}
	}
	// "Can you see…?" comes past a full town's eleven lines, so its rule is
	// asked directly.
	notice := func(line SpeechLine, want string) {
		t.Helper()
		view, err := b.Observe(c.scope, porter)
		if err != nil {
			t.Fatal(err)
		}
		if x := b.answer(player, view, DialogueChoice{Line: line}); x.Reply != want {
			t.Fatal(x.Reply, "want", want)
		}
	}
	// On hard they meet first.
	if r := c.Submit(player, spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: porter})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b, worker = c.town, c.town.Entities[porter] // The turn made a new town.
	worker.SeekingRestSpot = true
	b.Entities[porter] = worker
	notice(SpeechLine{Topic: spoon, Intent: "notice", Tone: "curious"}, "I can't see it from here.")
	condition := SpeechLine{Topic: "condition", Intent: "ask", Tone: "gentle"}
	ask(condition, "I could use a place to sit.")
	worker.SeekingRestSpot, worker.ReliefTurns = false, reliefDuration
	b.Entities[porter] = worker
	ask(condition, "Better. I needed that rest.")
	ask(SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}, "Nothing comes to mind.")
}
