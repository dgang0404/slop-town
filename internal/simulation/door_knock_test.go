// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Somebody who comes to see the player knocks, waits, and comes in or goes away.
func TestAKnockAtTheDoor(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	atHomeAwake(t, c)
	n := 0
	do := func(action ActionKind) Turn {
		n++
		withTraits(c.town, player, func(e *SpatialEntity) { e.Asleep = false })
		r := c.SubmitTurn(player, spatialProposal(c, fmt.Sprint(action, n), action, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(action, r)
		}
		return r
	}
	b, today := c.town, townDay(c.clock.Tick())
	var friend string
	for _, id := range b.sortedActors() {
		if h := b.homeOf(id); b.isTownsfolk(id) && !b.isChild(id) && h != nil && h != b.Home && b.outingStart(id, today) >= 16*60+30 && !b.keepsTable(id) {
			friend = id
			break
		}
	}
	if friend == "" {
		t.Fatal("nobody to visit")
	}
	for c.town.ClockMinute(c.clock.Tick()) < b.outingStart(friend, today)+1 {
		do(ActionWait)
	}
	for _, answer := range []ActionKind{ActionWait, ActionLeaveDoor, ActionLetIn} {
		b := c.town
		withTraits(b, friend, func(e *SpatialEntity) {
			e.Asleep, e.PausedUntil, e.BusyWith, e.BusyUntil = false, 0, "", 0
			e.Placement = Placement{Cell: b.Home.Outside}
			e.Outing, e.OutingDay, e.VisitedDay = seekPrefix+player, today, 0
		})
		if _, failure := b.planSpatial(Observation{ObserverID: player}, Proposal{Action: ActionLetIn}); failure == nil {
			t.Fatal("let nobody in")
		}
		var r Turn
		for range 15 {
			if r = do(ActionWait); c.town.AtDoor != nil {
				break
			}
		}
		if c.town.AtDoor == nil {
			t.Fatalf("no knock: %+v", c.town.Entities[friend].Placement)
		}
		if !strings.Contains(r.Message, "It's nobody you know.") && !strings.Contains(r.Message, "It's ") || strings.ContainsAny(r.Message, "{}") {
			t.Fatal(r.Message)
		}
		if !c.town.StopsBlock(player, r.Scene.Interrupted) {
			t.Fatal("a block goes on through a knock")
		}
		if !restores(t, c.town, c) {
			t.Fatal("it doesn't restore")
		}
		for range 12 {
			r = do(answer)
			t.Log(r.Message)
			if c.town.AtDoor == nil {
				break
			}
		}
		in := c.town.homeAt(c.town.Entities[friend].Placement.Cell) == c.town.Home
		if c.town.AtDoor != nil || in != (answer == ActionLetIn) {
			t.Fatal(answer, c.town.AtDoor, in)
		}
		if answer == ActionLetIn && r.TalkWith != friend {
			t.Fatal("they came in and said nothing", r.TalkWith)
		}
		if answer != ActionLetIn && !strings.Contains(r.Message, "go") {
			t.Fatal(r.Message)
		}
	}
}
