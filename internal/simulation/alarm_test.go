// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A shout for help is heard within earshot, and an officer who hears it
// comes and asks what the trouble is; then they go back to their day.
func TestShoutForHelp(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, nil)
	// Until an officer is out on the street: their shifts and days off are
	// their own (days_off.go).
	var officer string
	b := c.town
	for minute := 0; officer == "" && minute < 2*minutesPerDay; minute++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		for _, id := range staffOf(b.station()) {
			_, _, start, end, ok := b.workShiftOf(id)
			if minute := b.ClockMinute(c.clock.Tick()); b.outdoors(b.Entities[id].Placement.Cell) && ok && !b.offWork(id, townDay(c.clock.Tick())) && minute >= start && minute < end {
				officer = id
			}
		}
	}
	// Stand beside them, so they're sure to hear.
	if officer == "" {
		t.Fatal("no officer on the street")
	}
	moveTo(b, player, Placement{Cell: b.Entities[officer].Placement.Cell})
	r := c.Submit(player, spatialProposal(c, "shout", ActionShout, ActionArgs{}))
	if r.Status != "accepted" || !strings.HasPrefix(r.Message, "You shout for help!") {
		t.Fatal(r.Status, r.Message)
	}
	if !slices.ContainsFunc(c.town.Callouts, func(o Callout) bool { return o.Officer == officer && o.Caller == player }) {
		t.Fatal("the officer didn't hear it", c.town.Callouts)
	}
	// Every officer who heard comes, on duty or not (days_off.go).
	came := false
	for minute := 0; minute < c.town.number(answerFor) && (!came || len(c.town.Callouts) != 0); minute++ {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("after-", minute), ActionWait, ActionArgs{}))
		if strings.Contains(r.Message, "“What's the trouble?”") {
			came = true
		}
	}
	if !came || len(c.town.Callouts) != 0 {
		t.Fatal("no officer came", c.town.Callouts)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}
