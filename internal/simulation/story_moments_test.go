// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestNewStoryMoments(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, c, other := b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)
	events := []Event{
		{Kind: "actors_conversed", ActorID: a, Sequence: 1, Tick: 1, Payload: EventPayload{Target: c, Dialogue: Exchange{Statement: SpeechLine{Intent: walkOutIntent}, Reply: b.walkOutNoWords()}}},
		{Kind: "actors_conversed", ActorID: c, Sequence: 2, Tick: 2, Payload: EventPayload{Target: a, Dialogue: Exchange{RecalledAt: -1, Reply: "I remember."}}},
		{Kind: "crime_committed", ActorID: c, Sequence: 3, Tick: 3, Payload: EventPayload{Target: a}},
	}
	for _, id := range []string{a, c, other} {
		beats, err := b.Beats(id, visitOf(events))
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{BeatCrossed, BeatTownPast, BeatOwnDeed} {
			found := slices.ContainsFunc(beats, func(m Beat) bool { return m.Kind == kind })
			if found != (id == c || id == a && kind != BeatOwnDeed) || b.RecapPlainBeat(kind) == "" || !validBeatSpec(kind) {
				t.Fatal(id, kind, beats)
			}
		}
	}
	if len(b.townMoments(b, events)) != len(events) {
		t.Fatal("missing town moments")
	}
	events[0].Kind = "walked_out"
	if exchangeBeat(events[0]) != "" {
		t.Fatal("mutual invitation")
	}
}
