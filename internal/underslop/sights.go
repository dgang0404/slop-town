// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// sight is something to be seen for a moment and nothing more: it changes
// nothing in the game.
type sight struct {
	what  sightKind
	magic Magic
	at    Vec
	from  Vec // The other end of a bolt.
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
	sightCall // A slop calling the others.
	sightBolt
	sightGas // Gas's ball going off.
	sightSplash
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

// Fill is a flat triangle in the air, seen from both sides. Light is how bright
// it is, up to 1.
type Fill struct {
	A, B, C Vec
	Colour  Colour
	Light   float64
}

// lines draws what isn't solid: loose lines, and flat shapes.
type lines struct {
	out   []Mark
	fills []Fill
}

func (l *lines) fill(a, b, c Vec, colour Colour, light float64) {
	l.fills = append(l.fills, Fill{a, b, c, colour, light})
}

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

// round gives the corners of a ring, one at a time.
func round(at, side, up Vec, radius, spin float64, corners int, wobble float64) func(int) Vec {
	return func(i int) Vec {
		a := spin + 2*math.Pi*float64(i%corners)/float64(corners)
		r := radius * (1 + wobble*math.Sin(3*a+spin*2))
		return at.add(side.scale(r * math.Cos(a))).add(up.scale(r * math.Sin(a)))
	}
}

func (l *lines) loop(at, side, up Vec, radius, spin float64, corners int, wobble float64, c Colour) {
	p := round(at, side, up, radius, spin, corners, wobble)
	for i := range corners {
		l.line(p(i), p(i+1), c)
	}
}

// disc is a loop filled in, and band the space between it and a smaller one.
func (l *lines) disc(at, side, up Vec, radius, spin float64, corners int, wobble float64, c Colour, light float64) {
	p := round(at, side, up, radius, spin, corners, wobble)
	for i := range corners {
		l.fill(at, p(i), p(i+1), c, light)
	}
}

func (l *lines) band(at, side, up Vec, radius, thick, spin float64, corners int, wobble float64, c Colour, light float64) {
	p, q := round(at, side, up, radius, spin, corners, wobble), round(at, side, up, max(0, radius-thick), spin, corners, wobble)
	for i := range corners {
		l.fill(p(i), p(i+1), q(i), c, light)
		l.fill(q(i), p(i+1), q(i+1), c, light)
	}
}

// cone joins a ring to a point, each side a little brighter or darker than the
// next.
func (l *lines) cone(tip Vec, ring func(int) Vec, corners int, c Colour) {
	for i := range corners {
		l.fill(tip, ring(i), ring(i+1), c, 1-.3*float64(i%2)-.1*float64(i%3))
	}
}

// bolt is a jagged flat ribbon from one place to another, drawn twice over so
// that it's seen from any side.
func (l *lines) bolt(from, to Vec, seed int, thick float64, c Colour) {
	line := to.sub(from)
	long := line.length()
	if long < .1 {
		return
	}
	side, up := frameOf(line.scale(1 / long))
	parts := min(24, 3+int(long/6))
	at := func(i int) Vec {
		off := .9 * min(1, long/12)
		if i == 0 || i == parts {
			off = 0
		}
		return from.add(line.scale(float64(i) / float64(parts))).add(side.scale(off * jag(i*2+seed*31))).add(up.scale(off * jag(i*2+1+seed*31)))
	}
	for i := range parts {
		a, b := at(i), at(i+1)
		// It starts thin, since it often starts at the hand of whoever is looking.
		wide := func(i int) float64 { return thick * min(1, .1+float64(i)*long/float64(parts)/25) }
		for k, d := range []Vec{side, up} {
			d, e := d.scale(wide(i)), d.scale(wide(i+1))
			l.fill(a.add(d), a.sub(d), b.add(e), c, 1-.2*float64(k))
			l.fill(b.add(e), a.sub(d), b.sub(e), c, 1-.2*float64(k))
		}
	}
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
	switch s.magic {
	case Fire: // Nine small sparks fan out, each a pointed cone with a tail.
		ring := round(s.at, side, up, .26, turn, 4, 0)
		l.cone(s.at.add(s.dir.scale(.5)), ring, 4, c)
		l.cone(s.at.sub(s.dir.scale(min(1.8, s.gone/2))), ring, 4, c)
	case Water: // A rolling hollow ball with drops behind.
		ring := round(s.at, side, up, .5, turn, 8, 0)
		l.cone(s.at.add(s.dir.scale(.45)), ring, 8, c)
		l.cone(s.at.sub(s.dir.scale(.45)), ring, 8, c)
		for i := range 3 {
			l.disc(s.at.sub(s.dir.scale(1+.6*float64(i))), side, up, .22-.05*float64(i), 0, 4, 0, c, .8)
		}
	case Ice: // A flat blade from side to side, its sharp edge ahead, as wide as what it hits.
		up := cross(s.side, s.dir)
		at := func(aside, ahead, high float64) Vec {
			return s.at.add(s.side.scale(aside)).add(s.dir.scale(ahead)).add(up.scale(high))
		}
		for _, high := range [2]float64{bladeThick, -bladeThick} {
			for _, end := range [2]float64{-s.left, s.right} {
				light := 1.0
				if high < 0 {
					light = .6
				} else if end > 0 {
					light = .85
				}
				l.fill(at(0, .9, 0), at(end, -.2, 0), at(0, 0, high), c, light)
				l.fill(at(0, 0, high), at(end, -.2, 0), at(0, -.5, 0), c, light*.75)
			}
		}
		white := Colour{255, 255, 255}
		l.line(at(-s.left, -.2, 0), at(0, .9, 0), white)
		l.line(at(0, .9, 0), at(s.right, -.2, 0), white)
	case Gas: // A big slow ball, rolling, with a hoop round it.
		const across, high = 9, 5
		at := func(i, j int) Vec {
			a, b := turn/3+2*math.Pi*float64(i%across)/across, math.Pi*float64(j)/high
			r := s.radius * math.Sin(b) * (1 + .08*math.Sin(turn+float64(3*(i%across)+j)))
			return s.at.add(side.scale(r * math.Cos(a))).add(s.dir.scale(r * math.Sin(a))).add(up.scale(s.radius * math.Cos(b)))
		}
		for i := range across {
			for j := range high {
				light := .95 - .12*float64(j) - .1*float64(i%2)
				l.fill(at(i, j), at(i+1, j), at(i, j+1), c, light)
				l.fill(at(i, j+1), at(i+1, j), at(i+1, j+1), c, light)
			}
		}
		l.band(s.at, side, s.dir, s.radius*1.35, .2, -turn/2, 12, .1, c, 1)
	case Electric: // A bolt from where it began, there almost at once.
		l.bolt(s.leg, s.at, s.age, .22, c)
	case Slop: // A lopsided blob that stretches.
		stretch := 1 + .3*math.Sin(turn)
		l.disc(s.at, side, up, .9*s.radius*stretch, turn/2, 9, .3, c, 1)
		l.disc(s.at, side, s.dir, s.radius/stretch, turn/2, 9, .3, c, .8)
		l.disc(s.at, up, s.dir, s.radius/stretch, turn/2, 9, .3, c, .65)
	}
}

func (l *lines) sightLines(s *sight) {
	c := s.magic.Colour()
	k := float64(s.age) / sightSteps // 0 as it begins, 1 as it goes.
	light := 1 - .5*k
	thin := .5 * (1 - k) // Rings and rays thin away to nothing.
	flatA, flatB, tall := Vec{1, 0, 0}, Vec{0, 1, 0}, Vec{0, 0, 1}
	rays := func(count int, from, to float64) {
		for i := range count {
			d := Vec{jag(i * 3), jag(i*3 + 1), jag(i*3+2)*.8 + .2}
			if n := d.length(); n > .1 {
				a, b := s.at.add(d.scale(from/n)), s.at.add(d.scale(to/n))
				side, _ := frameOf(d.scale(1 / n))
				side = side.scale(.2 * thin)
				l.fill(a.add(side), a.sub(side), b, c, light)
				l.fill(a.add(Vec{0, 0, .2 * thin}), a.sub(Vec{0, 0, .2 * thin}), b, c, light)
			}
		}
	}
	switch s.what {
	case sightHit:
		switch s.magic {
		case Water, Gas: // Rings spreading.
			l.band(s.at, flatA, flatB, .3+1.4*k, thin, k, 10, .1, c, light)
			l.band(s.at, flatA, tall, .2+k, thin, k, 10, .1, c, light)
		default:
			rays(9, .2+.8*k, .5+1.6*k)
		}
	case sightHeal: // Lobes folding inward.
		l.band(s.at, flatA, tall, 1.4*(1-k), .2, k*3, 9, .3, c, 1)
		l.band(s.at, flatB, tall, 1.4*(1-k), .2, -k*3, 9, .3, c, .8)
	case sightMiss:
		l.band(s.at, flatA, tall, .3, .2*thin, 0, 4, 0, c, light)
	case sightBlow:
		rays(6, .3+.5*k, .6+k)
	case sightBlast:
		l.band(s.at, flatA, flatB, blastReach*math.Sqrt(k), 4*thin, k, 24, .04, c, light)
		l.band(s.at.add(Vec{0, 0, 2}), flatA, flatB, blastReach*.8*math.Sqrt(k), 3*thin, -k, 20, .06, c, light)
	case sightBolt: // It's there at once and gone soon after.
		if s.age < 14 {
			l.bolt(s.from, s.at, s.age/3, .22*(1-float64(s.age)/14), c)
		}
	case sightGas:
		wide := gasBurst * math.Sqrt(k)
		for i := range 3 {
			l.band(s.at.add(Vec{0, 0, float64(i-1) * wide * .5}), flatA, flatB, wide*(1-.25*math.Abs(float64(i-1))), 5*thin, k*2+float64(i), 14, .12, c, light)
		}
		l.band(s.at, flatA, tall, wide, 3*thin, k, 14, .12, c, light)
		l.band(s.at, flatB, tall, wide, 3*thin, -k, 14, .12, c, light*.8)
	case sightSplash: // As wide as it reaches, all round.
		wide := slopSplash * min(1, math.Sqrt(2*k))
		l.band(s.at, flatA, flatB, wide, 2.5*thin, k, 14, .1, c, light)
		l.band(s.at, flatA, tall, wide, 1.5*thin, k, 14, .1, c, light)
		l.band(s.at, flatB, tall, wide, 1.5*thin, -k, 14, .1, c, light*.8)
		rays(9, wide*.3, wide)
	case sightCall:
		l.band(s.at, flatA, flatB, .5+3*k, thin, k, 12, 0, c, light)
		l.band(s.at, flatA, flatB, .3+1.5*k, thin/2, k, 12, 0, c, light)
	case sightTeleport:
		for i := range 4 {
			l.band(s.at.add(Vec{0, 0, float64(i)*1.5 - 2.5}), flatA, flatB, 1.2*(1-k), .3, k*4+float64(i), 5, .2, c, 1)
		}
	case sightBurst: // Blobs flying every way, and falling.
		t := float64(s.age) * dt
		for i := range 16 {
			d := Vec{jag(i * 3), jag(i*3 + 1), jag(i*3+2) + .6}
			p := s.at.add(d.scale(9 * t))
			p.Z -= gravity / 2 * t * t
			big := (.3 + .25*math.Abs(jag(i+50))) * (1 - .6*k)
			l.disc(p, flatA, tall, big, t*6, 6, .3, c, 1)
			l.disc(p, flatB, tall, big, t*6, 6, .3, c, .75)
		}
		l.band(s.at, flatA, flatB, 1+4*k, 2*thin, k, 14, .25, c, light)
	}
}

const (
	eyeSeen = 130.0              // How near a house's eyes are drawn.
	eyeTurn = 5 * StepsPerSecond // How long each looks, or doesn't.
)

// watch draws an eye of a house. Mostly it's half shut and looks at nothing.
func (l *lines) watch(e *Eye, n int, steps int64, viewer Vec) {
	to := viewer.sub(e.At)
	sin, cos := e.Face.sincos()
	if to.length() > eyeSeen || to.X*sin+to.Y*cos <= 0 {
		return
	}
	n /= 2 // The two eyes of a house go together.
	time := steps + int64(n)*97
	open, along := .45, 0.0
	if jag(int(time/eyeTurn)*13+n*7) > .1 {
		k := float64(time%eyeTurn) / eyeTurn
		open = .45 + .55*min(1, 8*min(k, 1-k))
		along = max(-.6, min(.6, 2*(to.Y*sin-to.X*cos)/to.length()))
	}
	at := func(x, up, out float64) Vec { // From -1 to 1 across it, as the viewer sees it, and up.
		a := x * e.Wide / 2
		return e.At.add(Vec{sin*out - cos*a, sin*a + cos*out, a*e.Slant + up*e.High/2})
	}
	lid := func(x float64) float64 { return open * (1 - x*x) }
	const parts = 6
	for i := range parts {
		x0, x1 := 2*float64(i)/parts-1, 2*float64(i+1)/parts-1
		for _, up := range []float64{-1, 1} {
			l.fill(at(0, 0, 0), at(x0*1.15, up*(lid(x0)*1.1+.25), 0), at(x1*1.15, up*(lid(x1)*1.1+.25), 0), rim, 1)
			l.fill(at(0, 0, .04), at(x0, up*lid(x0), .04), at(x1, up*lid(x1), .04), e.Colour, .55+.4*open)
		}
	}
	tall := lid(along) * .95
	l.fill(at(along-.1, 0, .08), at(along, tall, .08), at(along+.1, 0, .08), rim, 1)
	l.fill(at(along-.1, 0, .08), at(along, -tall, .08), at(along+.1, 0, .08), rim, 1)
}

// Scene is everything that moves about.
type Scene struct {
	Slops  []Pose
	Solids []Solid
	Fills  []Fill
	Lines  []Mark
}

// Scene is what's moving, part way between the last two steps.
func (c *Clock) Scene() Scene {
	g := c.Game
	part := c.owed * StepsPerSecond
	var s Scene
	var l lines
	cam, now := c.Camera(), g.Steps
	eye := cam.Eye
	if c.Tour != nil {
		now = c.Tour.Steps()
	}
	sin, cos := cam.Face.sincos()
	sinTilt, cosTilt := cam.Tilt.sincos()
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
		slop := &g.Creatures[i]
		if to := at.sub(cam.Eye); at.sub(eye).length() > DrawDistance || (to.X*sin+to.Y*cos)*cosTilt+to.Z*sinTilt < -2*p.Tall {
			continue // Too far, or behind.
		}
		s.Slops = append(s.Slops, pose(slop, at, now, cam.Eye))
		s.Solids = added(s.Solids, slop, at, now)
		if p.Guarding {
			l.band(at.add(Vec{0, 0, p.Tall / 2}), Vec{1, 0, 0}, Vec{0, 1, 0}, p.Girth+.8, .3, 0, 8, 0, Colour{255, 255, 255}, 1)
		}
	}
	for _, w := range g.Worlds() {
		for i := range w.Map.Eyes {
			l.watch(&w.Map.Eyes[i], i, now, eye)
		}
	}
	for i := range g.shots {
		b := g.shots[i]
		b.at = b.at.add(b.dir.scale((part - 1) * b.speed * dt)) // It's part way here.
		if b.gone > max(1.2, 2.4*b.radius, 1.7*b.right) && (b.magic != Fire || b.gone > 4) || b.by != g.Players[c.Me].ID {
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
		if p.InAir { // Rings where the feet and the head will be, and a line to the ground.
			l.band(at.add(Vec{0, 0, standHeight}), Vec{1, 0, 0}, Vec{0, 1, 0}, 1, .2, float64(g.Steps)*.05, 6, 0, mark, 1)
			l.band(at.add(Vec{0, 0, standHeight / 2}), Vec{1, 0, 0}, Vec{0, 0, 1}, standHeight/2, .25, 0, 10, 0, mark, 1)
			l.band(at.add(Vec{0, 0, standHeight / 2}), Vec{0, 1, 0}, Vec{0, 0, 1}, standHeight/2, .25, 0, 10, 0, mark, .8)
			down, _, _ := g.ray(at, at.sub(Vec{0, 0, 200}), 0)
			l.line(at, at.sub(Vec{0, 0, 200 * down}), mark)
		}
		spin := float64(g.Steps) * .05
		l.band(at, Vec{1, 0, 0}, Vec{0, 1, 0}, 1, .2, spin, 6, 0, mark, 1)
		if p.CanLand {
			l.disc(at, Vec{1, 0, 0}, Vec{0, 1, 0}, .6, -spin, 6, 0, mark, 1)
			l.line(at, at.add(Vec{0, 0, 3}), mark)
		}
	}
	s.Lines, s.Fills = l.out, l.fills
	return s
}
