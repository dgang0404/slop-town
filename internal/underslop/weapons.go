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

// arms is what each weapon does. The reaches, the 1 more damage for a weapon and
// the hammer's surer heavy blow are from docs/plans/mods.md ("Movement and melee
// in both views" and "Weapons"). How often the hammer and bare hands strike, and
// the hammer's further damage, are ours, so that each is best at something: the
// sword at guarding, the spear at reach, the hammer at one great blow, and bare
// hands at quick ones.
var arms = [weapons]struct {
	name   string
	reach  float64
	damage int  // More than bare hands do.
	every  int  // Steps between blows. Spells are always one a second.
	surer  int  // Added to the roll of a heavy blow.
	guards bool // It turns blows from in front when guarding.
}{
	NoWeapon:  {"", fistReach, 0, attackEvery, 0, false},
	Sword:     {"sword", 5, 1, attackEvery, 0, true},
	Spear:     {"spear", 8, 1, attackEvery, 0, false},
	Hammer:    {"hammer", 8, 3, attackEvery * 3 / 2, 1, false},
	BareHands: {"bare hands", fistReach, 0, attackEvery * 3 / 4, 0, false},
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
		return []pane{{palm, []Point{{-.25, -.045}, {.02, -.05}, {.02, .055}, {-.25, .055}}}, bar(wraps, -.06, -.053, .025, .058),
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
	// The hand's place, and which way the weapon points: 0 is up, a quarter turn
	// is to the left.
	x, y, lean := .38, .46, .35
	thrusts := p.Weapon == Spear || p.Weapon == BareHands
	switch {
	case p.Guarding:
		x, y, lean = .27, .3, 1.35
		if p.Weapon == BareHands {
			x, y, lean = .12, .42, .15
		}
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
	sin, cos := math.Sincos(lean)
	at := func(q Point) Point {
		return Point{x - sin*q.X + cos*q.Y, y - cos*q.X - sin*q.Y}
	}
	parts := p.Weapon.inHand()
	for i := range parts {
		for k, q := range parts[i].corners {
			parts[i].corners[k] = at(q)
		}
		f.edged(parts[i].corners)
	}
	for _, q := range parts {
		f.shape(q.colour, 1, q.corners...)
	}
	// A gem of the magic in hand, by the hand.
	var gem []Point
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		gem = append(gem, Point{x + .024*math.Cos(a), y + .024*math.Sin(a)})
	}
	f.edged(gem)
	f.shape(p.Magic.Colour(), 1, gem...)
}
