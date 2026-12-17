// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// postTo introduces the player to someone beside them, asks for their
// address and posts them a letter.
func postTo(t *testing.T, c *Coordinator, porter string) letter {
	t.Helper()
	const player = "town/player"
	act := func(kind ActionKind, args ActionArgs) {
		t.Helper()
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("post-", c.clock.Tick()), kind, args)); r.Status != "accepted" {
			t.Fatal(kind, r)
		}
	}
	act(ActionIntroduce, ActionArgs{Target: porter})
	act(ActionSpeak, ActionArgs{Target: porter, Speech: askAddress})
	act(ActionPost, ActionArgs{Target: porter, Body: "Is the blue spoon yours?"})
	if len(c.town.Letters) != 1 {
		t.Fatal(c.town.Letters)
	}
	return c.town.Letters[0]
}

func deliveredAt(c *Coordinator) int64 {
	for _, e := range c.History() {
		if e.Kind == "letter_delivered" {
			return e.Tick
		}
	}
	return 0
}
