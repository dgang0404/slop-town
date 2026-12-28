// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// The thirty are the plan's: their names, grades, magic, stats and damage are
// read from its table and compared.
func TestTheThirtyAreThePlans(t *testing.T) {
	doc, err := os.ReadFile("../../docs/plans/mods.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(doc), "First stat choices for all 30 slops\n")
	if !ok {
		t.Fatal("the plan's table has moved")
	}
	rows := 0
	for line := range strings.Lines(table) {
		if strings.HasPrefix(line, "#") {
			break
		}
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if len(cells) != 10 || len(cells[0]) != 1 {
			continue
		}
		rows++
		i := BreedNamed(cells[1])
		if i < 0 {
			t.Errorf("no %s", cells[1])
			continue
		}
		b := &Breeds[i]
		s := b.Stats
		got := fmt.Sprintf("%d %s %d %d %d %d %d %d %d / %d", b.Grade, b.Magic, s.Strength, s.Intellect, s.Coordination, s.Perception, s.Fighting, s.Magic,
			damageOf(s.Strength, s.Fighting), damageOf(s.Intellect, s.Magic))
		want := cells[0] + " " + strings.ToLower(cells[2]) + " " + strings.Join(cells[3:], " ")
		if strings.ToLower(got) != want {
			t.Errorf("%s: got %s, and the plan says %s", b.Name, got, want)
		}
	}
	if rows != len(Breeds) {
		t.Errorf("%d rows in the plan's table", rows)
	}
}

func TestNoTwoSlopsAreAlike(t *testing.T) {
	type kind struct {
		grade int
		magic Magic
	}
	kinds, trades := map[kind]string{}, map[trade]string{}
	gaits := map[gait]string{}
	for i := range Breeds {
		b := &Breeds[i]
		for _, had := range []string{kinds[kind{b.Grade, b.Magic}], trades[b.trade], gaits[b.gait]} {
			if had != "" {
				t.Errorf("%s is like %s", b.Name, had)
			}
		}
		kinds[kind{b.Grade, b.Magic}], trades[b.trade], gaits[b.gait] = b.Name, b.Name, b.Name
	}

	// Outlines from in front and from the side, in quarters of a foot, with no
	// colour and no eyes.
	const cells = 64
	outline := func(i int) (on [2 * cells * cells]bool) {
		var c Creature
		c.become(i)
		for _, s := range slopShape(nil, &c, Vec{}, 0, Vec{}) {
			for view := range 2 {
				low, high := math.Inf(1), math.Inf(-1)
				for _, p := range s.Corners {
					v := p.X
					if view == 1 {
						v = p.Y
					}
					low, high = min(low, v), max(high, v)
				}
				for x := range cells {
					for z := range cells {
						if v, up := float64(x-cells/2)/4+.125, float64(z)/4+.125; v > low && v < high && up > s.Bottom && up < s.Top {
							on[(view*cells+z)*cells+x] = true
						}
					}
				}
			}
		}
		return on
	}
	alike, pair := 0.0, ""
	for i := range Breeds {
		a := outline(i)
		for j := range i {
			b := outline(j)
			both, either := 0, 0
			for k := range a {
				if a[k] && b[k] {
					both++
				}
				if a[k] || b[k] {
					either++
				}
			}
			if s := float64(both) / float64(either); s > alike {
				alike, pair = s, Breeds[i].Name+" and "+Breeds[j].Name
			}
		}
	}
	t.Logf("most alike: %s, sharing %.0f%% of their outlines", pair, alike*100)
	if alike > .75 {
		t.Errorf("%s look too alike: %.0f%%", pair, alike*100)
	}
}

func TestCompanyKeepsToThePlan(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n, row := range meetings {
		if s := row.grades; s[0]+s[1]+s[2]+s[3]+s[4] != 1000 {
			t.Errorf("row %d adds up to %v", n, s)
		}
		const goes = 20_000
		var tops [5]int
		for range goes {
			var count [6]int
			top := 0
			for _, b := range company(r, row, Fire) {
				count[Breeds[b].Grade]++
				top = max(top, Breeds[b].Grade)
			}
			tops[top-1]++
			low, high := common[top-1][0]+row.extra, common[top-1][1]+row.extra
			if c := count[1]; c < max(1, low) || c > high {
				t.Fatalf("row %d: %d grade 1 slops with a grade %d", n, c, top)
			}
			for grade := 2; grade <= 5; grade++ {
				want := 0
				if grade == top {
					want = 1
				}
				for _, o := range others[top-1] {
					if o == grade {
						want++
					}
				}
				if count[grade] != want {
					t.Fatalf("row %d: %d of grade %d with a grade %d", n, count[grade], grade, top)
				}
			}
		}
		for i, got := range tops {
			if want := row.grades[i]; math.Abs(float64(got)*1000/goes-float64(want)) > 15 {
				t.Errorf("row %d: grade %d led %d in %d, not %d in 1,000", n, i+1, got, goes, want)
			}
		}
	}
}

// inside says whether a slop is in something solid or in somebody.
func (g *Game) inside(c *Creature) bool {
	return !g.fits(&c.Fighter, c.Feet.X, c.Feet.Y, c.Feet.Z+1e-4, c.Height-2e-4)
}

// Each of the thirty comes after somebody in the test room by itself, and
// manages to hurt them, without ever being anywhere it shouldn't.
func TestEveryBreedFights(t *testing.T) {
	for i := range Breeds {
		t.Run(Breeds[i].Name, func(t *testing.T) { t.Parallel(); aBreedFights(t, i) })
	}
}

func aBreedFights(t *testing.T, i int) {
	b := &Breeds[i]
	m := TestRoom()
	m.Lairs[0].Slops = []string{b.Name}
	g := game(t, m, 1)
	p := &g.Players[0]
	if len(g.Creatures) != 1 || g.Creatures[0].Breed != i {
		t.Fatalf("%s: %d slops", b.Name, len(g.Creatures))
	}
	first, low, was, r := 0, 0, 0, rand.New(rand.NewPCG(uint64(i), 5))
	in := Input{}
	for n := range 60 * StepsPerSecond {
		if p.Struck > was {
			if first == 0 {
				first = n
			}
			low++
		}
		was = p.Struck
		p.Health, p.MaxHealth, p.Shield = 1000, 1000, p.OwnShield
		c := &g.Creatures[0]
		if n == 30*StepsPerSecond {
			c.Health = c.MaxHealth / 2 // Bosses change their ways.
		}
		if n%StepsPerSecond == 0 {
			g.Rouse() // An Ambusher would wait for ever.
		}
		if n%30 == 0 {
			in = randomInput(r)
			in.Cast, in.Swing, in.Power = false, false, false
		}
		g.Step([]Input{in})
		if len(g.Creatures) != 1 {
			t.Errorf("%s has gone", b.Name)
			break
		}
		if g.inside(&g.Creatures[0]) {
			t.Errorf("%s is inside something at %+v", b.Name, g.Creatures[0].Feet)
			break
		}
	}
	if low == 0 {
		t.Errorf("%s did nothing in a minute", b.Name)
	} else {
		t.Logf("%-20s first landed after %4.1f s, and on %d occasions", b.Name, float64(first)/StepsPerSecond, low)
	}
	if b.Grade == 5 && len(g.Creatures) == 1 && !g.Creatures[0].changed {
		t.Errorf("%s didn't change its ways", b.Name)
	}
}

func party(t *testing.T, names ...string) *Game {
	m := TestRoom()
	m.Lairs[0].Slops = names
	return game(t, m, 1)
}

func TestSlopsHealAndLoseHeart(t *testing.T) {
	t.Parallel()
	// Slop magic heals slop.
	g := party(t, "Healer", "Commander")
	hurt := &g.Creatures[1]
	hurt.Health = 5
	id, best := hurt.ID, 0
	for range 30 * StepsPerSecond {
		g.Players[0].Health = 1000
		g.Rouse()
		g.Step(nil)
		if c := g.creature(id); c != nil {
			best = max(best, c.Health)
		}
	}
	if best <= 5 {
		t.Error("nobody healed the hurt one")
	}

	// When a leader bursts, some of those who see it run and some don't.
	ran, stayed := 0, 0
	for range 40 {
		g := party(t, "Pack leader", "Swarmer", "Swarmer", "Swarmer")
		g.dice = newDice(int64(ran*100 + stayed))
		for i := range g.Creatures {
			g.Creatures[i].Feet = Vec{40 + 4*float64(i), 14, 0}
			g.Creatures[i].Health = 1 + i%2
		}
		g.loseHeart(&g.Creatures[0].Fighter)
		for i := range g.Creatures[1:] {
			if g.Creatures[i+1].resting > 0 {
				ran++
			} else {
				stayed++
			}
		}
	}
	t.Logf("%d ran and %d stood", ran, stayed)
	if ran == 0 || stayed == 0 {
		t.Error("they all did the same")
	}
}

func TestBurstSlopsStayBurst(t *testing.T) {
	g := party(t, "Swarmer", "Scout", "Pursuer")
	g.hurt(&g.Creatures[1].Fighter, 1000, 0, Fire, Vec{})
	g.Step(nil)
	g.Creatures, g.groups, g.peopled = nil, nil, map[int]bool{} // As when an area is dropped.
	g.hatch()
	if len(g.Creatures) != 2 {
		t.Fatalf("%d came back, not 2", len(g.Creatures))
	}
	for _, c := range g.Creatures {
		if Breeds[c.Breed].Name == "Scout" {
			t.Error("the burst one came back")
		}
	}
}
