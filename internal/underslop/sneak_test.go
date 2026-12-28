// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "testing"

// oneSlop is a game with a Swarmer some way north of the player.
func oneSlop(t *testing.T, gap float64, face Turn, more ...Solid) (*Game, *Creature) {
	g := game(t, quiet(Map{Solids: append([]Solid{Box(-20, -10, 20, 160, -1, 0, grey)}, more...), Starts: []Start{{}}}), 1)
	at := Vec{0, gap, 0}
	c := Creature{Fighter: standAt(Start{At: at, Face: face}), post: at}
	c.become(BreedNamed("Swarmer"))
	c.ID = 999
	g.Creatures = append(g.Creatures, c)
	return g, &g.Creatures[0]
}

// TestSneaking has somebody come up to one slop from 140 feet away.
func TestSneaking(t *testing.T) {
	t.Parallel()
	const goes = 60
	try := func(facing bool, in func(int) Input, more ...Solid) (reached int, seen float64) {
		face := Turn(0)
		if facing {
			face = Degrees(180)
		}
		for seed := range int64(goes) {
			g, c := oneSlop(t, 140, face, more...)
			g.dice = newDice(seed)
			wary := false
			for n := 0; ; n++ {
				g.Step([]Input{in(n)})
				gap := c.Feet.sub(g.Players[0].Feet).length()
				if c.awake || n > 120*StepsPerSecond {
					seen += gap / goes
					break
				}
				if gap < 3.2 {
					reached++
					break
				}
				if wary = wary || g.Notice(0) == Suspected; !wary {
					c.Face = face // It would look round in time.
				}
			}
		}
		return reached, seen
	}
	always := func(in Input) func(int) Input { return func(int) Input { return in } }
	creep := always(Input{Forward: 1, Sneak: true})
	stops := func(n int) Input { // Two seconds on and a bit over one off.
		if n%200 < 120 {
			return Input{Forward: 1, Sneak: true}
		}
		return Input{Sneak: true}
	}
	for _, facing := range []bool{true, false} {
		if n, seen := try(facing, always(Input{Forward: 1})); n > 0 || seen < 95 {
			t.Errorf("openly, facing %v: %d got there, seen from %.0f feet", facing, n, seen)
		}
	}
	behind, _ := try(false, creep)
	front, seen := try(true, creep)
	slow, _ := try(false, stops)
	t.Logf("of %d: %d get right up behind it, %d if they stop now and then, and %d from in front, where it sees them from %.0f feet", goes, behind, slow, front, seen)
	if behind < goes/4 || behind > goes*9/10 || front > goes/10 || seen < 15 || seen > 60 || slow < behind {
		t.Error("that isn't how sneaking should go")
	}
	if _, low := try(true, creep, Box(-20, 125, 20, 126, 0, 3, grey)); low >= seen {
		t.Errorf("behind cover it saw them from %.0f feet", low)
	}
}

// If neither moves there are no rolls, and a noise gives somebody away.
func TestKeepingStill(t *testing.T) {
	g, c := oneSlop(t, 15, Degrees(180))
	g.Step([]Input{{Sneak: true}})
	g.dice = newDice(5)
	for range 20 * StepsPerSecond {
		g.Step([]Input{{Sneak: true}})
	}
	if c.awake || g.Notice(0) != Unnoticed {
		t.Error("noticed somebody keeping still")
	}
	if g.dice.Int64() != newDice(5).Int64() {
		t.Error("there were rolls though nobody moved")
	}
	for name, in := range map[string]Input{"a spell": {Sneak: true, Cast: true, Tilt: Degrees(60)}, "a jump": {Sneak: true, Jump: true}} {
		g, c := oneSlop(t, 25, 0)
		g.Step([]Input{{Sneak: true}})
		g.Step([]Input{in})
		for range 2 * StepsPerSecond {
			g.Step([]Input{{Sneak: true}})
		}
		if !c.awake {
			t.Errorf("%s didn't give them away", name)
		}
	}
}

// A slop that has grown suspicious stops and turns to look, and gets over it if
// they keep still.
func TestASuspiciousSlopLooks(t *testing.T) {
	g, c := oneSlop(t, 20, 0)
	g.Step([]Input{{Sneak: true}})
	c.noticing[0] = noticing{wary: waryFor, where: g.Players[0].Feet}
	for range 2 * StepsPerSecond {
		g.Step([]Input{{Sneak: true}})
	}
	if g.Notice(0) != Suspected || !within(c.bearing(g.Players[0].Feet), 1000) {
		t.Errorf("notice %d, and it's looking %d away", g.Notice(0), c.bearing(g.Players[0].Feet))
	}
	for range 3 * StepsPerSecond {
		g.Step([]Input{{Sneak: true}})
	}
	if c.awake || g.Notice(0) != Unnoticed {
		t.Error("it didn't get over it")
	}
}

// The first blow by someone unnoticed lands more often and does half as much
// harm again, as in the town. The next one is like any other.
func TestAnUnseenBlow(t *testing.T) {
	t.Parallel()
	land := func(sneak, awake bool) (hits, most int) {
		for n := range 80 {
			g, p, o := duel(t, 4, Fire)
			g.Creatures[0].awake = awake
			g.quiet = true
			g.dice = newDice(int64(n))
			alone(g, 3, Input{Swing: true, Sneak: sneak})
			alone(g, 1, Input{Sneak: sneak})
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
