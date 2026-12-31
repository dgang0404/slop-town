// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
)

// Fight nights, with the brawler's pack (docs/plans/mods.md, "Fight clubs and
// boxing"). One evening a week there are bouts at the
// boxing gym (brawl_gym.go), or with none at a gang's place, or a corner
// where there's no gang either: up to two between townsfolk, and more for anyone who puts
// their name down, the player included. A bout is agreed, so it's fought with
// the same blows as any fight and nobody thinks the worse of anyone, and the
// law isn't called. It stops when one of them is badly hurt, gives in or
// walks off, or goes to whoever's in better shape when time's up.
//
// Those watching bet. All of it goes in one pot: those who backed the winner
// have their own back and share the losing side's, less a tenth that goes to
// the winner. So no money comes from nowhere.
const (
	ActionEnterRing ActionKind = "enter_ring"
	ActionGiveIn    ActionKind = "give_in"
	ActionBet       ActionKind = "bet" // Target is who on, Body the sum as typed.

	ringTripKind = "ring"
	boutWon      = "bout_won" // By whoever has it, its Target the one they beat.
	ringPurse    = 10         // The winner has one part in this many of what the losing side bet.
	ringStops    = 3          // A bout stops at one part in this many of someone's health.
	ringSoft     = 2          // A blow in a bout does one part in this many of its harm: gloves on, or fists wrapped.
	ringMost     = 4          // Bouts in a night.
	ringNamed    = 3          // Wins it takes to have a name for it.
)

// Seeded: each draws its own (seeded_number.go).
var (
	ringStarts = seededNumber{"ring starts", 19*60 + 30, 20*60 + 15} // When the first bout is due.
	ringWord   = seededNumber{"ring word", 12 * 60, 17 * 60}         // When word of it goes round.
	ringCalled = seededNumber{"ring called", 6, 10}                  // Minutes to bet in, once two are called.
	ringWaits  = seededNumber{"ring waits", 15, 25}                  // How long it waits for someone who hasn't come.
	ringLasts  = seededNumber{"ring lasts", 12, 20}                  // Minutes a bout may last.
	ringDraws  = seededNumber{"ring draws", 5, 30}                   // Chances in a hundred that someone goes to watch.
	ringBets   = seededNumber{"ring bets", 20, 80}                   // And that they bet on a bout.
)

// Ring is this week's fight night.
type Ring struct {
	Day     int64
	Turf    string // The place it's at, or whose door it's outside, as a gang's.
	Bouts   []Bout
	Standby string `json:",omitempty"` // A willing visitor for a walk-in bout in a small town.
}

// Bout is one fight of the night. Its times are ticks, 0 for not yet.
type Bout struct {
	A, B   string
	From   int64            // Due.
	Called int64            `json:",omitempty"` // Both there, and bets taken.
	Began  int64            `json:",omitempty"`
	Over   int64            `json:",omitempty"`
	Winner string           `json:",omitempty"` // None if it never came off, or was a draw.
	Purse  int64            `json:",omitempty"`
	GaveIn string           `json:",omitempty"`
	Stakes map[string]Stake `json:",omitempty"` // By who bet.
}

// Stake is what someone put on a fighter, and what they had back.
type Stake struct {
	On       string
	Sum, Won int64
}

func (x Bout) has(id string) bool { return id != "" && (x.A == id || x.B == id) }

func (x Bout) other(id string) string {
	if x.A == id {
		return x.B
	}
	return x.A
}

func (b *Town) ringDay(day int64) bool {
	return b.brawls() && day > 1 && day%7 == int64(b.rangeFor("ring/weekday", 0, 6))
}

func (b *Town) onRing(at CellPosition) bool {
	return b.Ring != nil && b.businessOn(b.Ring.Turf) != nil && b.onTurf(Gang{Turf: b.Ring.Turf}, at)
}

// ringOn reports whether tonight's bouts are still to come or going on.
func (b *Town) ringOn(tick int64) bool {
	return b.Ring != nil && b.Ring.Day == townDay(tick) && slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.Over == 0 })
}

// bout is the first of tonight's not yet over, or -1.
func (b *Town) bout() int {
	if b.Ring == nil {
		return -1
	}
	return slices.IndexFunc(b.Ring.Bouts, func(x Bout) bool { return x.Over == 0 })
}

