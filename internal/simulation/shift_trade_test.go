// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func townForShifts(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownLarge, SeasonDays: RealSeason}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// standBy has somebody awake beside another they're fond of.
func standBy(b *Town, id, by string) {
	e := b.Entities[id]
	e.Asleep, e.BusyWith, e.BusyUntil = false, "", 0
	e.Placement, e.Affection = b.Entities[by].Placement, map[string]int{by: maxAffection}
	b.Entities[id] = e
	e = b.Entities[by]
	e.Asleep = false
	b.Entities[by] = e
}

// shiftPair is the player with a job in a large town, a friend standing by them who's free
// on a day the player works, and that day.
func shiftPair(t *testing.T) (c *Coordinator, me, friend string, day int64) {
	t.Helper()
	c = townForShifts(t, 7)
	b := c.town
	me = b.playerID()
	b.now = tickAt(1, 9*60)
	for d := int64(2); d < coverAhead; d++ {
		for i := 1; i <= b.townsfolkCount(); i++ {
			if id := b.TownsfolkID(i); b.couldCover(id, me, d) && !b.coverSkipped(&ShiftCover{By: id, Day: d}) {
				standBy(b, id, me)
				return c, me, id, d
			}
		}
	}
	t.Fatal("nobody free on a day the player works")
	return nil, "", "", 0
}

// agreed has a shift taken for an offer, without the asking.
func agreed(b *Town, who, by string, day int64, offer CoverOffer) {
	b.shiftsAgreed(Event{Kind: shiftTraded, ActorID: who, Tick: b.now, Payload: coverPayload(coverAsk, by, day, offer)})
}

func TestAShiftWorkedForSomebodyElse(t *testing.T) {
	t.Parallel()
	c, me, friend, day := shiftPair(t)
	b := c.town
	e := b.Entities[me]
	e.Money = 1000
	b.Entities[me] = e
	j, start, end, ok := b.shiftOn(me, day)
	if !ok {
		t.Fatal("no shift")
	}
	agreed(b, me, friend, day, CoverOffer{Kind: offerMoney, Money: 40})
	if _, _, _, still := b.shiftOn(me, day); still || !b.offWork(me, day) || b.offWork(friend, day) {
		t.Fatal("the shift hasn't changed hands")
	}
	b.now = tickAt(day, start+1)
	floor, _, from, to, works := b.workShiftOf(friend)
	if !works || floor != j.Floor || from != start || to != end || b.contractOn(friend, day).Role != j.Role {
		t.Fatal("the friend's day", floor, from, to, works)
	}
	if err := b.validShifts(); err != nil {
		t.Fatal(err)
	}
	mine, theirs, trust := b.Entities[me].Money, b.Entities[friend].Money, b.Entities[me].Trust[friend]
	f := b.Entities[friend]
	f.Attendance.Worked = day
	b.Entities[friend] = f
	b.shiftRounds(tickAt(day, end))
	b.payWages(tickAt(day, end))
	if got := b.Entities[me].Money; got != mine-40 {
		t.Fatal("paid", mine-got)
	}
	if b.Entities[friend].Money <= theirs+40 {
		t.Fatal("no wage for the shift", b.Entities[friend].Money-theirs)
	}
	if b.Entities[friend].Covered[j.Floor] != 1 || b.Entities[me].Trust[friend] <= trust {
		t.Fatal("nobody thinks the better of them")
	}
	b.shiftRounds(tickAt(day+1, 1))
	if len(b.Shifts.Covers) != 0 || b.contractOn(friend, day+7) != nil && b.contractOn(friend, day+7).Floor == j.Floor {
		t.Fatal("still going on", b.Shifts.Covers)
	}
}

func TestNotTurningUpForAShift(t *testing.T) {
	t.Parallel()
	c, me, friend, day := shiftPair(t)
	b := c.town
	_, _, end, _ := b.shiftOn(me, day)
	agreed(b, me, friend, day, CoverOffer{Kind: offerFavour})
	floor := b.covering(friend, day).Job.Floor
	b.now = tickAt(day, end)
	b.shiftRounds(b.now)
	if b.Entities[friend].Covered[floor] >= 0 || b.Entities[me].Trust[friend] >= 0 || b.Entities[friend].Bonds[me].Owed != 0 {
		t.Fatal("nobody minds", b.Entities[friend].Covered, b.Entities[me].Trust[friend])
	}
}

