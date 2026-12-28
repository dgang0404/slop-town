// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

// hitFrom gives the average harm of one cast, straight at somebody so far off
// who stands still, over many rolls.
func hitFrom(t *testing.T, m Magic, away float64) float64 {
	all := 0
	const casts = 200
	for n := range casts {
		g, p, o := duel(t, away, NoMagic)
		g.dice = newDice(int64(n))
		p.arm(arcadeStats, playerHealth, playerShield, m)
		alone(g, 1, Input{Cast: true, Tilt: Turn(math.Atan2(o.Tall/2-standEye, away) / (2 * math.Pi) * float64(fullTurn))})
		for i := 0; i < 400 && len(g.shots) > 0; i++ {
			alone(g, 1, Input{})
		}
		all += 1000 - o.Health
	}
	return float64(all) / casts
}

// Fire is strongest of all up close and next to nothing far off, and electric is
// the other way round.
func TestFireIsForNearAndElectricForFar(t *testing.T) {
	t.Parallel()
	hit := map[Magic]map[float64]float64{}
	for _, m := range []Magic{Fire, Water, Ice, Electric, Gas} {
		hit[m] = map[float64]float64{}
		row := fmt.Sprintf("%-9s", m)
		for _, d := range []float64{5, 10, 20, 30, 40, 60, 95} {
			hit[m][d] = hitFrom(t, m, d)
			row += fmt.Sprintf("  %2.0f ft %.1f", d, hit[m][d])
		}
		t.Log(row)
	}
	for _, m := range []Magic{Water, Ice, Electric, Gas} {
		if hit[Fire][5] <= hit[m][5] || hit[Fire][10] <= hit[m][10] {
			t.Errorf("fire does less than %s up close", m)
		}
		if m != Electric && m != Gas && hit[Electric][95] <= hit[m][95] {
			t.Errorf("electric does less than %s far off", m)
		}
	}
	if hit[Fire][40] > hit[Fire][5]/4 || hit[Electric][5] > hit[Water][5]*.8 {
		t.Error("they're much the same at any distance")
	}
}

// Gas's ball goes off by whoever it lands near, never hurting its own side, nor
// anybody behind a wall.
func TestGasBursts(t *testing.T) {
	for _, c := range []struct {
		name   string
		friend bool
		aside  float64
		wall   bool
		hurt   bool
	}{{"beside it", false, 5, false, true}, {"far aside", false, 14, false, false}, {"a friend", true, 5, false, false}, {"behind a wall", false, 5, true, false}} {
		hurt := false
		for n := range 30 {
			more := []Solid{Box(40, -50, 41, 50, 0, 30, grey)}
			if c.wall {
				more = append(more, Box(20, 2, 45, 3, 0, 30, grey))
			}
			g := game(t, quiet(flat(Vec{}, more...)), 1)
			g.dice = newDice(int64(n))
			g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: Vec{38, c.aside, 0}}), Home: 9})
			g.Creatures[0].become(5)
			o, p := &g.Creatures[0].Fighter, &g.Players[0]
			o.arm(Breeds[5].Stats, 1000, 0, Fire)
			o.ID, o.Slop = 99, !c.friend
			p.arm(arcadeStats, playerHealth, playerShield, Gas)
			p.Face = Degrees(90)
			alone(g, 1, Input{Cast: true})
			alone(g, 200, Input{})
			hurt = hurt || o.Health < 1000
			if p.Health < playerHealth || len(g.shots) > 0 {
				t.Fatalf("%s: hurt whoever threw it, or never went off", c.name)
			}
		}
		if hurt != c.hurt {
			t.Errorf("%s: hurt %v", c.name, hurt)
		}
	}
}

// bouts plays a clumsy player with one magic against slops of another, and says
// how many of the goes the player won.
func bouts(t testing.TB, mine, theirs Magic, grade, count int) int {
	return against(t, mine, count, Breeds[breedOf(grade, theirs)].Name)
}

func against(t testing.TB, mine Magic, count int, slops ...string) int {
	won := 0
	for n := range count {
		m := TestRoom()
		m.Lairs[0].Slops = slops
		g := game(t, m, 1)
		g.dice = newDice(int64(n))
		p, bot := &g.Players[0], NewBot(int64(n))
		p.arm(arcadeStats, playerHealth, playerShield, mine)
		for i := 0; i < 90*StepsPerSecond && !g.Over && len(g.Creatures) > 0; i++ {
			if i%60 == 0 {
				g.Rouse()
			}
			g.Step([]Input{bot.Play(g)})
		}
		if len(g.Creatures) == 0 {
			won++
		}
	}
	return won
}

