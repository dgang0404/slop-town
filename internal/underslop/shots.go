// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"slices"
)

// From docs/plans/mods.md, "Six flight paths to try".
const (
	shotSpeed   = 50.0
	shotRange   = 150.0
	shotRadius  = 0.5
	arcRise     = 0.1 // Water rises a tenth of the way to the aimed point.
	lowMana     = 30  // Hundredths: water hits harder at or below this.
	lowManaIce  = 40
	lowManaGive = 1
)

// flights are how each kind of spell flies. All but slop were changed for the
// first person by the owner (docs/plans/arcade-underslop.md): "fire should be
// shotgun, gas should be a bigger ball, electric should be way longer", "the
// water ball should bounce a few times before it pops" and "ice should be a
// horizontal blade". Their numbers are ours, to change by play.
var flights = [kindsOfMagic]struct{ speed, reach, radius float64 }{
	Fire: {80, 45, .25}, Water: {shotSpeed, shotRange, shotRadius}, Ice: {shotSpeed, shotRange, bladeThick},
	Electric: {900, 300, shotRadius}, Gas: {22, 110, 1.5}, Slop: {shotSpeed, shotRange, shotRadius}}

const (
	sparks    = 9
	sparkMost = 1.8  // All of fire's sparks together do this many times an ordinary spell's damage,
	sparkFull = 12.0 // up to this far, and then less and less,
	sparkEnds = 40.0 // to here,
	sparkLast = .3   // where each does this much of what it did.
	// Electric does this much of an ordinary spell's damage up close, and more the
	// further it goes.
	boltNear, boltFar         = .55, 1.4
	boltNearFeet, boltFarFeet = 15.0, 110.0
	// Gas bursts, hurting those within this many feet, half as much at the edge.
	gasBurst     = 8.0
	waterTouches = 3    // Water pops the third time it meets something solid: our "a few".
	waterKeeps   = .8   // How much of its speed it has after each bounce.
	waterFalls   = 32.0 // From its first bounce on it falls like anything else, in feet a second each second.
	bladeHalf    = 2.0  // Ice's blade reaches this far to each side of its middle, in feet,
	bladeThick   = .15  // and this far up and down.
	bladeSweep   = 3.0  // Whoever it would reach in this many feet more is hit with the first.
)

// slopSplash is how far slop's shot splashes from where it lands, in feet, doing
// half as much at the edge. The owner picked the size, 27 December 2026.
var slopSplash = 6.0

// castEvery is how many steps there are from one spell to the next for a player,
// for as long as the button's held: "all of the magic should fire faster… you
// should be able to rip through your shield if you need to" (the owner,
// 27 December 2026). A full shield lasts between 4 and 7 seconds. Slop, which has
// no shield to run out of, is as quick as it can be and still win no more than 55
// in 100 in TestSlopRate. Slops keep to slopEvery, the rates there
// were before.
var (
	castEvery = [kindsOfMagic]int{Fire: 36, Water: 32, Ice: 30, Electric: 30, Gas: 40, Slop: 32}
	slopEvery = [kindsOfMagic]int{Fire: attackEvery, Water: attackEvery, Ice: attackEvery, Electric: attackEvery, Gas: 90, Slop: 48}
)

// share is how much of an ordinary spell's damage this does after going so far.
// It's out of one for each spark too.
func (s *shot) share() float64 {
	between := func(a, b float64) float64 { return max(0, min(1, (s.gone-a)/(b-a))) }
	switch s.magic {
	case Fire:
		return sparkMost / sparks * (1 - (1-sparkLast)*between(sparkFull, sparkEnds))
	case Electric:
		return boltNear + (boltFar-boltNear)*between(boltNearFeet, boltFarFeet)
	}
	return 1
}

