// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func intents(choices []DialogueChoice) map[string]int {
	got := map[string]int{}
	for _, c := range choices {
		got[c.Line.Intent]++
	}
	return got
}

func mustObserve(t *testing.T, b *Town, id string) Observation {
	t.Helper()
	view, err := b.Observe(Scope{"town", "main"}, id)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// quietTable waits until nobody at the table spoke on the last turn, so no
// cut-in is on offer (cut_in.go).
func quietTable(t *testing.T, c *Coordinator) {
	t.Helper()
	for range 30 {
		choices, err := c.TableChoices("town/player")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent }) {
			return
		}
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	t.Fatal("the table never fell quiet")
}
