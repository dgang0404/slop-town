// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A rise to office, the plays' last moment (owner, 20 December 2026): a seat
// taken from someone is a beat for the one who took it, the one who lost it
// and whoever stood and lost; keeping a seat is none. The histories follow
// it: Henry V's accord, Henry IV's honour earned, Richard II's loss.
func TestARiseToOffice(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	holder, winner, loser := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3)
	seat := &CouncilMatter{Kind: "seat", Subject: holder, Candidates: []string{holder, winner, loser}, Winner: winner, Passed: true, Settled: true}
	events := []Event{{Sequence: 9, Tick: 600, Kind: "council_met", ActorID: holder, Payload: EventPayload{Seat: seat}}}
	has := func(id, kind, with string) bool {
		beats, err := b.Beats(id, visitOf(events))
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == kind && x.With == with })
	}
	if !has(winner, BeatOffice, holder) || !has(holder, BeatUnseated, winner) || !has(loser, BeatStood, winner) {
		t.Fatal("a seat taken isn't told")
	}
	kept := *seat
	kept.Winner = holder
	events[0].Payload.Seat = &kept
	for _, id := range []string{holder, winner, loser} {
		beats, _ := b.Beats(id, visitOf(events))
		if slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == BeatOffice || x.Kind == BeatUnseated }) {
			t.Fatal("a kept seat changed hands for", id)
		}
	}
	// Henry V: new ground, an ally, standing together, and an accord that a
	// rise to office reaches.
	var henry Play
	for _, p := range b.playList() {
		if p.ID == "henry-v" {
			henry = p
		}
	}
	steps := []Beat{{Tick: 1, Kind: BeatPlace}, {Tick: 2, Kind: BeatMet, With: loser}, {Tick: 3, Kind: BeatHelped, With: loser}, {Tick: 4, Kind: BeatOffice, With: holder}}
	if p := progressIn(henry, steps); len(p.Reached) != len(henry.Stages) {
		t.Fatal("a rise to office doesn't end Henry V", p.Reached)
	}
	if b.phrase("recap-beat-office", "") == "" || b.phrase("recap-beat-unseated", "") == "" || b.phrase("recap-beat-stood", "") == "" {
		t.Fatal("no words for a rise to office")
	}
}