// shot is one spell in flight.
type shot struct {
	magic  Magic
	at     Vec
	dir    Vec
	from   Vec // Where it was cast.
	gone   float64
	speed  float64
	reach  float64
	radius float64
	leg    Vec // Where electric's bolt is drawn from: the hand, or its last bounce.
	damage int // Of the whole spell, for a clean hit.
	bonus  int
	by     int // Who cast it, and whether a slop did.
	slop   bool
	cast   int
	turns  int   // How often electric or water has bounced.
	past   []int // Whom it has gone through or missed.
	// Ice's blade: which way is right, and how far it goes to the left and right.
	side        Vec
	left, right float64
	halved      bool // It has been through somebody.
	// Water's path: where along the line to the aimed point it is.
	aimed Vec
	part  float64
	age   int
	// sly is whether it was cast while sneaking, and when that was.
	sly  bool
	step int64
}

// volley keeps one roll for each target of a cast, and rounds once.
type volley struct {
	cast, target int
	quality      quality
	unseen       bool
	met          bool    // The first of it to meet them has.
	share        float64 // How much of a spell has hit them so far.
	given, raw   int
	age          int
}

// cast sends off the spell in hand.
func (g *Game) cast(p *Fighter) {
	damage := damageOf(p.Stats.Intellect, p.Stats.Magic)
	if p.Magic != Slop {
		if p.Shield < spellCost {
			return
		}
		if p.Magic == Water && p.low(lowMana) || p.Magic == Ice && p.low(lowManaIce) {
			damage += lowManaGive
		}
		p.Shield -= spellCost
		p.castWait = castPause
	}
	p.fired = true
	p.attackWait = p.chilled(castEvery[p.Magic])
	if p.steady {
		p.attackWait = p.chilled(slopEvery[p.Magic])
	}
	g.nextID++
	dir, fly := p.aim(), flights[p.Magic]
	sin, cos := p.Face.sincos()
	right := Vec{cos, -sin, 0}
	up := Vec{right.Y*dir.Z - right.Z*dir.Y, right.Z*dir.X - right.X*dir.Z, right.X*dir.Y - right.Y*dir.X}
	// It leaves with the caster's own speed that way as well, so that it always
	// goes ahead of them at the same rate, even at fire's speed.
	s := shot{reach: fly.reach, leg: p.eyeAt().add(right.scale(.7)).sub(up.scale(.6)), speed: fly.speed + max(0, p.Speed.X*dir.X+p.Speed.Y*dir.Y), magic: p.Magic, at: p.eyeAt(), from: p.eyeAt(), dir: dir, radius: fly.radius, damage: damage,
		bonus: p.toHit(p.Stats.Magic), by: p.ID, slop: p.Slop, cast: g.nextID, sly: p.Sneaking(), step: g.Steps}
	switch p.Magic {
	case Fire: // One spark down the middle, three round it and five wider, turned a little each time.
		g.shots = append(g.shots, s)
		for i := range sparks - 1 {
			wide, turn := 3.0, float64(i)/3
			if i >= 3 {
				wide, turn = 7.5, float64(i-3)/5
			}
			wide *= math.Pi / 180
			a, b := math.Sincos(2*math.Pi*turn + float64(s.cast%7))
			s.dir = dir.scale(math.Cos(wide)).add(right.scale(b * math.Sin(wide))).add(up.scale(a * math.Sin(wide)))
			g.shots = append(g.shots, s)
		}
		return
	case Water:
		s.aimed = g.aimedAt(p)
	case Ice:
		s.side, s.left, s.right = right, bladeHalf, bladeHalf
		g.trim(&s)
	}
	g.shots = append(g.shots, s)
}

// aimedAt is the first thing in the way of where someone is looking.
func (g *Game) aimedAt(p *Fighter) Vec {
	eye := p.eyeAt()
	end := eye.add(p.aim().scale(shotRange))
	t, _, _ := g.ray(eye, end, 0)
	for _, o := range g.bodies {
		if o == p || o.Health <= 0 {
			continue
		}
		if k, _, met := meets(eye, end, o, 0); met && k < t {
			t = k
		}
	}
	return eye.toward(end, max(t, 2/shotRange))
}

