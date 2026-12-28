// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Weapon is what somebody holds to fight up close. Players pick one at the start
// of each go, from the same few for everyone (the owner, 27 December 2026).
type Weapon int8

// The choices. A slop has none of them.
const (
	NoWeapon Weapon = iota
	Sword
	Spear
	Hammer
	BareHands
	weapons
)

// punchEvery is how many steps go by between punches. Ours.
const punchEvery = 16

// arms is what each weapon does. The reaches, the 1 more damage for a weapon and
// the hammer's surer heavy blow are from docs/plans/mods.md ("Movement and melee
// in both views" and "Weapons"). How often the hammer strikes and its
// further damage are ours, so that each is best at something: the sword at
// guarding, the spear at reach, the hammer at one great blow, and bare hands at a
// flurry. The owner found those "need to be so much faster" (27 December 2026):
// they strike nearly three times as often as they did, for less each time, and do
// a little more than the rest by the second, since they have to be so close.
var arms = [weapons]struct {
	name   string
	reach  float64
	damage int  // More than bare hands do.
	every  int  // Steps between blows. Spells are always one a second.
	surer  int  // Added to the roll of a heavy blow.
	guards bool // It turns blows from in front when guarding.
	quick  bool // Left and right by turns for as long as the button's held, each half as hard.
}{
	NoWeapon:  {"", fistReach, 0, attackEvery, 0, false, false},
	Sword:     {"sword", 5, 1, attackEvery, 0, true, false},
	Spear:     {"spear", 8, 1, attackEvery, 0, false, false},
	Hammer:    {"hammer", 8, 3, attackEvery * 3 / 2, 1, false, false},
	BareHands: {"bare hands", fistReach, 0, punchEvery, 0, false, true},
}

func (w Weapon) String() string { return arms[w].name }

// Hold puts a weapon in somebody's hands. One there isn't is a sword.
func (p *Fighter) Hold(w Weapon) {
	if w <= NoWeapon || w >= weapons {
		w = Sword
	}
	p.Weapon, p.Reach = w, arms[w].reach
}

// pane is a filled shape with its own colour.
type pane struct {
	colour  Colour
	corners []Point
}

// What weapons are made of, a light and a dark side of each.
var (
	steel, dull  = Colour{0xe6, 0xec, 0xf0}, Colour{0xa4, 0xb0, 0xba}
	wood, dark   = Colour{0xa8, 0x70, 0x40}, Colour{0x78, 0x4c, 0x2c}
	brass        = Colour{0xff, 0xcf, 0x80}
	skinny, palm = Colour{0xd8, 0xa0, 0x78}, Colour{0xb0, 0x7a, 0x58}
	wraps        = Colour{0xf0, 0xe8, 0xd8}
)

func bar(c Colour, from, low, to, high float64) pane {
	return pane{c, []Point{{from, low}, {to, low}, {to, high}, {from, high}}}
}

// inHand gives the shapes of what's held, as it's drawn at the side of the view:
// X goes along it from the hand and Y across.
func (w Weapon) inHand() []pane {
	switch w {
	case Sword:
		return []pane{bar(wood, -.09, -.012, .05, .012), bar(dark, -.09, 0, .05, .012),
			{steel, []Point{{.05, -.02}, {.4, -.018}, {.47, 0}, {.05, 0}}}, {dull, []Point{{.05, 0}, {.47, 0}, {.4, .018}, {.05, .02}}},
			bar(brass, .035, -.065, .06, .065)}
	case Spear:
		return []pane{bar(wood, -.3, -.01, .5, .002), bar(dark, -.3, .002, .5, .01), bar(brass, .47, -.016, .5, .016),
			{steel, []Point{{.5, 0}, {.53, -.034}, {.64, 0}}}, {dull, []Point{{.5, 0}, {.64, 0}, {.53, .034}}}}
	case Hammer:
		return []pane{bar(wood, -.3, -.014, .38, .002), bar(dark, -.3, .002, .38, .014),
			bar(steel, .36, -.1, .51, .02), bar(dull, .36, .02, .51, .1), bar(brass, .35, -.105, .52, -.075), bar(brass, .35, .075, .52, .105)}
	case BareHands: // A fist in wraps, seen from behind.
		return []pane{{palm, []Point{{-.8, -.045}, {.02, -.05}, {.02, .055}, {-.8, .055}}}, bar(wraps, -.06, -.053, .025, .058),
			{skinny, []Point{{.02, -.05}, {.06, -.066}, {.12, -.062}, {.13, .045}, {.06, .06}, {.02, .055}}},
			{palm, []Point{{.03, -.06}, {.035, -.095}, {.085, -.098}, {.1, -.05}, {.06, -.045}}},
			{skinny, []Point{{.11, -.06}, {.145, -.052}, {.145, -.034}, {.11, -.03}}}, {palm, []Point{{.11, -.03}, {.152, -.028}, {.152, -.006}, {.11, -.003}}},
			{skinny, []Point{{.11, -.003}, {.148, 0}, {.148, .02}, {.11, .022}}}, {palm, []Point{{.11, .022}, {.138, .024}, {.138, .042}, {.11, .045}}}}
	}
	return nil
}