// A favour's owed after, and called in for another shift.
func TestAFavourForAShift(t *testing.T) {
	t.Parallel()
	c, me, friend, day := shiftPair(t)
	b := c.town
	_, _, end, _ := b.shiftOn(me, day)
	agreed(b, me, friend, day, CoverOffer{Kind: offerFavour})
	f := b.Entities[friend]
	f.Attendance.Worked = day
	b.Entities[friend] = f
	b.shiftRounds(tickAt(day, end))
	if b.Entities[friend].Bonds[me].Owed != 1 {
		t.Fatal("no favour owed")
	}
	if _, no := b.readOffer("what I owe you", friend, me, day+1); no != nil {
		t.Fatal(no.message)
	}
	if _, no := b.readOffer("what you owe me", me, friend, day+1); no == nil {
		t.Fatal("a favour nobody owes")
	}
}

// The asking itself, by the player's own words: a better offer never does worse, and the
// price that's named is taken.
func TestAskingSomebodyToTakeAShift(t *testing.T) {
	t.Parallel()
	asked, priced := 0, 0
	for seed := int64(1); seed < 9; seed++ {
		c := townForShifts(t, seed)
		b := c.town
		me := b.playerID()
		b.now = tickAt(1, 9*60)
		e := b.Entities[me]
		e.Money = 1 << 20
		b.Entities[me] = e
		for i := 1; i <= b.townsfolkCount(); i++ {
			who := b.TownsfolkID(i)
			for d := int64(2); d < coverAhead; d++ {
				if !b.couldCover(who, me, d) {
					continue
				}
				standBy(b, who, me)
				if !b.knowsForTalk(me, who) {
					continue
				}
				view := Observation{ObserverID: me}
				r, no := b.planShiftTrade(view, b.Entities[me], ActionArgs{Target: who, Stream: coverAsk, Body: b.dayWords(d), Place: "a favour"})
				if no != nil {
					t.Fatal(no.message)
				}
				asked++
				if r.payload.Verdict != coverAsk+"/more" {
					continue
				}
				priced++
				j, _, _, _ := b.shiftOn(me, d)
				for sum := int64(1); ; sum++ {
					if strings.Contains(r.message, "want "+b.amount(sum)+" for") {
						if !b.takesShift(who, me, d, b.worthOf(CoverOffer{Kind: offerMoney, Money: sum}, b.coverWage(j))) {
							t.Fatal(who, "won't take what they asked for:", r.message)
						}
						break
					}
					if sum > 1<<16 {
						t.Fatal("no price in", r.message)
					}
				}
			}
		}
	}
	if t.Log("asked", asked, "named a price", priced); asked == 0 || priced == 0 {
		t.Fatal("nobody was asked, or nobody named a price")
	}
}

func TestShiftTradeWords(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]ActionArgs{
		"ask Edgar Vega to take my shift Thursday for 5":  {Stream: coverAsk, Target: "Edgar Vega", Body: "thursday", Place: "5"},
		"ask Edgar to take my shift":                      {Stream: coverAsk, Target: "Edgar", Body: "tomorrow"},
		"take Edgar's shift Thursday":                     {Stream: coverTake, Target: "Edgar", Body: "thursday"},
		"take Edgar's shift Thursday for my shift Friday": {Stream: coverTake, Target: "Edgar", Body: "thursday", Place: "my shift friday"},
		"take the shift":                                  {Stream: coverYes},
		"call off the shift Thursday":                     {Stream: coverOff, Body: "thursday"},
	} {
		if got, ok := ShiftTradeWords(said); !ok || got != want {
			t.Error(said, got, ok)
		}
	}
	if _, ok := ShiftTradeWords("take the spoon"); ok {
		t.Error("a spoon's no shift")
	}
}

// Townsfolk ask whoever's by them that could work a shift: the player, and each other.
func TestTownsfolkTradeShifts(t *testing.T) {
	t.Parallel()
	c := townForShifts(t, 7)
	b := c.town
	seen := map[string]int{}
	// A newcomer may know no shift workers. Introduce the player before
	// testing who asks them, leaving schedules and willingness unchanged.
	for _, id := range b.sortedActors() {
		if id != player && b.worksShifts(id) && !b.isStaffMember(id) {
			introduce(b, id, player)
		}
	}
	for d := int64(1); d <= 21; d++ {
		b.now = tickAt(d, 10*60)
		for _, id := range b.sortedActors() {
			if id == b.playerID() || !b.worksShifts(id) || b.isStaffMember(id) {
				continue
			}
			for _, by := range b.sortedActors() {
				if by != id && !b.isChild(by) && b.knowsForTalk(id, by) && b.freeToCover(by, d+1) {
					standBy(b, by, id)
				}
			}
			if effect, ok := b.shiftTurn(id, b.now); ok {
				seen[effect.payload.Verdict]++
				b.Entities[id] = effect.entity
				b.shiftsAgreed(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload})
				if line, asks := b.shiftTradeLine(b.playerID(), Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload}); asks {
					t.Log(line)
					if strings.ContainsAny(line, "{}") || b.AskedForShift() == "" {
						t.Fatal(line)
					}
					b.Shifts.Ask = CoverAsk{}
				}
			}
		}
		if err := b.validShifts(); err != nil {
			t.Fatal(err)
		}
		for i, x := range b.Shifts.Covers {
			for _, y := range b.Shifts.Covers[:i] {
				if x.By == y.By && x.Day == y.Day {
					t.Fatal(x.By, "has two shifts on day", x.Day)
				}
			}
		}
		b.shiftRounds(tickAt(d, 23*60))
	}
	if t.Log(seen); seen[coverAsk] == 0 || seen[coverAsk+"/no"] == 0 || seen[coverAsked] == 0 {
		t.Fatal("not everything happens")
	}
}