// next is where a shot will be a step later.
func (s *shot) next() Vec {
	if s.magic == Water && s.turns > 0 {
		v := s.dir.scale(s.speed)
		v.Z -= waterFalls * dt
		s.speed = max(v.length(), 1)
		s.dir = v.scale(1 / s.speed)
	}
	if s.magic != Water || s.turns > 0 {
		return s.at.add(s.dir.scale(min(s.speed*dt, s.reach-s.gone)))
	}
	line := s.aimed.sub(s.from)
	long := line.length()
	// The slope of the arc here, so that the speed is the same along the path.
	along := line.add(Vec{0, 0, 4 * arcRise * long * (1 - 2*s.part)})
	part := s.part + min(s.speed*dt, s.reach-s.gone)/along.length()
	at := s.from.add(line.scale(part))
	at.Z += 4 * arcRise * long * part * (1 - part)
	s.part = part
	return at
}

// fly moves every shot on a step and lands those that meet something.
func (g *Game) fly() {
	kept := g.shots[:0]
	for i := range g.shots {
		if s := g.shots[i]; g.flyOne(&s) {
			kept = append(kept, s)
		}
	}
	g.shots = kept
	casts := g.casts[:0]
	for _, c := range g.casts {
		if c.age++; c.age < 4*StepsPerSecond {
			casts = append(casts, c)
		}
	}
	g.casts = casts
}

func (g *Game) flyOne(s *shot) bool {
	s.age++
	to := s.next()
	for range 4 { // It can go through someone, or bounce, and carry on.
		step := to.sub(s.at)
		if step.length() == 0 {
			return false
		}
		t, n, on := g.ray(s.at, to, s.radius)
		var met *Fighter
		var off float64
		for _, o := range g.bodies {
			if o.ID == s.by || slices.Contains(s.past, o.ID) || o.Health <= 0 || o.Slop == s.slop && !(s.magic == Slop && o.Magic == Slop) {
				continue // Friends are never hurt, but slop can heal them.
			}
			if k, d, hit := s.touches(s.at, to, o); hit && k <= t {
				t, off, met, on = k, d, o, nil
			}
		}
		here := s.at.toward(to, t)
		s.gone += step.length() * t
		s.dir = step.scale(1 / step.length())
		if s.magic == Gas && (met != nil || on != nil || s.gone >= s.reach-hair) {
			s.at = here
			g.burstGas(s, met)
			return false
		}
		if s.magic == Electric && (met != nil || on != nil || s.gone >= s.reach-hair) {
			g.show(sight{what: sightBolt, magic: Electric, at: here, from: s.leg})
			s.leg = here
		}
		if met != nil {
			s.at = here
			if s.magic == Ice {
				if !g.slice(s, met, off) {
					return false
				}
				continue
			}
			if !g.strikeWith(s, met, off) {
				g.splash(s, met)
				return false
			}
			s.past = append(slices.Clone(s.past), met.ID)
			continue
		}
		if on == nil {
			s.at = to
			if s.magic == Ice {
				g.trim(s)
			}
			return s.gone < s.reach-hair
		}
		s.at = here
		if s.magic == Slop {
			g.splash(s, nil)
			return false
		}
		g.show(sight{what: sightHit, magic: s.magic, at: here})
		s.turns++
		left := step.length() * (1 - t)
		switch {
		case s.magic == Electric && s.turns == 1:
			s.damage /= 2
		case s.magic == Water && s.turns < waterTouches:
			s.speed *= waterKeeps
			left *= waterKeeps
		default:
			return false
		}
		s.dir = s.dir.sub(n.scale(2 * s.dir.dot(n)))
		s.at = here.add(n.scale(1e-3))
		to = s.at.add(s.dir.scale(max(left, 1e-3)))
	}
	return true
}

