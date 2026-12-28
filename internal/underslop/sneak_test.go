// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "testing"

// Somebody sneaking is noticed much later than somebody going at the usual
// speed, and from behind they can get close enough to strike.
func TestSneaking(t *testing.T) {
	near := func(facing bool, in Input) float64 {
		g := game(t, plain(), 1)
		p := &g.Players[0]
		c := Creature{Fighter: standAt(Start{At: Vec{0, 140, 0}, Face: Degrees(180)}), post: Vec{0, 140, 0}}
		if !facing {
			c.Face = 0
		}
		c.become(BreedNamed("Swarmer"))
		c.ID = 999
		g.Creatures = append(g.Creatures, c)
		o := &g.Creatures[0]
		for range 60 * StepsPerSecond {
			face := o.Face
			g.Step([]Input{in})
			if o.awake {
				break
			}
			o.Face = face // It would look round in time.
			if o.Feet.sub(p.Feet).length() < 3.2 {
				break
			}
		}
		return o.Feet.sub(p.Feet).length()
	}
	for _, c := range []struct {
		name        string
		facing      bool
		in          Input
		least, most float64
	}{
		{"openly", true, Input{Forward: 1}, 95, 100}, {"sprinting up behind", false, Input{Forward: 1, Run: true}, 95, 100},
		{"sneaking up in front", true, Input{Forward: 1, Duck: true}, 28, 30}, {"sneaking up behind", false, Input{Forward: 1, Duck: true}, 3, 5},
	} {
		if d := near(c.facing, c.in); d < c.least || d > c.most {
			t.Errorf("%s: noticed at %.1f feet", c.name, d)
		}
	}
}

// The first blow by someone unnoticed lands more often and does half as much
// harm again, as in the town. The next one is like any other.
func TestAnUnseenBlow(t *testing.T) {
	land := func(sneak, awake bool) (hits, most int) {
		for n := range 80 {
			g, p, o := duel(t, 4, Fire)
			c := &g.Creatures[0]
			c.awake = awake
			g.quiet = true
			g.dice = newDice(int64(n))
			alone(g, 3, Input{Swing: true, Duck: sneak})
			alone(g, 1, Input{Duck: sneak})
			if o.Health < 1000 {
				hits, most = hits+1, max(most, 1000-o.Health)
			}
			if (p.Unseen > 0) != (sneak && !awake) {
				t.Fatalf("sneaking %v, noticed %v: unseen %d", sneak, awake, p.Unseen)
			}
		}
		return
	}
	plain, most := land(false, false)
	sly, more := land(true, false)
	seen, same := land(true, true)
	if sly < plain || more != most*3/2 || seen != plain || same != most {
		t.Errorf("plainly %d hits, %d at most; unseen %d and %d; sneaking but noticed %d and %d", plain, most, sly, more, seen, same)
	}
}
