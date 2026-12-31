// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A whole fight night: townsfolk come, box, bet and go home, the player boxes
// one of them, no money comes from nowhere, and nobody's in trouble for it.
func TestAFightNight(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, _ := brawlTown(t)
	b := c.town
	day := townDay(c.clock.Tick())
	c.clock.tick = tickAt(day, 14*60) // The gym's open by then (brawl_gym.go).
	b.now = c.clock.Tick()
	b.drawUpRing(day, c.clock.Tick()-c.town.ClockMinute(c.clock.Tick())+int64(b.number(ringStarts))-100)
	if b.Ring == nil || b.validRing() != nil {
		t.Fatal("no fight night", b.Ring)
	}
	first := b.Ring.Bouts[0]
	from := c.clock.Tick() + 40 // This afternoon, so it needn't be waited for.
	for i := range b.Ring.Bouts {
		b.Ring.Bouts[i].From = from
	}
	spot := b.businessOn(b.Ring.Turf).Outside
	if b.turfIndoors(b.Ring.Turf) {
		spot = b.businessOn(b.Ring.Turf).Entry
	}
	come := []string{player, first.A, first.B, b.Ring.Bouts[1].A, b.Ring.Bouts[1].B}
	for n := 1; len(come) < 12; n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.isOfficer(id) && !strings.Contains(strings.Join(come, " ")+" ", id+" ") {
			come = append(come, id)
		}
	}
	for _, id := range come {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Money = false, max(e.Money, 50000)
			if id != player {
				e.TripDay, e.TripKind = day, ringTripKind
			}
		})
		moveTo(b, id, Placement{Cell: spot})
	}
	wanted := len(b.Fights)
	said, bet, entered := "", false, false
	for turn := 0; turn < 260 && c.town.ringOn(c.clock.Tick()); turn++ {
		b := c.town
		var r Result
		i := b.bout()
		x := b.Ring.Bouts[i]
		switch {
		case !entered && b.canEnterRing(player) && b.willBox(player) != "":
			r = submit(ActionEnterRing, ActionArgs{})
			entered = r.Status == "accepted"
		case !bet && x.Called > 0 && x.Began == 0 && b.canBet(player, x.A):
			r = submit(ActionBet, ActionArgs{Target: x.A, Body: "2"})
			if bet = r.Status == "accepted"; !bet {
				t.Fatal("no bet", r)
			}
			if again := submit(ActionBet, ActionArgs{Target: x.A, Body: "2"}); again.Status == "accepted" {
				t.Fatal("bet twice on one bout")
			}
		case b.inBout(player):
			r = submit(ActionAttack, ActionArgs{Target: x.other(player)})
			if r.Status != "accepted" {
				r = submit(ActionWait, ActionArgs{})
			}
		default:
			r = submit(ActionWait, ActionArgs{})
		}
		said += r.Message + "\n"
		if err := c.town.validRing(); err != nil {
			t.Fatal(err)
		}
		for _, x := range c.town.Ring.Bouts { // Every coin staked is paid out, and no more.
			put, paid := int64(0), x.Purse
			for _, s := range x.Stakes {
				put, paid = put+s.Sum, paid+s.Won
			}
			if x.Over > 0 && put != paid {
				t.Fatal("money from nowhere", put, paid, x)
			}
		}
	}
	b = c.town
	fought, bets := 0, 0
	for _, x := range b.Ring.Bouts {
		if x.Began > 0 && x.Over > 0 {
			fought++
		}
		bets += len(x.Stakes)
	}
	for _, x := range b.Ring.Bouts {
		t.Log(x.A, "against", x.B, "lasted", x.Over-x.Began, "won by", x.Winner, "purse", x.Purse, "bets", len(x.Stakes))
	}
	if !entered || !bet || fought < 2 || bets < 3 {
		t.Fatal("entered", entered, "bet", bet, "fought", fought, "bets", bets, "\n"+said)
	}
	knew := 0
	for _, id := range b.sortedActors() {
		for _, n := range b.Notebooks[id] {
			if n.Action != SightBout || n.Reported != 0 {
				continue
			}
			knew++
			if !slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.Winner == n.Subject && x.other(n.Subject) == n.Target && x.Over == n.Tick }) || id == n.Subject || id == n.Target {
				t.Error("a win nobody had", id, n)
			}
			if words := b.observedAct(n, id, player); strings.ContainsAny(words, "{}") || !strings.HasSuffix(words, "at the fights") || !b.worthTelling(n) {
				t.Error("told as", words)
			} else if knew == 1 {
				t.Log("I saw", words)
			}
		}
	}
	if knew == 0 {
		t.Error("nobody remembers who won")
	}
	for _, f := range b.Fights[min(wanted, len(b.Fights)):] {
		for _, x := range b.Ring.Bouts {
			if x.has(f.Attacker) && x.has(f.Victim) {
				t.Fatal("a bout taken for a fight", f)
			}
		}
	}
	for _, want := range []string{"Somebody comes round for bets.", "No more bets.", "Your name goes down", "You put "} {
		if !strings.Contains(said, want) {
			t.Errorf("no %q in:\n%s", want, said)
		}
	}
	if strings.ContainsAny(said, "{}") {
		t.Error("an unfilled line in:\n", said)
	}
	for turn := 0; turn < 40; turn++ {
		submit(ActionWait, ActionArgs{})
	}
	for _, id := range come[1:] {
		if e := c.town.Entities[id]; e.TripKind == ringTripKind && e.aware() && !c.town.onShift(id) { // At work they go once it's done.
			t.Fatal("still there after it's all over", id, e.Placement, e.TripUntil, e.HeldUntil, c.town.ClockMinute(c.clock.Tick()))
		}
	}
}