// strikeWith is a shot meeting someone. It says whether the shot goes on.
func (g *Game) strikeWith(s *shot, o *Fighter, off float64) bool {
	if s.magic == Slop && o.Magic == Slop {
		g.show(sight{what: sightHeal, magic: Slop, at: s.at})
		o.Health = min(o.MaxHealth, o.Health+s.damage+1+slopHeals)
		return false
	}
	v := g.rolled(s, o, off)
	if v.quality == missed {
		if !v.met {
			g.show(sight{what: sightMiss, magic: s.magic, at: s.at})
		}
		v.met = true
		return true // A miss carries on past.
	}
	if s.magic != Slop { // Its splash shows it.
		g.show(sight{what: sightHit, magic: s.magic, at: s.at})
	}
	g.hit(s, o, v, s.share())
	return false
}

// touches is where a shot going from a to b first meets a fighter, and how near
// its middle comes to the middle of them, seen from above.
func (s *shot) touches(a, b Vec, o *Fighter) (t, off float64, met bool) {
	if s.magic != Ice {
		return meets(a, b, o, s.radius)
	}
	// The blade is a level line across the way it flies. How far they are to its
	// right and ahead of it:
	to, d := o.Feet.sub(a), b.sub(a)
	aside, ahead := to.X*s.side.X+to.Y*s.side.Y, to.Y*s.side.X-to.X*s.side.Y
	past := max(0, aside-s.right, -s.left-aside)
	if past > o.Girth {
		return 0, 0, false
	}
	deep := math.Sqrt(o.Girth*o.Girth - past*past)
	from, end := 0.0, 1.0
	keep := func(low, high, by float64) bool {
		if by == 0 {
			return low <= 0 && high >= 0
		}
		from, end = max(from, min(low/by, high/by)), min(end, max(low/by, high/by))
		return from <= end
	}
	if !keep(ahead-deep, ahead+deep, d.Y*s.side.X-d.X*s.side.Y) || !keep(to.Z-s.radius, to.Z+o.high()+s.radius, d.Z) {
		return 0, 0, false
	}
	return from, math.Abs(aside), true
}

// trim breaks off as much of each end of ice's blade as is inside something, so
// that it goes on through a gap narrower than itself.
func (g *Game) trim(s *shot) {
	t, _, _ := g.ray(s.at, s.at.sub(s.side.scale(s.left)), 0)
	s.left *= t
	t, _, _ = g.ray(s.at, s.at.add(s.side.scale(s.right)), 0)
	s.right *= t
}

// slice is ice's blade meeting someone, and whoever is beside them. It says
// whether the blade goes on: past those it missed, and at half its harm, once,
// if everyone it hit is beaten.
func (g *Game) slice(s *shot, first *Fighter, off float64) bool {
	end, stopped, beaten, passed := s.at.add(s.dir.scale(bladeSweep)), false, false, slices.Clone(s.past)
	one := func(o *Fighter, off float64) {
		passed = append(passed, o.ID)
		if !g.strikeWith(s, o, off) {
			beaten = beaten || o.Health == 0
			stopped = stopped || o.Health > 0
		}
	}
	one(first, off)
	if !stopped && !beaten {
		s.past = passed // It missed. Those further on have their own turn.
		return true
	}
	for _, o := range g.bodies {
		if o == first || o.ID == s.by || o.Health <= 0 || o.Slop == s.slop || slices.Contains(s.past, o.ID) {
			continue
		}
		if k, off, met := s.touches(s.at, end, o); met && g.sees(s.at, s.at.toward(end, k).add(s.side.scale(max(-s.left, min(s.right, o.Feet.sub(s.at).dot(s.side)))))) {
			one(o, off)
		}
	}
	if stopped || s.halved || s.damage/2 == 0 {
		return false
	}
	s.past, s.halved = passed, true
	s.damage /= 2
	s.cast = g.newCast()
	return true
}

