// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The player goes to work from bed, is told when they're early, and works a
// shift. Having chosen to carry on past a meal, they aren't asked again each
// time one task runs into the next.
func TestAShiftFromBed(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var b *Town
	found := false
	for seed := int64(1); seed <= 20 && !found; seed++ { // A town and a job with a long enough shift on the first day.
		c = villageAt(t, Easy, seed)
		b = c.town
		for n := 1; n <= len(b.Postings) && !found; n++ {
			if err := b.startJob(n); err != nil {
				t.Fatal(err)
			}
			_, _, start, end, ok := b.workShiftOf(player)
			found = ok && !b.offWork(player, 1) && end-start >= 3*60 && start > b.ClockMinute(1)+60
		}
	}
	if !found {
		t.Fatal("nobody has a shift on the first day")
	}
	n := 0
	run := func(action ActionKind, args ActionArgs) (text, status string) {
		for range 12 * 60 {
			n++
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("shift-", n), action, args))
			text += r.Message + "\n"
			status = r.Status
			if r.Status != "accepted" || !r.ContinueWalk {
				return text, status
			}
		}
		t.Fatal(action, "never ended")
		return "", ""
	}
	floor, _, start, end, ok := b.workShiftOf(player)
	if !ok {
		t.Fatal("no shift")
	}
	offersShift := func() bool {
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionWork && o.Args.Until == "shift" })
	}
	if offersShift() {
		t.Fatal("a shift is offered before it starts")
	}
	if text, status := run(ActionWork, ActionArgs{Until: "shift"}); status == "accepted" || !strings.Contains(text, fmt.Sprintf("%02d:%02d", start/60, start%60)) {
		t.Fatal("early, and not told when the shift starts:", text)
	}
	for i := 0; c.town.ClockMinute(c.clock.Tick()) < start; i++ {
		run(ActionWait, ActionArgs{})
	}
	for range 20 { // Stopped on the way, they set off again.
		if c.town.Entities[player].Placement.Cell.FloorID == floor {
			break
		}
		run(ActionGoInto, ActionArgs{Target: "town/work"})
	}
	if at := c.town.Entities[player].Placement.Cell.FloorID; at != floor {
		t.Fatal("didn't get to work:", at, floor)
	}
	withTraits(c.town, player, func(e *SpatialEntity) { e.Hungry = true; e.ToiletBy, e.ToiletWorse = 0, 0 })
	if task, ok := c.town.contractedTask(player); ok { // To their station.
		if spot, ok := c.town.taskSpot(c.town.businessOn(floor), task); ok {
			moveTo(c.town, player, Placement{Cell: spot})
		}
	} else if floor == c.town.InteriorID { // A job at the workplace itself is done at its own stations.
		moveTo(c.town, player, Placement{Cell: c.town.dutySpot(c.town.contractOn(player, 1).Duty.Equipment)})
	}
	if !offersShift() {
		t.Fatal("at their station, and carrying on until something happens isn't offered")
	}
	asked, worked := 0, 0
	for range 200 {
		if c.town.ClockMinute(c.clock.Tick())+1 >= end {
			break
		}
		before := c.clock.Tick()
		text, _ := run(ActionWork, ActionArgs{Until: "shift"})
		worked += int(c.clock.Tick() - before)
		asked += strings.Count(text, "bite to eat") + strings.Count(text, "meal break") + strings.Count(text, "Eat something")
		if c.clock.Tick() == before { // No task to carry on with from this spot.
			break
		}
	}
	t.Log("minutes worked", worked, "asked to eat", asked)
	if worked < 30 {
		t.Fatal("hardly worked", worked)
	}
	if asked > 3 {
		t.Fatal("kept asking about a meal they'd put off:", asked)
	}
}
