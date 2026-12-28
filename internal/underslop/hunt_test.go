// SPDX-License-Identifier: GPL-3.0-or-later
package underslop_test

import (
	"fmt"
	"testing"

	"github.com/dgang0404/slop-town/internal/underslop"
	"github.com/dgang0404/slop-town/internal/underslop/maps"
)

// Slops who know where somebody is get to them from all over an area they can't
// see across: through its rooms, up and down its storeys, and in and out of its
// buildings.
func TestSlopsFindSomebodyTheyCantSee(t *testing.T) {
	t.Parallel()
	hunt := func(m func(int64) underslop.Land, seeds []int64, seconds int) {
		reached, all := 0, 0
		for _, seed := range seeds {
			g, err := underslop.NewGame(m(seed), seed, 1)
			if err != nil {
				t.Fatal(err)
			}
			g.Crowd(3)
			p := &g.Players[0]
			start, got := p.Feet, map[int]bool{}
			for n := range seconds * underslop.StepsPerSecond {
				p.Health, p.MaxHealth = 1e6, 1e6 // So that the go isn't over.
				p.Feet = start
				g.Rouse()
				g.Step(nil)
				for i := range g.Creatures {
					if n%10 == 0 && g.GotThere(i) {
						got[g.Creatures[i].ID] = true
					}
				}
			}
			for i := range g.Creatures {
				c := &g.Creatures[i]
				if c.Home != 0 || g.Waits(i) {
					continue
				}
				all++
				if got[c.ID] {
					reached++
				} else {
					t.Errorf("seed %d: the %s stuck at %.1f, after somebody at %.1f", seed, underslop.Breeds[c.Breed].Name, c.Feet, p.Feet)
				}
			}
		}
		t.Logf("%d of %d got there", reached, all)
	}
	seeds := []int64{1, 5, 11, 16}
	if !testing.Short() {
		seeds = nil
		for seed := range int64(18) {
			seeds = append(seeds, seed)
		}
	}
	hunt(func(seed int64) underslop.Land { return maps.NewUnderslop(seed) }, seeds, 90)

	// From the road, and from upstairs in one house, to the top of another.
	street := maps.Street()
	street.Starts = []underslop.Start{{At: underslop.Vec{X: 84, Y: 26, Z: 24}}}
	street.Lairs = []underslop.Lair{
		{Start: underslop.Start{At: underslop.Vec{X: 210, Y: 58}}, Slops: []string{"Pack leader", "Swarmer", "Swarmer", "Harasser"}},
		{Start: underslop.Start{At: underslop.Vec{X: 156, Y: 90, Z: 12}}, Slops: []string{"Pursuer", "Ambusher"}},
	}
	hunt(func(int64) underslop.Land { return underslop.Only(street) }, []int64{1}, 60)
}

// Nobody is safe on a roof, with stairs to it or without: every slop comes to
// where it can see them, or waits right behind those there already.
func TestRoofsAreNoRefuge(t *testing.T) {
	for _, x := range []float64{20, 52, 84, 156, 188, 220} {
		for n := range 2 * 3 { // Three goes at each.
			y, seed := []float64{26, 90}[n%2], int64(n/2+1)
			t.Run(fmt.Sprintf("the house at %.0f, %.0f, go %d", x, y, seed), func(t *testing.T) {
				t.Parallel()
				street := maps.Street()
				street.Lairs = []underslop.Lair{
					{Start: underslop.Start{At: underslop.Vec{X: 120, Y: 58}}, Slops: []string{"Pack leader", "Swarmer", "Swarmer", "Harasser"}},
				}
				g, err := underslop.NewGame(underslop.Only(street), seed, 1)
				if err != nil {
					t.Fatal(err)
				}
				p := &g.Players[0]
				top, got := g.Top(x, y), map[int]bool{}
				for n := range 50 * underslop.StepsPerSecond {
					p.Health, p.MaxHealth, p.Feet = 1e6, 1e6, top
					g.Rouse()
					g.Step(nil)
					for i := range g.Creatures {
						if n%10 == 0 && (g.GotThere(i) || g.Queues(i)) {
							got[i] = true
						}
					}
				}
				if len(got) < len(g.Creatures) || len(got) == 0 {
					t.Errorf("%d of %d got to somebody at %.1f", len(got), len(g.Creatures), top)
					for i := range g.Creatures {
						c := &g.Creatures[i]
						if !got[i] {
							t.Logf("the %s is at %.1f and making for %.1f", underslop.Breeds[c.Breed].Name, c.Feet, g.MakingFor(0))
						}
					}
				}
			})
		}
	}
}

// Somebody clumsy gets somewhere, and their go comes to an end.
func TestAGoGoesSomewhere(t *testing.T) {
	t.Parallel()
	seeds, areas, beaten, steps := 8, 0, 0, 0
	for seed := range int64(seeds) {
		g, err := underslop.NewGame(maps.NewUnderslop(seed), seed, 1)
		if err != nil {
			t.Fatal(err)
		}
		bot := underslop.NewBot(seed)
		for range 10 * 60 * underslop.StepsPerSecond {
			if g.Step([]underslop.Input{bot.Play(g)}); g.Over || g.Err != nil {
				break
			}
		}
		if g.Err != nil || !g.Over {
			t.Errorf("seed %d: over %v after %d steps, %v", seed, g.Over, g.Steps, g.Err)
		}
		areas, beaten, steps = areas+g.Reached, beaten+g.Beaten, steps+int(g.Steps)
	}
	t.Logf("a go lasts %d seconds, reaches %.1f areas and bursts %.1f slops", steps/seeds/underslop.StepsPerSecond, float64(areas)/float64(seeds), float64(beaten)/float64(seeds))
	if areas < seeds*3/2 || beaten < seeds {
		t.Errorf("%d areas and %d slops in %d goes", areas, beaten, seeds)
	}
}