// boxing reports whether these two are in a bout with each other now.
func (b *Town) boxing(id, other string) bool {
	i := b.bout()
	return i >= 0 && b.Ring.Bouts[i].Began > 0 && b.Ring.Bouts[i].has(id) && b.Ring.Bouts[i].other(id) == other
}

func (b *Town) inBout(id string) bool {
	i := b.bout()
	return i >= 0 && b.Ring.Bouts[i].Began > 0 && b.Ring.Bouts[i].has(id)
}

// fitToBox is whether someone could go in tonight.
func (b *Town) fitToBox(id string) bool {
	e := b.Entities[id]
	return e.Kind == Actor && !e.Dead && !b.isChild(id) && !b.isOfficer(id) && e.HeldUntil == 0 && woundWord(e.Hurt) == "" && !b.grieving(id) && !b.crimeTonight(id)
}

// crimeTonight is whether someone's evening is already the mystery's (crime.go).
func (b *Town) crimeTonight(id string) bool {
	m := b.Mystery
	return m != nil && !m.Done && (id == m.Victim || id == m.Culprit)
}

func (b *Town) boxer(id string) int {
	e := b.Entities[id]
	return b.strengthNow(e) + 2*e.Fighting + e.Coordination/2
}

// setBout replaces the ring, not changing it in place, because staged turns
// share it.
func (b *Town) setBout(i int, x Bout) {
	r := *b.Ring
	r.Bouts = slices.Clone(r.Bouts)
	r.Bouts[i] = x
	b.Ring = &r
}

// drawUpRing makes the day's card: the likeliest to fight, each against
// someone near their own strength.
func (b *Town) drawUpRing(day, tick int64) {
	turf := ""
	if z := b.gym(); z != nil {
		turf = z.FloorID // brawl_gym.go
	} else if len(b.Gangs) > 0 {
		turf = b.Gangs[seededSample(b.Seed, "ring/gang", uint64(day))%uint64(len(b.Gangs))].Turf
	} else if turfs := b.gangTurfs(); len(turfs) > 0 {
		turf = turfs[0]
	}
	if turf == "" {
		return
	}
	keen := map[string]int{}
	var up []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != b.Guide && b.fitToBox(id) {
			keen[id] = b.temper(id) + 2*b.Entities[id].Fighting + int(seededSample(b.Seed, "ring/keen/"+id, uint64(day))%10)
			up = append(up, id)
		}
	}
	if len(up) < 2 {
		return
	}
	slices.SortStableFunc(up, func(x, y string) int { return cmp.Compare(keen[y], keen[x]) })
	// With only three or four fighters, leave a willing opponent free
	// for someone who arrives on the night. Ordinary trip rules still apply.
	standby := ""
	if len(up) > 2 && len(up) <= 4 {
		for _, who := range up {
			if !b.isFamily(b.playerID(), who) {
				standby = who
				break
			}
		}
		up = slices.DeleteFunc(up, func(who string) bool { return who == standby })
	}
	up = up[:min(4, len(up)/2*2)]
	slices.SortStableFunc(up, func(x, y string) int { return cmp.Compare(b.boxer(x), b.boxer(y)) })
	from := tick - b.ClockMinute(tick) + int64(b.number(ringStarts))
	b.Ring = &Ring{Day: day, Turf: turf, Standby: standby}
	for i := 0; i < len(up); i += 2 {
		b.Ring.Bouts = append(b.Ring.Bouts, Bout{A: up[i], B: up[i+1], From: from})
	}
}

