// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// How the thirty slops look: simple solid shapes of our own, each with its own
// outline, so they can be told apart before their colour is made out. Only the
// size and girth in Breeds matter to the rules.

// part is one upright piece of a slop: a ring of corners, longer or wider if
// need be, from one height to another. Places are in feet from the middle of its
// feet, facing ahead.
type part struct {
	ahead, side, up  float64
	long, wide, high float64 // Half as long and wide as it is, and how tall.
	corners          int     // Minus 4 is a box square to the way it faces.
	does             does
	pair             bool // One on each side.
}

// does is how a part moves.
type does int

const (
	sits  does = iota // Breathes a little.
	steps             // A foot, forward and back as it goes.
	hits              // An arm: up before a blow and out as it lands.
	flaps             // A wing, up and down.
	bobs              // Hangs in the air, rising and falling.
	sways             // Swings from side to side, more the further back it is.
	turns             // Goes round the middle.
)

// box is a piece with square corners.
func box(ahead, side, up, long, wide, high float64, d does) part {
	return part{ahead, side, up, long * math.Sqrt2, wide * math.Sqrt2, high, -4, d, false}
}

// post is an upright with so many corners.
func post(ahead, side, up, radius, high float64, corners int, d does) part {
	return part{ahead, side, up, radius, radius, high, corners, d, false}
}

func two(p part) part { p.pair = true; return p }

