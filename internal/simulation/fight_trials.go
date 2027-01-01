// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Trying fights out (owner, 28 December 2026: "a report that says how many times
// people had to switch magic and move to flank and use powers, pick something up,
// how many turns"). It's for developers. Two sides fight on a copy of a town by
// the real rules, each making the move a townsperson of their nature would, and
// everything they do is counted. Combat sports shares the turn rules on a private copy.

// TrialFighter is one of the people in a trial.
type TrialFighter struct {
	Strength, Coordination, Perception, Intellect int
	Fighting, Magic, Warm                         int
	Kind                                          string // Their kind of magic to start with, or empty for their own.
}

// FightTrial is what happened in one fight.
type FightTrial struct {
	Rounds   int
	Winner   int            // 0 or 1, or -1 if nobody had won when it was stopped.
	Left     int            // How much of the winning side's health was left, out of a hundred.
	Leads    int            // How many times the side that was ahead changed.
	First    int            // Which side moved first.
	Powers   map[string]int // By kind, already counted in Moves.
	Moves    map[string]int // By what was done: see TrialMoves.
	Blows    map[string]int // By how it landed: miss, glance, clean or double.
	Harm     map[string]int // Harm to the health, by blow or spell.
	Shielded int            // Harm the shields took.
	Refused  int            // Moves the rules turned down: a turn wasted.
}

// The things a turn in a trial can go on.
const (
	TrialBlow     = "blow"
	TrialHeavy    = "heavy blow"
	TrialSpell    = "spell"
	TrialChange   = "change of magic" // Counted as well as the spell it goes with.
	TrialFlank    = "flanking"        // As well as the blow or spell.
	TrialGuard    = "guard"
	TrialPower    = "power"
	TrialSnatched = "snatched up"
	TrialDrew     = "weapon drawn"
	TrialWalked   = "walked up"
	TrialNothing  = "nothing"
)

// TrialMoves are those in the order a report shows them.
var TrialMoves = []string{TrialBlow, TrialHeavy, TrialSpell, TrialChange, TrialFlank, TrialGuard, TrialPower, TrialSnatched, TrialDrew, TrialWalked, TrialNothing}

const mostTrialRounds = 200

// TryFight has two sides fight it out, starting so many squares apart. Each n is
// another fight with other dice, and the same n always goes the same way. The town
// itself isn't changed.
//
// Every other pair of fights has the sides change places, and people, so that
// neither where somebody stands nor whose dice they are tells in the end.
func (b *Town) TryFight(n int, sides [2][]TrialFighter, apart int) (FightTrial, error) {
	if n/2%2 == 0 {
		return b.tryFight(n, sides, apart)
	}
	out, err := b.tryFight(n, [2][]TrialFighter{sides[1], sides[0]}, apart)
	if out.First = 1 - out.First; out.Winner >= 0 {
		out.Winner = 1 - out.Winner
	}
	return out, err
}

