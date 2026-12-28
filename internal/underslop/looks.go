// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// How the thirty slops look: each is one of the models in models.go, stretched to
// its size, moving in its own way, in the colour of its magic. There are fewer
// models than slops, so some have things of their own added, made of simple
// solid shapes. Which is which is ours (docs/plans/arcade-underslop.md). Only the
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
	hits              // An arm: up before a blow and out as it lands.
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

// moves is how a slop carries itself.
type moves int

const (
	waddles moves = iota // From foot to foot.
	bounces
	stomps
	hovers
)

// kind is how one of the thirty looks.
type kind struct {
	form  form
	wide  float64 // How wide it is for its height, where 1 is as it was made.
	moves moves
	// Its wings or arms start so far out, as a part of its height, and go up and
	// down so much, so fast. With no flaps they only stir.
	wing, flaps, beat float64
	extra             []part
}

// kinds are in the order of Breeds.
var kinds = [len(Breeds)]kind{
	// Grade 1.
	{form: slime, wide: .78, moves: bounces, wing: 9},
	{form: smallBat, wide: .9, moves: hovers, wing: .4, flaps: .55, beat: 17},
	{form: skull, wide: .62, moves: bounces, wing: 9},
	{form: alien, wide: .69, moves: waddles, wing: .34},
	{form: crab, wide: 1.25, moves: waddles, wing: .45, flaps: .2, beat: 6},
	{form: demon, wide: .64, moves: waddles, wing: .43},
	// Grade 2.
	{form: deer, wide: 1.1, moves: bounces, wing: 9},
	{form: bee, wide: .88, moves: hovers, wing: .36, flaps: .5, beat: 31},
	{form: chicken, wide: .92, moves: waddles, wing: .43, flaps: .5, beat: 14},
	{form: penguin, wide: .84, moves: waddles, wing: .43, flaps: .3, beat: 5, extra: []part{ // A light held out in front.
		box(1.3, 0, 6.5, 1.7, .08, .14, sits), post(2.9, 0, 5.2, .05, 1.3, 3, bobs), post(2.9, 0, 4.4, .45, .9, 6, bobs)}},
	{form: panda, wide: .72, moves: stomps, wing: 9, extra: []part{ // A shield.
		box(2.2, 0, 1, .1, 1.3, 3.2, hits)}},
	{form: alien, wide: 1.5, moves: waddles, wing: .34, flaps: .3, beat: 9, extra: []part{ // Low and wide, with a fin on its back.
		box(-.7, 0, 2.2, .7, .08, 1.1, sways)}},
	// Grade 3.
	{form: greenDemon, wide: .45, moves: waddles, wing: 9, extra: []part{ // Blocks going round its head.
		post(2.1, 0, 5.4, .28, .7, 4, turns), post(-1.05, 1.8, 5.8, .28, .7, 4, turns), post(-1.05, -1.8, 6.2, .28, .7, 4, turns)}},
	{form: crab, wide: 1.28, moves: stomps, wing: .45},
	{form: mushroom, wide: .78, moves: waddles, wing: 9, extra: []part{ // A plus over its head.
		box(0, 0, 6.5, .2, .75, .4, bobs), box(0, 0, 6.2, .2, .22, 1, bobs)}},
	{form: greatBat, wide: 1.15, moves: hovers, wing: .1, flaps: .5, beat: 9},
	{form: cyclops, wide: 1.18, moves: stomps, wing: 9},
	{form: cactus, wide: .54, moves: waddles, wing: .34, flaps: .35, beat: 7},
	// Grade 4.
	{form: cyclops, wide: .93, moves: stomps, wing: 9, extra: []part{ // A pole and flag.
		post(-2, 0, 2, .1, 8.6, 4, sits), box(-3.1, 0, 8.6, 1, .06, 1.7, sways)}},
	{form: mushroom, wide: 1.45, moves: hovers, wing: 9, extra: []part{ // Long threads hang from its cap.
		two(post(1.5, 1.3, .3, .08, 2.6, 3, bobs)), two(post(-.2, 2, .2, .08, 2.7, 3, bobs)), two(post(-1.7, .8, .4, .08, 2.5, 3, bobs))}},
	{form: pig, wide: 1.13, moves: stomps, wing: 9, extra: []part{ // A ram in front.
		box(3, 0, 1.2, .8, .5, 1, hits), two(box(2.3, 1.1, 1.4, 1.1, .12, .35, hits))}},
	{form: yeti, wide: .67, moves: stomps, wing: 9},
	{form: hornedDragon, wide: .86, moves: waddles, wing: .4, flaps: .3, beat: 5},
	{form: skeleton, wide: 1.1, moves: waddles, wing: .13, extra: []part{ // One great blade.
		box(1.9, 2.3, 2, 1.1, .08, 4.8, hits), box(.7, 2.3, 4.2, .6, .14, .35, hits)}},
	// Grade 5.
	{form: demon, wide: .93, moves: stomps, wing: 9, extra: []part{ // A crown over it.
		post(0, 0, 10.3, 1.5, .5, 8, sits), post(1.2, 0, 10.8, .22, 1.4, 3, sits), two(post(.4, 1.1, 10.8, .22, 1.1, 3, sits)), two(post(-.9, .7, 10.8, .22, 1.2, 3, sits))}},
	{form: slime, wide: .62, moves: bounces, wing: 9, extra: []part{ // Little ones all about it.
		post(4.6, 0, 0, .7, 1, 7, turns), post(-2.3, 4, 0, .8, 1.2, 7, turns), post(-2.3, -4, 0, .6, .8, 7, turns)}},
	{form: dragon, wide: 1, moves: stomps, wing: .28, flaps: .25, beat: 4, extra: []part{ // A long lance.
		box(3.4, 1.9, 4.2, 3.2, .1, .22, hits)}},
	{form: tallAlien, wide: .62, moves: hovers, wing: .3, flaps: .3, beat: 3, extra: []part{ // Shards going round.
		post(3.2, 0, 4.4, .25, 1.9, 4, turns), post(-1.6, 2.8, 3, .25, 1.9, 4, turns), post(-1.6, -2.8, 5.8, .25, 1.9, 4, turns)}},
	{form: tentacles, wide: .85, moves: stomps, wing: .5, flaps: .2, beat: 3},
	{form: ghost, wide: .58, moves: hovers, wing: 9, extra: []part{ // A bar, with four blocks hung from it.
		box(0, 0, 4.4, .12, 3.2, .18, bobs), box(0, 0, 4.4, 3.2, .12, .18, bobs), two(post(0, 3.1, 1, .05, 3.4, 3, bobs)), post(3.1, 0, 1, .05, 3.4, 3, bobs), post(-3.1, 0, 1, .05, 3.4, 3, bobs),
		two(box(0, 3.1, .3, .3, .3, .8, bobs)), box(3.1, 0, .3, .3, .3, .8, hits), box(-3.1, 0, .3, .3, .3, .8, bobs)}},
}

// added is what a slop has besides its model, as it stands now, in a paler colour.
func added(out []Solid, c *Creature, at Vec, step int64) []Solid {
	p := &c.Fighter
	colour := p.Magic.Colour()
	for _, v := range []*uint8{&colour.R, &colour.G, &colour.B} {
		*v += (255 - *v) / 2
	}
	if p.Struck > 0 && p.Struck/4%2 == 0 {
		colour = Colour{255, 255, 255}
	}
	parts := kinds[c.Breed].extra
	time := float64(step)*dt + float64(c.ID)*1.7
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
			case hits:
				if p.Held > 0 {
					up += 1.6 * min(1, float64(p.Held)/heavySteps)
				} else if p.Swung > 0 {
					ahead += 1.2 * float64(p.Swung) / swingSteps
				}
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
