// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCrowdedPassage(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, brawlPack(t))
	b := c.town
	id := b.playerID()
	at := b.homeOf(id).Outside
	moveTo(b, id, Placement{Cell: at})
	dest, dir, ok := b.routeStep(at, func(pos CellPosition) bool { return pos != at && b.outdoors(pos) && !b.frontDoorway(pos) })
	if !ok {
		t.Fatal("missing walk")
	}
	var others []string
	for i := 1; i <= 5; i++ {
		other := b.TownsfolkID(i)
		e := b.Entities[other]
		e.Asleep, e.Seated, e.Dead = false, false, false
		e.Placement = Placement{Cell: dest}
		b.Entities[other] = e
		others = append(others, other)
	}
	if !b.spreadCrowd() {
		t.Fatal("no space")
	}
	if !b.NeedsExcuse(id, dir) {
		t.Fatal("missing excuse")
	}
	e, fail := b.move(id, b.Entities[id], dir)
	if fail != nil || e.yieldID == "" {
		t.Fatal(fail)
	}
	if b.Entities[e.yieldID].Placement.Cell != dest {
		t.Fatal("moved before accepting")
	}
	// Making room must not move a participant out of a live contest.
	b.Contests = map[string]Contest{"archery": {Name: "archery", Players: [2]string{e.yieldID}}}
	if step, _ := b.move(id, b.Entities[id], dir); step.yieldID == e.yieldID {
		t.Fatal("displaced an archer")
	}
	b.Contests = nil
	b.Fights = []Fight{{Attacker: others[0], Victim: others[1], Tick: b.now}}
	if _, fail := b.move(id, b.Entities[id], dir); fail == nil {
		t.Fatal("walked into a fight")
	}
	b.Fights = nil
	if err := b.applySpatial(&Event{Kind: e.kind, ActorID: id, Payload: e.payload, Tick: b.now}, e, c.clock); err != nil {
		t.Fatal(err)
	}
	if b.Entities[e.yieldID].Placement.Cell != at || b.Entities[id].Placement.Cell != dest {
		t.Fatal("failed to exchange places")
	}
}

func TestCrowdedExit(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, brawlPack(t))
	b := c.town
	id := b.playerID()
	home := b.homeOf(id)
	moveTo(b, id, Placement{Cell: home.Entry})
	for i := 1; i <= 4; i++ {
		other := b.TownsfolkID(i)
		e := b.Entities[other]
		e.Asleep, e.Seated, e.Dead = false, false, false
		e.Placement = Placement{Cell: home.Outside}
		b.Entities[other] = e
	}
	p := spatialProposal(c, "exit", ActionGoOut, ActionArgs{})
	e, fail := b.resolveSpatial(id, p)
	if fail != nil || e.yieldID == "" || e.yieldAt.FloorID != home.Outside.FloorID || e.yieldAt == home.Outside {
		t.Fatal("blocked exit", fail, e.yieldID, e.yieldAt)
	}
	b.Fights = []Fight{{Attacker: b.TownsfolkID(1), Victim: b.TownsfolkID(2), Tick: b.now}}
	if _, fail := b.resolveSpatial(id, p); fail == nil {
		t.Fatal("went outside into a fight")
	}
}