// shapes are in the order of Breeds. The biggest pieces come first: far off,
// only the first few are drawn.
var shapes = [len(Breeds)][]part{
	// Grade 1.
	{ // Swarmer: a squat heap on two feet.
		post(0, 0, .5, .9, 1, 8, sits), post(.1, 0, 1.5, .65, .8, 7, sits), post(.15, .05, 2.3, .35, .7, 5, sits), two(box(0, .5, 0, .25, .2, .5, steps))},
	{ // Scout: a small saucer with two wings.
		post(0, 0, .8, .6, .7, 6, bobs), two(box(-.1, 1.2, 1.2, .35, .7, .12, flaps)), post(.5, 0, 1.1, .2, .25, 4, bobs), post(-.6, 0, 1, .15, 1.2, 3, bobs)},
	{ // Ambusher: a bunch of tall shards.
		post(0, 0, 0, .4, 5, 3, sits), post(.2, .45, 0, .3, 3.6, 3, sits), post(-.25, -.4, 0, .32, 4.2, 4, sits), post(.4, -.3, 0, .22, 2.4, 3, hits), post(-.4, .3, 0, .2, 1.8, 3, sits)},
	{ // Harasser: a box high up on three thin legs, with two rods.
		box(0, 0, 2.6, .5, .6, .9, sits), two(post(.45, .6, 0, .12, 2.6, 4, steps)), post(-.6, 0, 0, .12, 2.6, 4, steps), two(post(0, .4, 3.5, .06, 1.1, 3, sits))},
	{ // Scavenger: long and low, with a hump behind and two claws in front.
		post(-.5, 0, .4, .9, 2.4, 7, sits), box(.6, 0, .4, .7, .5, .8, sits), two(box(1.4, .7, .3, .45, .15, .4, hits)), two(box(-.2, .8, 0, .15, .15, .5, steps)), box(-.4, .3, 2.8, .3, .3, .3, sits)},
	{ // Pursuer: leaning into its run on two long legs.
		post(.25, 0, 1.9, .75, 1.5, 6, sits), post(.7, 0, 3.3, .6, 1.2, 6, sits), post(1.05, 0, 4.2, .4, 1, 5, sits), two(post(0, .4, 0, .22, 1.9, 5, steps)), two(post(.6, .95, 2.3, .22, .7, 5, hits))},
	// Grade 2.
	{ // Pack leader: a long body on four legs, its head up, with a crest.
		box(0, 0, 1.4, 1.5, .5, 1.1, sits), box(1.5, 0, 2.2, .4, .35, 1, sits), two(post(1.1, .4, 0, .16, 1.4, 4, steps)), two(post(-1.1, .4, 0, .16, 1.4, 4, steps)), box(1.3, 0, 3.2, .5, .06, 1.2, sits), box(-1.8, 0, 2, .4, .08, .3, sways)},
	{ // Skirmisher: a middle with four pods out on the corners.
		post(0, 0, 1, .55, 1, 6, bobs), two(post(.95, .95, .8, .38, 1.4, 5, bobs)), two(post(-.95, .95, .8, .38, 1.4, 5, bobs)), box(0, 0, 1.4, 1.1, .08, .15, bobs)},
	{ // Interceptor: a wedge, all point.
		post(0, 0, 1.2, 1.2, .8, 3, sits), post(.15, 0, 2, .9, .8, 3, sits), post(.3, 0, 2.8, .6, 1.2, 3, sits), two(post(-.2, .4, 0, .2, 1.2, 3, steps))},
	{ // Lure: a tall bent stalk with a light held out in front.
		post(0, 0, 0, .55, 1.4, 6, sits), post(-.1, 0, 1.4, .28, 4, 5, sways), box(.7, 0, 5.9, .9, .1, .15, sits), post(1.5, 0, 4.7, .35, .7, 6, bobs), post(1.5, 0, 5.4, .05, .5, 3, bobs), post(-.1, 0, 5.4, .4, 1, 5, sits)},
	{ // Sentry: a block with a slab for a lid and a wide plate held in front.
		box(-.2, 0, .8, .6, .7, 3.9, sits), box(-.2, 0, 4.7, .9, 1, .5, sits), box(.85, 0, .7, .1, 1.1, 3, hits), two(box(-.2, .45, 0, .3, .25, .8, steps)), box(-.2, 0, 5.2, .25, .25, .8, sits)},
	{ // Disruptor: wide and flat, with big pincers and many legs.
		part{0, 0, .9, .8, 1.3, .9, 8, sits, false}, two(part{1.2, .9, .9, .55, .3, .5, 6, hits, true}), two(post(.4, 1.3, 0, .1, 1.2, 3, steps)), two(post(-.1, 1.4, 0, .1, 1.2, 3, steps)), two(post(-.6, 1.2, 0, .1, 1.2, 3, steps)), two(post(.5, .3, 1.8, .07, .8, 3, sits))},
	// Grade 3.
	{ // Coordinator: a column with blocks going round its head.
		post(0, 0, 0, .7, 2.6, 6, sits), post(0, 0, 2.6, .45, 2, 6, sits), post(0, 0, 4.6, .35, 1, 5, sits), post(1.1, 0, 4.9, .22, .6, 4, turns), post(-.55, .95, 5.3, .22, .6, 4, turns), post(-.55, -.95, 5.7, .22, .6, 4, turns)},
	{ // Bodyguard: square, with a slab on each side.
		box(0, 0, 1, .7, .8, 3.8, sits), two(box(.2, 1.35, .4, .9, .12, 4.8, hits)), box(.1, 0, 4.8, .4, .4, 1.2, sits), two(box(0, .4, 0, .3, .3, 1, steps))},
	{ // Healer: a ball on a thin stalk, with four short arms like a plus.
		post(0, 0, 2.2, .9, 1.6, 8, bobs), post(0, 0, 0, .18, 2.2, 5, sways), box(0, 0, 2.8, 1.1, .25, .4, bobs), box(0, 0, 2.8, .25, 1.1, .4, bobs), post(0, 0, 3.8, .3, 1.6, 4, bobs), post(0, 0, 0, .6, .25, 6, sits)},
	{ // Hunter: great wings, a beak and a long tail.
		part{0, 0, 1.2, 1.1, .45, .9, 6, bobs, false}, two(box(0, 1.3, 1.6, .55, .85, .12, flaps)), two(box(-.2, 2.6, 1.6, .35, .5, .1, flaps)), post(1.3, 0, 1.5, .3, .5, 3, bobs), box(-1.6, 0, 1.5, .8, .1, .12, sways), box(-2.6, 0, 1.4, .3, .35, .12, sways)},
	{ // Breaker: a great hammer of a head on little legs.
		box(.1, 0, 3.4, .8, 1.4, 1.8, sits), post(0, 0, 1.2, .45, 2.2, 6, sits), two(box(0, .35, 0, .25, .2, 1.2, steps)), box(.1, 0, 5.2, .3, .3, 1.1, sits)},
	{ // Elementalist: thin tiers with a ring of spikes on top.
		post(0, 0, 0, .8, 1.2, 7, sits), post(0, 0, 1.2, .55, 1.8, 6, sits), post(0, 0, 3, .35, 1.8, 5, sits), post(0, 0, 4.8, .15, 2.2, 3, sits), two(post(.35, .35, 4.8, .1, 1.3, 3, sits)), two(post(-.35, .35, 4.8, .1, 1.3, 3, sits))},
	// Grade 4.
	{ // Commander: a stepped mound with a pole and flag.
		post(0, 0, 0, 1.6, 1.3, 8, sits), post(0, 0, 1.3, 1.15, 1.3, 8, sits), post(0, 0, 2.6, .7, 1.3, 7, sits), post(-.6, 0, 2.6, .08, 4.8, 3, sits), box(-1.2, 0, 6.2, .55, .05, 1.1, sways), post(.1, 0, 3.9, .35, .8, 5, sits)},
	{ // Strategist: a wide cap with long threads hanging down.
		post(0, 0, 3, 1.8, .6, 10, bobs), post(0, 0, 3.6, 1.1, .7, 8, bobs), two(post(.9, .7, .3, .07, 2.7, 3, bobs)), two(post(-.2, 1.2, 0, .07, 3, 3, bobs)), two(post(-1, .4, .5, .07, 2.5, 3, bobs)), post(0, 0, 4.3, .35, .3, 6, bobs)},
	{ // Siegemaster: a long low ram on six feet.
		box(0, 0, 1.2, 1.9, .7, 1.6, sits), box(2.2, 0, 1.4, .5, .45, 1.2, hits), two(box(1.3, .9, 0, .25, .2, 1.3, steps)), two(box(0, .9, 0, .25, .2, 1.3, steps)), two(box(-1.3, .9, 0, .25, .2, 1.3, steps)), box(-1, 0, 2.8, .6, .5, 2.2, sits)},
	{ // Warden: a walking gateway, two posts and a beam.
		two(box(0, 1.1, 0, .4, .35, 6, steps)), box(0, 0, 6, .5, 1.6, .9, sits), box(0, 0, 6.9, .3, .6, 1.1, sits), post(0, 0, 4.7, .25, 1.3, 4, bobs)},
	{ // Reinforcement leader: upright, with three tall poles on its back.
		post(0, 0, 2, .8, 2, 6, sits), post(.1, 0, 4, .45, 1.1, 5, sits), two(post(0, .45, 0, .25, 2, 5, steps)), post(-.7, 0, 2.6, .07, 5, 3, sways), two(post(-.6, .6, 2.6, .07, 4.2, 3, sways)), two(post(.5, 1, 2.5, .22, 1, 5, hits))},
	{ // Executioner: tall and thin, with one great blade.
		post(0, 0, 3, .5, 2.8, 5, sits), post(0, 0, 0, .3, 3, 4, sits), post(.1, 0, 5.8, .3, 2.6, 4, sits), box(1.3, .9, 1.6, .9, .06, 4.4, hits), box(.4, .9, 3.8, .5, .12, .3, hits)},
	// Grade 5.
	{ // Overlord: a tower with a crown.
		post(0, 0, 0, 1.8, 2.4, 6, sits), post(0, 0, 2.4, 1.4, 2.6, 6, sits), post(0, 0, 5, 1.6, .7, 6, sits), post(1.1, 0, 5.7, .3, 3.7, 3, sits), two(post(.35, 1.05, 5.7, .3, 3, 3, sits)), two(post(-.9, .65, 5.7, .3, 3.4, 3, sits)), two(post(1, 1.7, 2.4, .35, 1.6, 5, hits))},
	{ // Broodmaster: a huge round body with little ones all about it.
		post(0, 0, .6, 2.3, 2.4, 10, sits), post(0, 0, 3, 1.7, 1.8, 9, sits), post(.4, 0, 4.8, .9, 1.6, 7, sits), post(2.5, 0, 0, .45, .8, 6, turns), post(-1.2, 2.2, 0, .5, 1, 6, turns), post(-1.2, -2.2, 0, .4, .7, 6, turns), two(post(.8, 1.5, 4.8, .3, .7, 6, sits))},
	{ // Conqueror: four legs, an upright chest, and a long lance.
		box(-.6, 0, 2.2, 1.6, .6, 1.4, sits), post(.8, 0, 3.4, .75, 2.6, 6, sits), post(.9, 0, 6, .4, 1.3, 5, sits), two(post(.7, .5, 0, .22, 2.2, 4, steps)), two(post(-1.9, .5, 0, .22, 2.2, 4, steps)), box(2.6, 1, 4.4, 2.2, .07, .16, hits), box(.7, 0, 7.3, .6, .06, 1.1, sits)},
	{ // Archmage: thin tiers with air between, and shards going round.
		post(0, 0, .4, 1.1, .5, 8, bobs), post(0, 0, 1.6, .85, 1.6, 7, bobs), post(0, 0, 3.8, .6, 1.8, 6, bobs), post(0, 0, 6.2, .35, 2.4, 4, bobs), post(1.3, 0, 4.4, .16, 1.6, 3, turns), post(-.65, 1.15, 3.4, .16, 1.6, 3, turns), post(-.65, -1.15, 5.4, .16, 1.6, 3, turns)},
	{ // Behemoth: a huge hunched back, thick legs, and a low horned head.
		part{-.5, 0, 2.2, 2.2, 2.1, 3.4, 9, sits, false}, post(-.8, 0, 5.6, 1.5, 1.6, 8, sits), box(2, 0, 1.8, .7, .7, 1.6, sits), two(post(1, 1.4, 0, .6, 2.2, 6, steps)), two(post(-1.6, 1.4, 0, .6, 2.2, 6, steps)), two(post(2.6, .8, 2.8, .18, 2, 3, sits)), box(-.8, 0, 7.2, .8, .1, .8, sits)},
	{ // Puppetmaster: a small body high up, a bar, and four blocks hung from it.
		post(0, 0, 5.4, .7, 1.6, 6, bobs), post(0, 0, 7, .4, 1.4, 5, bobs), box(0, 0, 5, 1.5, .1, .15, bobs), box(0, 0, 5, .1, 1.4, .15, bobs), two(post(0, 1.3, 1.4, .05, 3.6, 3, bobs)), post(1.4, 0, 1, .05, 4, 3, bobs), post(-1.4, 0, 1.2, .05, 3.8, 3, bobs),
		two(box(0, 1.3, .7, .25, .25, .7, bobs)), box(1.4, 0, .3, .25, .25, .7, hits), box(-1.4, 0, .5, .25, .25, .7, bobs)},
}