// The pot pays the winners out of the losers, and hands everything back when
// nobody wins or nobody backed them.
func TestTheRingsPot(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, brawlPack(t)).town
	one, other, w, x, y := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3), b.TownsfolkID(4), b.TownsfolkID(5)
	b.now = tickAt(2, 1200)
	for _, tc := range []struct {
		winner     string
		on         map[string]string
		wins, lost []int64 // For w, x, y after 100, 200 and 303 are bet, and the purse.
		purse      int64
	}{
		{one, map[string]string{w: one, x: one, y: other}, []int64{91, 182, -303}, nil, 30},
		{"", map[string]string{w: one, x: one, y: other}, []int64{0, 0, 0}, nil, 0},
		{one, map[string]string{w: other, x: other, y: other}, []int64{0, 0, 0}, nil, 0},
		{one, map[string]string{w: one, x: one, y: one}, []int64{0, 0, 0}, nil, 0},
	} {
		b.Ring = &Ring{Day: 2, Turf: b.gangTurfs()[0], Bouts: []Bout{{A: one, B: other, From: b.now, Called: b.now, Began: b.now}}}
		had := map[string]int64{}
		for n, id := range []string{w, x, y, one} {
			withTraits(b, id, func(e *SpatialEntity) { e.Money = 1000 })
			had[id] = 1000
			if id != one {
				b.placeStake(0, id, tc.on[id], []int64{100, 200, 303}[n])
			}
		}
		b.settleBout(0, tc.winner, b.now)
		total := int64(0)
		for n, id := range []string{w, x, y} {
			got := b.Entities[id].Money - had[id]
			total += got
			if got != tc.wins[n] {
				t.Error(tc.winner, id, "is up", got, "not", tc.wins[n])
			}
		}
		if got := b.Entities[one].Money - 1000; got != tc.purse {
			t.Error("the purse", got, "not", tc.purse)
		} else if total+got != 0 {
			t.Error("money made or lost", total+got)
		}
	}
}

// A Hard village can put on a bout without booking every possible opponent.
func TestVillageFightNight(t *testing.T) {
	for seed := int64(1); seed <= 32; seed++ {
		c := townWith(t, seed, TownVillage, 0, -1, brawlPack(t))
		b := c.town
		day := int64(2)
		for !b.ringDay(day) {
			day++
		}
		b.now = tickAt(day, int64(b.number(ringWord)))
		b.drawUpRing(day, b.now)
		if b.Ring == nil || b.Ring.Standby == "" {
			continue
		}
		spare := b.Ring.Standby
		if len(b.Ring.Bouts) != 1 || !b.goesToRing(spare, day) || b.validRing() != nil {
			t.Fatal(b.Ring)
		}
		scene := Scene{Observation: mustObserve(t, b, player), tick: b.now - 2}
		if b.FightNight(scene) != "" {
			t.Fatal("announced early")
		}
		scene.tick++
		if b.FightNight(scene) == "" {
			t.Fatal("missing announcement")
		}
		if _, fail := b.planOwnSpot(player, b.Entities[player], "boxing"); fail != nil {
			t.Fatal(fail)
		}
		z := b.businessOn(b.Ring.Turf)
		at := z.Outside
		if b.turfIndoors(z.FloorID) {
			at = z.Entry
		}
		for _, id := range []string{player, spare} {
			withTraits(b, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: at}; e.Asleep = false; e.WakeAt = 0 })
		}
		if !b.canEnterRing(player) || b.willBox(player) != spare {
			t.Fatal("no walk-in opponent", spare)
		}
		t.Log("Hard village", seed, spare, b.Ring.Turf)
		return
	}
	t.Fatal("no small card in 32 villages")
}

func TestWalkInForMissingBoxer(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, brawlPack(t)).town
	b.now = tickAt(6, 20*60)
	b.drawUpRing(6, b.now)
	if b.Ring == nil {
		t.Fatal("no ring")
	}
	z := b.businessOn(b.Ring.Turf)
	at := z.Outside
	if b.turfIndoors(z.FloorID) {
		at = z.Entry
	}
	x := b.Ring.Bouts[0]
	x.From = b.now
	b.Ring.Bouts = []Bout{x}
	for _, id := range []string{player, x.A} {
		withTraits(b, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: at}; e.Asleep = false; e.WakeAt = 0 })
	}
	b.now--
	if b.waitingBoxer(player) != "" {
		t.Fatal("replaced before the start")
	}
	b.now++
	if b.waitingBoxer(player) != x.A {
		t.Fatal("cannot take the vacant place", x)
	}
	b.Ring.Bouts[0].Stakes = map[string]Stake{player: {On: x.A, Sum: 1}}
	if b.waitingBoxer(player) != "" {
		t.Fatal("changed a bet")
	}
	b.Ring.Bouts[0] = x
	b.ringed(Event{Kind: "ring_entered", Tick: b.now, ActorID: player, Payload: EventPayload{Target: x.A}})
	if len(b.Ring.Bouts) != 1 || b.Ring.Bouts[0].other(player) != x.A {
		t.Fatal(b.Ring)
	}
}