// watchRing is the evening's minute at the ring: two called, begun, stopped.
func (b *Town) watchRing(tick int64) {
	day, minute := townDay(tick), b.ClockMinute(tick)
	if b.ringDay(day) && (b.Ring == nil || b.Ring.Day != day) && minute >= int64(b.number(ringWord))-60 && minute < int64(b.number(ringStarts))-60 {
		b.drawUpRing(day, tick)
	}
	i := b.bout()
	if i < 0 {
		return
	}
	if b.Ring.Day != day {
		b.settleBout(i, "", tick) // Midnight: whatever's left is off.
		return
	}
	x := b.Ring.Bouts[i]
	there := func(id string) bool {
		e := b.Entities[id]
		return e.aware() && !e.Dead && e.HeldUntil == 0 && b.onRing(e.Placement.Cell)
	}
	a, z := there(x.A), there(x.B)
	switch {
	case x.Called == 0 && tick >= x.From && a && z:
		x.Called = tick
		b.setBout(i, x)
	case x.Called == 0:
		if tick >= x.From+int64(b.number(ringWaits)) || b.Entities[x.A].Dead || b.Entities[x.B].Dead {
			b.settleBout(i, "", tick)
		}
	case x.Began == 0 && (!a || !z):
		if tick >= x.Called+int64(b.number(ringWaits)) { // Gone, and not for a minute.
			b.settleBout(i, "", tick)
		}
	case x.Began == 0:
		if tick >= x.Called+int64(b.number(ringCalled)) {
			b.crowdBets(i, tick)
			x = b.Ring.Bouts[i]
			x.Began = tick
			b.setBout(i, x)
		}
	default:
		done := func(id string, here bool) bool {
			return !here || x.GaveIn == id || b.fighter(id, b.Entities[id]).Health*ringStops <= b.mostHealth()
		}
		doneA, doneB := done(x.A, a), done(x.B, z)
		hA, hB := b.fighter(x.A, b.Entities[x.A]).Health, b.fighter(x.B, b.Entities[x.B]).Health
		switch {
		case doneA && !doneB:
			b.settleBout(i, x.B, tick)
		case doneB && !doneA:
			b.settleBout(i, x.A, tick)
		case doneA && doneB, tick >= x.Began+int64(b.number(ringLasts)):
			winner := ""
			if hA > hB {
				winner = x.A
			} else if hB > hA {
				winner = x.B
			}
			b.settleBout(i, winner, tick)
		}
	}
}

// crowdBets is those watching putting money on whichever they like, or think
// the better.
func (b *Town) crowdBets(i int, tick int64) {
	x := b.Ring.Bouts[i]
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if x.has(id) || b.isChild(id) || !e.aware() || !b.onRing(e.Placement.Cell) || b.isOfficer(id) ||
			!b.chance("ring/bets/"+id, uint64(x.Called), 100, int64(b.numberOf(id, ringBets))) {
			continue
		}
		sum := b.coinsBetween("ring/stake/"+id, uint64(x.Called), 1, 5)
		if e.Money-sum < b.moneyKeptBack(id) {
			continue
		}
		view := func(who string) int {
			return b.boxer(who) + 2*e.Affection[who] + int(seededSample(b.Seed, "ring/fancies/"+id+"/"+who, uint64(x.Called))%8)
		}
		on := x.A
		if view(x.B) > view(x.A) {
			on = x.B
		}
		b.placeStake(i, id, on, sum)
	}
}

func (b *Town) placeStake(i int, id, on string, sum int64) {
	x := b.Ring.Bouts[i]
	stakes := map[string]Stake{id: {On: on, Sum: sum}}
	for who, s := range x.Stakes {
		stakes[who] = s
	}
	x.Stakes = stakes
	b.setBout(i, x)
	e := b.Entities[id]
	e.Money -= sum
	b.Entities[id] = e
}

