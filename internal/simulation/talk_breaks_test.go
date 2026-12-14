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
	events := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_waited", ActorID: player},
		{Sequence: 2, Tick: 200, Kind: "actors_conversed", ActorID: a, Payload: EventPayload{Target: player}},
		{Sequence: 3, Tick: 250, Kind: "actors_conversed", ActorID: a, Payload: EventPayload{Target: "town/someone-else"}},
		{Sequence: 4, Tick: 700, Kind: "actor_waited", ActorID: player},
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
	if q := quiet(); len(q) != 2 || q[0].From != 0 || q[0].To != 200 || q[1].From != 200 || q[1].To != 700 {
		t.Fatal("the talk at 200 didn't end the quiet, or another's talk did:", q)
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

// A long quiet stretch after a morning out is told by its parts, not as
// “the day” (the large town's first day: the café and the tailor's, then
// home). A stretch from the start of the story is still a day.
func TestQuietAfterAMorningOutIsntTheDay(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, _ := unrelated(t, b)
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "" })
	at := func(hour, minute int64) int64 { return (hour-7)*60 + minute } // Tick 0 is 7:00.
	parts := func(events []Event) (got []string) {
		story, err := b.Story(player, visitOf(events))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range story {
			if m.Quiet {
				got = append(got, m.Part)
			}
		}
		return got
	}
	out := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_waited", ActorID: player},
		{Sequence: 2, Tick: at(9, 13), Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: a}},
		{Sequence: 3, Tick: at(20, 6), Kind: "actor_waited", ActorID: player},
	}
	if got := parts(out); len(got) != 2 || got[0] != QuietAfternoon || got[1] != QuietEvening {
		t.Fatal("9:13 to 20:06 after a talk should be the afternoon and the evening:", got)
	}
	home := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_waited", ActorID: player},
		{Sequence: 2, Tick: at(20, 6), Kind: "actor_waited", ActorID: player},
	}
	if got := parts(home); len(got) != 1 || got[0] != QuietDay {
		t.Fatal("7:00 to 20:06 from the start should be the day:", got)
	}
}