const (
	// farOff is where a slop is drawn with only its biggest pieces: ours, for
	// speed.
	farOff   = 90.0
	farParts = 3
)

// slopShape is a slop as it stands now.
func slopShape(out []Solid, c *Creature, at Vec, step int64, eye Vec) []Solid {
	p := &c.Fighter
	colour := p.Magic.Colour()
	if p.Struck > 0 && p.Struck/4%2 == 0 {
		colour = Colour{255, 255, 255}
	}
	parts := shapes[c.Breed]
	if at.sub(eye).length() > farOff && len(parts) > farParts {
		parts = parts[:farParts]
	}
	time := float64(step)*dt + float64(c.ID)*1.7
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	sin, cos := p.Face.sincos()
	for i := range parts {
		q := &parts[i]
		sides := 1
		if q.pair {
			sides = 2
		}
		for n := range sides {
			ahead, side, up, long, wide := q.ahead, q.side, q.up, q.long, q.wide
			phase := float64(i)
			if n == 1 {
				side, phase = -side, phase+math.Pi
			}
			switch q.does {
			case sits:
				k := 1 + .05*math.Sin(time*4+phase)
				long, wide = long*k, wide*k
			case steps:
				ahead += math.Sin(time*min(speed, 14)+phase) * min(speed/12, 1) * .45
			case hits:
				if p.Held > 0 {
					up += 1.6 * min(1, float64(p.Held)/heavySteps)
				} else if p.Swung > 0 {
					ahead += 1.2 * float64(p.Swung) / swingSteps
				}
			case flaps:
				up += .5 * math.Sin(time*11) * math.Abs(side)
			case bobs:
				up += .15 * math.Sin(time*3+phase)
			case sways:
				side += .25 * math.Sin(time*3+phase) * (1 + math.Abs(ahead))
			case turns:
				s, k := math.Sincos(time * 1.6)
				ahead, side = ahead*k-side*s, ahead*s+side*k
			}
			corners, turn := q.corners, 0.0
			if corners < 0 {
				corners, turn = -corners, .5
			}
			s := Solid{Bottom: at.Z + up, Top: at.Z + up + q.high, Colour: colour, Corners: make([]Point, corners)}
			for k := range corners {
				b, a := math.Sincos(2 * math.Pi * (float64(k) + turn) / float64(corners))
				x, y := ahead+long*a, side+wide*b
				// Ahead is the way it faces, and side is to its right.
				s.Corners[corners-1-k] = Point{at.X + sin*x + cos*y, at.Y + cos*x - sin*y}
			}
			out = append(out, s)
		}
	}
	return out
}