// splash is slop's shot landing. Whoever it met has had all of it. Those of slop
// near are healed, whichever side they're on, but never who threw it.
func (g *Game) splash(s *shot, met *Fighter) {
	if slopSplash == 0 {
		g.show(sight{what: sightHit, magic: s.magic, at: s.at})
		return
	}
	if met == nil || met.Magic != Slop {
		g.show(sight{what: sightSplash, magic: Slop, at: s.at})
	}
	for _, o := range g.bodies {
		if o == met || o.ID == s.by || o.Slop == s.slop && o.Magic != Slop {
			continue
		}
		share, near := g.reached(s, o, slopSplash)
		switch {
		case share == 0:
		case o.Magic == Slop:
			o.Health = min(o.MaxHealth, o.Health+int(float64(s.damage+1+slopHeals)*share))
		default:
			if v := g.rolled(s, o, o.Girth); v.quality == missed {
				g.show(sight{what: sightMiss, magic: Slop, at: near})
			} else {
				g.hit(s, o, v, share)
			}
		}
	}
}

// reached is how much of something going off reaches someone: from all of it at
// the middle to half at the edge, and none past that or behind something solid.
func (g *Game) reached(s *shot, o *Fighter, wide float64) (share float64, near Vec) {
	near = Vec{o.Feet.X, o.Feet.Y, max(o.Feet.Z, min(o.Feet.Z+o.high(), s.at.Z))}
	far := max(0, near.sub(s.at).length()-o.Girth)
	if o.Health <= 0 || far > wide || !g.sees(s.at, near) {
		return 0, near
	}
	return 1 - .5*far/wide, near
}

// burstGas is gas's ball going off: one roll for everyone near on the other
// side who isn't behind something. Whoever it touched gets all of it.
func (g *Game) burstGas(s *shot, met *Fighter) {
	g.show(sight{what: sightGas, magic: Gas, at: s.at})
	for _, o := range g.bodies {
		if o.Health <= 0 || o.Slop == s.slop {
			continue
		}
		share, near := g.reached(s, o, gasBurst)
		if o == met {
			share = 1
		}
		if share == 0 {
			continue
		}
		if v := g.rolled(s, o, o.Girth); v.quality == missed {
			g.show(sight{what: sightMiss, magic: Gas, at: near})
		} else {
			g.hit(s, o, v, share)
		}
	}
}

// rolled is the one roll a cast gets for each target, made the first time any of
// it meets them.
func (g *Game) rolled(s *shot, o *Fighter, off float64) *volley {
	var v *volley
	for i := range g.casts {
		if c := &g.casts[i]; c.cast == s.cast && c.target == o.ID {
			v = c
		}
	}
	if v == nil {
		bonus, defence := s.bonus, o.defence(o.Stats.Magic)
		unseen := s.sly && g.unnoticed(o, s.step)
		if unseen {
			defence -= o.guard()
		}
		if unseen || !within(o.bearing(s.from), frontWidth) {
			bonus += flankBonus
		}
		if off <= centralHit*o.Girth {
			bonus += aimBonus
		} else if off > o.Girth {
			bonus -= aimBonus
		} else if g.covered(s.from, o) {
			defence += coverBonus
		}
		g.casts = append(g.casts, volley{cast: s.cast, target: o.ID, quality: judge(g.roll(), bonus, defence), unseen: unseen})
		v = &g.casts[len(g.casts)-1]
	}
	return v
}

// hit hurts someone with so much of a spell. What has hit them already is added
// up first, so that all its parts are rounded once together.
func (g *Game) hit(s *shot, o *Fighter, v *volley, share float64) {
	v.met = true
	v.share += share
	total := int(float64(s.damage*int(v.quality))*v.share/2 + 1e-9)
	if v.unseen {
		total = total * unseenHarder / 2
	}
	total = max(1, total)
	bare := o.Shield == 0
	raw, _ := g.hurt(o, total-v.given, v.raw, s.magic, s.from)
	v.given, v.raw = total, v.raw+raw
	// The shield keeps a chill or a soaking off, unless some of it got through.
	if (raw > 0 || bare) && o.Health > 0 {
		switch s.magic {
		case Ice:
			o.Chilled = effectSteps
		case Water:
			o.Soaked = effectSteps
		}
	}
}

