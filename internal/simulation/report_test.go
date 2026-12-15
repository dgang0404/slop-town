// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// eyewitness is a full town where the miller (a given townsperson) opens
// and closes the bakery's cupboard behind the shut painted door. The porter,
// inside, sees it; the baker and the player, out on the street, don't.
type eyewitness struct {
	c                                  *Coordinator
	player, baker, porter, miller, box string // box is the cupboard's ID.
	sight                              NotebookEntry
	inside, outside                    Placement
}

func fullEyewitness(t *testing.T) eyewitness {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownTown, Given: []GivenPerson{{Key: "miller"}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	w := eyewitness{c: c, player: "town/player", baker: workerID(t, b, 0), porter: workerID(t, b, 1), miller: b.GivenID("miller"), box: b.supplyHolderID()}
	w.inside, w.outside = b.Entities[w.box].Placement, b.Entities[w.player].Placement
	if door := b.Entities["town/door"]; door.Open {
		t.Fatal("the painted door starts open")
	}
	w.place(w.miller, w.inside)
	w.place(w.porter, w.inside)
	w.place(w.baker, w.outside)
	for _, action := range []ActionKind{ActionOpen, ActionClose} {
		w.place(w.miller, w.inside)
		if r := c.Submit(w.miller, spatialProposal(c, string(action), action, ActionArgs{Target: w.box})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	b = c.town
	ok := false
	for _, e := range b.Notebooks[w.porter] {
		if e.Reported == 0 && e.Subject == w.miller && e.Action == ActionOpen && e.Target == w.box {
			w.sight, ok = e, true
		}
	}
	if !ok || b.Entities[w.box].Open {
		t.Fatal("the porter didn't see the miller open the cupboard", b.Notebooks[w.porter])
	}
	if _, saw := b.firsthandAt(w.baker, w.sight.SourceSequence); saw {
		t.Fatal("baker saw through the closed door")
	}
	return w
}

// place puts someone on a square, as if they had walked there.
func (w eyewitness) place(id string, at Placement) {
	putAt(w.c, id, at, false)
}

// words fills in a line about who saw the miller open the cupboard: {porter},
// {they} (the porter's pronoun), {miller}, {box}, {baker}.
func (w eyewitness) words(line string) string {
	b := w.c.town
	return strings.NewReplacer("{Porter}", b.theWhoCap(b.Entities[w.porter].Name), "{porter}", b.theWho(b.Entities[w.porter].Name),
		"{Baker}", b.theWhoCap(b.Entities[w.baker].Name), "{they}", b.pronounSubject(w.porter),
		"{miller}", b.theWho(b.Entities[w.miller].Name), "{box}", b.Entities[w.box].Name).Replace(line)
}

func TestEyewitnessReportAndRetelling(t *testing.T) {
	t.Parallel()
	w := fullEyewitness(t)
	c, player, baker, porter, sight := w.c, w.player, w.baker, w.porter, w.sight
	b := c.town
	say := func(who, to string, line SpeechLine) Result {
		t.Helper()
		w.place(to, b.Entities[who].Placement)
		p := spatialProposal(c, who+"/"+line.Intent, ActionSpeak, ActionArgs{Target: to, Speech: line})
		r := c.Submit(who, p)
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		b = c.town
		return r
	}
	w.place(baker, w.outside)
	w.place(porter, w.outside)
	attributed := w.words("{Porter} told me {they} saw {miller} open the {box}.")
	find := func(from, to, words string) (SpeechLine, bool) {
		t.Helper()
		w.place(from, b.Entities[to].Placement)
		options, err := c.DialogueChoices(from, to)
		if err != nil {
			t.Fatal(options, err)
		}
		for _, option := range options {
			if option.Words == words {
				return option.Line, true
			}
		}
		return SpeechLine{}, false
	}
	if _, ok := find(baker, player, attributed); ok {
		t.Fatal("private observation appeared before anyone spoke")
	}
	askWitness := w.words("{Baker} said you saw {miller} open the {box}. Is that right?")
	if _, ok := find(player, porter, askWitness); ok {
		t.Fatal("witness question appeared before the account reached the player")
	}
	say(porter, baker, sight.speechLine("share", "plain"))
	b = c.town
	if effect := b.residentReport(c.scope, porter, baker); effect.payload.Dialogue.SpeakerSource == sight.SourceSequence {
		t.Fatal("repeated an observation already shared with this coworker")
	}
	w.place(player, b.Entities[baker].Placement)
	news := spatialProposal(c, "own-sightings", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})
	answer, failure := b.resolveSpatial(player, news)
	if failure != nil || strings.Contains(answer.payload.Dialogue.Reply, w.words("open the {box}")) {
		t.Fatal("secondhand news appeared among firsthand sightings", answer, failure)
	}
	line, ok := find(baker, player, attributed)
	if !ok || line.Intent != "relay" {
		t.Fatal(line)
	}
	// Borrowing the origin event directly would lose the person who told the baker.
	forged := spatialProposal(c, "forged", ActionSpeak, ActionArgs{Target: player, Speech: sight.speechLine("share", "plain")})
	if r := submitUnchanged(t, c, baker, forged); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	r := say(baker, player, line)
	if !strings.Contains(r.Message, attributed) || strings.Contains(r.Message, utensilName(b)) {
		t.Fatal(r.Message)
	}
	b = c.town
	i := slices.IndexFunc(b.Notebooks[player], func(e NotebookEntry) bool { return e.Reported == line.Source && e.Subject == baker })
	if i < 0 {
		t.Fatal("player did not retain the baker's account", b.Notebooks[player])
	}
	report := b.Notebooks[player][i]
	heard, ok := b.entryAt(baker, report.Reported)
	if !ok || report.Subject != baker || heard.Subject != porter || heard.Reported != sight.SourceSequence {
		t.Fatal(report, heard)
	}
	if _, ok := b.firsthandAt(player, report.SourceSequence); ok {
		t.Fatal("retelling became a firsthand observation")
	}
	_, ok = find(player, baker, w.words("Did {porter} tell you {they} saw {miller} open the {box}?"))
	if !ok {
		t.Fatal("missing source confirmation")
	}
	w.place(player, b.Entities[porter].Placement)
	choices, err := c.DialogueChoices(player, porter)
	if err != nil || slices.ContainsFunc(choices, func(o DialogueChoice) bool { return o.Line.Intent == "relay" && o.Line.Source == report.SourceSequence }) {
		t.Fatal(choices, err)
	}
	query, ok := find(player, porter, askWitness)
	if !ok || query.Source != report.SourceSequence {
		t.Fatal("witness question missed the player's specific account", query)
	}
	w.place(player, b.Entities[baker].Placement)
	bad := spatialProposal(c, "wrong-person", ActionSpeak, ActionArgs{Target: baker, Speech: query})
	if r := submitUnchanged(t, c, player, bad); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	bad.Args.Target, bad.Args.Speech.Source = porter, sight.SourceSequence
	w.place(player, b.Entities[porter].Placement)
	if r := submitUnchanged(t, c, player, bad); r.Code != "line_unavailable" {
		t.Fatal("raw event guessed as a report", r)
	}
	// A line from the menu as it was before witness questions joined it
	// still goes through, though a witness question may now take its slot.
	view, err := c.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	previous, now := b.dialogueChoices(view, porter, false), b.dialogueChoices(view, porter, true)
	moved := 0
	for _, choice := range previous {
		if slices.Contains(now, choice) {
			continue
		}
		moved++
		old := spatialProposal(c, "saved-choice", ActionSpeak, ActionArgs{Target: porter, Speech: choice.Line})
		if _, failure := b.resolveSpatial(player, old); failure != nil {
			t.Fatal(choice, failure)
		}
	}
	t.Log(moved, "lines moved by witness questions")

	answerFromWitness := say(player, porter, query)
	if !strings.Contains(answerFromWitness.Message, w.words("{Porter} replies, “I saw {miller} open the {box}.”")) ||
		strings.Contains(answerFromWitness.Message, utensilName(c.town)) {
		t.Fatal(answerFromWitness.Message)
	}
	if _, ok := find(player, porter, askWitness); ok {
		t.Fatal("offered the same source check after the direct answer")
	}
	bad.Args.Speech = query
	w.place(player, b.Entities[baker].Placement)
	bad.Args.Target = baker
	if r := submitUnchanged(t, c, player, bad); r.Code != "line_unavailable" {
		t.Fatal("accepted a stale question", r)
	}

}

func TestReportSourcesAcrossSave(t *testing.T) {
	t.Parallel()
	w := fullEyewitness(t)
	c, player, baker, porter := w.c, w.player, w.baker, w.porter
	w.place(baker, w.outside)
	w.place(porter, w.outside)
	if r := c.Submit(porter, spatialProposal(c, "share", ActionSpeak, ActionArgs{Target: baker, Speech: w.sight.speechLine("share", "plain")})); r.Status != "accepted" {
		t.Fatal(r)
	}
	w.place(player, c.town.Entities[baker].Placement)
	if r := c.Submit(player, spatialProposal(c, "hearsay", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, w.words("{they} saw {miller} open the {box}")) {
		t.Fatal(r)
	}
	b := c.town
	restore := func() error {
		t.Helper()
		raw, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(raw, c.scope.WorldID, c.clock)
		return err
	}
	if effect := b.residentReport(c.scope, porter, baker); effect.kind != "" && effect.payload.Dialogue.SpeakerSource == w.sight.SourceSequence {
		t.Fatal("the porter repeated the same observation to the baker", effect)
	}
	original := slices.Clone(b.Notebooks[player])
	i := slices.IndexFunc(original, func(e NotebookEntry) bool { return e.Reported != 0 && e.Subject == baker })
	if err := restore(); err != nil || i < 0 {
		t.Fatal(original, err)
	}
	wrongTeller, circular := slices.Clone(original), slices.Clone(original)
	wrongTeller[i].Subject = porter
	circular[i].Reported = circular[i].SourceSequence
	for _, bad := range [][]NotebookEntry{wrongTeller, circular} {
		b.Notebooks[player] = bad
		if restore() == nil {
			t.Fatal("restored a missing or circular source", bad[i])
		}
	}
	b.Notebooks[player] = original
	if err := restore(); err != nil {
		t.Fatal(err)
	}
}
