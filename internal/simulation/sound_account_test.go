// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSoundChoicesBelongToTheListener(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := workerID(t, c.town, 1)
	// At the workplace's door, footsteps come and go (workplace_floor.go).
	moveTo(c.town, player, Placement{Cell: c.town.workplaceDoorstep()})
	var heard []PerceptionKind
	for i := 0; len(heard) == 0; i++ {
		if i == 30 {
			t.Fatal("nothing heard at the workplace's door")
		}
		heard = c.SubmitTurn(player, spatialProposal(c, fmt.Sprint("listen-", i), ActionListen, ActionArgs{})).Observation.Heard
	}
	if !slices.Contains(heard, Footsteps) {
		t.Fatal(heard)
	}
	moveTo(c.town, porter, c.town.Entities[player].Placement) // To talk it over.
	choices, err := c.DialogueChoices(player, porter)
	shares := 0
	for _, choice := range choices {
		if choice.Line.Intent == "share" {
			shares++
		}
	}
	if err != nil || shares != len(heard) { // One line for each sound heard, no more.
		t.Fatal(choices, err)
	}
	sources := make(map[PerceptionKind]uint64)
	for _, choice := range choices {
		if choice.Line.Intent != "share" {
			continue
		}
		entry, ok := c.town.firsthandAt(player, choice.Line.Source)
		if !ok || entry.Action != ActionListen || choice.Words != "I heard "+entry.Sound.SoundPhrase()+"." ||
			entry.Subject != "" || entry.Target != "" || entry.Container != "" {
			t.Fatal(choice, entry)
		}
		sources[entry.Sound] = entry.SourceSequence
	}
	// The porter cannot claim the player's footfalls as a firsthand sound.
	line := SpeechLine{Topic: string(Footsteps), Intent: "share", Tone: "plain", Source: sources[Footsteps]}
	p := spatialProposal(c, "borrowed", ActionSpeak, ActionArgs{Target: player, Speech: line})
	if r := submitUnchanged(t, c, porter, p); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	// Nor can the player give a source they never heard.
	p.Args.Target, p.Args.Speech.Source = porter, sources[Footsteps]-1
	if r := submitUnchanged(t, c, player, p); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	for _, topic := range []string{"sounds", "news"} {
		p := spatialProposal(c, "ask-"+topic, ActionSpeak, ActionArgs{Target: player, Speech: SpeechLine{Topic: topic, Intent: "ask", Tone: "curious"}})
		answer, failure := c.town.resolveSpatial(porter, p)
		if failure != nil || (answer.payload.Dialogue.Reply == "I heard footsteps.") != (topic == "sounds") ||
			strings.Contains(answer.payload.Dialogue.Reply, "saw footsteps") {
			t.Fatal(topic, answer.payload.Dialogue, failure)
		}
	}
	original := c.town.Notebooks[player][len(c.town.Notebooks[player])-1]
	for _, invalid := range []NotebookEntry{
		{Action: ActionListen, Sound: OnStreet}, {Action: ActionListen, Sound: Footsteps, Subject: porter},
		{Action: ActionListen, Sound: Footsteps, Target: "town/door"}, {Action: ActionRest, Sound: Footsteps, Subject: porter},
	} {
		invalid.Tick, invalid.SourceSequence = original.Tick, original.SourceSequence
		c.town.Notebooks[player][len(c.town.Notebooks[player])-1] = invalid
		if err := c.town.validateNotebooks(c.clock.Tick()); err == nil {
			t.Fatal("accepted invalid sound memory", invalid)
		}
	}
}
