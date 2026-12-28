// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"os"
	"testing"
)

// Every weapon is best at something, and none is at least as good as another at
// everything.
func TestWeaponsAreAFairTrade(t *testing.T) {
	good := func(w Weapon) []float64 {
		a := arms[w]
		damage := float64(damageOf(arcadeStats.Strength, 0) + a.damage)
		if a.quick {
			damage = damage/2 - .5
		}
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
	}{Sword: {5, 10, 60}, Spear: {8, 10, 60}, Hammer: {8, 14, 90}, BareHands: {3, 4, punchEvery}} {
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
				if wait = p.attackWait; arms[w].quick {
					wait += 3 // It went as the button went down.
				}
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

// harm is how much a weapon takes off a big slop each second, struck as often as
// it goes by somebody close enough for bare hands, and how many of the blows land.
func harm(t *testing.T, w Weapon, heavy bool) (each, landed float64) {
	const goes, seconds = 24, 30
	total, blows, hits := 0, 0, 0
	for n := range goes {
		g, p, o := duel(t, 2.7, Fire)
		p.Hold(w)
		g.dice = newDice(int64(n))
		for range seconds * StepsPerSecond {
			was, waited := o.Health, p.attackWait
			in := Input{Swing: p.Held == 0 && p.attackWait <= 1 || heavy && p.Held > 0 && p.Held < heavySteps || arms[w].quick}
			alone(g, 1, in)
			if p.attackWait > waited {
				blows++
			}
			if o.Health < was {
				hits++
				total += was - o.Health
			}
			o.Health = 1000
		}
	}
	return float64(total) / goes / seconds, float64(hits) / float64(blows)
}

// A flurry of punches does a little more than any other weapon does, for having
// to be so close, and no more than that. Every punch that lands shows.
func TestAFlurryIsFair(t *testing.T) {
	most := 0.0
	for w := Sword; w < weapons; w++ {
		quick, landed := harm(t, w, false)
		if arms[w].quick {
			t.Logf("%s: %.2f a second, %.0f in 100 land", w, quick, landed*100)
			if quick < most || quick > most*1.25 {
				t.Errorf("a flurry does %.2f a second, and the best of the others %.2f", quick, most)
			}
			continue
		}
		heavy, sure := harm(t, w, true)
		t.Logf("%s: %.2f a second, %.0f in 100 land; heavy blows %.2f, %.0f in 100", w, quick, landed*100, heavy, sure*100)
		most = max(most, quick, heavy)
	}
	g, p, o := duel(t, 2.7, Fire)
	p.Hold(BareHands)
	left, right := 0, 0
	for range 600 {
		was := o.Health
		alone(g, 1, Input{Swing: true})
		if o.Health == was {
			continue
		}
		if o.Struck < hurtSteps-1 {
			t.Fatal("a punch landed and the slop didn't show it")
		}
		if p.Left {
			left++
		} else {
			right++
		}
	}
	if left < 8 || right < 8 {
		t.Errorf("%d landed with one hand and %d with the other", left, right)
	}
	// Quick taps count as well as holding it, and guarding stops them.
	punches := 0
	for n := range 600 {
		was := p.attackWait
		if alone(g, 1, Input{Swing: n%7 < 3}); p.attackWait > was {
			punches++
		}
	}
	if punches < 600/punchEvery-6 {
		t.Errorf("tapping fast gave %d punches in ten seconds", punches)
	}
	if alone(g, 60, Input{Swing: true, Guard: true}); !p.Guarding || p.attackWait > 0 {
		t.Error("it punched while guarding")
	}
}

// Being punched without a stop holds no slop still: it goes on hitting back.
func TestAFlurryHoldsNothingStill(t *testing.T) {
	for _, magic := range []Magic{Fire, Water, Ice, Electric, Gas} {
		hurt := [2]int{}
		for n := range 6 {
			m := TestRoom()
			m.Lairs[0].Slops = []string{Breeds[breedOf(4, magic)].Name}
			g := game(t, m, 1)
			g.dice = newDice(int64(n))
			p := &g.Players[0]
			p.Hold(BareHands)
			for range 15 * StepsPerSecond {
				if len(g.Creatures) == 0 {
					break
				}
				g.Rouse()
				c := &g.Creatures[0]
				c.Health, p.Health = c.MaxHealth, 1000
				look, tilt := p.turnTo(c.Feet.add(Vec{0, 0, c.Tall / 2}))
				g.Step([]Input{{Look: look, Tilt: tilt, Forward: 1, Run: true, Swing: n%2 == 0}})
				if p.Struck == hurtSteps {
					hurt[n%2]++
				}
			}
		}
		t.Logf("%s: punched without a stop it hurt the player %d times in 45 seconds, and left alone %d", magic, hurt[0], hurt[1])
		if hurt[0] < hurt[1]/2 {
			t.Errorf("a big %s slop was held still", magic)
		}
	}
}

// TestWeaponBouts prints how a clumsy player does with each weapon, when it's
// asked to with how many goes of each.
func TestWeaponBouts(t *testing.T) {
	count := 0
	if fmt.Sscan(os.Getenv("UNDERSLOP_WEAPONS"), &count); count == 0 {
		t.Skip("set UNDERSLOP_WEAPONS to how many goes of each")
	}
	for w := Sword; w < weapons; w++ {
		won := 0
		for _, theirs := range []Magic{Fire, Water, Ice, Electric, Gas} {
			for n := range count {
				m := TestRoom()
				m.Lairs[0].Slops = []string{Breeds[breedOf(2, theirs)].Name}
				g := game(t, m, 1)
				g.dice = newDice(int64(n))
				p, bot := &g.Players[0], NewBot(int64(n))
				p.arm(arcadeStats, playerHealth, 0, theirs) // No mana: up close only.
				p.Hold(w)
				for i := 0; i < 90*StepsPerSecond && !g.Over && len(g.Creatures) > 0; i++ {
					if i%60 == 0 {
						g.Rouse()
					}
					p.Shield, p.ShieldPotions = 0, 0
					g.Step([]Input{bot.Play(g)})
				}
				if len(g.Creatures) == 0 {
					won++
				}
			}
		}
		t.Logf("%s: won %d in 100, up close only", w, won*100/count/5)
	}
}
