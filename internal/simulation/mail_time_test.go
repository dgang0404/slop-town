// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// postToPorter introduces the player to the porter, asks for their address
// and posts a letter, the way the mail test does on the 24-turn day.
func postToPorter(t *testing.T, c *Coordinator) letter {
	t.Helper()
	const player, porter = "town/player", "town/porter"
	act := func(kind ActionKind, args ActionArgs) {
		t.Helper()
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("post-", c.clock.Tick()), kind, args)); r.Status != "accepted" {
			t.Fatal(kind, r)
		}
	}
	act(ActionWait, ActionArgs{})
	act(ActionWait, ActionArgs{})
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

// On town time a letter takes three hours to arrive, as three turns did on
// the 24-turn day. Earlier saves keep three turns.
func TestLettersTakeThreeHours(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ClockRules < mailOnTownTime || c.town.mailDelay() != 180 {
		t.Fatal(c.town.ClockRules)
	}
	sent := postToPorter(t, c)
	waitUntilTick(t, c, sent.Tick+179)
	if deliveredAt(c) != 0 || c.town.Letters[0].Delivered {
		t.Fatal("the letter arrived early")
	}
	// The save checks the envelope against the three hours.
	early := *c.town
	early.Letters = []letter{c.town.Letters[0]}
	early.Letters[0].Delivered = true
	if err := early.validateCorrespondence(c.clock.Tick()); err == nil {
		t.Fatal("accepted a letter delivered before its time")
	}
	waitUntilTick(t, c, sent.Tick+180)
	if got := deliveredAt(c); got != sent.Tick+180 || !c.town.Letters[0].Delivered {
		t.Fatal(got, sent.Tick+180)
	}
	if err := c.town.validateCorrespondence(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}

	for _, rules := range []int{-1, plantsOnTownTime} {
		older, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: rules >= 0}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		if rules >= 0 {
			older.town.ClockRules = rules
		}
		sent := postToPorter(t, older)
		waitUntilTick(t, older, sent.Tick+mailTurns)
		if got := deliveredAt(older); got != sent.Tick+mailTurns {
			t.Fatal(rules, got)
		}
	}
}
