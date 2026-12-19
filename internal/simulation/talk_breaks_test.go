// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// From version 233 a conversation, either side of it, ends a quiet stretch
// without being told; others' conversations don't, and older towns keep
// the whole stretch.
func TestTalkEndsAQuietStretch(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, _ := unrelated(t, b)
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "" })
	gap := b.minutes(quietGap) // The seed's.
	talk, end := gap+20, 2*gap+100
	events := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_waited", ActorID: player},
		{Sequence: 2, Tick: talk, Kind: "actors_conversed", ActorID: a, Payload: EventPayload{Target: player}},
		{Sequence: 3, Tick: talk + 50, Kind: "actors_conversed", ActorID: a, Payload: EventPayload{Target: "town/someone-else"}},
		{Sequence: 4, Tick: end, Kind: "actor_waited", ActorID: player},
	}
	quiet := func() []StoryMoment {
		story, err := b.Story(player, visitOf(events))
		if err != nil {
			t.Fatal(err)
		}
		var q []StoryMoment
		for _, m := range story {
			if m.Quiet {
				q = append(q, m)
			} else if m.Beat.Kind == "" {
				t.Fatal("a conversation was told as a moment:", m)
			}
		}
		return q
	}
	if q := quiet(); len(q) != 2 || q[0].From != 0 || q[0].To != talk || q[1].From != talk || q[1].To != end {
		t.Fatal("the talk didn't end the quiet, or another's talk did:", q)
	}

}

// From version 237 lying down to sleep ends a quiet stretch, untold.
func TestSleepEndsAQuietStretch(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "" })
	events := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_waited", ActorID: player},
		{Sequence: 2, Tick: 400, Kind: "actor_slept", ActorID: player},
		{Sequence: 3, Tick: 900, Kind: "actor_waited", ActorID: player},
	}
	quiet := func() (q []StoryMoment) {
		story, err := b.Story(player, visitOf(events))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range story {
			if m.Quiet {
				q = append(q, m)
			}
		}
		return q
	}
	if q := quiet(); len(q) != 2 || q[0].To != 400 || q[1].From != 400 {
		t.Fatal("going to sleep didn't end the quiet:", q)
	}

}
