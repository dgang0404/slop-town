// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// longWait submits a long wait the way the terminal does: one request per
// turn, counting down the minutes left, until the result stops continuing.
func longWait(t *testing.T, c *Coordinator, actor string, args ActionArgs) (Result, int) {
	t.Helper()
	for turns := 1; ; turns++ {
		r := c.Submit(actor, spatialProposal(c, fmt.Sprint("long-wait-", c.clock.Tick()), ActionWait, args))
		if r.Status != "accepted" {
			t.Fatal(turns, r)
		}
		if !r.ContinueWalk {
			return r, turns
		}
		if turns > 2*minutesPerDay {
			t.Fatal("the wait never ended")
		}
		if args.Minutes > 0 {
			args.Minutes--
		}
	}
}

func TestLongWaitsAreChecked(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	minute, err := (TownSetup{MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	hours, err := (TownSetup{Practice: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		c       *Coordinator
		p       Proposal
		message string
	}{
		{minute, spatialProposal(minute, "negative", ActionWait, ActionArgs{Minutes: -1}), "You can wait up to 720 minutes at a time."},
		{minute, spatialProposal(minute, "too-long", ActionWait, ActionArgs{Minutes: maxWaitMinutes + 1}), "You can wait up to 720 minutes at a time."},
		{minute, spatialProposal(minute, "both", ActionWait, ActionArgs{Minutes: 5, Until: "morning"}), "Wait takes a number of minutes or a time of day."},
		{minute, spatialProposal(minute, "target", ActionWait, ActionArgs{Target: "town/door"}), "Wait takes a number of minutes or a time of day."},
		{minute, spatialProposal(minute, "teatime", ActionWait, ActionArgs{Until: "teatime"}), "That is not a time of day you can wait for."},
		{minute, spatialProposal(minute, "already", ActionWait, ActionArgs{Until: "early morning"}), "It is already early morning."},
		{hours, spatialProposal(hours, "no-clock", ActionWait, ActionArgs{Until: "morning"}), "Without the minute clock, you can only wait a number of turns."},
	} {
		if r := submitUnchanged(t, tc.c, player, tc.p); r.Status != "rejected" || r.Message != tc.message {
			t.Fatal(tc.p.RequestID, r)
		}
	}
}

// In a quiet town a wait runs its full length, one turn per minute.
func TestALongWaitRunsItsLength(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := (TownSetup{MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	r, turns := longWait(t, c, player, ActionArgs{Minutes: 45})
	if turns != 45 || c.clock.Tick() != 45 || strings.Contains(r.Message, "stop") {
		t.Fatal(turns, c.clock.Tick(), r)
	}
	// Waiting until a time of day stops on the first minute of it.
	r, turns = longWait(t, c, player, ActionArgs{Until: "morning"})
	if c.clock.Tick() != 60 || turns != 15 || !strings.HasSuffix(r.Message, "It is morning now.") {
		t.Fatal(turns, c.clock.Tick(), r)
	}
	r, _ = longWait(t, c, player, ActionArgs{Until: "around noon"})
	if c.town.ClockMinute(c.clock.Tick()) != 11*60 || !strings.HasSuffix(r.Message, "It is around noon now.") {
		t.Fatal(c.town.ClockMinute(c.clock.Tick()), r)
	}
	// A wait of one minute is an ordinary wait.
	if r := c.Submit(player, spatialProposal(c, "one", ActionWait, ActionArgs{Minutes: 1})); r.Status != "accepted" || r.ContinueWalk || r.Message != "You wait." {
		t.Fatal(r)
	}
	// On the 24-turn day a long wait counts turns.
	hours, err := (TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if _, turns := longWait(t, hours, player, ActionArgs{Minutes: 30}); turns != 30 || hours.clock.Tick() != 30 {
		t.Fatal(turns)
	}
}

// Something the character notices ends the wait early: here the workers
// introducing themselves and their check-in heard from the doorway.
func TestNoticingSomethingEndsALongWait(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := (TownSetup{Difficulty: Hard, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	stops := 0
	for c.clock.Tick() < 120 {
		start := c.clock.Tick()
		r, turns := longWait(t, c, player, ActionArgs{Minutes: 60})
		if turns < 60 {
			stops++
			if !strings.HasSuffix(r.Message, "You stop waiting.") || c.clock.Tick() != start+int64(turns) {
				t.Fatal(turns, r)
			}
		}
	}
	if stops == 0 {
		t.Fatal("nothing ended a wait")
	}
	var introduced bool
	for _, e := range c.town.Notebooks[player] {
		introduced = introduced || e.Action == ActionIntroduce
	}
	if !introduced {
		t.Fatal("the workers never introduced themselves")
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}
