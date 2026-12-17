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
