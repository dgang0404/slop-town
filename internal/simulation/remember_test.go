// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// On seeing someone a kept memory is about, the player recalls the strongest
// one, once a day for each person; nobody else does, and memories from before
// the story, people out of view and older towns bring nothing.
func TestMemoryInTheTelling(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, o := unrelated(t, b)
	withTraits(b, player, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{
			{Sequence: 5, Tick: 5, Kind: memoryLie, About: a, Feeling: feelIrritated, Strength: 2},
			{Sequence: 6, Tick: 6, Kind: memoryHelp, About: a, Feeling: feelPleased, Strength: 3},
			{Sequence: 7, Tick: 7, Kind: memoryDrawIn, About: o, Feeling: feelPleased, Strength: 2},
			{Tick: -seasonMinutes, Kind: memoryHelp, About: o, Feeling: feelPleased, Strength: 4},
		}
	})
	scene := Scene{}
	scene.Details = map[string]VisibleDetail{a: {}}
	lines := b.recallOnMeeting(player, scene, 600)
	if len(lines) != 1 || lines[0].Kind != memoryHelp || lines[0].Who != b.Entities[a].Name {
		t.Fatal("seeing them:", lines)
	}
	if again := b.recallOnMeeting(player, scene, 700); again != nil {
		t.Fatal("recalled twice in a day:", again)
	}
	if next := b.recallOnMeeting(player, scene, 600+minutesPerDay); len(next) != 1 {
		t.Fatal("not recalled the next day:", next)
	}
	scene.Details = map[string]VisibleDetail{o: {}}
	if lines := b.recallOnMeeting(player, scene, 800); len(lines) != 1 || lines[0].Kind != memoryDrawIn {
		t.Fatal("the past or the wrong memory was recalled:", lines)
	}
	if lines := b.recallOnMeeting(a, Scene{Details: map[string]VisibleDetail{player: {}}}, 900); lines != nil {
		t.Fatal("someone else recalled:", lines)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	for name, bad := range map[string]map[string]int64{"nobody": {"nobody": 1}, "no day": {a: 0}, "empty": {}} {
		withTraits(b, player, func(e *SpatialEntity) { e.RecalledDay = bad })
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	old := fullFeelingsTown(t, 42).town
	withTraits(old, player, func(e *SpatialEntity) { e.Kept = nil })
	if lines := old.recallOnMeeting(player, scene, 600); lines != nil {
		t.Fatal("an older town recalled", lines)
	}
}

// A turn tells the memory once, when the person it's about is in view.
func TestATurnRemembers(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	view, _ := c.town.Observe(c.scope, player)
	var someone string
	for _, ref := range view.Targets {
		if c.town.Entities[ref.Ref].Kind == Actor {
			someone = ref.Ref
			break
		}
	}
	if someone == "" {
		t.Skip("nobody in view at the start")
	}
	withTraits(c.town, player, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{{Sequence: 1, Tick: 0, Kind: memoryHelp, About: someone, Feeling: feelPleased, Strength: 3}}
	})
	first := c.Submit(player, spatialProposal(c, "wait-1", ActionWait, ActionArgs{}))
	second := c.Submit(player, spatialProposal(c, "wait-2", ActionWait, ActionArgs{}))
	if len(first.Remembered) != 1 || first.Remembered[0].Who != c.town.called(someone) || len(second.Remembered) != 0 {
		t.Fatal(first.Remembered, second.Remembered)
	}
}
