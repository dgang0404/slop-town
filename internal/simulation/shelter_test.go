// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// TestTheShelter: every sized town has one, open at any hour to anyone. The
// player sleeps there and wakes, eats there, and is never turned away; a
// townsperson short of money and alone goes there to bed by themselves.
func TestTheShelter(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 6; seed++ {
		for _, size := range []string{TownVillage, TownLarge} {
			made, err := fullTown(TownSetup{Town: size}).NewCoordinator(Scope{"town", "main"}, seed)
			if err != nil {
				t.Fatal(err)
			}
			b := made.town
			z := b.publicPlace(shelterKind)
			if z == nil || !b.openAt(z, tickAt(2, 3*60)) {
				t.Fatal(seed, size, "no shelter open at three in the morning")
			}
			if err := b.Validate(); err != nil {
				t.Fatal(seed, size, err)
			}
			regulars := 0
			for i := 1; i <= b.townsfolkCount(); i++ {
				if b.shelterRegularOf(b.TownsfolkID(i)) {
					regulars++
				}
			}
			t.Log(seed, size, b.kindOf(z).Name, "warden:", z.Worker != "", "regulars:", regulars)
		}
	}
	c, day := meetingEveningIn(t, 42, TownLarge)
	b := c.town
	me, z := b.playerID(), b.publicPlace(shelterKind)
	moveTo(b, me, Placement{Cell: b.hall().Entry})
	c.clock.tick, b.now = tickAt(day, 23*60), tickAt(day, 23*60)
	if r := c.Submit(me, spatialProposal(c, "s-0", ActionSleep, ActionArgs{})); r.Status == "accepted" || !strings.Contains(r.Message, b.kindOf(z).Name) {
		t.Fatal("not pointed to the shelter:", r.Message)
	}
	b = c.town
	b.now = c.clock.Tick()
	z = b.publicPlace(shelterKind)
	moveTo(b, me, Placement{Cell: z.Entry})
	scene, err := c.Scene(me)
	if err != nil || !strings.Contains(scene.Text, "free to anyone") {
		t.Fatal(err, scene.Text)
	}
	slept := false
	for i := range 12 {
		r := c.Submit(me, spatialProposal(c, "s-"+string(rune('a'+i)), ActionSleep, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if c.town.Entities[me].Asleep {
			slept = true
			break
		}
	}
	if !slept || !c.town.atShelter(me) {
		t.Fatal("never got to bed")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}

	// Someone alone, out of work and out of money.
	c, day = meetingEveningIn(t, 42, TownLarge)
	b = c.town
	guest := ""
	for i := 1; i <= b.townsfolkCount(); i++ {
		if id := b.TownsfolkID(i); !b.isChild(id) && b.livesAlone(id) && !b.worksShifts(id) && !b.Entities[id].Dead {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Skip("nobody alone and out of work")
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Money, e.Asleep, e.WakeAt, e.SleptNight = 0, false, 0, day-1 })
	if !b.shelterGuest(guest) {
		t.Fatal("not a guest")
	}
	scope := Scope{"town", "main"}
	tick := b.bedTick(guest, day)
	for range 240 {
		b.now = tick
		e := b.Entities[guest]
		if e.Asleep {
			break
		}
		effect, ok := b.bedtime(guest, e, tick, func(p Proposal) spatialEffect {
			p.Scope = scope
			effect, fail := b.resolveSpatial(guest, p)
			if fail != nil {
				t.Log(tick, p.Action, fail.message, b.Entities[guest].Placement.Cell)
			}
			return effect
		})
		if ok && effect.entityID == guest {
			b.Entities[guest] = effect.entity
		}
		tick++
	}
	if !b.Entities[guest].Asleep || !b.atShelter(guest) {
		t.Fatal("not asleep at the shelter:", b.Entities[guest].Placement, b.Entities[guest].Asleep)
	}
}
