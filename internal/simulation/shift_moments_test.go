// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Working together (follow-ups.md, part 1): a hand given leaves a favour
// owed, returned by the next hand; a hand refused when owed cools the one
// owed; a running joke grows; a caught slip warms; and the moments come up
// by themselves on a working day, between townsfolk and the player alike.
func TestWorkingTogether(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	a, z := b.TownsfolkID(1), b.TownsfolkID(2)
	b.applyShiftMoment(ShiftMoment{Kind: "hand", A: a, B: z, Done: true}, 600)
	if b.Entities[a].HandSoughtDay != townDay(600) {
		t.Fatal("forgot the request")
	}
	for minute := int64(601); minute < 700; minute++ {
		if x, ok := b.shiftMoment("work", a, z, minute); ok && x.Kind == "hand" {
			t.Fatal("same coworker asked again", x)
		}
	}
	if !b.owes(a, z) {
		t.Fatal("a hand given leaves nothing owed")
	}
	b.applyShiftMoment(ShiftMoment{Kind: "hand", A: z, B: a, Done: true, Returned: true}, 700)
	if b.owes(a, z) || b.owes(z, a) {
		t.Fatal("a favour returned is still owed")
	}
	b.applyShiftMoment(ShiftMoment{Kind: "hand", A: a, B: z, Done: true}, 800)
	for range 6 {
		b.warmTo(z, a)
	}
	cool := b.Entities[z].Affection[a]
	b.applyShiftMoment(ShiftMoment{Kind: "hand", A: z, B: a}, 900)
	if b.Entities[z].Affection[a] >= cool {
		t.Fatal("a favour owed and not given doesn't cool")
	}
	for i := range 4 {
		b.applyShiftMoment(ShiftMoment{Kind: "joke", A: a, B: z, Topic: "the squeaky door"}, int64(1000+i))
	}
	if b.Entities[a].Jokes[z] != 4 || b.Entities[z].Jokes[a] != 4 {
		t.Fatal("a running joke doesn't keep count")
	}
	if line := b.shiftLine(ShiftMoment{Kind: "joke", A: a, B: z, Topic: "the squeaky door"}, b.playerID()); !strings.Contains(line, "only has to mention the squeaky door") {
		t.Fatal("an old joke is told as new:", line)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// On a working morning, things pass between coworkers of their own accord;
// the player on shift is asked for a hand, pitches in, and asks in turn.
func TestShiftMomentsComeUp(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	kinds := map[string]bool{}
	for minute := range 360 { // From waking, through the morning's work.
		c.Submit(me, spatialProposal(c, fmt.Sprint("w-", minute), ActionWait, ActionArgs{}))
	}
	for _, e := range c.History() {
		if e.Kind == "shift_moment" && e.Payload.Shift != nil && e.Payload.Shift.A != me && e.Payload.Shift.B != me {
			kinds[e.Payload.Shift.Kind] = true
		}
	}
	if len(kinds) < 2 {
		t.Fatal("hardly anything passes between coworkers in a morning:", kinds)
	}
	// The player, on shift beside a coworker.
	b = c.town
	b.now = c.clock.Tick()
	for d := townDay(b.now); d < townDay(b.now)+7; d++ {
		if !b.offWork(me, d) {
			_, _, start, _, _ := b.workShiftOf(me)
			at := tickAt(d, start+60) // An hour into the player's next working day.
			c.clock.tick, b.now = at, at
			break
		}
	}
	floor := b.shiftFloor(me)
	here := func(id string) {
		moveTo(b, id, Placement{Cell: b.businessOn(floor).Entry})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.HandAsk, e.HandAskAt, e.WalkWith = false, 0, "", 0, nil
			e.Exhausted, e.Groggy, e.RestedAt, e.WokeAt = false, false, b.now, b.now // The clock skipped their night: rested, or they'd rightly head for the ward (care.go).
		})
	}
	here(me)
	other := ""
	for _, id := range b.sortedActors() {
		if id != me && b.shiftFloor(id) == floor && other == "" {
			here(id)
			if b.onShiftHere(id) {
				other = id
			}
		}
	}
	if !b.onShiftHere(me) || other == "" {
		t.Fatal("the player isn't on shift with anyone this morning")
	}
	withTraits(b, me, func(e *SpatialEntity) { e.HandAsk, e.HandAskAt = other, b.now })
	r := c.Submit(me, spatialProposal(c, "pitch", ActionPitchIn, ActionArgs{}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "You give") || c.town.Entities[me].HandAsk != "" || !c.town.owes(other, me) {
		t.Fatal("pitching in", r.Status, r.Message)
	}
	c.town.now = c.clock.Tick()
	r = c.Submit(me, spatialProposal(c, "ask", ActionAskHand, ActionArgs{Target: other}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "manage alone") && !strings.Contains(r.Message, "gives you a hand") {
		t.Fatal("asking for a hand", r.Status, r.Message)
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
}

// A slow hour turns into a chat, and someone bringing a delivery in from
// another trade may stop for a word, once for each delivery (follow-ups.md,
// part 1; roadmap step 6's leftovers, 23 December 2026).
func TestASlowHourAndADropIn(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	me := c.town.playerID()
	for minute := range 240 { // Into the morning's work.
		c.Submit(me, spatialProposal(c, fmt.Sprint("w-", minute), ActionWait, ActionArgs{}))
	}
	b := c.town
	b.now = c.clock.Tick()
	groups := b.shiftGroups()
	floor := ""
	for f, ids := range groups {
		if bz := b.businessOn(f); bz != nil && len(ids) > 0 && (floor == "" || f < floor) {
			floor = f
		}
	}
	if floor == "" {
		t.Fatal("nobody on shift anywhere")
	}
	bz := b.businessOn(floor)
	for id, e := range b.Entities { // Everyone else out of the shop.
		if e.Kind == Actor && e.Placement.Cell.FloorID == floor && !worksAt(bz, id) && !b.onShiftHere(id) {
			moveTo(b, id, b.Entities[me].Placement)
		}
	}
	if !b.slowHour(bz) {
		t.Fatal("a shop with only its workers in isn't slow")
	}
	a, z, warmed := groups[floor][0], "", false
	withTraits(b, a, func(e *SpatialEntity) { e.SocialWear = 0 }) // Fresh: a worn-out worker warms to nobody (emotional_endurance.go).
	for n := 1; n <= 8 && !warmed; n++ {                          // Some pairs clash, and warm by half steps (kinship.go).
		if z = b.TownsfolkID(n); z == a {
			continue
		}
		before := b.Entities[a].Affection[z]
		b.applyShiftMoment(ShiftMoment{Kind: "chat", A: a, B: z, Floor: floor}, b.now)
		warmed = b.Entities[a].Affection[z] > before
	}
	if !warmed {
		t.Fatal("a chat warms nobody")
	}
	if line := b.shiftLine(ShiftMoment{Kind: "chat", A: a, B: z, Floor: floor}, ""); strings.Contains(line, "{") || !strings.Contains(line, "get talking about") {
		t.Fatal(line)
	}
	// A carrier from elsewhere comes in holding a delivery.
	carrier := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !worksAt(bz, id) && !b.onShiftHere(id) && !b.isChild(id) && id != me {
			carrier = id
			break
		}
	}
	moveTo(b, carrier, Placement{Cell: bz.Entry})
	withTraits(b, carrier, func(e *SpatialEntity) { e.Outgoing = maxStat })
	item := b.GivenID("test-delivery")
	b.Entities[item] = SpatialEntity{Name: "crate", Kind: Item, Placement: Placement{HolderID: carrier}}
	b.Deliveries = append(b.Deliveries, Delivery{Item: item, Carrier: carrier, To: floor, Until: b.now + 60})
	x := b.dropIns(b.now)
	if len(x) != 1 || x[0].A != carrier || x[0].Kind != "dropin" || worksAt(bz, carrier) {
		t.Fatal("no drop-in", x)
	}
	if again := b.dropIns(b.now + 1); len(again) != 0 {
		t.Fatal("a drop-in twice for one delivery")
	}
	if line := b.shiftLine(x[0], x[0].B); strings.Contains(line, "{") || !strings.Contains(line, "with you") {
		t.Fatal(line)
	}
}