// Fire beats gas in play, and not only in the ring: gas slops fly about.
func TestFireBeatsGasThatFlies(t *testing.T) {
	t.Parallel()
	const count = 12
	won := map[Magic]*int{Fire: new(int), Water: new(int), Ice: new(int), Gas: new(int)}
	t.Run("bouts", func(t *testing.T) {
		for m, w := range won {
			t.Run(m.String(), func(t *testing.T) { t.Parallel(); *w = bouts(t, m, Gas, 2, count) })
		}
	})
	fire, others := *won[Fire], *won[Water]+*won[Ice]+*won[Gas]
	t.Logf("against a Skirmisher fire wins %d of %d, and the others %.1f", fire, count, float64(others)/3)
	if fire*3 < count*2 || fire*3 < others {
		t.Error("fire doesn't beat gas")
	}
}

// TestBouts prints how every kind does against every other, when it's asked to
// with how many bouts of each.
func TestBouts(t *testing.T) {
	count := 0
	if fmt.Sscan(os.Getenv("UNDERSLOP_BOUTS"), &count); count == 0 {
		t.Skip("set UNDERSLOP_BOUTS to how many of each")
	}
	for _, grade := range []int{2, 3} {
		rows := make([]string, kindsOfMagic)
		t.Run("grade", func(t *testing.T) {
			for mine := Fire; mine <= Slop; mine++ {
				t.Run(mine.String(), func(t *testing.T) {
					t.Parallel()
					row := []string{mine.String()}
					for theirs := Fire; theirs <= Slop; theirs++ {
						row = append(row, fmt.Sprint(100*bouts(t, mine, theirs, grade, count)/count))
					}
					rows[mine] = "| " + strings.Join(row, " | ") + " |"
				})
			}
		})
		t.Logf("grade %d\n%s", grade, strings.Join(rows, "\n"))
	}
}

// Water's ball bounces off floors, walls and ceilings, pops the third time it
// touches one, or on the first body it hits, and goes the same way each time.
func TestWaterBounces(t *testing.T) {
	t.Parallel()
	throw := func(seed int64, tilt float64, body bool) (path []Vec, touches int, hurt bool) {
		g := game(t, quiet(flat(Vec{}, Box(20, -50, 21, 50, 0, 30, grey), Box(-50, -50, 50, 50, 12, 13, grey))), 1)
		g.dice = newDice(seed)
		p := &g.Players[0]
		p.arm(arcadeStats, playerHealth, playerShield, Water)
		p.Face = Degrees(60)
		var o *Fighter
		if body {
			g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: Vec{15.6, 9, 0}}), Home: 9})
			g.Creatures[0].become(5)
			o = &g.Creatures[0].Fighter
			o.arm(Breeds[5].Stats, 1000, 0, Fire)
			o.ID, o.Slop, o.Tall = 99, true, 7
		}
		alone(g, 1, Input{Cast: true, Tilt: Degrees(tilt)})
		for i := 0; i < 400 && len(g.shots) > 0; i++ {
			s := &g.shots[0]
			path, touches = append(path, s.at), s.turns
			if s.at.X > 20 || s.at.Z < 0 || s.at.Z > 12 {
				t.Fatalf("it went through something to %.1f", s.at)
			}
			alone(g, 1, Input{})
		}
		if len(g.shots) > 0 {
			t.Fatal("it never popped")
		}
		return path, touches, o != nil && o.Health < 1000
	}
	for _, tilt := range []float64{0, -20, 25} {
		path, touches, _ := throw(1, tilt, false)
		if touches != waterTouches-1 {
			t.Errorf("looking %.0f up: it bounced %d times before it popped, not %d", tilt, touches, waterTouches-1)
		}
		if again, _, _ := throw(1, tilt, false); !slices.Equal(path, again) {
			t.Errorf("looking %.0f up: not the same way twice", tilt)
		}
	}
	hits := 0
	for n := range int64(20) {
		if _, touches, hurt := throw(n, 0, true); hurt {
			hits++
			if touches != 0 {
				t.Error("it bounced before it reached the slop in front of it")
			}
		}
	}
	if hits < 8 {
		t.Errorf("only %d of 20 hit the slop in the way", hits)
	}
	// And round a corner: off the wall, to somebody the wall hides nothing from
	// but who isn't where it was aimed.
	hits = 0
	for n := range 30 {
		g := game(t, quiet(flat(Vec{}, Box(20, -50, 21, 50, 0, 30, grey), Box(2, 6, 11, 7, 0, 30, grey))), 1)
		g.dice = newDice(int64(n))
		g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: Vec{12, 12, 0}}), Home: 9})
		g.Creatures[0].become(5)
		o, p := &g.Creatures[0].Fighter, &g.Players[0]
		o.arm(Breeds[5].Stats, 1000, 0, Fire)
		o.ID, o.Slop, o.Tall = 99, true, 7
		p.arm(arcadeStats, playerHealth, playerShield, Water)
		if g.sees(p.eyeAt(), o.eyeAt()) {
			t.Fatal("the slop isn't round a corner")
		}
		p.Face = Degrees(math.Atan2(27, 12) * 180 / math.Pi)
		alone(g, 1, Input{Cast: true, Tilt: Degrees(5)})
		alone(g, 200, Input{})
		if o.Health < 1000 {
			hits++
		}
	}
	if hits < 5 {
		t.Errorf("only %d of 30 went round the corner", hits)
	}
}

