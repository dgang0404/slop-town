// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A wait can end at a time on the clock, and stops there and not before.
func TestWaitingUntilATime(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	want := c.town.ClockMinute(c.clock.Tick()) + 25
	until := fmt.Sprintf("%d:%02d", want/60, want%60)
	for n := range 200 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("until-", n), ActionWait, ActionArgs{Until: until}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		now := c.town.ClockMinute(c.clock.Tick())
		if now == want {
			if r.ContinueWalk || !strings.Contains(r.Message, "It is "+until+" now.") {
				t.Fatal("didn't end:", r.Message)
			}
			break
		}
		if now > want || strings.Contains(r.Message, "It is ") {
			t.Fatal(now, want, r.Message)
		}
	}
	if r := c.Submit(player, spatialProposal(c, "already", ActionWait, ActionArgs{Until: until})); r.Status == "accepted" {
		t.Fatal("waited for now:", r.Message)
	}
	for _, bad := range []string{"24:00", "7:5", "07:30", "7:60", "-1:00", "7:30 ", "lunch"} {
		if r := c.Submit(player, spatialProposal(c, "bad"+bad, ActionWait, ActionArgs{Until: bad})); r.Status == "accepted" {
			t.Error("took", bad)
		}
	}
}
