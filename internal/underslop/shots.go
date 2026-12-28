// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// From docs/plans/mods.md, "Six flight paths to try".
const (
	shotSpeed   = 50.0
	shotRange   = 150.0
	shotRadius  = 0.5
	puffRadius  = 0.25 // One of gas's five.
	puffs       = 5
	arcRise     = 0.1 // Water rises a tenth of the way to the aimed point.
	lowMana     = 30  // Hundredths: water hits harder at or below this.
	lowManaIce  = 40
	lowManaGive = 1
)

var puffAngle = 10 * math.Pi / 180

// shot is one spell in flight.
type shot struct {
	magic  Magic
	at     Vec
	dir    Vec
	from   Vec // Where it was cast.
	gone   float64
	speed  float64
	radius float64
	damage int // Of the whole spell, for a clean hit.
	bonus  int
	by     int // Who cast it, and whether a slop did.
	slop   bool
	cast   int
	turned bool // Electric has bounced already.
	past   int  // Whom ice has gone through.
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
	puffs        int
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
	p.attackWait = p.chilled(attackEvery)
	g.nextID++
	dir := p.aim()
	// It leaves with the caster's own speed that way as well, so that it always
	// goes ahead of them at the same rate, even at fire's speed.
	s := shot{speed: shotSpeed + max(0, p.Speed.X*dir.X+p.Speed.Y*dir.Y), magic: p.Magic, at: p.eyeAt(), from: p.eyeAt(), dir: dir, radius: shotRadius, damage: damage,
		bonus: p.toHit(p.Stats.Magic), by: p.ID, slop: p.Slop, cast: g.nextID, sly: p.Sneaking(), step: g.Steps}
	switch p.Magic {
	case Gas:
		s.radius = puffRadius
		g.shots = append(g.shots, s)
		sin, cos := p.Face.sincos()
		right := Vec{cos, -sin, 0}
		up := Vec{right.Y*dir.Z - right.Z*dir.Y, right.Z*dir.X - right.X*dir.Z, right.X*dir.Y - right.Y*dir.X}
		for i := range puffs - 1 {
			a, b := math.Sincos(float64(i) * math.Pi / 2)
			s.dir = dir.scale(math.Cos(puffAngle)).add(right.scale(b * math.Sin(puffAngle))).add(up.scale(a * math.Sin(puffAngle)))
			g.shots = append(g.shots, s)
		}
		return
	case Water:
		s.aimed = g.aimedAt(p)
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
	if s.magic != Water {
		return s.at.add(s.dir.scale(min(s.speed*dt, shotRange-s.gone)))
	}
	line := s.aimed.sub(s.from)
	long := line.length()
	// The slope of the arc here, so that the speed is the same along the path.
	along := line.add(Vec{0, 0, 4 * arcRise * long * (1 - 2*s.part)})
	part := s.part + min(s.speed*dt, shotRange-s.gone)/along.length()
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
			if o.ID == s.by || o.ID == s.past || o.Health <= 0 || o.Slop == s.slop && !(s.magic == Slop && o.Magic == Slop) {
				continue // Friends are never hurt, but slop can heal them.
			}
			if k, d, hit := meets(s.at, to, o, s.radius); hit && k <= t {
				t, off, met, on = k, d, o, nil
			}
		}
		here := s.at.toward(to, t)
		s.gone += step.length() * t
		s.dir = step.scale(1 / step.length())
		if met != nil {
			s.at = here
			if !g.strikeWith(s, met, off) {
				return false
			}
			s.past = met.ID
			continue
		}
		if on == nil {
			s.at = to
			return s.gone < shotRange-hair
		}
		if s.magic != Electric || s.turned {
			g.show(sight{what: sightHit, magic: s.magic, at: here})
			return false
		}
		g.show(sight{what: sightHit, magic: s.magic, at: here})
		s.turned = true
		s.damage /= 2
		left := step.length() * (1 - t)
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
		o.Health = min(o.MaxHealth, o.Health+s.damage+1)
		return false
	}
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
	if v.quality == missed {
		if v.puffs == 0 {
			g.show(sight{what: sightMiss, magic: s.magic, at: s.at})
		}
		v.puffs++
		return s.magic != Gas // A miss carries on past.
	}
	v.puffs++
	total := s.damage * int(v.quality) / 2
	if s.magic == Gas {
		total = s.damage * int(v.quality) * v.puffs / (2 * puffs)
	}
	if v.unseen {
		total = total * unseenHarder / 2
	}
	total = max(1, total)
	g.show(sight{what: sightHit, magic: s.magic, at: s.at})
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
	if s.magic == Ice && o.Health == 0 && s.past == 0 && s.damage/2 > 0 {
		s.damage /= 2
		s.cast = g.newCast()
		return true
	}
	return false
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