// settleBout ends one and pays out. With no winner everyone has their own back.
func (b *Town) settleBout(i int, winner string, tick int64) {
	x := b.Ring.Bouts[i]
	x.Over, x.Winner = tick, winner
	var backed, lost int64
	for _, s := range x.Stakes {
		if s.On == winner {
			backed += s.Sum
		} else {
			lost += s.Sum
		}
	}
	paid := map[string]Stake{}
	left := lost
	if winner != "" && backed > 0 {
		x.Purse = lost / ringPurse
		left = lost - x.Purse
	}
	share := left
	for _, who := range sortedStakes(x.Stakes) {
		s := x.Stakes[who]
		switch {
		case winner == "" || backed == 0:
			s.Won = s.Sum // Nobody to pay it to.
		case s.On == winner:
			part := share * s.Sum / backed
			s.Won, left = s.Sum+part, left-part
		}
		paid[who] = s
		e := b.Entities[who]
		e.Money += s.Won
		b.Entities[who] = e
	}
	if winner != "" {
		b.note(winner, boutWon, EventPayload{Target: x.other(winner)})
		if backed > 0 {
			x.Purse += left // The odd coins too.
		}
		loser := x.other(winner)
		w, l := b.Entities[winner], b.Entities[loser]
		w.Money += x.Purse
		w.RingWins++
		b.Entities[winner] = w
		if l.Warm >= traitMiddle {
			b.warmTo(loser, winner) // No hard feelings.
		}
		if p, q := b.gangOf(winner), b.gangOf(loser); p >= 0 && q >= 0 && p != q {
			b.setBlood(p, q, max(0, b.blood(p, q, townDay(tick))-bloodPerBlow), townDay(tick)) // It's let some of it out.
		}
	}
	if len(paid) > 0 {
		x.Stakes = paid
	}
	b.setBout(i, x)
	for j := i + 1; j < len(b.Ring.Bouts); j++ { // The next is due once people have had a minute.
		if next := b.Ring.Bouts[j]; next.From < tick+2 {
			next.From = tick + 2
			b.setBout(j, next)
		}
	}
}

// SightBout is having seen someone win a bout, its Target the one they beat.
// It's news like any other: told unasked, passed on, and what's said when
// asked about the winner or the evening (crime_talk.go has its words).
const SightBout ActionKind = "win_bout"

// sawBout gives those round the ring a memory of who won.
func (b *Town) sawBout(event Event) {
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; id != event.ActorID && id != event.Payload.Target && e.aware() && b.onRing(e.Placement.Cell) {
			b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: event.Payload.Target, Action: SightBout})
		}
	}
}

func sortedStakes(stakes map[string]Stake) []string {
	var all []string
	for who := range stakes {
		all = append(all, who)
	}
	slices.Sort(all)
	return all
}

// canEnterRing is whether someone's here on the night with room on the card.
func (b *Town) canEnterRing(id string) bool {
	return b.ringOn(b.now) && b.onRing(b.Entities[id].Placement.Cell) && len(b.Ring.Bouts) < ringMost && b.fitToBox(id) &&
		!slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.has(id) })
}

// willBox is who'd go in with someone tonight, nearest their own strength, or "".
func (b *Town) willBox(id string) (best string) {
	for n := 1; n <= b.townsfolkCount(); n++ {
		who := b.TownsfolkID(n)
		if e := b.Entities[who]; who == id || !e.aware() || !b.onRing(e.Placement.Cell) || !b.fitToBox(who) || b.isFamily(id, who) ||
			slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.has(who) }) {
			continue
		}
		if best == "" || abs(b.boxer(who)-b.boxer(id)) < abs(b.boxer(best)-b.boxer(id)) {
			best = who
		}
	}
	return best
}

// A walk-in can take a missing fighter's place only once the bout is due.
// Never change a pairing after a call or a stake, even if someone walks off.
func (b *Town) waitingBoxer(id string) string {
	i := b.bout()
	if i < 0 {
		return ""
	}
	x := b.Ring.Bouts[i]
	if b.now < x.From || x.Called != 0 || x.Began != 0 || len(x.Stakes) != 0 {
		return ""
	}
	for _, who := range []string{x.A, x.B} {
		if b.onRing(b.Entities[who].Placement.Cell) && !b.onRing(b.Entities[x.other(who)].Placement.Cell) &&
			b.fitToBox(who) && b.Entities[who].aware() && !b.isFamily(id, who) && !b.onShift(who) {
			return who
		}
	}
	return ""
}

func (b *Town) planEnterRing(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	switch {
	case !b.ringOn(b.now) || !b.onRing(actor.Placement.Cell):
		return no("fail-ring-none", "There are no fights to put your name down for here just now.")
	case slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.has(id) }):
		return no("fail-ring-again", "Your name's down already. Once a night is enough for anybody.")
	case !b.fitToBox(id):
		return no("fail-ring-hurt", "You're in no state for it tonight.")
	case len(b.Ring.Bouts) >= ringMost:
		return no("fail-ring-full", "There's no room left on tonight's card.")
	}
	who := b.willBox(id)
	if who == "" {
		who = b.waitingBoxer(id)
	}
	if who == "" {
		return no("fail-ring-nobody", "Nobody here fancies it.")
	}
	return spatialEffect{kind: "ring_entered", payload: EventPayload{Target: who}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-ring-enter", "Your name goes down, and {name}'s goes down against it."), map[string]string{"name": b.theName(who)})}, nil
}