// Ice's blade hits two slops side by side, or one a little to the side of where
// it was aimed, goes over a low one and under a high one, and breaks on walls.
func TestIceIsAFlatBlade(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		at    []Vec
		tall  float64
		walls []Solid
		want  bool
	}{
		{"side by side", []Vec{{15, -1.6, 0}, {15, 1.6, 0}}, 7, nil, true},
		{"one to the side", []Vec{{15, 2.6, 0}}, 7, nil, true},
		{"too far to the side", []Vec{{15, 3.4, 0}}, 7, nil, false},
		{"a low one", []Vec{{15, 0, 0}}, standEye - .4, nil, false},
		{"a high one", []Vec{{15, 0, standEye + .4}}, 5, nil, false},
		{"behind a wall", []Vec{{15, 0, 0}}, 7, []Solid{Box(8, -9, 9, 9, 0, 20, grey)}, false},
		{"past the side of a gap", []Vec{{15, 2.6, 0}}, 7, []Solid{Box(8, 1, 9, 9, 0, 20, grey), Box(8, -9, 9, -1, 0, 20, grey)}, false},
		{"through a gap", []Vec{{15, 0, 0}}, 7, []Solid{Box(8, 1, 9, 9, 0, 20, grey), Box(8, -9, 9, -1, 0, 20, grey)}, true},
	} {
		both, any := 0, 0
		for n := range 60 {
			g := game(t, quiet(flat(Vec{}, c.walls...)), 1)
			g.dice = newDice(int64(n))
			for i, at := range c.at {
				g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: at}), Home: 9})
				g.Creatures[i].become(5)
				o := &g.Creatures[i].Fighter
				o.arm(Breeds[5].Stats, 1000, 0, Fire)
				o.ID, o.Slop, o.Girth, o.Tall = 99+i, true, 1, c.tall
			}
			p := &g.Players[0]
			p.arm(arcadeStats, playerHealth, playerShield, Ice)
			p.Face = Degrees(90)
			alone(g, 1, Input{Cast: true})
			alone(g, 200, Input{})
			hurt := 0
			for i := range g.Creatures {
				if g.Creatures[i].Health < 1000 {
					hurt++
				}
			}
			if hurt > 0 {
				any++
			}
			if hurt == len(c.at) {
				both++
			}
		}
		if c.want && (both < 6 || any < 15) || !c.want && any > 0 {
			t.Errorf("%s: %d of 60 hit, and %d hit them all", c.name, any, both)
		}
	}
}

