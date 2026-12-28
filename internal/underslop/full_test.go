// SPDX-License-Identifier: GPL-3.0-or-later
package underslop_test

import (
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/underslop"
	"github.com/dgang0404/slop-town/internal/underslop/maps"
)

// TestFullAreas times steps with every area near the players as full of slops as
// can be, all of them after four players in different places. It's to be read,
// and only fails when a step is hopeless. UNDERSLOP_FULL sets how many slops, and
// UNDERSLOP_SEEDS how many seeds the biggest areas are looked for in.
func TestFullAreas(t *testing.T) {
	number := func(name string, or int) int {
		if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
			return n
		}
		return or
	}
	count := number("UNDERSLOP_FULL", 30)
	var g *underslop.Game
	most, seed := 0, int64(0)
	for s := range int64(number("UNDERSLOP_SEEDS", 2)) {
		try, err := underslop.NewGame(maps.NewUnderslop(s), s, underslop.MaxPlayers)
		if err != nil {
			t.Fatal(err)
		}
		if _, places := try.Ground(); places > most {
			g, most, seed = try, places, s
		}
	}
	g.Fill(count)
	// Spread the players out, to where slops are.
	for i := range g.Players {
		c := &g.Creatures[i*len(g.Creatures)/len(g.Players)]
		g.Players[i].Feet, c.Feet = c.Feet, g.Players[i].Feet
		g.Players[i].Area, c.Area = c.Area, g.Players[i].Area
	}
	slops := len(g.Creatures)
	var took []float64
	for n := range 20 * underslop.StepsPerSecond {
		in := make([]underslop.Input, len(g.Players))
		for i := range g.Players {
			g.Players[i].Health, g.Players[i].MaxHealth = 1e6, 1e6
			in[i] = underslop.Input{Forward: 1, Run: true, Look: underslop.Turn(200 * (i - 1)), Cast: n%40 == 0, Jump: n%200 == 0}
		}
		g.Alarm()
		start := time.Now()
		g.Step(in)
		took = append(took, time.Since(start).Seconds()*1000)
	}
	slices.Sort(took)
	areas, places := g.Ground()
	at := func(k float64) float64 { return took[int(k*float64(len(took)-1))] }
	t.Logf("seed %d: %d slops in %d areas with %d places: a step takes %.2f ms, 95 in 100 under %.2f, 99 under %.2f, and %.2f at most",
		seed, slops, areas, places, at(.5), at(.95), at(.99), at(1))
	if at(.5) > 50 {
		t.Error("too slow to play")
	}
}
