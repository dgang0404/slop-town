// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Asked for news, someone tells what's worth telling before the latest
// person they saw sit down; with nothing better, the sitting down will do.
func TestNewsWorthTellingComesFirst(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := fullFeelingsTown(t, 42).town
	baker := workerID(t, b, 0)
	b.now = 100
	sat := NotebookEntry{Tick: 60, SourceSequence: 60, Subject: guest, Action: ActionRest}
	fell := NotebookEntry{Tick: 50, SourceSequence: 50, Subject: clerk, Action: SightFall}
	view := Observation{ObserverID: baker, Scope: Scope{"town", "main"}}
	ask := DialogueChoice{Line: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}}
	b.Notebooks = map[string][]NotebookEntry{baker: {fell, sat}}
	if x := b.answer(player, view, ask); x.ReplySource != fell.SourceSequence {
		t.Fatalf("asked for news, they told %q, not the fall", x.Reply)
	}
	b.Notebooks = map[string][]NotebookEntry{baker: {sat}}
	if x := b.answer(player, view, ask); x.ReplySource != sat.SourceSequence {
		t.Fatalf("with only someone sitting down to tell, they said %q", x.Reply)
	}
}