// eyesAt are two marks on the front, to show which way it's looking.
func (l *lines) eyesAt(c *Creature, at Vec) {
	// They go on the highest piece in the middle that's wide enough for them.
	b := &Breeds[c.Breed]
	front, up, wide := 0.0, 0.0, 0.0
	for _, q := range shapes[c.Breed] {
		w, long := q.wide, q.long
		if q.corners < 0 {
			w, long = w/math.Sqrt2, long/math.Sqrt2
		}
		if q.corners == 3 {
			long /= 2
		}
		if v := q.up + q.high*.6; q.side == 0 && q.does != turns && w >= .25 && q.high >= .4 && v > up {
			front, up, wide = q.ahead+long, v, w
		}
	}
	sin, cos := c.Face.sincos()
	size := min(.06+.025*b.Tall, wide*.35)
	for _, s := range []float64{-1.4 * size, 1.4 * size} {
		f := front + .1
		v := Vec{at.X + sin*f + cos*s, at.Y + cos*f - sin*s, at.Z + up}
		l.disc(v, Vec{cos, -sin, 0}, Vec{0, 0, 1}, size*1.5, 0, 4, 0, rim, 1)
		l.disc(v.add(Vec{sin * .03, cos * .03, 0}), Vec{cos, -sin, 0}, Vec{0, 0, 1}, size, 0, 4, 0, Colour{255, 255, 255}, 1)
	}
}
