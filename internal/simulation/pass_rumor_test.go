// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"testing"
)

func lieToTheGuest(t *testing.T, seed int64, witness string) *Coordinator {
	t.Helper()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, seed)
	c.Submit(player, spatialProposal(c, "s1", ActionMove, ActionArgs{Direction: South}))
	c.Submit(player, spatialProposal(c, "s2", ActionMove, ActionArgs{Direction: South}))
	choices, err := c.DialogueChoices(player, guest)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range choices {
		if ch.Line.Intent == rumorIntent && ch.Line.Topic == witness {
			if r := c.Submit(player, spatialProposal(c, "lie", ActionSpeak, ActionArgs{Target: guest, Speech: ch.Line})); r.Status != "accepted" {
				t.Fatal(r)
			}
			return c
		}
	}
	t.Fatal("no lie naming", witness, choices)
	return nil
}

// The guest can't check a rumor that names the porter, so they pass it on to
// the clerk at the table's talk at 11:04. On seed 41 the second worker, who is
// named, is not in earshot, so repeating it does not yet cost the guest
// their trust.
func TestRumorsArePassedOn(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	porter := workerID(t, fullFeelingsTown(t, 41).town, 1) // lieToTheGuest names them before the town is made.
	c := lieToTheGuest(t, 41, porter)
	var passed []Event
	for len(passed) == 0 && c.clock.Tick() < 660 {
		waitUntilTick(t, c, c.clock.Tick()+1)
		for _, e := range c.History() {
			if e.Kind == "actors_conversed" && e.Payload.Dialogue.RumorFrom == player { // The clerk's own rumor goes round too.
				passed = append(passed, e)
			}
		}
	}
	b := c.town
	if len(passed) != 1 || passed[0].ActorID != guest /* at the next table round, whenever that falls */ || passed[0].Payload.Target != clerk ||
		passed[0].Payload.Dialogue.Words != "The player told me "+b.Entities[porter].Name+" saw me sit down." {
		t.Fatal(passed)
	}
	open := b.openRumors(clerk)
	if len(open) != 1 || open[0].Subject != guest || open[0].From != player || open[0].Witness != porter || open[0].About != guest {
		t.Fatal(open)
	}
	if w := b.tableWords(open[0], clerk, ""); w != named(c.town, "The guest told me that the player said ")+b.Entities[porter].Name+named(c.town, " saw the guest sit down.") {
		t.Fatal(w)
	}
	// The player knows it's their own story, so it isn't a lead for them.
	// (The clerk's own rumor, later, is.)
	for _, e := range b.openRumors(player) {
		if e.Witness == porter {
			t.Fatal(e)
		}
	}
	var heard NotebookEntry
	for _, e := range b.Notebooks[player] {
		if e.From == player {
			heard = e
		}
	}
	if w := b.asideWords(heard); w != named(c.town, "I heard the guest tell the clerk that the player said ")+b.Entities[porter].Name+named(c.town, " saw the guest sit down.") {
		t.Fatal(w)
	}
	if got := b.Entities[porter].Trust[guest]; got != 0 {
		t.Fatal(b.Entities[porter].Trust)
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// The player can pass a rumor on too, and the one who hears it can check it
// with the witness. If it was untrue, the player is trusted a step less, not
// two, because they only repeated it.
func TestThePlayerPassesARumorOn(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := fullFeelingsTown(t, 42).town
	baker, porter := workerID(t, b, 0), workerID(t, b, 1)
	b.Notebooks = map[string][]NotebookEntry{
		player: {{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk}},
	}
	lines := b.passRumorLines(player, porter)
	if len(lines) != 1 || lines[0].Words != named(b, "Pass on: “The guest told me the baker saw the clerk sit down.”") {
		t.Fatal(lines)
	}
	// Not to the witness, who'd be asked instead, nor back to the one who told it.
	if len(b.passRumorLines(player, baker)) != 0 || len(b.passRumorLines(player, guest)) != 0 {
		t.Fatal("offered to the witness or the teller")
	}
	if got := b.passRumorLines(player, clerk); len(got) != 1 || got[0].Words != named(b, "Pass on: “The guest told me the baker saw you sit down.”") {
		t.Fatal(got)
	}
	effect, failure := b.passRumor(Observation{ObserverID: player}, porter, lines[0].Line)
	if failure != nil || effect.message != named(b, "You tell the porter, “The guest told me the baker saw the clerk sit down.”\nThe porter replies, “Oh? Did ")+b.pronounSubject(baker)+"?”" {
		t.Fatal(effect.message, failure)
	}
	told := Event{Kind: effect.kind, Tick: 6, Sequence: 60, ActorID: player, Payload: effect.payload}
	if !b.recordRumor(told) {
		t.Fatal("not recorded")
	}
	// Already told, so not offered again.
	if len(b.passRumorLines(player, porter)) != 0 {
		t.Fatal("offered twice")
	}
	q := b.rumorQuestions(porter, baker)
	if len(q) != 1 || q[0].Words != named(b, "The player said the guest told them you saw the clerk sit down. Is that right?") {
		t.Fatal(q)
	}
	x := b.answer(porter, Observation{ObserverID: baker, Scope: Scope{"town", "main"}}, q[0])
	asked := Event{Kind: "actors_conversed", Tick: 7, Sequence: 70, ActorID: porter, Payload: EventPayload{Target: baker, Dialogue: x}}
	if !isAny(b, x.Reply, "reply-witness-denied") || !b.recordRumor(asked) {
		t.Fatal(x)
	}
	b.advanceTrust([]Event{asked})
	if b.Entities[porter].Trust[player] != -passCost || b.Entities[porter].Trust[guest] != 0 {
		t.Fatal(b.Entities[porter].Trust)
	}
	if err := b.validateNotebooks(7); err != nil {
		t.Fatal(err)
	}
}

// Nobody passes on a rumor about someone they like.
func TestRumorsAboutFriendsStop(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	b := fullFeelingsTown(t, 42).town
	baker, porter := workerID(t, b, 0), workerID(t, b, 1)
	withTraits(b, porter, func(e *SpatialEntity) { e.Curious = 6 }) // Open enough to pass rumors on at all.
	b.Notebooks = map[string][]NotebookEntry{
		porter: {{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: clerk, About: guest}},
	}
	passes := func() (n int) {
		for tick := int64(1); tick <= 100; tick++ {
			if _, ok := b.residentPassRumor(porter, baker, tick); ok {
				n++
			}
		}
		return n
	}
	if n := passes(); n == 0 || n == 100 {
		t.Fatal(n)
	}
	p := b.Entities[porter]
	p.Affection = map[string]int{guest: likedLevel}
	b.Entities[porter] = p
	if n := passes(); n != 0 {
		t.Fatal("passed on a rumor about a friend", n)
	}
}

func TestSavedPassedRumorsAreChecked(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	baker := workerID(t, c.town, 0)
	waitUntilTick(t, c, 2)
	for _, tc := range []struct {
		name string
		note NotebookEntry
		ok   bool
	}{
		{"passed", NotebookEntry{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk, From: clerk}, true},
		{"from the witness", NotebookEntry{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk, From: baker}, false},
		{"from the teller", NotebookEntry{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk, From: guest}, false},
		{"no rumor", NotebookEntry{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, From: clerk}, false},
	} {
		b := *c.town
		b.Entities = maps.Clone(c.town.Entities)
		b.Notebooks = map[string][]NotebookEntry{player: {tc.note}}
		if got := restores(t, &b, c); got != tc.ok {
			t.Fatal(tc.name, got)
		}
	}
}