func (b *Town) planGiveIn(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.inBout(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ring-give-in", "You're not in a bout.")}
	}
	return spatialEffect{kind: "ring_gave_in", entityID: id, entity: actor, message: b.packLine("brawl-ring-give-in", "You drop your hands and step back. That's enough.")}, nil
}

// canBet is whether someone could put money on a fighter now.
func (b *Town) canBet(id, on string) bool {
	i := b.bout()
	if i < 0 || !b.ringOn(b.now) || !b.onRing(b.Entities[id].Placement.Cell) {
		return false
	}
	x := b.Ring.Bouts[i]
	_, had := x.Stakes[id]
	return x.Began == 0 && x.has(on) && !x.has(id) && !had
}

func (b *Town) planBet(view Observation, actor SpatialEntity, on, typed string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	if !b.canBet(id, on) {
		return no("fail-ring-bet", "You can bet once on each bout, on one of the two who are up next, before it starts, and not on your own.")
	}
	sum, ok := b.typedSum(typed)
	if !ok || sum <= 0 {
		return no("fail-ring-sum", "Say how much: bet 2 on a name.")
	}
	if sum > actor.Money {
		return no("fail-ring-poor", "You haven't that much on you.")
	}
	return spatialEffect{kind: "ring_bet", payload: EventPayload{Target: on, Value: uint64(sum)}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-ring-bet", "You put {amount} on {name}."), map[string]string{"amount": b.amount(sum), "name": b.theName(on)})}, nil
}

// ringed is what was done at the ring, on the town.
func (b *Town) ringed(event Event) {
	i := b.bout()
	if i < 0 {
		return
	}
	switch event.Kind {
	case "ring_entered":
		r := *b.Ring
		if r.Standby == event.Payload.Target || r.Standby == event.ActorID {
			r.Standby = ""
		}
		next := Bout{A: event.ActorID, B: event.Payload.Target, From: event.Tick}
		r.Bouts = slices.Clone(r.Bouts)
		if r.Bouts[i].has(next.B) {
			r.Bouts[i] = next
		} else {
			r.Bouts = append(r.Bouts, next)
		}
		b.Ring = &r
	case "ring_bet":
		b.placeStake(i, event.ActorID, event.Payload.Target, int64(event.Payload.Value))
	case "ring_gave_in":
		x := b.Ring.Bouts[i]
		x.GaveIn = event.ActorID
		b.setBout(i, x)
	case "bout_blow":
		if !b.boxing(event.ActorID, event.Payload.Target) || event.Payload.Blow == nil {
			return
		}
		e := b.Entities[event.Payload.Target]
		b.takeBlow(event.Payload.Target, &e, int(event.Payload.Delta), *event.Payload.Blow, event.Tick)
		e.HurtTick = event.Tick
		b.Entities[event.Payload.Target] = e
	}
}

// goesToRing is whether someone's there tonight: to fight, or to watch.
func (b *Town) goesToRing(id string, day int64) bool {
	if b.Ring.Standby == id && b.fitToBox(id) || slices.ContainsFunc(b.Ring.Bouts, func(x Bout) bool { return x.has(id) && x.Over == 0 }) {
		return true
	}
	return !b.isOfficer(id) && (b.gangOf(id) >= 0 && b.Gangs[b.gangOf(id)].Turf == b.Ring.Turf || b.gymRegular(id) ||
		b.chance("ring/watches/"+id, uint64(day), 100, int64(b.numberOf(id, ringDraws))))
}

// ringTurn is a townsperson's evening at the fights: there, their bout if
// they've one, and home when it's all over.
func (b *Town) ringTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if e.TripKind != ringTripKind {
		if !b.ringOn(tick) || !e.aware() || e.HeldUntil != 0 || b.isChild(id) || b.ClockMinute(tick) < int64(b.number(ringStarts))-30-int64(b.rangeFor("ring/early/"+id, 0, 20)) ||
			b.onShift(id) || b.grieving(id) || b.crimeTonight(id) || !b.freeForTrip(id) || !b.goesToRing(id, b.Ring.Day) || b.turfShut(Gang{Turf: b.Ring.Turf}, tick) {
			return spatialEffect{}, false
		}
		e.TripDay, e.TripKind, e.TripUntil = b.Ring.Day, ringTripKind, 0
		b.Entities[id] = e
	}
	at := e.Placement.Cell
	if !b.ringOn(tick) || woundWord(e.Hurt) == "down" || b.turfShut(Gang{Turf: b.Ring.Turf}, tick) {
		e.TripKind, e.TripUntil = "", 0
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	i := b.bout()
	if x := b.Ring.Bouts[i]; x.Called > 0 && x.has(id) && b.onRing(at) {
		foe := x.other(id)
		there := b.Entities[foe].Placement.Cell
		if !inReach(at, there) {
			next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, there) })
			if !ok {
				return spatialEffect{}, true
			}
			effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
			return effect, failure == nil
		}
		if x.Began == 0 {
			return spatialEffect{}, true
		}
		f := b.fighter(id, e)
		roll := func(what string) uint64 { return seededSample(b.Seed, "ring/"+what+"/"+id, uint64(b.now)) % 100 }
		switch { // As in any fight (brawlMove), with fists alone.
		case f.Health*2 <= b.mostHealth() && f.Guard < b.now-1 && roll("guard") < uint64(20+4*e.Perception):
			return act(Proposal{Action: ActionDefend}), true
		case roll("heavy") < uint64(3*atLeastOne(b.strengthNow(e))+2*e.Quick()):
			return act(Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe, Body: heavyBlow}}), true
		}
		return act(Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}), true
	}
	if b.onRing(at) || b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	return b.towardsTurf(id, e, Gang{Turf: b.Ring.Turf}, act)
}

