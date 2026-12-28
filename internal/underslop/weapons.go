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

// inHand gives the lines of what's held, as it's drawn at the side of the view:
// along it from the hand and across, from one end to the other.
func (w Weapon) inHand() [][4]float64 {
	switch w {
	case Sword:
		return [][4]float64{{.05, -.014, .4, -.012}, {.05, .014, .4, .012}, {.4, -.012, .45, 0}, {.4, .012, .45, 0},
			{.05, -.05, .05, .05}, {-.05, -.008, .05, -.008}, {-.05, .008, .05, .008}}
	case Spear:
		return [][4]float64{{-.2, -.007, .5, -.007}, {-.2, .007, .5, .007}, {.5, -.03, .5, .03}, {.5, -.03, .62, 0}, {.5, .03, .62, 0}, {.5, 0, .62, 0}}
	case Hammer:
		return [][4]float64{{-.2, -.01, .36, -.01}, {-.2, .01, .36, .01}, {.36, -.09, .36, .09}, {.5, -.09, .5, .09}, {.36, -.09, .5, -.09}, {.36, .09, .5, .09},
			{.36, -.06, .5, -.06}, {.36, .06, .5, .06}}
	case BareHands: // A fist, seen from behind.
		return [][4]float64{{-.2, -.035, .02, -.045}, {-.2, .045, .02, .05}, {.02, -.045, .06, -.06}, {.06, -.06, .13, -.055}, {.13, -.055, .145, -.03},
			{.145, -.03, .13, -.005}, {.13, -.005, .145, .02}, {.145, .02, .125, .045}, {.125, .045, .06, .055}, {.06, .055, .02, .05},
			{.13, -.03, .09, -.03}, {.13, -.005, .085, -.005}, {.13, .02, .085, .02}, {.05, -.06, .03, -.085}, {.03, -.085, .07, -.09}, {.07, -.09, .1, -.057}}
	}
	return nil
}

// weapon draws what's in hand: held low, raised as a heavy blow is readied,
// across the view when guarding, and sweeping or thrusting when it strikes.
func (r *Renderer) weapon(p *Fighter, line func(x0, y0, x1, y1, bright float64, c Colour)) {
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
	at := func(along, across float64) (float64, float64) {
		return x - sin*along + cos*across, y - cos*along - sin*across
	}
	for _, l := range p.Weapon.inHand() {
		x0, y0 := at(l[0], l[1])
		x1, y1 := at(l[2], l[3])
		line(x0, y0, x1, y1, .9, Colour{0xe0, 0xe4, 0xd8})
	}
	// A ring of the magic in hand, by the hand.
	c := p.Magic.Colour()
	for i := range 6 {
		a, b := float64(i)*math.Pi/3, float64(i+1)*math.Pi/3
		line(x+.022*math.Cos(a), y+.022*math.Sin(a), x+.022*math.Cos(b), y+.022*math.Sin(b), 1, c)
	}
}
