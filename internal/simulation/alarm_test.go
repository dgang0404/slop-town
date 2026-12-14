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
	for minute := range 2*60 + 20 { // To 9:20, the station open and its officers about.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	// Stand beside an officer out on the street, so they're sure to hear.
	b := c.town
	var officer string
	for _, id := range staffOf(b.station()) {
		if b.outdoors(b.Entities[id].Placement.Cell) {
			officer = id
		}
	}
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
	came := false
	for minute := range answerFor {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("after-", minute), ActionWait, ActionArgs{}))
		if strings.Contains(r.Message, "“What's the trouble?”") {
			came = true
			break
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
