// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"strings"
	"testing"
)

func TestJobsSmallStaff(t *testing.T) {
	var hands, helpers int
	for seed := int64(1); seed <= 16; seed++ {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
		hands += len(b.hands)
		for i := range b.Businesses {
			if !b.notShop(&b.Businesses[i]) {
				helpers += len(b.Businesses[i].Helpers)
			}
		}
	}
	if hands == 0 || helpers == 0 {
		t.Fatal(hands, helpers)
	}
}
func TestHelpersAndHandsWorkShifts(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownCustom, 100, -1, nil)
	b := c.town
	helpers := 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isWorkplace(bz) {
			continue // Its people are its posts and hands, checked below (workplace_staff.go).
		}
		helpers += len(bz.Helpers)
		for _, id := range bz.Helpers { // Each with their own role at the place (roles.go).
			if b.workplaceOf(id) != bz || b.Career(id) != cmp.Or(b.roleName(bz.Kind, roleOf(bz, id)), b.kindOf(bz).Job)+" at the "+b.kindOf(bz).Name || b.homeOf(id) == nil {
				t.Fatal(id, b.Career(id))
			}
		}
	}
	if helpers == 0 || len(b.hands) < 2 {
		t.Fatal("no helpers or hands in a town of 100:", helpers, len(b.hands))
	}
	for _, h := range b.hands {
		if b.Career(h.ID) != h.Role+" at the "+b.Workplace() || b.homeOf(h.ID) == nil {
			t.Fatal(h, b.Career(h.ID))
		}
		// “an apprentice at the workplace”, not “a apprentice”.
		if want := indefinite(h.Role) + " " + h.Role + " at the " + b.Workplace(); b.workRole(h.ID) != want {
			t.Fatal(b.workRole(h.ID), "want", want)
		}
	}
	if indefinite("apprentice") != "an" || indefinite("shop assistant") != "a" {
		t.Fatal("a or an")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// About two in three grown-ups work (version 259), and the town starts
	// fed, housed and with every shop staffed.
	if r := b.Balance(); r.Working < r.GrownUps*2/3-2 || r.Working > r.GrownUps*2/3+2 || r.Hungry != 0 || r.EmptyHomes != 0 || r.Unstaffed != 0 || r.LarderFood == 0 {
		t.Fatalf("%+v", r)
	}
	onShift, offShift, atPost := map[string]int{}, map[string]int{}, map[string]int{}
	delivering := map[string]bool{} // Out with a delivery, or on the way back.
	for minute := range 12 * 60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		now := c.town
		clock := now.ClockMinute(c.clock.Tick())
		// away reports whether someone is out with a delivery, or on their
		// way back from one, which is work too.
		away := func(id string, in bool) bool {
			if now.Entities[id].Carrying != "" {
				delivering[id] = true
			} else if in {
				delivering[id] = false
			}
			return delivering[id]
		}
		for i := range now.Businesses {
			bz := &now.Businesses[i]
			for _, id := range bz.Helpers {
				start, end := now.shiftOf(bz, id)
				in := now.Entities[id].Placement.Cell.FloorID == bz.FloorID
				if now.offWork(id, 1) && now.Entities[id].Outing != "" {
					continue // On their day off, in only on an outing of their own: looking for a friend there, say (seek.go).
				}
				if away(id, in) {
					onShift[id]++ // Out with a delivery, and back (supply_chains.go).
					continue
				}
				if now.Entities[id].LunchAt != "" {
					onShift[id]++ // Out for lunch, and back (lunch_out.go).
					continue
				}
				switch {
				case in && clock >= start+60 && clock < end:
					onShift[id]++
				case in && now.Entities[id].away(c.clock.Tick()):
				// A break can finish after closing. Check departure when it ends.
				case in && strings.HasPrefix(now.Entities[id].Outing, seekPrefix):
				// Back after their shift, to see a friend there (seek.go).
				case in && clock > end && now.Entities[id].BusyWith == ActionStudy:
				// Stayed on after their shift with a book (reading.go).
				case in && (clock > end+5 || clock < start-60):
					offShift[id]++
				}
			}
		}
		for i := range now.hands {
			h := &now.hands[i]
			start, end := now.handShift(h)
			in := now.inPlace(now.Entities[h.ID].Placement.Cell, now.InteriorID)
			if away(h.ID, in) {
				onShift[h.ID]++ // Out with a delivery, and back (supply_chains.go).
				atPost[h.ID]++
				continue
			}
			if post, ok := now.handPost(h); ok && now.Entities[h.ID].Placement.Cell == post && clock >= start+60 && clock < end {
				atPost[h.ID]++
			}
			switch {
			case in && clock >= start+60 && clock < end:
				onShift[h.ID]++
			case in && strings.HasPrefix(now.Entities[h.ID].Outing, seekPrefix):
				// Back after their shift, to see a friend there (seek.go), as a helper may.
			case in && (clock > end+5 || clock < start-60):
				offShift[h.ID]++
			}
		}
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isStation(bz) {
			continue // Its officers walk the streets (law_test.go).
		}
		for _, id := range bz.Helpers {
			start, end := b.shiftOf(bz, id)
			if start >= dayStartMinute+12*60 {
				continue // An evening shift the test doesn't reach.
			}
			if b.offWork(id, 1) {
				if onShift[id] > 0 {
					t.Fatal(id, "came to work on their day off")
				}
				continue // Their day off (days_off.go).
			}
			if want := min(end, dayStartMinute+12*60) - start - 60; int64(onShift[id]) < want-30 || offShift[id] > 0 {
				t.Fatal(id, "worked", onShift[id], "of", want, "minutes of their shift, and", offShift[id], "outside it")
			}
		}
	}
	for i := range b.hands {
		h := &b.hands[i]
		if b.offWork(h.ID, 1) {
			if onShift[h.ID] > 0 {
				t.Fatal(h.ID, "worked on a free day")
			}
			continue
		}
		start, end := b.handShift(h)
		if want := min(end, dayStartMinute+12*60) - max(start, dayStartMinute) - 60; start < dayStartMinute+12*60 && (int64(onShift[h.ID]) < want-30 || offShift[h.ID] > 0 || int64(atPost[h.ID]) < want-45) { // A front hand steps off their post to meet someone at the door: still at work.
			t.Fatal(h, "worked", onShift[h.ID], "of", want, "minutes of their shift,", atPost[h.ID], "at their post, and", offShift[h.ID], "outside it")
		}
		// Their work trains the stats it uses.
		before, after := b.Entities[h.ID], c.town.Entities[h.ID]
		for _, stat := range c.town.handPractice(h) {
			_, s0, _ := before.statPractice(stat)
			_, s1, _ := after.statPractice(stat)
			if l, _, _ := after.statPractice(stat); start < dayStartMinute+12*60 && *l > 0 && *s1 <= *s0 {
				t.Fatal(h, "had no practice at", stat)
			}
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// Everyone who works a shop goes to their own task's spot on their shift,
// the bench, the desk, the chair or the supplies, and back by the door in
// between, each on their own rhythm; at it they train their task's own stats
// (place_work.go, full-town-cleanup.md, step 3, part 4, pieces 4 and 5).
func TestEveryoneWorksTheirOwnSpot(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownCustom, 100, -1, nil)
	b := c.town
	workers := map[string]*Business{}
	before := map[string]int{}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		for _, id := range staffOf(bz) {
			task, spot, ok := b.workSpot(bz, id)
			if !ok || spot == bz.Entry {
				continue // Serving or watching by the door, as before.
			}
			workers[id] = bz
			e := b.Entities[id]
			_, sessions, _ := e.statPractice(task.Duty.Practice[0])
			before[id] = *sessions
		}
	}
	atSpot, atDoor := map[string]bool{}, map[string]bool{}
	for minute := range 8 * 60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		now := c.town
		for id, bz := range workers {
			_, spot, _ := now.workSpot(bz, id)
			switch now.Entities[id].Placement.Cell {
			case spot:
				atSpot[id] = true
			case bz.Entry:
				atDoor[id] = true
			}
		}
	}
	both, trained := map[string]int{}, map[string]int{}
	for id, bz := range workers {
		task, _, _ := c.town.workSpot(bz, id)
		if atSpot[id] && atDoor[id] {
			both[task.Duty.Equipment]++
		}
		e := c.town.Entities[id]
		if _, sessions, _ := e.statPractice(task.Duty.Practice[0]); *sessions > before[id] {
			trained[task.Duty.Equipment]++
		}
	}
	// This town's one desk is the post office's, whose postmaster is mostly
	// out on the round (post_round.go), so a desk or a chair will do.
	if both["bench"] == 0 || trained["bench"] == 0 || both["supplies"] == 0 || trained["supplies"] == 0 || both["desk"]+both["chair"] == 0 || trained["desk"]+trained["chair"] == 0 {
		t.Fatal(len(workers), "working away from the door; at both their spot and the door:", both, "trained:", trained)
	}
}
