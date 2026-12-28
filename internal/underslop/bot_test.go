// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"math/rand/v2"
)

// Bot plays roughly as somebody new to it might: it makes for the way on, turns
// on any slop it sees, throws spells from afar and swings close to, and drinks
// its potions when it's low. Its aim wavers and it's slow to notice things.
type Bot struct {
	r     *rand.Rand
	way   field
	leg   int // Which area it's finding its way through, or minus that in a passage.
	seen  int // Steps it has had its eye on someone.
	last  Vec
	stuck int
	side  int8
}

func NewBot(seed int64) *Bot { return &Bot{r: rand.New(rand.NewPCG(uint64(seed), 77)), side: 1} }

func (b *Bot) Play(g *Game) Input {
	p := &g.Players[0]
	var in Input
	in.DrinkHealth, in.DrinkShield = p.Health <= 5 && g.Steps%2 == 0, p.Shield <= 3 && g.Steps%2 == 0
	var foe *Creature
	best := 60.0
	for i := range g.Creatures {
		c := &g.Creatures[i]
		if d := c.Feet.sub(p.Feet).length(); c.Health > 0 && d < best && g.sees(p.eyeAt(), c.eyeAt()) {
			foe, best = c, d
		}
	}
	turn := func(to Vec) bool {
		look, tilt := p.turnTo(to)
		in.Look, in.Tilt = max(-1000, min(1000, look)), max(-600, min(600, tilt))
		return within(look, 1500) && within(tilt, 1500)
	}
	if foe != nil {
		if b.seen++; b.seen < 20 {
			return in
		}
		wobble := func() float64 { return (b.r.Float64() - .5) * best * .12 }
		at := foe.Feet.add(Vec{wobble(), wobble(), foe.Tall/2 + wobble()/2})
		if speed := flights[p.Magic].speed; speed < 100 { // It half allows for how they're moving.
			at = at.add(foe.Speed.scale(best / speed / 2))
		}
		ready := turn(at)
		mana := p.Shield
		if p.Magic == Slop {
			mana = playerShield // It costs none.
		}
		near := best < p.Reach+foe.Girth-bodyRadius
		switch {
		case near:
			in.Swing = ready && g.Steps%2 == 0
			in.Guard = !in.Swing && p.attackWait > 12
		case p.Magic == Fire && best > 14 && p.Shield > 2: // Sparks are for up close.
			in.Forward, in.Run = 1, true
			in.Power = best > 30 && p.PowerLeft() == 0 && g.Steps%2 == 0
			in.Cast = ready && best < 20 && g.Steps%2 == 0
		case mana > 3 || best > 35:
			in.Cast = ready && mana > 2 && g.Steps%2 == 0
			in.Side, in.Run = int8(g.Steps/90%2*2-1), true
		default:
			in.Forward, in.Run = 1, true
		}
		return in
	}
	b.seen = 0
	w := g.area(p.Area)
	next := g.area(p.Area + 1)
	if w == nil || next == nil {
		return in
	}
	// The passage on belongs to the next area, so there are two ways to follow:
	// to the doorway, and then to the next area's start.
	on := next.Map.Starts[0].At
	to := on.sub(p.Feet)
	if w.Map.Inside.holds(p.Feet) {
		if b.leg != p.Area+1 {
			b.leg = p.Area + 1
			door, gap := int32(-1), math.Inf(1)
			for i, far := range w.ways.entry.far {
				if d := w.ways.pos(int32(i)).sub(on).length(); far < unreached && d < gap {
					door, gap = int32(i), d
				}
			}
			b.way.begin(w.ways, door, nil)
			b.way.work(w.ways, 1<<30)
		}
	} else if at := next.ways.at(on); b.leg != -p.Area-1 {
		b.leg = -p.Area - 1
		b.way.begin(next.ways, at, nil)
		b.way.work(next.ways, 1<<30)
	}
	if dir, hop, ok := wayBy(&b.way, b.way.ways, b.way.ways.at(p.Feet), p.Feet); ok {
		to, in.Jump = dir, hop && g.Steps%2 == 0
	}
	if turn(p.eyeAt().add(Vec{to.X, to.Y, 0})) || math.Hypot(to.X, to.Y) > 4 {
		in.Forward, in.Run = 1, math.Hypot(to.X, to.Y) > 3
	}
	if p.Feet.sub(b.last).length() < 1 {
		if b.stuck++; b.stuck > 40 {
			in.Side, in.Jump = b.side, g.Steps%2 == 0
			if b.stuck > 80 {
				b.stuck, b.side = 0, -b.side
			}
		}
	} else {
		b.last, b.stuck = p.Feet, 0
	}
	return in
}