func (g *Game) newCast() int { g.nextID++; return g.nextID }

// covered says whether something solid hides part of a fighter from a place.
func (g *Game) covered(from Vec, o *Fighter) bool {
	for _, up := range [3]float64{.4, o.high() / 2, o.high() - .3} {
		if !g.sees(from, o.Feet.add(Vec{0, 0, up})) {
			return true
		}
	}
	return false
}

// meets finds where a shot of some size going from a to b first touches a
// fighter, and how near the line comes to the middle of them, seen from above.
func meets(a, b Vec, o *Fighter, radius float64) (t, off float64, met bool) {
	dx, dy, dz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
	fx, fy := a.X-o.Feet.X, a.Y-o.Feet.Y
	r := o.Girth + radius
	from, to := 0.0, 1.0
	flat := dx*dx + dy*dy
	if flat > 0 {
		m := (fx*dx + fy*dy) / flat
		rest := m*m - (fx*fx+fy*fy-r*r)/flat
		if rest < 0 {
			return 0, 0, false
		}
		k := math.Sqrt(rest)
		from, to = max(from, -m-k), min(to, -m+k)
		off = math.Abs(fx*dy-fy*dx) / math.Sqrt(flat)
	} else if fx*fx+fy*fy > r*r {
		return 0, 0, false
	}
	low, high := o.Feet.Z-radius-a.Z, o.Feet.Z+o.high()+radius-a.Z
	if dz != 0 {
		u, v := low/dz, high/dz
		from, to = max(from, min(u, v)), min(to, max(u, v))
	} else if low > 0 || high < 0 {
		return 0, 0, false
	}
	return from, off, from <= to
}

// ray finds the first solid in the way of something of some size going from a to
// b: how far along, which way its face looks, and the solid. With nothing in the
// way it gives 1 and nil.
func (g *Game) ray(a, b Vec, radius float64) (t float64, n Vec, on *Solid) {
	t = 1
	lo := Vec{min(a.X, b.X) - radius, min(a.Y, b.Y) - radius, min(a.Z, b.Z) - radius}
	hi := Vec{max(a.X, b.X) + radius, max(a.Y, b.Y) + radius, max(a.Z, b.Z) + radius}
	for _, l := range g.ground {
		w := l.world
		if hi.X < w.x0 || hi.Y < w.y0 || lo.X > w.x1 || lo.Y > w.y1 {
			continue
		}
		for _, i := range g.find.solids(w, lo.X, lo.Y, hi.X, hi.Y) {
			s := &w.shapes[i]
			if s.lo.X > hi.X || s.lo.Y > hi.Y || s.lo.Z > hi.Z || s.hi.X < lo.X || s.hi.Y < lo.Y || s.hi.Z < lo.Z {
				continue
			}
			from, to := math.Inf(-1), 1.0
			var face Vec
			for _, p := range s.planes {
				u, v := p.over(a), p.over(b)
				// Something already closer than its own size only just touches.
				r := max(0, min(radius, u))
				u, v = u-r, v-r
				if u >= 0 && v >= 0 {
					from = 2
					break
				}
				if u >= 0 {
					if k := u / (u - v); k > from {
						from, face = k, p.n
					}
				} else if v > 0 {
					to = min(to, u/(u-v))
				}
			}
			if from >= 0 && from < to && from < t {
				t, n, on = from, face, &w.Map.Solids[i]
			}
		}
	}
	return t, n, on
}

// sees says whether nothing solid is between two places.
func (g *Game) sees(a, b Vec) bool {
	_, _, on := g.ray(a, b, 0)
	return on == nil
}
