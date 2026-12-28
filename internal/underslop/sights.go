// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// sight is something to be seen for a moment and nothing more: it changes
// nothing in the game.
type sight struct {
	what  sightKind
	magic Magic
	at    Vec
	age   int
}

type sightKind int

const (
	sightHit sightKind = iota
	sightHeal
	sightMiss
	sightBlow
	sightBlast
	sightBurst
	sightTeleport
)

const (
	sightSteps = 36 // How long each lasts. Ours.
	mostSights = 64
)

func (g *Game) show(s sight) {
	if len(g.sights) < mostSights {
		g.sights = append(g.sights, s)
	}
}

func (g *Game) age() {
	kept := g.sights[:0]
	for _, s := range g.sights {
		if s.age++; s.age < sightSteps {
			kept = append(kept, s)
		}
	}
	g.sights = kept
}

// Colour is the colour of a kind of magic.
func (m Magic) Colour() Colour {
	return [kindsOfMagic]Colour{{230, 230, 230}, {0xff, 0x78, 0x48}, {0x58, 0xa8, 0xff}, {0xd0, 0xf0, 0xff},
		{0xff, 0xec, 0x60}, {0x80, 0xe8, 0x88}, {0xe8, 0x90, 0xf8}}[m]
}

// lines draws with loose lines, which nothing hides behind but which hide behind
// everything solid.
type lines struct{ out []Mark }

func (l *lines) line(a, b Vec, c Colour) {
	if a != b {
		l.out = append(l.out, Mark{a, b, c})
	}
}

// frameOf gives two directions square to a third and each other.
func frameOf(dir Vec) (side, up Vec) {
	side = Vec{dir.Y, -dir.X, 0}
	if l := side.length(); l < .01 {
		side = Vec{1, 0, 0}
	} else {
		side = side.scale(1 / l)
	}
	return side, Vec{side.Y*dir.Z - side.Z*dir.Y, side.Z*dir.X - side.X*dir.Z, side.X*dir.Y - side.Y*dir.X}
}

func (l *lines) loop(at, side, up Vec, radius, spin float64, corners int, wobble float64, c Colour) {
	var first, last Vec
	for i := range corners {
		a := spin + 2*math.Pi*float64(i)/float64(corners)
		r := radius * (1 + wobble*math.Sin(3*a+spin*2))
		p := at.add(side.scale(r * math.Cos(a))).add(up.scale(r * math.Sin(a)))
		if i == 0 {
			first = p
		} else {
			l.line(last, p, c)
		}
		last = p
	}
	l.line(last, first, c)
}

// jag is a number from -1 to 1 that looks like chance but is always the same.
func jag(n int) float64 {
	v := math.Sin(float64(n)*127.1+11.7) * 43758.5
	return 2*(v-math.Floor(v)) - 1
}

// shotLines draws each kind of spell its own way (docs/plans/mods.md, "Seeing
// spells meet").
func (l *lines) shotLines(s *shot) {
	c := s.magic.Colour()
	side, up := frameOf(s.dir)
	turn := float64(s.age) * .35
	around := func(back, radius, a float64) Vec {
		return s.at.sub(s.dir.scale(back)).add(side.scale(radius * math.Cos(a))).add(up.scale(radius * math.Sin(a)))
	}
	switch s.magic {
	case Fire: // A pointed spinning cone, shedding sparks.
		tip := s.at.add(s.dir.scale(.7))
		l.loop(s.at.sub(s.dir.scale(.5)), side, up, .45, turn, 5, 0, c)
		for i := range 5 {
			a := turn + 2*math.Pi*float64(i)/5
			l.line(tip, around(.5, .45, a), c)
			l.line(around(.6+.2*float64(i%3), .3, a), around(1.1+.3*float64(i%3), .5, a+.8), c)
		}
	case Water: // A rolling hollow ball with drops behind.
		roll := Vec{s.dir.X * math.Cos(turn), s.dir.Y * math.Cos(turn), math.Sin(turn)}
		l.loop(s.at, side, up, .5, turn, 8, 0, c)
		l.loop(s.at, side, roll, .5, 0, 8, 0, c)
		for i := range 3 {
			l.loop(s.at.sub(s.dir.scale(1+.6*float64(i))), side, up, .22-.05*float64(i), 0, 4, 0, c)
		}
	case Ice: // A long faceted spear.
		tip, tail := s.at.add(s.dir.scale(1.1)), s.at.sub(s.dir.scale(1.6))
		for i := range 4 {
			a := turn/3 + math.Pi/2*float64(i)
			l.line(tip, around(0, .3, a), c)
			l.line(around(0, .3, a), tail, c)
			l.line(around(0, .3, a), around(0, .3, a+math.Pi/2), c)
		}
	case Gas: // A small hoop; five leave together.
		l.loop(s.at, side, up, .28, turn, 7, .15, c)
		l.loop(s.at.sub(s.dir.scale(.35)), side, up, .18, -turn, 6, .15, c)
	case Electric: // A forked bolt, never still.
		last := s.at.sub(s.dir.scale(1.8))
		for i := 1; i <= 5; i++ {
			k := s.age/2*7 + i
			p := around(1.8-.45*float64(i), .35*math.Abs(jag(k)), math.Pi*jag(k+3))
			l.line(last, p, c)
			if i > 2 {
				l.line(p, around(1.4-.45*float64(i), .6, math.Pi*jag(k+5)), c)
			}
			last = p
		}
	case Slop: // A lopsided blob that stretches.
		stretch := 1 + .3*math.Sin(turn)
		l.loop(s.at, side, up, .45*stretch, turn/2, 9, .3, c)
		l.loop(s.at, side, s.dir, .5/stretch, turn/2, 9, .3, c)
	}
}

