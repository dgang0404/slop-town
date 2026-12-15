// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// strangers finds two grown townsfolk who aren't family and don't like each other.
func unrelated(t *testing.T, b *Town) (string, string) {
	t.Helper()
	for i := 1; i <= b.townsfolkCount(); i++ {
		for j := 1; j <= b.townsfolkCount(); j++ {
			a, o := b.TownsfolkID(i), b.TownsfolkID(j)
			if a != o && !b.isFamily(a, o) && !b.likes(a, o) {
				return a, o
			}
		}
	}
	t.Fatal("everyone is family or friends")
	return "", ""
}

// A strong feeling is kept as a memory and its notebook entry keeps it; a
// faint one isn't; something stronger pushes out the faintest of eight.
func TestFeelingsAreKept(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, o := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) { e.Kept = nil }) // Leave aside what they keep from before the story (history.go).
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[a] = []NotebookEntry{{Tick: 1, SourceSequence: 1, Subject: o, Action: ActionRest}}

	b.remember(Event{Sequence: 1, Tick: 1}, reaction{who: a, feeling: feelPleased, steps: 1, about: o, kind: memoryDrawIn})
	if n := b.Notebooks[a][len(b.Notebooks[a])-1]; n.Feeling != feelPleased || n.Strength != 1 || b.Entities[a].Kept != nil {
		t.Fatal("a faint feeling:", n, b.Entities[a].Kept)
	}
	for n := range maxKept {
		b.remember(Event{Sequence: uint64(10 + n), Tick: int64(10 + n)}, reaction{who: a, feeling: feelLow, steps: 2, about: o, kind: memoryDeath})
	}
	b.remember(Event{Sequence: 30, Tick: 30}, reaction{who: a, feeling: feelIrritated, steps: 2, about: o, kind: memoryLie})
	if kept := b.Entities[a].Kept; len(kept) != maxKept || kept[0].Sequence != 10 {
		t.Fatal("an equal memory pushed one out", kept)
	}
	b.remember(Event{Sequence: 31, Tick: 31}, reaction{who: a, feeling: feelIrritated, steps: 3, about: o, kind: memoryLie})
	kept := b.Entities[a].Kept
	if len(kept) != maxKept || kept[0].Sequence != 11 || kept[maxKept-1].Sequence != 31 || kept[maxKept-1].Strength != 3 {
		t.Fatal("a stronger memory didn't push out the oldest faintest", kept)
	}
	if err := b.validateNotebooks(1); err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}

	// A death in the family is kept at full strength; liking someone adds a step.
	victim := b.TownsfolkID(1)
	family := ""
	for _, id := range b.homeOf(victim).household() {
		if id != victim {
			family = id
		}
	}
	for _, r := range b.reactionsTo(Event{Kind: "body_found", ActorID: victim}) {
		if r.about != victim || r.kind != memoryDeath {
			t.Fatal("the news isn't about the dead", r)
		}
		if r.who == family && b.strength(r) != maxFelt {
			t.Fatal("a death at home kept at", b.strength(r))
		}
	}
}

// Asked what's on their mind, someone with nothing pressing tells their
// strongest memory, and its feeling comes back a step.
func TestTalkingBringsItBack(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, o := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Mood, e.MoodFade = 0, 0
		e.Kept = []KeptMemory{
			{Sequence: 5, Tick: 5, Kind: memoryHelp, About: o, Feeling: feelPleased, Strength: 2},
			{Sequence: 6, Tick: 6, Kind: memoryDeath, About: o, Feeling: feelLow, Strength: 3},
		}
	})
	moveTo(b, player, Placement{Cell: b.Entities[a].Placement.Cell})
	view, _ := b.Observe(c.scope, a)
	x := b.answer(player, view, DialogueChoice{Line: MindLine, Words: b.mindWords()})
	if x.Reply != "I keep thinking about "+b.Entities[o].Name+". I can't believe they're gone." || x.Recalled != 6 {
		t.Fatal(x.Reply, x.Recalled)
	}
	b.advanceGroupFeelings([]Event{{Sequence: 40, Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: a, Dialogue: x}}})
	grief, _ := b.strongestMemory(a)
	if e := b.Entities[a]; e.Mood != -b.recallSteps(a, grief) || len(e.Kept) != 2 {
		t.Fatal("telling it didn't bring the feeling back, or kept the telling", e.Mood, e.Kept)
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 5 })
	if x := b.answer(player, view, DialogueChoice{Line: MindLine, Words: b.mindWords()}); x.Recalled != 0 {
		t.Fatal("something pressing gave way to an old memory", x.Reply)
	}
}

// A memory kept for a week nudges who someone is, once.
func TestMemoriesShapePeople(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, o := unrelated(t, b)
	natures(b, a, 5, 5, 5, 5)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Values = nil
		e.Kept = []KeptMemory{
			{Sequence: 5, Tick: 5, Kind: memoryDeath, About: o, Feeling: feelLow, Strength: 3},
			{Sequence: 6, Tick: 6, Kind: memoryHelp, About: o, Feeling: feelPleased, Strength: 2},
			{Sequence: 7, Tick: 7, Kind: memoryLie, About: o, Feeling: feelIrritated, Strength: 2},
		}
	})
	before := b.Entities[a]
	b.advanceMemories(keptSettles)
	if e := b.Entities[a]; e.Nerves != before.Nerves || e.Kept[0].Settled {
		t.Fatal("a memory settled early")
	}
	for range 2 {
		b.advanceMemories(keptSettles + 10)
	}
	e := b.Entities[a]
	if e.Nerves != before.Nerves+1 || e.Warm != before.Warm+1 || e.Values[valueHonesty] != 1 || !e.Kept[2].Settled {
		t.Fatal("memories didn't shape them once", e.Nerves, e.Warm, e.Values, e.Kept)
	}
	if !strings.Contains(strings.Join(b.MemoriesOf(a), "; "), "death about "+b.Entities[o].Name+", low 3, settled") {
		t.Fatal(b.MemoriesOf(a))
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}

// Broken memories are rejected.
func TestBrokenMemoriesAreRejected(t *testing.T) {
	t.Parallel()
	good := func(b *Town) KeptMemory {
		return KeptMemory{Sequence: 5, Tick: 5, Kind: memoryHelp, About: b.TownsfolkID(2), Feeling: feelPleased, Strength: 2}
	}
	for name, breakIt := range map[string]func(*Town, *KeptMemory){
		"unknown kind":    func(_ *Town, k *KeptMemory) { k.Kind = "cake" },
		"unknown feeling": func(_ *Town, k *KeptMemory) { k.Feeling = "smug" },
		"too faint":       func(_ *Town, k *KeptMemory) { k.Strength = 1 },
		"too strong":      func(_ *Town, k *KeptMemory) { k.Strength = 11 },
		"about nobody":    func(_ *Town, k *KeptMemory) { k.About = "nobody" },
		"no event":        func(_ *Town, k *KeptMemory) { k.Sequence = 0 },
	} {
		b := townWith(t, 1, TownTown, 0, -1, nil).town
		k := good(b)
		breakIt(b, &k)
		withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.Kept = []KeptMemory{k} })
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) {
		for range maxKept + 1 {
			e.Kept = append(e.Kept, good(b))
		}
	})
	if b.Validate() == nil {
		t.Fatal("nine memories were accepted")
	}
	old := feelingsTown(t, 42).town
	withTraits(old, guest, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{{Sequence: 1, Kind: memoryHelp, About: player, Feeling: feelPleased, Strength: 2}}
	})
	if old.Validate() == nil {
		t.Fatal("memories in an older town were accepted")
	}
}
