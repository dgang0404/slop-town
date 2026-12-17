// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func hobbySight(who string) NotebookEntry {
	return NotebookEntry{Tick: 1, SourceSequence: 1, Subject: who, Action: hobbyAction("painting")}
}

func remember(b *Town, id string, entry NotebookEntry) {
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[id] = append(b.Notebooks[id], entry)
}

func TestHobbyShareRestores(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	neighbour := freeTownsperson(b)
	b.setShare(player, HobbyShare{Who: neighbour, Kind: "painting", Place: b.hobbyPlace(neighbour), Meet: 40, Day: 1, Coming: true})
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.Entities[player].Share != b.Entities[player].Share {
		t.Fatal(err, restored)
	}
	// A town with no share still loads, and a bad kind does not.
	plain := c.town
	plain.setShare(player, HobbyShare{})
	if plain.Entities[player].Share != (HobbyShare{}) {
		t.Fatal(plain.Entities[player].Share)
	}
	saved, err = plain.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	bad := b.Entities[player]
	bad.Share = HobbyShare{Who: neighbour, Kind: "chess"}
	b.Entities[player] = bad
	saved, err = b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("invalid hobby share loaded")
	}
}

func containsHobbyLine(choices []DialogueChoice) bool {
	return hasHobbyIntent(choices, hobbyAskIntent) || hasHobbyIntent(choices, hobbyInviteIntent)
}

func hasHobbyIntent(choices []DialogueChoice, intent string) bool {
	for _, c := range choices {
		if c.Line.Intent == intent {
			return true
		}
	}
	return false
}

func hobbyChoice(choices []DialogueChoice, intent string) DialogueChoice {
	for _, c := range choices {
		if c.Line.Intent == intent {
			return c
		}
	}
	return DialogueChoice{}
}