func (l *lines) sightLines(s *sight) {
	c := s.magic.Colour()
	k := float64(s.age) / sightSteps // 0 as it begins, 1 as it goes.
	c = Colour{fade(c.R, ground.R, k), fade(c.G, ground.G, k), fade(c.B, ground.B, k)}
	flatA, flatB, tall := Vec{1, 0, 0}, Vec{0, 1, 0}, Vec{0, 0, 1}
	rays := func(count int, from, to float64) {
		for i := range count {
			d := Vec{jag(i * 3), jag(i*3 + 1), jag(i*3+2)*.8 + .2}
			if n := d.length(); n > .1 {
				l.line(s.at.add(d.scale(from/n)), s.at.add(d.scale(to/n)), c)
			}
		}
	}
	switch s.what {
	case sightHit:
		switch s.magic {
		case Water, Gas: // Rings spreading.
			l.loop(s.at, flatA, flatB, .3+1.4*k, k, 10, .1, c)
			l.loop(s.at, flatA, tall, .2+k, k, 10, .1, c)
		default:
			rays(9, .2+.8*k, .5+1.6*k)
		}
	case sightHeal: // Lobes folding inward.
		l.loop(s.at, flatA, tall, 1.4*(1-k), k*3, 9, .3, c)
		l.loop(s.at, flatB, tall, 1.4*(1-k), -k*3, 9, .3, c)
	case sightMiss:
		l.loop(s.at, flatA, tall, .3, 0, 4, 0, c)
	case sightBlow:
		rays(6, .3+.5*k, .6+k)
	case sightBlast:
		l.loop(s.at, flatA, flatB, blastReach*math.Sqrt(k), k, 24, .04, c)
		l.loop(s.at.add(Vec{0, 0, 2}), flatA, flatB, blastReach*.8*math.Sqrt(k), -k, 20, .06, c)
	case sightTeleport:
		for i := range 4 {
			l.loop(s.at.add(Vec{0, 0, float64(i)*1.5 - 2.5}), flatA, flatB, 1.2*(1-k), k*4+float64(i), 5, .2, c)
		}
	case sightBurst: // Blobs flying every way, and falling.
		t := float64(s.age) * dt
		for i := range 16 {
			d := Vec{jag(i * 3), jag(i*3 + 1), jag(i*3+2) + .6}
			p := s.at.add(d.scale(9 * t))
			p.Z -= gravity / 2 * t * t
			l.loop(p, flatA, tall, .3+.25*math.Abs(jag(i+50)), t*6, 6, .3, c)
		}
		l.loop(s.at, flatA, flatB, 1+4*k, k, 14, .25, c)
	}
}

func fade(from, to uint8, k float64) uint8 { return uint8(float64(from)*(1-k) + float64(to)*k) }

