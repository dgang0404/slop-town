// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"math"
	"os"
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
	won := 0
	for n := range count {
		m := TestRoom()
		m.Lairs[0].Slops = []string{Breeds[breedOf(grade, theirs)].Name}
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
