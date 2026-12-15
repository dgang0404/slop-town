// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// visitOf replays a list of events for Beats.
func visitOf(events []Event) func(func(Event) error) error {
	return func(record func(Event) error) error {
		for _, e := range events {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	}
}

// Each kind of beat comes from what the character knew, once for each first,
// in order, and keeps the events it stands for.
func TestBeatsFromWhatTheyKnew(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, o := unrelated(t, b)
	victim := b.TownsfolkID(3)
	bz := b.Businesses[0]
	events := []Event{
		{Sequence: 10, Tick: 100, Kind: "actor_introduced", ActorID: player, Payload: EventPayload{Target: a}},
		{Sequence: 11, Tick: 101, Kind: "actor_introduced", ActorID: a, Payload: EventPayload{Target: player}}, // Not a second first.
		{Sequence: 12, Tick: 102, Kind: "actor_introduced", ActorID: a, Payload: EventPayload{Target: o}},      // Not theirs.
		{Sequence: 20, Tick: 200, Kind: "actor_went_in", ActorID: player, Payload: EventPayload{Target: bz.FloorID}},
		{Sequence: 21, Tick: 260, Kind: "actor_went_in", ActorID: player, Payload: EventPayload{Target: bz.FloorID}}, // Not new.
		{Sequence: 30, Tick: 300, Kind: "door_knocked", ActorID: player, Payload: EventPayload{Target: b.homeOf(a).Door, Destination: b.homeOf(a).Entry}},
		{Sequence: 40, Tick: 1500, Kind: "body_found", ActorID: victim},
		{Sequence: 50, Tick: 1600, Kind: goalReached, ActorID: player, Payload: EventPayload{Goal: goalLearned}},
		{Sequence: 60, Tick: 1700, Kind: "mystery_accused", ActorID: player, Payload: EventPayload{Target: o}},
		{Sequence: 61, Tick: 1701, Kind: "mystery_accused", ActorID: o, Payload: EventPayload{Target: player}},
	}
	b.Notebooks = map[string][]NotebookEntry{player: {
		{Tick: 400, SourceSequence: 70, Subject: o, Action: ActionSpeak, Witness: a, About: victim},
		{Tick: 500, SourceSequence: 71, Subject: a, Action: ActionSpeak, Checked: 70, Denied: true},
		{Tick: 600, SourceSequence: 72, Subject: o, Action: SightExpression, Expression: glancedAway},
		{Tick: 700, SourceSequence: 73, Subject: a, Action: ActionRest, Feeling: feelPleased, Strength: 3},
		{Tick: 800, SourceSequence: 74, Subject: a, Action: ActionRest, Feeling: feelPleased, Strength: 1}, // Too faint.
	}}
	withTraits(b, player, func(e *SpatialEntity) {
		e.Goal = goalLove
		e.Kept = []KeptMemory{
			{Sequence: 40, Tick: 1500, Kind: memoryDeath, About: victim, Feeling: feelLow, Strength: 3},
			{Sequence: 73, Tick: 700, Kind: memoryHelp, About: a, Feeling: feelPleased, Strength: 3}, // Already in the notebook.
			{Tick: -seasonMinutes, Kind: memoryHelp, About: a, Feeling: feelPleased, Strength: 2},    // Before the story.
		}
	})
	beats, err := b.Beats(player, visitOf(events))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, beat := range beats {
		if beat.Kind != BeatHope {
			got = append(got, fmt.Sprint(beat.Kind, " ", beat.With, " ", beat.Place, " ", beat.Events))
		}
	}
	want := []string{
		fmt.Sprint(BeatMet, " ", a, "  [10]"),
		fmt.Sprint(BeatPlace, "  ", bz.FloorID, " [20]"),
		fmt.Sprint(BeatPlace, "  ", b.homeOf(a).FloorID, " [30]"),
		fmt.Sprint(BeatLetIn, " ", a, " ", b.homeOf(a).FloorID, " [30]"),
		fmt.Sprint(BeatRumor, " ", o, "  [70]"),
		fmt.Sprint(BeatLieFound, " ", o, "  [70 71]"),
		fmt.Sprint(BeatSlip, " ", o, "  [72]"),
		fmt.Sprint(BeatFelt, " ", a, "  [73]"),
		fmt.Sprint(BeatDeath, " ", victim, "  [40]"),
		fmt.Sprint(BeatFelt, " ", victim, "  [40]"),
		fmt.Sprint(BeatGoal, "   [50]"),
		fmt.Sprint(BeatAccused, " ", o, "  [60]"),
		fmt.Sprint(BeatAccusedBy, " ", o, "  [61]"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
	hopes := 0
	for _, beat := range beats {
		if beat.Kind == BeatHope {
			hopes++
			if b.DayPull(player, beat.Tick) == "" || len(beat.Events) != 0 || beat.Tick > events[len(events)-1].Tick {
				t.Fatal("a hope without its pull, or before its morning came", beat)
			}
		}
	}
	if hopes != 1 && b.DayPull(player, 0) != "" || hopes > 2 {
		t.Fatal("hopes", hopes)
	}
	if others, _ := b.Beats(o, visitOf(events)); !slices.ContainsFunc(others, func(x Beat) bool { return x.Kind == BeatAccusedBy && x.With == player }) {
		t.Fatal("the accused has no beat of it", others)
	}
}

// In a played mystery, every beat the player has traces to events in the
// history that the player knew of, and the same game gives the same beats.
func TestBeatsInAPlayedMystery(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		if w := b.alibiWitness(player); w == "" || !b.Entities[m.Culprit].aware() {
			continue
		}
		moveTo(b, player, Placement{Cell: b.Entities[m.Culprit].Placement.Cell})
		c.Submit(player, spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: m.Culprit}))
		ask(t, c, m.Culprit, "alibi", LastNightLine)
		moveTo(c.town, player, Placement{Cell: c.town.Entities[m.Culprit].Placement.Cell}) // Feared, they may set off to tell someone (confide.go).
		c.Submit(player, spatialProposal(c, "accuse", ActionAccuse, ActionArgs{Target: m.Culprit, Place: m.Place, Weapon: c.town.Entities[m.Weapon].Name}))
		beats, err := c.StoryBeats(player)
		if err != nil {
			t.Fatal(err)
		}
		history := map[uint64]Event{}
		for _, e := range c.History() {
			history[e.Sequence] = e
		}
		kinds := map[string]bool{}
		for _, beat := range beats {
			kinds[beat.Kind] = true
			for _, seq := range beat.Events {
				e, ok := history[seq]
				if !ok || !c.town.knew(player, e) {
					t.Fatal(seed, "a beat from an event the player didn't know", beat, e)
				}
			}
		}
		// Accusing rightly is the truth named. The alibi was a rumor beat
		// before version 226 (TestAlibiBeat).
		for _, k := range []string{BeatDeath, BeatAlibi, BeatSolved} {
			if !kinds[k] {
				t.Fatal(seed, "no", k, "beat in", beats)
			}
		}
		again, _ := c.StoryBeats(player)
		if fmt.Sprint(again) != fmt.Sprint(beats) {
			t.Fatal(seed, "the same game told other beats")
		}
		return
	}
	t.Fatal("no mystery to play in 12 towns")
}
