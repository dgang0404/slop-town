// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"strings"
	"testing"
)

// A beat weighs by its kind, the feeling kept about it, the hope it touches
// and whether it's the first of its kind; a kept feeling is told with the
// beat it was about, not again.
func TestWeighingBeats(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, o := unrelated(t, b)
	victim := b.TownsfolkID(3)
	withTraits(b, player, func(e *SpatialEntity) {
		e.Goal = goalLove
		e.Kept = []KeptMemory{{Sequence: 40, Tick: 400, Kind: memoryDeath, About: victim, Feeling: feelLow, Strength: 3}}
	})
	b.Notebooks = map[string][]NotebookEntry{player: {
		{Tick: 300, SourceSequence: 30, Subject: o, Action: ActionSpeak, Witness: a, About: victim},
		{Tick: 500, SourceSequence: 50, Subject: a, Action: ActionRest, Feeling: feelPleased, Strength: 3},
	}}
	events := []Event{
		{Sequence: 10, Tick: 100, Kind: "actor_introduced", ActorID: player, Payload: EventPayload{Target: a}},
		{Sequence: 20, Tick: 200, Kind: "actor_introduced", ActorID: player, Payload: EventPayload{Target: o}},
		{Sequence: 40, Tick: 400, Kind: "body_found", ActorID: victim},
	}
	story, err := b.Story(player, visitOf(events))
	if err != nil {
		t.Fatal(err)
	}
	weights := map[uint64]StoryMoment{}
	for _, m := range story {
		if !m.Quiet && len(m.Beat.Events) > 0 {
			if _, twice := weights[m.Beat.Events[0]]; twice {
				t.Fatal("told twice:", m.Beat)
			}
			weights[m.Beat.Events[0]] = m
		}
	}
	for seq, want := range map[uint64]int{
		10: beatWeights[BeatMet] + firstWeight + hopeWeight, // The first meeting, for someone hoping for love.
		20: beatWeights[BeatMet] + hopeWeight,
		30: beatWeights[BeatRumor] + firstWeight, // A rumor doesn't touch love.
		40: beatWeights[BeatDeath] + 3 + firstWeight,
		50: 3 + firstWeight + hopeWeight, // A kept feeling of its own.
	} {
		if weights[seq].Weight != want || weights[seq].Mattered != (want >= matteredWeight) {
			t.Fatal(seq, "weighs", weights[seq].Weight, "not", want)
		}
	}
	if d := weights[40].Beat; d.Kind != BeatDeath || d.Feeling != feelLow || d.Strength != 3 {
		t.Fatal("the death didn't carry its feeling", d)
	}
}

// Three hours or more without a beat fold into one quiet moment: which part
// of the day, and where the character spent most of it.
func TestQuietStretches(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, _ := unrelated(t, b)
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "" })
	inside := b.Entities[b.firstBakingWorker()].Placement.Cell
	if b.cellPlace(inside) != b.InteriorID {
		t.Fatal("the baker isn't inside", inside)
	}
	events := []Event{
		{Sequence: 1, Tick: 0, Kind: "actor_moved", ActorID: player, Payload: EventPayload{Destination: inside}},
		{Sequence: 2, Tick: 300, Kind: "actor_introduced", ActorID: player, Payload: EventPayload{Target: a}}, // 12:00.
		{Sequence: 3, Tick: 310, Kind: "actor_went_out", ActorID: player, Payload: EventPayload{Destination: b.streetEnd()}},
		{Sequence: 4, Tick: 700, Kind: "actor_waited", ActorID: player}, // 18:40.
	}
	story, err := b.Story(player, visitOf(events))
	if err != nil {
		t.Fatal(err)
	}
	// Going into the bakery is a first visit, then the quiet morning there.
	if len(story) != 4 || story[0].Beat.Kind != BeatPlace || !story[1].Quiet || story[2].Beat.Kind != BeatMet || !story[3].Quiet {
		t.Fatal(story)
	}
	morning, day := story[1], story[3]
	if morning.Part != QuietMorning || morning.Place != b.InteriorID || morning.From != 0 || morning.To != 300 {
		t.Fatal("the morning:", morning)
	}
	if day.Part != QuietAfternoon || day.Place != b.StreetID || day.From != 300 || day.To != 700 {
		t.Fatal("the afternoon into evening, mostly afternoon (heard_sympathy.go):", day)
	}
	for _, c := range []struct {
		from, to int64
		want     string
	}{
		{0, 300, QuietMorning}, {6 * 60, 9 * 60, QuietAfternoon}, {11 * 60, 14 * 60, QuietEvening},
		{16 * 60, 22 * 60, QuietNight}, {0, 10 * 60, QuietDay}, {0, 2 * minutesPerDay, QuietDays},
	} {
		if got := b.dayPart(c.from, c.to); got != c.want {
			t.Fatal(c, got)
		}
	}
	want := "Day 1 of spring, 7:00  quiet morning until 12:00, mostly at the " + b.workplaceKind()
	if line := b.StoryLine(morning); line != want {
		t.Fatal(line)
	}
}

// In a played village, the story is in order, every quiet stretch is three
// hours or more, and the same game tells the same story.
func TestAPlayedStory(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitMinutes(t, c, minutesPerDay, "day")
	story, err := c.StoryOf(player)
	if err != nil {
		t.Fatal(err)
	}
	quiet := 0
	var at int64
	for _, m := range story {
		tick := m.Beat.Tick
		if m.Quiet {
			quiet++
			tick = m.From
			if m.To-m.From < quietGap || m.Place == "" {
				t.Fatal("a short or placeless quiet stretch", m)
			}
		}
		if tick < at {
			t.Fatal("out of order", m)
		}
		at = tick
	}
	if quiet == 0 {
		t.Fatal("a day of waiting had no quiet stretch", story)
	}
	again, _ := c.StoryOf(player)
	if len(again) != len(story) {
		t.Fatal("the same game told another story")
	}
}

// A goal saved before goals had touches encodes as it did, so saves made then
// still load as canonical.
func TestOldGoalsStayCanonical(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(Goal{ID: "x", Name: "x", Hope: "a", Pull: "b", Done: "c"})
	if err != nil || strings.Contains(string(data), "Touches") {
		t.Fatal(string(data), err)
	}
}

func TestBusyMorningRecallsOnlyPersonalEvents(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	b.Notebooks = make(map[string][]NotebookEntry)
	me, friend, other := b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)
	events := []Event{
		{Tick: 1, ActorID: me, Kind: "plant_watered"},
		{Tick: 2, ActorID: friend, Kind: "actors_conversed", Payload: EventPayload{Target: me}},
		{Tick: 3, ActorID: other, Kind: "item_eaten"},
		{Tick: 4, ActorID: me, Kind: "item_given", Payload: EventPayload{HolderID: friend}},
		{Tick: 250, ActorID: me, Kind: "actor_waited"},
	}
	b.Notebooks[me] = []NotebookEntry{{Tick: 5, Subject: other, Action: ActionOpen}, {Tick: 6, Subject: b.TownsfolkID(3), Action: ActionOpen, Reported: 1}}
	moments, err := b.Story(me, visitOf(events))
	if err != nil {
		t.Fatal(err)
	}
	got := b.dayRecap(me, moments, townDay(1))
	if len(got) != 4 || got[0].Kind != "plant_watered" || got[1].Who != b.called(friend) || got[2].Kind != "item_given" || got[3].Who != b.called(other) {
		t.Fatalf("recap: %+v", got)
	}
}