// even plays two fighters alike but for their magic against each other, both by
// the same rules: keep about so far apart, step from side to side, throw a spell
// whenever they can with an aim that wavers, and drink when low. It gives how
// many of the goes the first won, with half for a draw. With guards, each defends
// between its shots once it's worn down, slop with its blast.
func even(t testing.TB, a, b Magic, apart float64, count int, guards bool) float64 {
	won := 0.0
	for n := range count {
		m := quiet(flat(Vec{}))
		m.Starts = append(m.Starts, Start{At: Vec{20, 0, 0}})
		g := game(t, m, 2)
		g.dice = newDice(int64(n))
		r := rand.New(rand.NewPCG(uint64(n), 5))
		var side [2]int8
		for i, m := range [2]Magic{a, b} {
			p := &g.Players[i]
			health, shield := p.HealthPotions, p.ShieldPotions
			p.arm(arcadeStats, playerHealth, playerShield, m)
			p.HealthPotions, p.ShieldPotions, p.Slop, p.Grade = health, shield, i == n%2, 1 // Either can be the one on the slops' side.
			p.Feet = Vec{apart * (float64(i) - .5), 0, 0}
			side[i] = 1
		}
		for i := 0; i < 90*StepsPerSecond && g.Players[0].Health > 0 && g.Players[1].Health > 0; i++ {
			var in [2]Input
			for k := range in {
				p, o := &g.Players[k], &g.Players[1-k]
				far := o.Feet.sub(p.Feet).length()
				if r.IntN(40) == 0 {
					side[k] = -side[k]
				}
				wobble := func() float64 { return (r.Float64() - .5) * far * .12 }
				at := o.Feet.add(Vec{wobble(), wobble(), o.Tall/2 + wobble()/2})
				if speed := flights[p.Magic].speed; speed < 100 {
					at = at.add(o.Speed.scale(far / speed / 2))
				}
				look, tilt := p.turnTo(at)
				q := Input{Look: max(-1000, min(1000, look)), Tilt: max(-600, min(600, tilt)), Side: side[k], Magic: p.Magic}
				if far > apart+3 {
					q.Forward = 1
				} else if far < apart-3 {
					q.Forward = -1
				}
				q.Cast = within(look, 1500) && within(tilt, 1500) && g.Steps%2 == 0
				if guards && (p.Health <= 6 || p.MaxShield() > 0 && p.Shield <= 3) && p.attackWait > 12 {
					q.Guard = true // Worn down, each defends between shots.
				}
				q.DrinkHealth, q.DrinkShield = p.Health <= 5 && g.Steps%2 == 0, p.Shield <= 3 && g.Steps%2 == 0
				in[k] = q
			}
			g.Step(in[:])
		}
		switch x, y := g.Players[0].Health, g.Players[1].Health; {
		case x > 0 && y == 0:
			won++
		case (x > 0) == (y > 0):
			won += .5
		}
	}
	return won
}

// Slop holds its own against the others, having no shield and nothing to run out of.
func TestSlopIsAboutEven(t *testing.T) {
	t.Parallel()
	const count = 30
	all := 0.0
	for m := Fire; m < Slop; m++ {
		for _, d := range []float64{10, 25, 40} {
			all += even(t, Slop, m, d, count, false)
		}
	}
	if share := 100 * all / (15 * count); share < 38 || share > 60 || castEvery[Slop] > castEvery[Water] {
		t.Errorf("slop wins %.0f in 100", share)
	}
}

// TestSlopRate prints how slop does against the others at several rates, when
// it's asked to with how many goes of each.
func TestSlopRate(t *testing.T) {
	count := 0
	if fmt.Sscan(os.Getenv("UNDERSLOP_RATES"), &count); count == 0 {
		t.Skip("set UNDERSLOP_RATES to how many of each")
	}
	rate, heals, wide, reach := castEvery[Slop], slopHeals, slopSplash, blastReach
	defer func() { castEvery[Slop], slopHeals, slopSplash, blastReach = rate, heals, wide, reach }()
	tries := [][4]float64{{28, 0, 6, 25}, {32, 0, 6, 25}, {33, 0, 6, 25}}
	for _, try := range tries {
		castEvery[Slop], slopHeals, slopSplash, blastReach = int(try[0]), int(try[1]), try[2], try[3]
		all, row := 0.0, ""
		for _, guards := range []bool{false, true} {
			sum := 0.0
			for m := Fire; m < Slop; m++ {
				w := 0.0
				for _, d := range []float64{10, 25, 40} {
					w += even(t, Slop, m, d, count, guards)
				}
				sum += w
				row += fmt.Sprintf(" %.0f", 100*w/float64(3*count))
			}
			all += sum / 2
			row += fmt.Sprintf(" = %.0f |", 100*sum/float64(15*count))
		}
		t.Logf("every %.0f steps, +%.0f heal, %.1f ft splash, %.0f ft blast: %.1f in 100%s", try[0], try[1], try[2], try[3], 100*all/float64(15*count), row)
	}
}

