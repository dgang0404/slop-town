// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func examplePack() Pack {
	return Pack{
		Ref:             PackRef{"example", 1},
		BasementReasons: &ListEdit[HardLuck]{Entries: []HardLuck{{"lost-bet", "You lost a bet, and the {host} took you in."}}},
		Keepsakes:       &ListEdit[Keepsake]{Mode: ListAdd, Entries: []Keepsake{{"spyglass", "brass spyglass", "You look through the spyglass and see yourself."}}},
		QuestWants:      &ListEdit[QuestWant]{Mode: ListChange, Entries: []QuestWant{{"wooden-spoon", "recipe book"}}},
	}
}

// A pack's list adds to the base list by default, can change base entries by
// ID, or can replace the whole list; packs apply in order.
func TestComposeContent(t *testing.T) {
	t.Parallel()
	c, err := ComposeContent([]Pack{examplePack()})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.BasementReasons) != len(basementReasons)+1 || c.BasementReasons[len(basementReasons)].ID != "lost-bet" ||
		len(c.Keepsakes) != len(keepsakes)+1 || c.QuestWants[0] != (QuestWant{"wooden-spoon", "recipe book"}) || len(c.QuestWants) != len(questWants) ||
		!slices.Equal(c.Packs, []PackRef{{"example", 1}}) {
		t.Fatal(c)
	}
	if basementReasons[0].ID != "flood" || questWants[0].Item != "wooden spoon" {
		t.Fatal("composing changed the base game's lists")
	}
	second := Pack{Ref: PackRef{"second", 2}, Keepsakes: &ListEdit[Keepsake]{Mode: ListReplace, Entries: []Keepsake{{"pebble", "smooth pebble", "You see yourself in the pebble's shine."}}}}
	c, err = ComposeContent([]Pack{examplePack(), second})
	if err != nil || len(c.Keepsakes) != 1 || c.Keepsakes[0].ID != "pebble" || len(c.BasementReasons) != len(basementReasons)+1 {
		t.Fatal(c, err)
	}
	// No packs is the base game's lists.
	if c, err := ComposeContent(nil); err != nil || !slices.Equal(c.BasementReasons, basementReasons) || len(c.Packs) != 0 {
		t.Fatal(c, err)
	}
}

// Every entry is checked, whatever a pack says.
func TestComposeContentRejectsBadPacks(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]Pack{
		"bad pack ID":         {Ref: PackRef{"../up", 1}},
		"no version":          {Ref: PackRef{"pack", 0}},
		"add an existing ID":  {Ref: PackRef{"pack", 1}, BasementReasons: &ListEdit[HardLuck]{Entries: []HardLuck{{"flood", "A flood, and the {host} helped."}}}},
		"change a missing ID": {Ref: PackRef{"pack", 1}, BasementReasons: &ListEdit[HardLuck]{Mode: ListChange, Entries: []HardLuck{{"meteor", "A meteor, and the {host} helped."}}}},
		"unknown mode":        {Ref: PackRef{"pack", 1}, Keepsakes: &ListEdit[Keepsake]{Mode: "merge", Entries: []Keepsake{{"a", "a", "a"}}}},
		"no entries":          {Ref: PackRef{"pack", 1}, Keepsakes: &ListEdit[Keepsake]{Mode: ListReplace}},
		"bad entry ID":        {Ref: PackRef{"pack", 1}, Keepsakes: &ListEdit[Keepsake]{Entries: []Keepsake{{"Big Mirror", "mirror", "You look."}}}},
		"control character":   {Ref: PackRef{"pack", 1}, Keepsakes: &ListEdit[Keepsake]{Entries: []Keepsake{{"bell", "bell\x1b[2J", "You ring it."}}}},
		"line break":          {Ref: PackRef{"pack", 1}, Keepsakes: &ListEdit[Keepsake]{Entries: []Keepsake{{"bell", "bell", "You ring it.\nAgain."}}}},
		"other placeholder":   {Ref: PackRef{"pack", 1}, BasementReasons: &ListEdit[HardLuck]{Entries: []HardLuck{{"fire", "A fire, and {player} moved in."}}}},
		"too long":            {Ref: PackRef{"pack", 1}, QuestWants: &ListEdit[QuestWant]{Entries: []QuestWant{{"long", strings.Repeat("a", 41)}}}},
		"empty text":          {Ref: PackRef{"pack", 1}, QuestWants: &ListEdit[QuestWant]{Entries: []QuestWant{{"empty", ""}}}},
		"repeated in pack":    {Ref: PackRef{"pack", 1}, QuestWants: &ListEdit[QuestWant]{Mode: ListReplace, Entries: []QuestWant{{"a", "spoon"}, {"a", "fork"}}}},
	} {
		if _, err := ComposeContent([]Pack{p}); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
	if _, err := ComposeContent([]Pack{examplePack(), examplePack()}); err == nil {
		t.Fatal("the same pack twice was accepted")
	}
}

