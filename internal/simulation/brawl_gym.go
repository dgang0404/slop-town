// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// The boxing gym, with the brawler's pack (docs/plans/mods.md, "Fight clubs
// and boxing"). A town bigger than a village has one, on its own like the
// allotments, with a trainer who keeps it. Anyone grown can pay for a session
// while the trainer's there: “train” inside, or “train with” the trainer. It's
// a lesson like the master's (master.go), so it's half an hour, once a day
// between the two of them, and practises fighting and strength, but never
// past what the trainer knows. There's no asking to be liked first: that's
// what the money's for. Townsfolk with a taste for it go of an evening and
// pay the same, but not on the trainer's day off. Fight nights are held here where there's one (brawl_ring.go).
const (
	gymKind     = "boxing-gym"
	gymTripKind = "gym"
	gymLesson   = "gym_session" // Its Target the trainer, its Value what was paid.
)

// Seeded: each draws its own (seeded_number.go).
var (
	gymTrainer = seededNumber{"gym trainer's fighting", 7, 8} // Below a master's 9 or 10.
	gymKeen    = seededNumber{"gym keen", 29, 35}             // How much of a taste for it makes a regular.
	gymOften   = seededNumber{"gym often", 25, 60}            // Chances in a hundred a regular goes on an evening.
	gymStays   = seededNumber{"gym stays", 45, 80}            // Minutes there, the session and a sit down after.
	gymCosts   = seededNumber{"gym costs, in tenths", 10, 25} // A session, in tenths of a coin.
)

// gym is the town's boxing gym, or nil.
func (b *Town) gym() *Business {
	i := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == gymKind })
	if i < 0 || b.Businesses[i].Shut || !b.brawls() {
		return nil
	}
	return &b.Businesses[i]
}

// addGym opens one with a trainer nobody else has work for, leaving some hands free.
func (b *Town) addGym(chosen int, kinds []BusinessKind, free []int) error {
	if chosen >= 0 || !b.brawls() || !b.sized() || b.Population <= villageLargest || len(free) == 0 ||
		!slices.ContainsFunc(kinds, func(k BusinessKind) bool { return k.ID == gymKind }) {
		return nil
	}
	bz := Business{Kind: gymKind, FloorID: b.shopFloorID(len(b.Businesses), gymKind), Worker: b.TownsfolkID(free[len(free)-1])}
	cells, marks, err := b.shopFloor(bz.FloorID)
	if err != nil {
		return err
	}
	bz.Cells, bz.Entry = cells, marks['e']
	b.Businesses = append(b.Businesses, bz)
	return nil
}

// atGym reports whether someone's in there with it open and the trainer about.
func (b *Town) atGym(id string) bool {
	z := b.gym()
	if z == nil || b.Entities[id].Placement.Cell.FloorID != z.FloorID || !b.openAt(z, b.now) {
		return false
	}
	t := b.Entities[z.Worker]
	return z.Worker != id && t.aware() && t.HeldUntil == 0 && t.Placement.Cell.FloorID == z.FloorID
}

func (b *Town) gymFee() int64 { return max(1, b.coin()*int64(b.number(gymCosts))/10) }