func (b *Town) tryFight(n int, sides [2][]TrialFighter, apart int) (FightTrial, error) {
	out := FightTrial{Winner: -1, First: n % 2, Powers: map[string]int{}, Moves: map[string]int{}, Blows: map[string]int{}, Harm: map[string]int{}}
	if !b.brawls() {
		return out, fmt.Errorf("fights by these rules need a town with the %s theme", ThemeBrawl)
	}
	t := *b
	t.Entities, t.Fights, t.Reactions, t.Callouts = maps.Clone(b.Entities), nil, nil, nil
	t.now = tickAt(int64(2+n), noonMinute)
	near := t.homeOf(t.playerID()).Outside
	far := near
	for range 4 * apart {
		next, _, ok := t.routeStep(far, func(c CellPosition) bool { return t.outdoors(c) && chebyshev(c, near) >= apart })
		if !ok || chebyshev(far, near) >= apart {
			break
		}
		far = next
	}
	if chebyshev(far, near) < apart {
		return out, fmt.Errorf("no room to stand %d squares apart", apart)
	}

	var ids [2][]string
	side := map[string]int{}
	for i := 1; i <= t.townsfolkCount(); i++ {
		id := t.TownsfolkID(i)
		if t.isChild(id) || t.isOfficer(id) || t.Entities[id].Dead {
			continue
		}
		s := 0
		if len(ids[0]) == len(sides[0]) {
			s = 1
		}
		if len(ids[s]) == len(sides[s]) {
			break
		}
		want := sides[s][len(ids[s])]
		t.readyForTrial(id, want, []CellPosition{near, far}[s])
		ids[s], side[id] = append(ids[s], id), s
	}
	if len(ids[0]) < len(sides[0]) || len(ids[1]) < len(sides[1]) {
		return out, fmt.Errorf("this town hasn't enough grown-ups for that fight")
	}
	up := func(s int) (health, most int) {
		for _, id := range ids[s] {
			f := t.fighter(id, t.Entities[id])
			health, most = health+f.Health, most+t.mostHealth()
			if t.spells() {
				health, most = health+f.Shield, most+mostShield(f.Kind)
			}
		}
		return health, most
	}
	ahead := func() int {
		h0, m0 := up(0)
		h1, m1 := up(1)
		return h0*m1 - h1*m0
	}
	led := 0
	for out.Rounds < mostTrialRounds {
		out.Rounds++
		t.now++
		for turn := range 2 {
			s := (out.First + turn) % 2
			for _, id := range ids[s] {
				if t.Entities[id].down() {
					continue
				}
				if foe := t.nearestUp(id, ids[1-s]); foe != "" {
					t.trialTurn(id, foe, &out)
				}
			}
		}
		if a := ahead(); a != 0 {
			if led*a < 0 {
				out.Leads++
			}
			led = a
		}
		for s := range 2 {
			if t.nearestUp(ids[1-s][0], ids[s]) != "" {
				continue
			}
			out.Winner = 1 - s
			health, most := 0, 0
			for _, id := range ids[1-s] {
				health, most = health+t.fighter(id, t.Entities[id]).Health, most+t.mostHealth()
			}
			out.Left = health * 100 / most
			return out, nil
		}
	}
	return out, nil
}

// readyForTrial makes someone the fighter that's wanted: fresh, fed and rested,
// with nothing between them and anybody else.
func (b *Town) readyForTrial(id string, want TrialFighter, at CellPosition) {
	e := b.Entities[id]
	e.Placement = Placement{Cell: at}
	e.Strength, e.Coordination, e.Perception, e.Intellect = want.Strength, want.Coordination, want.Perception, want.Intellect
	e.Fighting, e.Magic, e.Warm = want.Fighting, want.Magic, want.Warm
	e.Hurt, e.Hungry, e.DaysUnfed, e.Exhausted, e.Groggy, e.Fatigue, e.Asleep, e.Seated, e.HiddenBehind = 0, false, 0, false, false, 0, false, false, ""
	e.WokeAt, e.AteBy, e.ToiletBy, e.Pause, e.BusyWith, e.BusyUntil, e.HeldUntil, e.Sinking = b.now, b.now+600, 0, Pause{}, "", 0, 0, nil
	e.Bonds, e.Affection, e.AffectionFade, e.Partner = nil, nil, nil, ""
	e.Fighter = nil
	b.Entities[id] = e
	f := b.fighter(id, e)
	f.Health, f.Hurt = b.mostHealth(), 0
	if b.spells() {
		if want.Kind != "" {
			f.Kind = want.Kind
		}
		f.Shield, f.ShieldAt = mostShield(f.Kind), b.now
	}
	e.Fighter = &f
	b.Entities[id] = e
}

