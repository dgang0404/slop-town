// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// correctionLine is the player's line setting the record straight with this listener, if they have one.
func correctionLine(t *testing.T, c *Coordinator, listener string) (DialogueChoice, bool) {
	t.Helper()
	choices, err := c.DialogueChoices("town/player", listener)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range choices {
		if ch.Line.Intent == correctIntent {
			return ch, true
		}
	}
	return DialogueChoice{}, false
}

// On seed 24 the player, by the table, overhears the clerk tell the guest at
// 10:34 that the player saw them sit down. Nobody can ask the player, so the
// player tells the guest it isn't true. The guest takes it as the witness's
// answer: the rumor is settled, and they trust the clerk two steps less.
func TestThePlayerSetsTheRecordStraight(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := feelingsTown(t, 24)
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 216)
	b := c.town
	held := b.openRumors(guest)
	if len(held) != 1 || held[0].Witness != player || held[0].Subject != clerk {
		t.Fatal(held)
	}
	ch, ok := correctionLine(t, c, guest)
	if !ok || ch.Words != "Set the record straight: “The clerk told you I saw you sit down. I never saw that.”" {
		t.Fatal(ch)
	}
	before := b.Entities[guest].Trust[clerk]
	r := c.Submit(player, spatialProposal(c, "fix", ActionSpeak, ActionArgs{Target: guest, Speech: ch.Line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "“The clerk told you I saw you sit down. I never saw that.”") || !strings.Contains(r.Message, correctedReply) {
		t.Fatal(r)
	}
	b = c.town
	if len(b.openRumors(guest)) != 0 {
		t.Fatal("the corrected rumor is still open", b.openRumors(guest))
	}
	if got := b.Entities[guest].Trust[clerk]; got != before-lieCost {
		t.Fatal(before, got)
	}
	if _, ok := correctionLine(t, c, guest); ok {
		t.Fatal("the player can correct the same rumor twice")
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// Someone told only that the rumor was untrue after they'd settled it says
// so, and their trust doesn't drop twice.
func TestCorrectingASettledRumor(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := feelingsTown(t, 24)
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 216)
	b := c.town
	held := b.openRumors(guest)[0]
	// The guest settled it some other way: a denial already in their notebook.
	b.Notebooks[guest] = append(b.Notebooks[guest], NotebookEntry{Tick: c.clock.Tick(), SourceSequence: b.Notebooks[guest][len(b.Notebooks[guest])-1].SourceSequence + 1,
		Subject: player, Action: ActionSpeak, Checked: held.SourceSequence, Denied: true})
	ch, ok := correctionLine(t, c, guest)
	if !ok {
		t.Fatal("the player doesn't know the guest settled it")
	}
	before := b.Entities[guest].Trust[clerk]
	if r := c.Submit(player, spatialProposal(c, "fix", ActionSpeak, ActionArgs{Target: guest, Speech: ch.Line})); r.Status != "accepted" || !strings.Contains(r.Message, alreadyHeardReply) {
		t.Fatal(r)
	}
	if got := c.town.Entities[guest].Trust[clerk]; got != before {
		t.Fatal(before, got)
	}
}

// Before version 55 a rumor naming the player can't be corrected.
func TestNoCorrectionsBeforeTheirVersion(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 24)
	c.town.ContentVersion = playerWitnessVersion
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 216)
	if ch, ok := correctionLine(t, c, "town/guest"); ok {
		t.Fatal(ch)
	}
}

// A correction memory must point at a rumor naming its owner, told to the
// person they corrected.
func TestCorrectionMemoryIsValidated(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := feelingsTown(t, 24)
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 216)
	ch, _ := correctionLine(t, c, guest)
	c.Submit(player, spatialProposal(c, "fix", ActionSpeak, ActionArgs{Target: guest, Speech: ch.Line}))
	b := c.town
	notes := b.Notebooks[player]
	last := notes[len(notes)-1]
	if !last.Corrected || last.Subject != guest || last.Checked != ch.Line.Source {
		t.Fatal(last)
	}
	last.Subject = "town/clerk"
	notes[len(notes)-1] = last
	if err := b.validateNotebooks(c.clock.Tick()); err == nil {
		t.Fatal("accepted a correction to someone who wasn't told the rumor")
	}
}