// ringNotice is what's chalked up at the place on the day.
func (b *Town) ringNotice(id string) string {
	if !b.ringOn(b.now) || !b.onRing(b.Entities[id].Placement.Cell) {
		return ""
	}
	i := b.bout()
	x := b.Ring.Bouts[i]
	vars := map[string]string{"one": b.theName(x.A), "other": b.theName(x.B), "time": b.spokenClock(int64(b.number(ringStarts)))}
	line := ""
	switch {
	case x.Began > 0:
		line = b.packLine("brawl-ring-now", "There's a ring of people here, and {one} and {other} inside it.")
	case b.now < x.From:
		line = b.packLine("brawl-ring-chalk", "It's chalked on the wall: fights tonight, from {time}. {One} against {other} first.")
	default:
		line = b.packLine("brawl-ring-next", "There are fights on here tonight. {One} against {other} is next.")
	}
	vars["One"] = capitalize(vars["one"])
	return fillVars(line, vars)
}

// ringTold is what the player hears of it this minute, if anything: word of
// it on the day, and at the ring each bout called, begun and over.
func (b *Town) ringTold(id string, tick int64) string {
	e := b.Entities[id]
	if b.Ring == nil || b.Ring.Day != townDay(tick) || !e.aware() {
		return ""
	}
	if !b.onRing(e.Placement.Cell) {
		if b.ClockMinute(tick) != int64(b.number(ringWord)) || !b.ringOn(tick) {
			return ""
		}
		bz := b.businessOn(b.Ring.Turf)
		where := b.packLine("brawl-ring-outside", "outside the {shop}")
		if b.turfIndoors(b.Ring.Turf) {
			where = b.packLine("brawl-ring-in", "in the {shop}")
		}
		return fillVars(b.packLine("brawl-ring-word", "Word's going round: there are fights tonight {where}, from {time}."),
			map[string]string{"where": fillVars(where, map[string]string{"shop": b.shopName(bz)}), "time": b.spokenClock(int64(b.number(ringStarts)))})
	}
	for _, x := range b.Ring.Bouts {
		one, other := b.boutName(x.A, id), b.boutName(x.B, id)
		vars := map[string]string{"One": capitalize(one), "one": one, "other": other}
		switch tick {
		case x.Over:
			line := ""
			switch {
			case x.Winner == "" && x.Began == 0:
				line = fillVars(b.packLine("brawl-ring-off", "{One} against {other} is off. Bets are handed back."), vars)
			case x.Winner == "":
				line = fillVars(b.packLine("brawl-ring-draw", "Nothing in it between {one} and {other}. It's called a draw, and bets are handed back."), vars)
			case x.Winner == id:
				line = fillVars(b.packLine("brawl-ring-won", "It's yours. Somebody holds your arm up, and {amount} goes into your hand."), map[string]string{"amount": b.amount(x.Purse)})
				if x.Purse == 0 {
					line = b.packLine("brawl-ring-won-bare", "It's yours. Somebody holds your arm up.")
				}
			case x.has(id):
				line = fillVars(b.packLine("brawl-ring-lost", "It's stopped, and it's {name}'s. {Name} holds out a hand."), map[string]string{"name": b.theName(x.Winner), "Name": capitalize(b.theName(x.Winner))})
			default:
				line = fillVars(b.packLine("brawl-ring-over", "It's over. {Name} has it."), map[string]string{"Name": capitalize(b.theName(x.Winner))})
			}
			if s, ok := x.Stakes[id]; ok && x.Winner != "" {
				if s.On == x.Winner {
					line += " " + fillVars(b.packLine("brawl-ring-paid", "You're handed {amount}."), map[string]string{"amount": b.amount(s.Won)})
				} else if s.Won == 0 {
					line += " " + fillVars(b.packLine("brawl-ring-unpaid", "That's your {amount} gone."), map[string]string{"amount": b.amount(s.Sum)})
				}
			}
			return line
		case x.Began:
			return fillVars(b.packLine("brawl-ring-begin", "No more bets. {One} and {other} touch hands, and it starts."), vars)
		case x.Called:
			return fillVars(b.packLine("brawl-ring-called", "{One} against {other}. Somebody comes round for bets."), vars)
		}
	}
	return ""
}