// Somebody who's agreed really goes and works it, and whoever they do it for doesn't.
func TestATownspersonWorksTheShiftTheyTook(t *testing.T) {
	t.Parallel()
	for seed := int64(42); seed < 60; seed++ {
		c := villageAt(t, Easy, seed)
		b := c.town
		b.now = tickAt(1, 5*60)
		for _, who := range b.sortedActors() {
			for _, by := range b.sortedActors() {
				if who == b.playerID() || by == b.playerID() || !b.couldCover(by, who, 1) || b.coverSkipped(&ShiftCover{By: by, Day: 1}) {
					continue
				}
				agreed(b, who, by, 1, CoverOffer{Kind: offerFavour})
				floor, end := b.covering(by, 1).Job.Floor, b.covering(by, 1).End
				if floor == b.InteriorID {
					b.Shifts.Covers = nil
					continue
				}
				b.now = 0
				there, away := 0, 0
				for i := 0; c.clock.Tick() <= tickAt(1, end); i++ {
					if r := c.Submit(player, spatialProposal(c, fmt.Sprint("cover-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
						t.Fatal(i, r.Status, r.Message)
					}
					if c.town.Entities[by].Placement.Cell.FloorID == floor {
						there++
					}
					if c.town.Entities[who].Placement.Cell.FloorID == floor {
						away++
					}
				}
				t.Log(seed, by, "for", who, "at", floor, "minutes there", there, "and of theirs", away)
				if c.town.Entities[by].Covered[floor] != 1 || c.town.Entities[by].Attendance.Worked != 1 || there < 60 || c.town.Entities[who].Bonds[by].Owed != 0 || c.town.Entities[by].Bonds[who].Owed != 0 && there == 0 {
					t.Fatal("they never worked it", c.town.Entities[by].Covered, c.town.Shifts)
				}
				if !restores(t, c.town, c) {
					t.Fatal("doesn't restore")
				}
				return
			}
		}
	}
	t.Fatal("nobody in any village could cover")
}

// The player works a townsperson's shift: their hours that day, their work, and their pay.
func TestThePlayerWorksSomebodysShift(t *testing.T) {
	t.Parallel()
	c := townForShifts(t, 7)
	b := c.town
	me := b.playerID()
	b.now = tickAt(1, 9*60)
	for i := 1; i <= b.townsfolkCount(); i++ {
		for day := int64(2); day < coverAhead; day++ {
			who := b.TownsfolkID(i)
			if !b.couldCover(me, who, day) || b.handOf(who) != nil {
				continue
			}
			j, start, end, _ := b.shiftOn(who, day)
			agreed(b, who, me, day, CoverOffer{Kind: offerFavour})
			e := b.Entities[me]
			e.Asleep, e.Placement = false, Placement{Cell: CellPosition{FloorID: j.Floor}}
			b.Entities[me] = e
			b.now = tickAt(day, start+1)
			if says := b.MyShift(Scene{Observation: Observation{ObserverID: me}, tick: b.now}); !strings.Contains(says, fmt.Sprintf("%02d:%02d", start/60, start%60)) {
				t.Fatal(says)
			}
			if z, _, to, on := b.shiftHere(me, b.now); !on || z.FloorID != j.Floor || to != end || !b.employedAt(z, me) {
				t.Fatal("not at work", j, on, to)
			}
			e.Attendance.Worked = day
			b.Entities[me] = e
			had := e.Money
			b.payWages(tickAt(day, end))
			b.shiftRounds(tickAt(day, end))
			if b.Entities[me].Money <= had || b.Entities[me].Bonds[who].Owed != 1 || b.Entities[me].Covered[j.Floor] != 1 {
				t.Fatal("nothing for it", b.Entities[me].Money-had, b.Entities[me].Covered)
			}
			if b.Entities[who].Bonds[me].Owed != 0 {
				t.Fatal("the wrong one owes")
			}
			return
		}
	}
	t.Fatal("no shift for the player to take")
}
