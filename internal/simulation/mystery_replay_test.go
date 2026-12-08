// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Asked about last night in the morning, someone who saw nothing in the night
// doesn't tell what they've seen since 6:00 as if it were last night.
func TestLastNightEndsAtSix(t *testing.T) {
	checked := 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		if b.ClockMinute(b.nightEnd()) != nightEndMinute || b.nightEnd() <= b.Mystery.CrimeTick {
			t.Fatal(seed, "the night doesn't end at 6:00 after the crime", b.nightEnd())
		}
		m := b.Mystery
		for _, w := range slices.Sorted(maps.Keys(b.Notebooks)) {
			if w == "town/player" || w == m.Victim || w == m.Culprit || len(nightSightings(b, w)) > 0 {
				continue
			}
			morning := false
			for _, e := range b.Notebooks[w] {
				morning = morning || (e.Tick >= b.nightEnd() && e.Reported == 0 && e.isObservation())
			}
			if !morning {
				continue
			}
			checked++
			x := &Exchange{}
			b.answerLastNight(x, "town/player", w)
			if want := b.phrase("clue-last-night-empty", ""); x.Reply != want || x.ReplySource != 0 {
				t.Fatal(seed, w, "a morning sighting told as last night:", x.Reply)
			}
		}
	}
	if checked == 0 {
		t.Fatal("nobody saw something only in the morning in 12 towns")
	}
}

// Something lying indoors is on the floor; on the street, on the ground.
func TestIndoorFloor(t *testing.T) {
	b := mysteryTown(t, 0).town
	street, indoor := CellPosition{}, CellPosition{}
	for y, row := range b.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if !b.isFloorCell(at) {
				continue
			}
			if cell.SpaceID == b.StreetID {
				street = at
			} else {
				indoor = at
			}
		}
	}
	if street == (CellPosition{}) || indoor == (CellPosition{}) {
		t.Fatal("no street or indoor floor", street, indoor)
	}
	if got := b.examineItemOnGroundState(indoor, indoor); !strings.HasPrefix(got, "on the floor") {
		t.Fatal(got)
	}
	if got := b.examineItemOnGroundState(street, street); !strings.HasPrefix(got, "on the ground") {
		t.Fatal(got)
	}
	b.ContentVersion = indoorFloorVersion - 1
	if got := b.examineItemOnGroundState(indoor, indoor); !strings.HasPrefix(got, "on the ground") {
		t.Fatal("an older town changed", got)
	}
}

// A culprit's alibi is a beat of its own in the hearer's story, and still
// counts for Hamlet's questions; before version 226 it was a rumor.
func TestAlibiBeat(t *testing.T) {
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found || !c.town.Entities[c.town.Mystery.Culprit].aware() || c.town.alibiWitness("town/player") == "" {
			continue
		}
		m := c.town.Mystery
		if r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine); r.Status != "accepted" {
			t.Fatal(seed, r)
		}
		alibi := slices.IndexFunc(c.town.Notebooks["town/player"], func(e NotebookEntry) bool { return e.Alibi })
		if alibi < 0 {
			t.Fatal(seed, "no alibi kept")
		}
		told := c.town.Notebooks["town/player"][alibi].SourceSequence
		kind := func() string {
			beats, err := c.StoryBeats("town/player")
			if err != nil {
				t.Fatal(err)
			}
			if i := slices.IndexFunc(beats, func(x Beat) bool { return slices.Contains(x.Events, told) }); i >= 0 {
				return beats[i].Kind
			}
			return ""
		}
		if got := kind(); got != BeatAlibi {
			t.Fatal(seed, "the alibi was told as", got)
		}
		if got := c.town.RecapPlainBeat(BeatAlibi); got != "{Who} told me where they'd been that night." {
			t.Fatal("alibi wording", got)
		}
		i := slices.IndexFunc(plays, func(p Play) bool { return p.ID == "hamlet" })
		if i < 0 || !slices.Contains(plays[i].Stages[1].Beats, BeatAlibi) {
			t.Fatal("Hamlet's questions don't count an alibi")
		}
		c.town.ContentVersion = alibiBeatVersion - 1
		if got := kind(); got != BeatRumor {
			t.Fatal(seed, "an older town changed:", got)
		}
		return
	}
	t.Fatal("no culprit could be asked in 12 towns")
}