func (b *Town) boutName(id, viewer string) string {
	if id == viewer {
		return "you"
	}
	return b.theName(id)
}

// ringLook is a name at the fights, seen where they're held.
func (b *Town) ringLook(id string) string {
	if b.Entities[id].RingWins < ringNamed || !b.onRing(b.Entities[id].Placement.Cell) {
		return ""
	}
	return fillVars(b.packLine("brawl-ring-look", "{Name} has a name for it here: people make room."), map[string]string{"Name": capitalize(b.theName(id))})
}

func (b *Town) validRing() error {
	if b.Ring == nil {
		return nil
	}
	if !b.brawls() || b.Ring.Day < 1 || b.businessOn(b.Ring.Turf) == nil || len(b.Ring.Bouts) == 0 || len(b.Ring.Bouts) > ringMost {
		return fmt.Errorf("invalid fight night")
	}
	if id := b.Ring.Standby; id != "" && (b.Entities[id].Kind != Actor || b.isChild(id)) {
		return fmt.Errorf("invalid standby boxer")
	}
	for _, x := range b.Ring.Bouts {
		if b.Entities[x.A].Kind != Actor || b.Entities[x.B].Kind != Actor || x.A == x.B || b.isChild(x.A) || b.isChild(x.B) || x.Winner != "" && !x.has(x.Winner) || x.GaveIn != "" && !x.has(x.GaveIn) || x.Purse < 0 {
			return fmt.Errorf("invalid bout")
		}
		for who, s := range x.Stakes {
			if b.Entities[who].Kind != Actor || !x.has(s.On) || x.has(who) || s.Sum <= 0 || s.Won < 0 {
				return fmt.Errorf("invalid bet by %q", who)
			}
		}
	}
	return nil
}

// FightNight gives the public announcement again while there is still a bout.
// Being told where to go never reveals who is free to fight.
func (b Town) FightNight(scene Scene) string {
	b.now = scene.Tick() + 1
	if !b.ringPublic() {
		return ""
	}
	if b.onRing(b.Entities[scene.ObserverID].Placement.Cell) {
		return b.ringNotice(scene.ObserverID)
	}
	return b.ringTold(scene.ObserverID, b.now-b.ClockMinute(b.now)+int64(b.number(ringWord)))
}

func (b *Town) ringPublic() bool {
	return b.brawls() && b.ringOn(b.now) && b.ClockMinute(b.now) >= int64(b.number(ringWord))
}