// A town made with packs draws from their lists, saves them with the packs
// that made them, and replays from the save alone.
func TestATownMadeWithPacks(t *testing.T) {
	t.Parallel()
	only := Pack{Ref: PackRef{"only", 1},
		BasementReasons: &ListEdit[HardLuck]{Mode: ListReplace, Entries: []HardLuck{{"lost-bet", "You lost a bet, and the {host} took you in."}}},
		Keepsakes:       &ListEdit[Keepsake]{Mode: ListReplace, Entries: []Keepsake{{"spyglass", "brass spyglass", "You look through the spyglass and see yourself."}}},
		QuestWants:      &ListEdit[QuestWant]{Mode: ListReplace, Entries: []QuestWant{{"book", "recipe book"}}},
	}
	lists, err := ComposeContent([]Pack{only})
	if err != nil {
		t.Fatal(err)
	}
	c, err := (TownSetup{Difficulty: SuperHard, Practice: true, SecondTable: true, MinuteClock: true, Content: lists}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if story := b.HomeStory("town/player"); !strings.HasPrefix(story, "You lost a bet, and the ") {
		t.Fatal(story)
	}
	q := b.Quests[0]
	if q.Want != "book" || b.Entities[q.Reward].Name != "brass spyglass" {
		t.Fatal(q, b.Entities[q.Reward])
	}
	if kind, ok := b.keepsakeOf(b.Entities[q.Reward]); !ok || kind.Use != "You look through the spyglass and see yourself." {
		t.Fatal(kind)
	}
	if !slices.Equal(b.ContentPacks(), []PackRef{{"only", 1}}) {
		t.Fatal(b.ContentPacks())
	}
	if !restores(t, b, c) {
		t.Fatal("a town made with packs doesn't restore")
	}
	// A tampered save is checked like a pack.
	b.Content.Keepsakes[0].Name = "glass\x07"
	if b.Validate() == nil {
		t.Fatal("a tampered keepsake was accepted")
	}
	b.Content.Keepsakes[0].Name = "brass spyglass"
	b.Content.BasementReasons = []HardLuck{{"other", "Another story, and the {host} helped."}}
	if b.Validate() == nil {
		t.Fatal("a home reason missing from the town's list was accepted")
	}
}

// Packs never change a town made without them, and a want the town can't
// supply is never asked for.
func TestWantsMustBeSuppliable(t *testing.T) {
	t.Parallel()
	setup := TownSetup{Difficulty: Hard, Practice: true, SecondTable: true, MinuteClock: true}
	plain, err := setup.Generate("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	base, _ := ComposeContent(nil)
	setup.Content = base
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := c.town.Quests[0], plain.Quests[0]; got.Giver != want.Giver || got.Want != want.Want || got.Reward != want.Reward || len(c.town.Entities) != len(plain.Entities) {
		t.Fatal("the base lists through a pack changed the town")
	}
	golden := Pack{Ref: PackRef{"golden", 1}, QuestWants: &ListEdit[QuestWant]{Mode: ListReplace, Entries: []QuestWant{{"egg", "golden egg"}}}}
	lists, err := ComposeContent([]Pack{golden})
	if err != nil {
		t.Fatal(err)
	}
	c, err = (TownSetup{Difficulty: Hard, Practice: true, SecondTable: true, MinuteClock: true, Content: lists}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil || len(c.town.Quests) != 0 {
		t.Fatal("asked for something the town can't supply", err)
	}
}