// Slop's splash reaches those close by whoever it hits, half as hard at its
// edge, and nobody further off, behind a wall, or on its own side but for slop.
func TestSlopSplashes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name         string
		aside        float64
		wall, friend bool
		magic        Magic
		want         int // 1 is hurt, and -1 healed.
	}{
		{"close by", 3.5, false, false, Fire, 1}, {"further off", 9, false, false, Fire, 0}, {"behind a wall", 3.5, true, false, Fire, 0},
		{"a friend", 3.5, false, true, Fire, 0}, {"a friend of slop", 3.5, false, true, Slop, -1}, {"another of slop", 3.5, false, false, Slop, -1},
	} {
		first, second := 0, 0
		for n := range 60 {
			var more []Solid
			if c.wall {
				more = append(more, Box(8, 1.8, 20, 2, 0, 20, grey))
			}
			g := game(t, quiet(flat(Vec{}, more...)), 1)
			g.dice = newDice(int64(n))
			for i, at := range []Vec{{15, 0, 0}, {15, c.aside, 0}} {
				g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: at}), Home: 9})
				g.Creatures[i].become(5)
				o := &g.Creatures[i].Fighter
				o.arm(Breeds[5].Stats, 1000, 0, Fire)
				o.ID, o.Slop, o.Girth, o.Tall = 99+i, true, 1, 7
			}
			o := &g.Creatures[1].Fighter
			o.Magic, o.Slop, o.Health = c.magic, !c.friend, 500
			p := &g.Players[0]
			p.arm(arcadeStats, playerHealth, playerShield, Slop)
			p.Face = Degrees(90)
			p.Health = 5
			alone(g, 1, Input{Cast: true})
			alone(g, 100, Input{})
			first, second = first+1000-g.Creatures[0].Health, second+500-g.Creatures[1].Health
			if p.Health != 5 {
				t.Fatalf("%s: it changed the health of who threw it", c.name)
			}
		}
		if first == 0 || max(-1, min(1, second)) != c.want || second >= first {
			t.Errorf("%s: %d off whoever it hit, and %d off the other", c.name, first, second)
		}
	}
}

// TestSlopGroups prints how a clumsy player does with each magic against three
// slops at once, and with several rates and splashes of slop, when it's asked to.
func TestSlopGroups(t *testing.T) {
	count := 0
	if fmt.Sscan(os.Getenv("UNDERSLOP_GROUPS"), &count); count == 0 {
		t.Skip("set UNDERSLOP_GROUPS to how many of each")
	}
	rate, wide := castEvery[Slop], slopSplash
	defer func() { castEvery[Slop], slopSplash = rate, wide }()
	try := func(m Magic) string {
		out := ""
		for _, grade := range []int{1, 2} {
			names := []string{Breeds[breedOf(grade, Fire)].Name, Breeds[breedOf(grade, Ice)].Name, Breeds[breedOf(grade, Water)].Name}
			out += fmt.Sprintf("  grade %d: %d in 100", grade, 100*against(t, m, count, names...)/count)
		}
		return out
	}
	for m := Fire; m < Slop; m++ {
		t.Logf("%s%s", m, try(m))
	}
	for _, r := range []int{60, 48} {
		for _, w := range []float64{0, 3, 4.5, 6} {
			castEvery[Slop], slopSplash = r, w
			t.Logf("slop every %d, %.1f ft%s", r, w, try(Slop))
		}
	}
}

// Holding the button spends a whole shield in a few seconds, down to nothing,
// and it shows when it's gone. Slops go on casting at their own rate.
func TestRippingThroughAShield(t *testing.T) {
	for m := Fire; m <= Slop; m++ {
		for _, steady := range []bool{false, true} {
			g, p, _ := duel(t, 200, Fire)
			p.arm(arcadeStats, playerHealth, playerShield, m)
			p.Shield, p.steady = p.MaxShield(), steady
			full, spells, last, since := p.Shield, int64(0), 0, 0
			for n := range 20 * StepsPerSecond {
				was := g.nextID
				alone(g, 1, Input{Cast: true})
				if g.nextID == was {
					continue
				}
				every := castEvery[m]
				if steady {
					every = slopEvery[m]
				}
				if spells++; spells > 1 && n-last != every {
					t.Errorf("%s: %d steps between spells", m, n-last)
				}
				if last = n; m != Slop && p.Shield == 0 {
					since = n
					break
				}
			}
			if m == Slop {
				continue
			}
			t.Logf("%s, a slop's rate %v: %d shield gone in %.1f seconds", m, steady, full, float64(since)/StepsPerSecond)
			if p.Shield != 0 || p.Dry == 0 || !steady && int(spells) != full {
				t.Errorf("%s: %d spells from %d shield, with %d left", m, spells, full, p.Shield)
			}
			if !steady && (since < 4*StepsPerSecond || since > 7*StepsPerSecond) {
				t.Errorf("%s: that's not a few seconds", m)
			}
			alone(g, dryFor+1, Input{})
			if alone(g, 1, Input{Cast: true}); p.Dry == 0 {
				t.Errorf("%s: nothing shows that there's no shield to cast with", m)
			}
		}
	}
}