// pursuerShape is the Pursuer: a lopsided blob leaning into its run, on two
// short legs, with an arm that goes up before a heavy blow. It's drawn, never
// used by the rules, which only know a body 2 feet wide.
func pursuerShape(p *Fighter, at Vec, step int64) []Solid {
	c := p.Magic.Colour()
	if p.Struck > 0 && p.Struck/4%2 == 0 {
		c = Colour{255, 255, 255}
	}
	sin, cos := p.Face.sincos()
	place := func(ahead, side, up float64) Vec {
		return Vec{at.X + sin*ahead + cos*side, at.Y + cos*ahead - sin*side, at.Z + up}
	}
	time := float64(step) * dt
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	lean := min(speed/24, 1) * .7
	stride := math.Sin(time*speed*1.2) * min(speed/12, 1) * .5
	breath := 1 + .06*math.Sin(time*5)
	h := p.Height / standHeight
	var out []Solid
	part := func(v Vec, radius float64, sides int, high float64) {
		s := Pillar(v.X, v.Y, radius, sides, v.Z, v.Z+high, c)
		// Turned to face the way it's going.
		for i := range s.Corners {
			dx, dy := s.Corners[i].X-v.X, s.Corners[i].Y-v.Y
			s.Corners[i] = Point{v.X + dx*cos + dy*sin, v.Y - dx*sin + dy*cos}
		}
		out = append(out, s)
	}
	part(place(stride, .45, 0), .3, 5, 1.2*h)
	part(place(-stride, -.45, 0), .3, 5, 1.2*h)
	part(place(0, 0, 1.2*h), .95*breath, 7, 1.6*h)
	part(place(lean*.6, .08, 2.8*h), .8/breath, 6, 1.3*h)
	part(place(lean, -.05, 4.1*h), .55, 5, 1.1*h)
	hand := 2.4 * h
	if p.Held > 0 {
		hand = (2.4 + 2.8*min(1, float64(p.Held)/heavySteps)) * h
	} else if p.Swung > 0 {
		hand = 1.8 * h
	}
	reach := .5 + float64(p.Swung)/swingSteps
	part(place(reach, .95, hand), .28, 5, .7*h)
	part(place(.5, -.95, 2.4*h), .28, 5, .7*h)
	return out
}

// eyes are two marks on a slop's face, to show which way it's looking.
func (l *lines) eyes(p *Fighter, at Vec) {
	sin, cos := p.Face.sincos()
	lean := min(math.Hypot(p.Speed.X, p.Speed.Y)/24, 1) * .7
	for _, s := range []float64{-.22, .22} {
		v := Vec{at.X + sin*(lean+.6) + cos*s, at.Y + cos*(lean+.6) - sin*s, at.Z + 4.75*p.Height/standHeight}
		l.loop(v, Vec{cos, -sin, 0}, Vec{0, 0, 1}, .12, 0, 4, 0, Colour{255, 255, 255})
	}
}

// Scene is everything that moves about: solids to draw as the map is, and loose
// lines.
type Scene struct {
	Solids []Solid
	Lines  []Mark
}

// Scene is what's moving, part way between the last two steps.
func (c *Clock) Scene() Scene {
	g := c.Game
	part := c.owed * StepsPerSecond
	var s Scene
	var l lines
	for i := range g.Players {
		if p := &g.Players[i]; i != c.Me && p.Health > 0 {
			s.Solids = append(s.Solids, Figure(c.between(i), p.Height, playerColours[i])...)
		}
	}
	for i := range g.Creatures {
		p := &g.Creatures[i].Fighter
		at := p.Feet
		for _, b := range c.slopsBefore {
			if d := p.Feet.sub(b.feet); b.id == p.ID && d.length() < 5 {
				at = b.feet.add(d.scale(part))
			}
		}
		s.Solids = append(s.Solids, pursuerShape(p, at, g.Steps)...)
		l.eyes(p, at)
		if p.Guarding {
			l.loop(at.add(Vec{0, 0, 3}), Vec{1, 0, 0}, Vec{0, 1, 0}, 1.4, 0, 8, 0, p.Magic.Colour())
		}
	}
	for i := range g.shots {
		b := g.shots[i]
		b.at = b.at.add(b.dir.scale((part - 1) * shotSpeed * dt)) // It's part way here.
		if b.gone > 1.2 || b.by != g.Players[c.Me].ID {
			l.shotLines(&b)
		}
	}
	for i := range g.sights {
		l.sightLines(&g.sights[i])
	}
	if p := &g.Players[c.Me]; p.Aiming {
		mark := Electric.Colour()
		if !p.CanLand {
			mark = Colour{150, 90, 90}
		}
		at := p.Landing.add(Vec{0, 0, .05})
		spin := float64(g.Steps) * .05
		l.loop(at, Vec{1, 0, 0}, Vec{0, 1, 0}, 1, spin, 6, 0, mark)
		if p.CanLand {
			l.loop(at, Vec{1, 0, 0}, Vec{0, 1, 0}, .6, -spin, 6, 0, mark)
			l.line(at, at.add(Vec{0, 0, 3}), mark)
		}
	}
	s.Lines = l.out
	return s
}
