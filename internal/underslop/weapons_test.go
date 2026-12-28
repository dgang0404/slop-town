// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "testing"

// Every weapon is best at something, and none is at least as good as another at
// everything.
func TestWeaponsAreAFairTrade(t *testing.T) {
	good := func(w Weapon) []float64 {
		a := arms[w]
		damage := float64(damageOf(arcadeStats.Strength, 0) + a.damage)
		guard := 0.0
		if a.guards {
			guard = 1
		}
		return []float64{a.reach, damage, damage / float64(a.every), float64(a.surer), guard}
	}
	for a := Sword; a < weapons; a++ {
		for b := Sword; b < weapons; b++ {
			if a == b {
				continue
			}
			better := false
			for i, v := range good(a) {
				better = better || v > good(b)[i]
			}
			if !better {
				t.Errorf("%s has nothing over %s", a, b)
			}
		}
	}
}

func TestEachWeapon(t *testing.T) {
	t.Parallel()
	for w, want := range map[Weapon]struct {
		reach float64
		most  int
		wait  int
	}{Sword: {5, 10, 60}, Spear: {8, 10, 60}, Hammer: {8, 14, 90}, BareHands: {3, 8, 45}} {
		land := func(away float64) (hits, most, wait int) {
			for n := range 60 {
				g, p, o := duel(t, away, Fire)
				p.Hold(w)
				g.dice = newDice(int64(n))
				alone(g, 3, Input{Swing: true})
				alone(g, 1, Input{})
				if o.Health < 1000 {
					hits, most = hits+1, max(most, 1000-o.Health)
				}
				wait = p.attackWait
			}
			return
		}
		if hits, most, wait := land(want.reach - .3); hits < 30 || most != want.most || wait != want.wait {
			t.Errorf("%s: %d of 60 hit, %d at most, %d steps to the next", w, hits, most, wait)
		}
		if hits, _, _ := land(want.reach + .3); hits > 0 {
			t.Errorf("%s hit from too far", w)
		}
	}
	var p Fighter
	if p.Hold(99); p.Weapon != Sword {
		t.Errorf("99 is %v", p.Weapon)
	}
}
