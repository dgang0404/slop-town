// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// tellClerk walks seed 42's player to the second table and tells the clerk
// something the guest does not know.
// porterSitsBy puts the workplace's second worker on the square north of the
// player and has them sit down there: something for the player to tell.
func porterSitsBy(t *testing.T, c *Coordinator) {
	t.Helper()
	porter := workerID(t, c.town, 1)
	at := c.town.Entities["town/player"].Placement
	at.Cell.Y--
	putAt(c, porter, at, false)
	if r := c.Submit(porter, spatialProposal(c, "porter-sits", ActionRest, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
}

func tellClerk(t *testing.T, c *Coordinator) {
	t.Helper()
	const player, clerk = "town/player", "town/clerk"
	walkToTable(t, c)
	porterSitsBy(t, c)
	var share DialogueChoice
	for share.Words == "" && c.clock.Tick() < 24 {
		choices, err := c.DialogueChoices(player, clerk)
		if err != nil {
			t.Fatal(err)
		}
		for _, choice := range choices {
			if choice.Line.Intent == "share" {
				share = choice
				break
			}
		}
		if share.Words == "" {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
		}
	}
	if share.Words == "" {
		t.Fatal("nothing to tell the clerk")
	}
	t.Log("at", c.clock.Tick(), "the player tells the clerk:", share.Words)
	if r := c.Submit(player, spatialProposal(c, "tell-clerk", ActionSpeak, ActionArgs{Target: clerk, Speech: share.Line})); r.Status != "accepted" {
		t.Fatal(r)
	}
}