// planSession is someone's session with the trainer.
func (b *Town) planSession(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	no := func(line, fallback string, vars map[string]string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	trainer, fee := b.gym().Worker, b.gymFee()
	vars := map[string]string{"name": b.theName(trainer), "Name": capitalize(b.theName(trainer)), "amount": b.amount(fee)}
	switch {
	case b.isChild(id):
		return no("fail-gym-child", "{Name} shakes their head. “Come back when you're grown.”", vars)
	case actor.LessonDay == townDay(b.now):
		return no("fail-gym-again", "“That's enough for one day,” says {name}. “Let it settle.”", vars)
	case woundWord(actor.Hurt) != "":
		return no("fail-gym-hurt", "“Not like that,” says {name}. “Come back when you've healed.”", vars)
	case actor.Money < fee:
		return no("fail-gym-poor", "A session is {amount}, and you haven't that much on you.", vars)
	}
	actor.Money -= fee
	actor.LessonDay = townDay(b.now)
	b.finishStudy(id, &actor, b.now)
	line := b.packLine("brawl-gym-session", "You pay {name} {amount}. “Hands up. Higher. Again.” By the end of it the bag's swinging, and so are you.")
	if actor.Fighting >= b.Entities[trainer].Fighting {
		line = b.packLine("brawl-gym-bag", "You pay {name} {amount}. There's nothing left they can show you, but the bag's as heavy as ever.")
	}
	b.practice(&actor.Fighting, &actor.FightingPractice, &actor.FightingTick, b.Entities[trainer].Fighting, b.now)
	b.practiseStrength(&actor, b.now)
	actor.BusyWith, actor.BusyUntil = ActionTrain, b.now+b.minutes(lessonMinutes)-1
	return spatialEffect{kind: gymLesson, payload: EventPayload{Target: trainer, Value: uint64(fee)}, entityID: id, entity: actor, message: fillVars(line, vars)}, nil
}

// gymPaid puts a session's money in the gym's till.
func (b *Town) gymPaid(event Event) {
	if z := b.gym(); event.Kind == gymLesson && z != nil {
		z.Money += int64(event.Payload.Value)
	}
}

// gymRegular is whether someone has the taste for it: their temper, their
// strength, what they know of fighting, and the company they keep.
func (b *Town) gymRegular(id string) bool {
	z := b.gym()
	if z == nil || id == z.Worker || !b.isTownsfolk(id) || b.isChild(id) || b.isOfficer(id) {
		return false
	}
	e := b.Entities[id]
	taste := b.temper(id) + e.Strength + int(seededSample(b.Seed, "gym/taste/"+id, 0)%10)
	if b.gangOf(id) >= 0 {
		taste += traitMiddle
	}
	return taste >= b.numberOf(id, gymKeen)
}

// gymTurn is a regular's evening there: in, a session, a while, and home.
func (b *Town) gymTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	z := b.gym()
	day, minute, at := townDay(tick), b.ClockMinute(tick), e.Placement.Cell
	if e.TripKind != gymTripKind {
		if z == nil || minute < tripFrom || minute >= tripLatest || e.TripDay == day || !b.gymRegular(id) || !b.openAt(z, tick) || b.offWork(z.Worker, day) || b.ringOn(tick) ||
			minute < tripFrom+int64(seededSample(b.Seed, "gym/start/"+id, uint64(day))%tripSpread) ||
			!b.chance("gym/goes/"+id, uint64(day), 100, int64(b.numberOf(id, gymOften))) ||
			b.homeAt(at) != b.homeOf(id) || b.onShift(id) || b.grieving(id) || !b.freeForTrip(id) || b.crimeTonight(id) ||
			woundWord(e.Hurt) != "" || e.LessonDay == day || e.Money-b.gymFee() < b.moneyKeptBack(id) {
			return spatialEffect{}, false
		}
		e.TripDay, e.TripKind, e.TripUntil = day, gymTripKind, 0
		b.Entities[id] = e
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if z == nil || e.TripUntil > 0 && tick >= e.TripUntil || !b.openAt(z, tick) {
		if b.gameOf(id) != "" {
			return spatialEffect{}, false // A game is played out first.
		}
		e.TripKind, e.TripUntil = "", 0
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if at.FloorID != z.FloorID {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: z.FloorID}}), true
	}
	if e.TripUntil == 0 {
		e.TripUntil = tick + int64(b.rangeFor("gym/stay/"+id, gymStays.least, gymStays.most))
		b.Entities[id] = e
	}
	if b.atGym(id) && e.LessonDay != day && e.Money-b.gymFee() >= b.moneyKeptBack(id) {
		return act(Proposal{Action: ActionTrain}), true
	}
	return spatialEffect{}, true
}
