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

func TestFullPlayList(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	seen := map[string]bool{}
	for _, play := range plays {
		if seen[play.ID] || !validPlayEntry(play) {
			t.Fatal(play.ID)
		}
		seen[play.ID] = true
		if play.ID == "midsummer" || len(seen) > 18 {
			var beats []Beat
			for i, s := range play.Stages {
				if len(s.Lines) > 0 {
					t.Fatal(play.ID)
				}
				beats = append(beats, Beat{Kind: s.Beats[0], Tick: int64(i + 1)})
			}
			if len(progressIn(play, beats).Reached) != len(play.Stages) {
				t.Fatal(play.ID)
			}
		}
	}
	progress := b.advancePlays(nil, []townMoment{{tick: 1, kind: BeatOwnDeed}, {tick: 2, kind: BeatDeath}})
	if slices.ContainsFunc(progress, func(p TownPlay) bool { return p.Play == "macbeth" }) {
		t.Fatal("tragedy without death theme")
	}
}

func TestStoryTieByPart(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	tied := []TownPlay{{Play: "midsummer", Reached: []int64{1}, Kinds: []string{BeatPlace}}, {Play: "twelfth-night", Reached: []int64{1}, Kinds: []string{BeatPlace}}}
	seen := map[string]bool{}
	for part := range 20 {
		winner, _, ok := b.playNow(tied, part)
		slices.Reverse(tied)
		again, _, _ := b.playNow(tied, part)
		if !ok || winner.ID != again.ID {
			t.Fatal(part, winner.ID, again.ID)
		}
		seen[winner.ID] = true
	}
	if len(seen) != 2 {
		t.Fatal(seen)
	}
	tied[0].Reached[0]++
	for part := range 20 {
		winner, _, _ := b.playNow(tied, part)
		if winner.ID != tied[1].Play {
			t.Fatal("overrode earlier progress")
		}
	}
}
