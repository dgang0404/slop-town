// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func TestTownWard(t *testing.T) {
	for _, seed := range []int64{11, 42, 77} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		z := b.publicPlace("hospital")
		if z == nil || z.Worker == "" || len(z.Helpers) == 0 {
			t.Fatal(seed, "missing ward staff")
		}
		if !restores(t, b, c) {
			t.Fatal(seed, "hospital did not restore")
		}
		for _, p := range []string{b.playerID(), b.TownsfolkID(1)} {
			e := b.Entities[p]
			e.Hurt = 1
			e.HurtTick = b.now
			e.Placement.Cell = z.Entry
			e.Asleep = false
			b.Entities[p] = e
			r, fail := b.careAction(p, "be seen")
			if fail != nil {
				t.Fatal(seed, p, fail)
			}
			b.Entities[p] = b.finishCare(Event{Tick: b.now, ActorID: p, Kind: r.kind, Payload: r.payload})
			end := b.Entities[p].WardUntil
			if end <= b.now {
				t.Fatal("no time on ward")
			}
			b.wardRound(end - 1)
			if b.Entities[p].Hurt == 0 {
				t.Fatal("early discharge")
			}
			b.wardRound(end)
			if x := b.Entities[p]; x.Hurt != 0 || x.WardUntil != 0 || x.Money != e.Money {
				t.Fatal("care must be free and help")
			}
		}
	}
}

func TestWardVisitorsAndRounds(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge, StartingJob: -1}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	z := b.publicPlace("hospital")
	id := b.playerID()
	spare := b.spareGrownUps("ward visitors")
	p := b.TownsfolkID(spare[0])
	for day := int64(1); day <= weekLength; day++ {
		b.now = tickAt(day, 14*60)
		if !b.offWork(z.Worker, day) {
			break
		}
	}
	for _, who := range []string{id, p, z.Worker} {
		e := b.Entities[who]
		e.Asleep = false
		e.ToiletBy, e.ToiletWorse = 0, 0
		e.Placement.Cell = z.Entry
		if who == p {
			e.Hungry = true
			e.Exhausted = true
		}
		if who == id {
			e.Partner = p
		}
		b.Entities[who] = e
	}
	b.admit(p, b.now)
	end := b.Entities[p].WardUntil
	for _, who := range []string{z.Worker, id} {
		opts := b.careChoices(who)
		if len(opts) == 0 {
			t.Fatal("no choice for", who, b.freeForService(who), b.wardVisiting(), b.serviceShift(who) != nil, b.wardContact(who, p))
		}
		r, f := b.careAction(who, opts[0].command)
		if f != nil {
			t.Fatal(f)
		}
		b.Entities[who] = b.finishCare(Event{ActorID: who, Tick: b.now, Kind: r.kind, Payload: r.payload})
	}
	if b.Entities[id].WardVisitor != p || !b.Entities[p].WardTended || b.Entities[p].WardUntil >= end {
		t.Fatal("the visit or the round had no effect")
	}
	b.wardRound(b.Entities[p].WardUntil)
	if b.needsWard(b.Entities[p]) || len(b.Ward) != 0 || b.Entities[id].WardVisitor != "" {
		t.Fatal("incomplete discharge")
	}
}

func TestPlayerHelpsToHospital(t *testing.T) {
	c := dyingTown(t, Hard)
	b := c.town
	p := someone(b, 1)[0]
	z := b.publicPlace("hospital")
	moveTo(b, player, Placement{Cell: z.Outside})
	moveTo(b, p, b.Entities[player].Placement)
	knockDown(b, p, "", c.clock.Tick())
	withTraits(b, player, func(e *SpatialEntity) { e.Strength = 1; e.ToiletBy = 1; e.ToiletWorse = 100 })
	for i := 0; i < 50 && b.Entities[p].WardUntil == 0; i++ {
		cmd := "continue to hospital"
		if i == 0 {
			cmd = "help " + b.nameSeenBy(player, p) + " to hospital"
		}
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("carry-", i), ActionCare, ActionArgs{Body: cmd}))
		b = c.town
		if r.Status != "accepted" {
			t.Fatal(i, r.Message, b.careOptions(player))
		}
	}
	if b.Entities[p].WardUntil == 0 {
		t.Fatal("did not reach ward")
	}
}
