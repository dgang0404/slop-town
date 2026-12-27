// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func gymTown(t *testing.T, size string, seed int64) *Coordinator {
	t.Helper()
	setup := fullTown(TownSetup{Town: size, Content: brawlPack(t), Difficulty: Hard})
	c, err := setup.NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestASessionAtTheGym(t *testing.T) {
	t.Parallel()
	if gymTown(t, TownVillage, 42).town.gym() != nil {
		t.Fatal("a gym in a village")
	}
	c := gymTown(t, TownTown, 42)
	b := c.town
	z := b.gym()
	if z == nil {
		t.Fatal("no gym")
	}
	trainer := z.Worker
	if f := b.Entities[trainer].Fighting; f < teachFrom || b.isOfficer(trainer) || b.isChild(trainer) || trainer == b.Master {
		t.Fatal("no trainer", f)
	}
	b.now = tickAt(2, 15*60)
	c.clock.tick = b.now
	fee := b.gymFee()
	for _, id := range []string{player, trainer} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Seated, e.WakeAt, e.Money = false, false, 0, 5*fee
			e.Placement = Placement{Cell: z.Entry}
		})
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Money = fee - 1 })
	if _, failure := b.planSession(player, b.Entities[player]); failure == nil || !strings.Contains(failure.message, "haven't that much") {
		t.Fatal("trained for nothing", failure)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Money = 3 * fee })
	before, till := b.Entities[player], z.Money
	r := c.Submit(player, spatialProposal(c, "train", ActionTrain, ActionArgs{}))
	if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}") || !strings.Contains(r.Message, "You pay") {
		t.Fatal(r)
	}
	t.Log(r.Message)
	b = c.town
	after := b.Entities[player]
	if after.Money != before.Money-fee || b.gym().Money < till+fee {
		t.Error("paid", before.Money, after.Money, "till", till, b.gym().Money, "fee", fee)
	}
	if after.Fighting == before.Fighting && after.FightingPractice == before.FightingPractice {
		t.Error("learned nothing", before.Fighting, after.Fighting)
	}
	for n := 0; c.town.Entities[player].BusyWith == ActionTrain && n < 2*lessonMinutes.most; n++ { // The rest of it.
		c.Submit(player, spatialProposal(c, fmt.Sprint("on-", n), ActionTrain, ActionArgs{}))
	}
	if r := c.Submit(player, spatialProposal(c, "again", ActionTrain, ActionArgs{})); r.Status == "accepted" {
		t.Error("twice in a day", r.Message)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Regulars go of an evening, and pay as the player does. Fight nights are
// held at the gym.
func TestTheGymsRegulars(t *testing.T) {
	t.Parallel()
	c := gymTown(t, TownLarge, 42)
	b := c.town
	regulars := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if b.gymRegular(b.TownsfolkID(n)) {
			regulars++
		}
	}
	t.Log(regulars, "regulars of", b.Population)
	if regulars < 3 || regulars > b.Population/4 {
		t.Error("too few regulars, or too many")
	}
	b.now = tickAt(3, 18*60)
	b.drawUpRing(3, b.now)
	if b.Ring == nil || b.Ring.Turf != b.gym().FloorID || !b.turfIndoors(b.Ring.Turf) {
		t.Error("the fights aren't at the gym", b.Ring)
	}
	for _, turf := range b.gangTurfs() {
		if turf == b.gym().FloorID {
			t.Error("a gang has the gym")
		}
	}
}

func TestAnEveningAtTheGym(t *testing.T) {
	t.Parallel()
	c := gymTown(t, TownTown, 7)
	id, day := "", int64(2)
	b := c.town
	for n := 1; n <= b.townsfolkCount(); n++ {
		who := b.TownsfolkID(n)
		if who == b.gym().Worker || b.isChild(who) || b.isOfficer(who) || b.workplaceOf(who) != nil {
			continue
		}
		id = who
		break
	}
	if id == "" {
		t.Fatal("nobody free")
	}
	z := b.gym()
	for b.offWork(z.Worker, day) {
		day++
	}
	c.clock.tick = tickAt(day, 18*60)
	b.now = c.clock.Tick()
	withTraits(b, z.Worker, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Placement = false, 0, Placement{Cell: z.Entry}
		e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0 // The day so far went by in one step: they've eaten, and rested.
	})
	withTraits(b, id, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Money = false, 0, 1000*b.coin()
		e.TripDay, e.TripKind, e.TripUntil = day, gymTripKind, 0 // They've made up their mind to go.
		e.Outing, e.OutingDay = "", 0
	})
	had := b.Entities[id]
	went := false
	for n := range 150 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(n, r)
		}
		e := c.town.Entities[id]
		went = went || e.LessonDay == day
		if went && e.TripKind == "" {
			break
		}
	}
	e := c.town.Entities[id]
	if !went || e.TripKind != "" {
		t.Error("went", went, "still on", e.TripKind, "at", e.Placement.Cell, "busy", e.BusyWith)
	}
	if had.Money-e.Money < c.town.gymFee() {
		t.Error("didn't pay", had.Money, e.Money)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}