// weapon draws what's in hand: held low, raised as a heavy blow is readied,
// across the view when guarding, and sweeping or thrusting when it strikes.
func (f *front) weapon(p *Fighter) {
	if p.Weapon == BareHands {
		f.fists(p)
		return
	}
	// The hand's place, and which way the weapon points: 0 is up, a quarter turn
	// is to the left.
	x, y, lean := .38, .46, .35
	thrusts := p.Weapon == Spear
	switch {
	case p.Guarding:
		x, y, lean = .27, .3, 1.35
	case p.Held > 0:
		k := min(1, float64(p.Held)/heavySteps)
		x, y, lean = .38+.06*k, .46-.16*k, .35-.75*k
		if thrusts {
			x, y, lean = .38+.06*k, .46+.08*k, .35+.2*k
		}
	case p.Swung > 0:
		k := 1 - float64(p.Swung)/swingSteps
		x, y, lean = .42-.5*k, .34+.08*k, -.3+2*k
		if thrusts { // Out and back.
			k = math.Sin(k * math.Pi)
			x, y, lean = .38-.22*k, .46-.22*k, .35+.35*k
		}
	}
	f.held(p.Weapon, x, y, lean, 1)
	f.gem(p, x, y)
}

// fists draws both hands: up in front, close together to guard, and each going
// out and back in turn.
func (f *front) fists(p *Fighter) {
	for _, side := range []float64{-1, 1} {
		x, y, lean := .27, .47, .2
		if p.Guarding {
			x, y, lean = .1, .42, .1
		} else if p.Swung > 0 && p.Left == (side > 0) { // Left is already the next one's.
			k := math.Sin(math.Pi * (1 - float64(p.Swung)/(swingSteps+1)))
			x, y, lean = x-.21*k, y-.3*k, lean+.15*k
		}
		f.held(BareHands, side*x, y, lean, side)
		if side > 0 {
			f.gem(p, x, y)
		}
	}
}

// held draws a weapon with the hand at a place, leaning over so far to the left,
// or the other way about for a left hand.
func (f *front) held(w Weapon, x, y, lean, side float64) {
	sin, cos := math.Sincos(lean)
	at := func(q Point) Point {
		return Point{x + side*(cos*q.Y-sin*q.X), y - cos*q.X - sin*q.Y}
	}
	parts := w.inHand()
	for i := range parts {
		for k, q := range parts[i].corners {
			parts[i].corners[k] = at(q)
		}
		f.edged(parts[i].corners)
	}
	for _, q := range parts {
		f.shape(q.colour, 1, q.corners...)
	}
}

// gem is a gem of the magic in hand, by the hand.
func (f *front) gem(p *Fighter, x, y float64) {
	var gem []Point
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		gem = append(gem, Point{x + .024*math.Cos(a), y + .024*math.Sin(a)})
	}
	f.edged(gem)
	c := p.Magic.Colour()
	if p.empty() {
		c = Colour{0x60, 0x68, 0x78}
	}
	f.shape(c, 1, gem...)
	if p.Dry == 0 {
		return
	}
	// Nothing left: a splutter of grey puffs, and cracks across the gem.
	k := 1 - float64(p.Dry)/dryFor
	for i := range 5 {
		a, big := float64(i)*2.4, .016*(1-.6*k)
		mid := Point{x + .07*k*math.Cos(a), y - .05 - .16*k + .05*k*math.Sin(a)}
		var puff []Point
		for n := range 6 {
			b := float64(n) * math.Pi / 3
			puff = append(puff, Point{mid.X + big*math.Cos(b), mid.Y + big*math.Sin(b)})
		}
		f.shape(Colour{0xc0, 0xc8, 0xd4}, 1-k, puff...)
	}
	f.line(Point{x - .02, y - .012}, Point{x + .004, y + .003}, .005, Colour{0xff, 0xff, 0xff}, 1)
	f.line(Point{x + .004, y + .003}, Point{x + .018, y - .016}, .005, Colour{0xff, 0xff, 0xff}, 1)
}