func (b *Town) nearestUp(id string, foes []string) (best string) {
	at := b.Entities[id].Placement.Cell
	for _, foe := range foes {
		e := b.Entities[foe]
		if !e.down() && !e.Dead && (best == "" || chebyshev(e.Placement.Cell, at) < chebyshev(b.Entities[best].Placement.Cell, at)) {
			best = foe
		}
	}
	return best
}

// trialMove is what they'd do about a foe, as somebody hitting back in town would
// (fight.go).
func (b *Town) trialMove(id, foe string) (Proposal, bool) {
	if inReach(b.Entities[id].Placement.Cell, b.Entities[foe].Placement.Cell) {
		return b.brawlMove(id, foe), true
	}
	if cast, ok := b.castMove(id, foe, false); ok {
		return cast, true
	}
	return Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}, b.shoots(id, foe)
}

func (b *Town) trialTurn(id, foe string, out *FightTrial) Event {
	was := b.fighter(id, b.Entities[id])
	p, ok := b.trialMove(id, foe)
	if ok {
		p.Scope = Scope{WorldID: b.WorldID, TimelineID: "main"}
		effect, failure := b.resolveSpatial(id, p)
		if failure == nil {
			return b.trialDone(id, was, p, effect, out)
		}
		out.Refused++
	}
	e, goal := b.Entities[id], b.Entities[foe].Placement.Cell
	if inReach(e.Placement.Cell, goal) {
		out.Moves[TrialNothing]++
		return Event{}
	}
	for range b.strides(id) {
		next, _, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return inReach(c, goal) })
		if !ok || inReach(e.Placement.Cell, goal) || b.blockedByPeople()[next] {
			break
		}
		e.Placement = Placement{Cell: next}
		e.HiddenBehind = ""
	}
	b.Entities[id] = e
	out.Moves[TrialWalked]++
	return Event{}
}

// trialDone lets what they did happen, and counts it.
func (b *Town) trialDone(id string, was Fighter, p Proposal, effect spatialEffect, out *FightTrial) Event {
	if effect.entityID != "" {
		b.Entities[effect.entityID] = effect.entity
	}
	event := Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload, Scope: p.Scope}
	switch p.Action {
	case ActionAttack:
		if p.Args.Body == heavyBlow {
			out.Moves[TrialHeavy]++
		} else {
			out.Moves[TrialBlow]++
		}
	case ActionCast:
		out.Moves[TrialSpell]++
	case ActionDefend:
		out.Moves[TrialGuard]++
	case ActionPower:
		out.Moves[TrialPower]++
		out.Powers[event.Payload.Body]++
	case ActionGrab:
		out.Moves[TrialSnatched]++
	case ActionReady:
		out.Moves[TrialDrew]++
	}
	if now := b.fighter(id, b.Entities[id]); now.Kind != was.Kind {
		out.Moves[TrialChange]++
	}
	if blow := event.Payload.Blow; blow != nil {
		out.Blows[blow.How]++
		if blow.Flanked {
			out.Moves[TrialFlank]++
		}
		with := TrialSpell
		if blow.Kind == "" {
			with = TrialBlow
		}
		out.Harm[with] += int(event.Payload.Delta)
		out.Shielded += blow.Shield
	}
	b.struck(event)
	b.mendedBySlop(event)
	b.blasted(event)
	b.Reactions = nil // Everybody's in it already.
	return event
}

// Different is how many of the things a turn can go on were done at all.
func (t FightTrial) Different() (n int) {
	for _, move := range []string{TrialBlow, TrialHeavy, TrialSpell, TrialChange, TrialFlank, TrialGuard, TrialPower, TrialSnatched, TrialDrew} {
		if t.Moves[move] > 0 {
			n++
		}
	}
	return n
}

// Turns is how many were taken.
func (t FightTrial) Turns() (n int) {
	for _, move := range slices.DeleteFunc(slices.Clone(TrialMoves), func(m string) bool { return m == TrialChange || m == TrialFlank }) {
		n += t.Moves[move]
	}
	return n
}
