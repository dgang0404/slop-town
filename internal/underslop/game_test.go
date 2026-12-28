// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
)

var grey = Colour{200, 200, 200}

func world(t testing.TB, m Map) *World {
	t.Helper()
	w, err := NewWorld(m)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// worlds are the maps made already, since making one is most of the work of a
// small test. A world never changes once it's made.
var worlds = struct {
	sync.Mutex
	made map[string]*World
}{made: map[string]*World{}}

func madeWorld(t testing.TB, m Map) *World {
	t.Helper()
	key := fmt.Sprintf("%+v", m)
	worlds.Lock()
	defer worlds.Unlock()
	w := worlds.made[key]
	if w == nil {
		var err error
		if w, err = NewWorld(m); err != nil {
			t.Fatal(err)
		}
		worlds.made[key] = w
	}
	return w
}

func game(t testing.TB, m Map, players int) *Game {
	t.Helper()
	g, err := newGame(Only(m), 1, players, madeWorld(t, m))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func flat(at Vec, more ...Solid) Map {
	return Map{Name: "flat", Solids: append([]Solid{Box(-100, -100, 100, 100, -1, 0, grey)}, more...), Starts: []Start{{At: at}}}
}

func near(t *testing.T, what string, got, want, within float64) {
	t.Helper()
	if math.Abs(got-want) > within {
		t.Errorf("%s: got %.4f, want %.4f", what, got, want)
	}
}

// quiet is a map with no slops in it.
func quiet(m Map) Map {
	m.Slopless = true
	return m
}

func randomInput(r *rand.Rand) Input {
	one := func(in int) bool { return r.IntN(in) == 0 }
	return Input{Cast: one(3), Swing: one(4), Guard: one(6), Dodge: one(5), Power: one(3), Magic: Magic(r.IntN(12)), Next: one(9),
		DrinkHealth: one(20), DrinkShield: one(20), Forward: int8(r.IntN(4)/2*2 - 1 + r.IntN(2)), Side: int8(r.IntN(3) - 1), Run: r.IntN(3) > 0,
		Jump: r.IntN(3) == 0, Duck: r.IntN(6) == 0, Look: Turn(r.IntN(8001) - 4000), Tilt: Turn(r.IntN(401) - 200)}
}

func TestSameInputsGiveTheSameGame(t *testing.T) {
	t.Parallel()
	play := func() ([]Fighter, []Creature, int64) {
		g, r := game(t, TestRoom(), 4), rand.New(rand.NewPCG(7, 7))
		in := make([]Input, 4)
		for n := range 6000 {
			if n%15 == 0 {
				for i := range in {
					in[i] = randomInput(r)
				}
			}
			g.Step(in)
		}
		return g.Players, g.Creatures, g.dice.Int64()
	}
	a, slopsA, diceA := play()
	b, slopsB, diceB := play()
	if !slices.Equal(a, b) || !slices.Equal(slopsA, slopsB) || diceA != diceB {
		t.Fatalf("two games with the same inputs differ:\n%+v\n%+v", a, b)
	}
}

func TestSpeeds(t *testing.T) {
	for _, c := range []struct {
		name string
		in   Input
		want float64
	}{
		{"go", Input{Forward: 1}, 17}, {"sprint", Input{Forward: 1, Run: true}, 25},
		{"sprint cornerwise", Input{Forward: 1, Side: 1, Run: true}, 25}, {"sneak", Input{Forward: 1, Run: true, Sneak: true}, 5}, {"duck", Input{Forward: 1, Duck: true}, 5},
	} {
		g := game(t, flat(Vec{}), 1)
		for range StepsPerSecond {
			g.Step([]Input{c.in})
		}
		near(t, c.name, g.Players[0].Feet.length(), c.want, 1e-6)
	}
	// Up a ramp the distance is along the slope.
	g := game(t, flat(Vec{Z: 10}, RampNorth(-5, -10, 5, 30, 0, 0, 40, grey)), 1)
	for range StepsPerSecond {
		g.Step([]Input{{Forward: 1}})
	}
	near(t, "go up a ramp", g.Players[0].Feet.sub(Vec{0, 0, 10}).length(), 17, 0.02)
}

// plain is a big level floor, with some things on it.
func plain(more ...Solid) Map {
	m := flat(Vec{}, more...)
	m.Solids = append(m.Solids, Box(-500, -500, 500, 500, -2, 0, grey))
	m.Slopless = true
	return m
}

// peaks drops someone and returns the height of every bounce.
func peaks(t *testing.T, m Map, in Input) []float64 {
	g := game(t, m, 1)
	var out []float64
	p := &g.Players[0]
	p.Grounded = false
	for range 60 * StepsPerSecond {
		was := p.Bounces
		high := p.Peak
		g.Step([]Input{in})
		in = Input{}
		if p.Bounces > was && was > 0 {
			out = append(out, high)
		}
		if p.Grounded {
			if was > 0 {
				out = append(out, high)
			}
			return out
		}
	}
	t.Fatal("never settled")
	return nil
}

func TestBounces(t *testing.T) {
	for _, c := range []struct {
		drop float64
		want []float64
	}{
		{4, nil}, {10, []float64{5, 2.5}}, {30, []float64{15, 7.5, 3.75}}, {32, []float64{16, 8, 4}},
		{100, []float64{50, 25, 12.5, 6.25, 3.125}}, {200, []float64{100, 50, 25, 12.5, 6.25, 3.125}},
	} {
		got := peaks(t, flat(Vec{Z: c.drop}), Input{})
		if len(got) != len(c.want) {
			t.Errorf("a drop of %v bounced %v, want %v", c.drop, got, c.want)
			continue
		}
		for i := range got {
			near(t, "bounce", got[i], c.want[i], 1e-3)
		}
	}
}

func TestLowCeilingShortensTheBounce(t *testing.T) {
	// Fall 40 feet past a ledge, drift under a roof 14 feet up, and bounce: only
	// 8 feet of room above a 6-foot head, so the next bounce is 4.
	m := flat(Vec{X: 0, Z: 40}, Box(2, -50, 50, 50, 14, 15, grey))
	g := game(t, m, 1)
	p := &g.Players[0]
	p.Grounded = false
	var high []float64
	for range 10 * StepsPerSecond {
		in := Input{}
		if p.Feet.Z < 8 && p.Feet.X < 4 && p.Bounces == 0 || p.Bounces == 1 && p.Feet.X < 4 {
			in = Input{Side: 1, Run: true}
		}
		was, peak := p.Bounces, p.Peak
		g.Step([]Input{in})
		if was > 0 && (p.Bounces != was || p.Grounded) {
			high = append(high, peak)
		}
		if p.Grounded {
			break
		}
	}
	if len(high) != 2 {
		t.Fatalf("bounces under a roof: %v", high)
	}
	near(t, "under the roof", high[0], 8, 1e-3)
	near(t, "after the roof", high[1], 4, 1e-3)
}

func TestJumpAndDuck(t *testing.T) {
	g := game(t, flat(Vec{}), 1)
	g.Step([]Input{{}})
	high := 0.0
	for n := range 2 * StepsPerSecond {
		g.Step([]Input{{Jump: n < 90}}) // Held down: one jump only.
		high = max(high, g.Players[0].Peak)
	}
	near(t, "jump", high, 4, 1e-9)
	if !g.Players[0].Grounded || g.Players[0].Feet.Z != 0 {
		t.Error("a plain jump didn't land cleanly")
	}

	// A gap 4 feet high: closed to someone standing, open to someone ducking,
	// who can't stand up inside it.
	gap := flat(Vec{}, Box(-50, 5, 50, 15, 4, 20, grey))
	walk := func(steps int, in Input, g *Game) {
		for range steps {
			g.Step([]Input{in})
		}
	}
	g = game(t, gap, 1)
	walk(300, Input{Forward: 1}, g)
	near(t, "standing at a low gap", g.Players[0].Feet.Y, 4, 1e-3)
	walk(90, Input{Forward: 1, Duck: true}, g)
	walk(30, Input{}, g)
	if p := g.Players[0]; !p.Ducking || p.Feet.Y < 6 {
		t.Errorf("should be ducking inside the gap: %+v", p)
	}
	walk(200, Input{Forward: 1}, g)
	if p := g.Players[0]; p.Ducking || p.Feet.Y < 16 {
		t.Errorf("should have come out and stood up: %+v", p)
	}
}

// TestNobodyGetsIntoAnything sends four players about at random and checks at
// every step that no body is inside a solid, another body or the outside.
func TestNobodyGetsIntoAnything(t *testing.T) {
	for part := range uint64(4) {
		t.Run(fmt.Sprint("part ", part+1), func(t *testing.T) { t.Parallel(); nobodyGetsIntoAnything(t, 3+part) })
	}
}

func nobodyGetsIntoAnything(t *testing.T, seed uint64) {
	g, r := game(t, TestRoom(), 4), rand.New(rand.NewPCG(seed, 9))
	in := make([]Input, 4)
	highest, lowest, bounced := 0.0, 0.0, 0
	flown, jumped, dodged, cast := 0, 0, 0, 0
	steps := 30_000
	if testing.Short() {
		steps = 10_000
	}
	for n := range steps {
		if n%20 == 0 {
			for i := range in {
				in[i] = randomInput(r)
			}
		}
		// Nobody tires, so it goes on for as long as it's asked to. A burst slop
		// comes back.
		if len(g.Creatures) == 0 {
			g.burstIn, g.peopled = map[int]uint64{}, map[int]bool{}
			g.hatch()
		}
		var bodies []*Fighter
		var was []Vec
		for i := range g.Players {
			bodies = append(bodies, &g.Players[i])
		}
		for i := range g.Creatures {
			bodies = append(bodies, &g.Creatures[i].Fighter)
		}
		for _, p := range bodies {
			p.Health = p.MaxHealth
			was = append(was, p.Feet)
		}
		g.Step(in)
		cast = max(cast, len(g.shots))
		bodies = bodies[:len(g.Players)]
		for i := range g.Creatures {
			bodies = append(bodies, &g.Creatures[i].Fighter)
		}
		for i, p := range bodies {
			f := p.Feet
			if p.Flying() {
				flown++
			}
			if p.dodging > 0 {
				dodged++
			}
			if i < len(g.Players) && f.sub(was[i]).length() > 5 {
				jumped++
			}
			if f.X < 1-1e-5 || f.X > 99+1e-5 || f.Y < 1-1e-5 || f.Y > 79+1e-5 || f.Z < -6-1e-5 || f.Z+p.Height > 45+1e-5 {
				t.Fatalf("step %d: player %d is outside the room: %+v", n, i, p)
			}
			// A hair smaller all round, for rounding.
			for j := range g.ground[0].world.Map.Solids {
				s := &g.ground[0].world.Map.Solids[j]
				cx, cy, _, _, away := s.nearest(f.X, f.Y)
				if away < bodyRadius-1e-5 && s.topAt(cx, cy) > f.Z+1e-5 && s.Bottom < f.Z+p.Height-1e-5 {
					t.Fatalf("step %d: player %d is inside solid %d: %+v", n, i, j, p)
				}
			}
			for j, o := range bodies[:i] {
				if math.Hypot(f.X-o.Feet.X, f.Y-o.Feet.Y) < 2*bodyRadius-1e-5 && f.Z < o.Feet.Z+o.Height-1e-5 && o.Feet.Z < f.Z+p.Height-1e-5 {
					t.Fatalf("step %d: players %d and %d overlap:\n%+v\n%+v", n, i, j, p, o)
				}
			}
			highest, lowest, bounced = max(highest, f.Z), min(lowest, f.Z), max(bounced, p.Bounces)
		}
	}
	if flown == 0 || jumped == 0 || dodged == 0 || cast == 0 {
		t.Errorf("not everything was tried: %d steps flown, %d teleports, %d steps dodging, %d spells at once", flown, jumped, dodged, cast)
	}
	if highest < 5 || lowest > -5 || bounced == 0 {
		t.Errorf("the walk didn't cover much: %.1f to %.1f feet, %d bounces", lowest, highest, bounced)
	}
}

// TestTheWayUp walks the ramps to the perch, the stairs to the balcony, and
// steps off the perch.
func TestTheWayUp(t *testing.T) {
	g := game(t, quiet(TestRoom()), 1)
	p := &g.Players[0]
	to := func(x, y float64) {
		t.Helper()
		for range 30 * StepsPerSecond {
			dx, dy := x-p.Feet.X, y-p.Feet.Y
			if math.Hypot(dx, dy) < 0.3 {
				return
			}
			g.Step([]Input{{Forward: 1, Run: true, Look: Turn(math.Round(math.Atan2(dx, dy)/(2*math.Pi)*float64(fullTurn))) - p.Face}})
		}
		t.Fatalf("stuck at %+v on the way to %v, %v", p.Feet, x, y)
	}
	to(4, 37)
	to(4, 60)
	near(t, "balcony", p.Feet.Z, 10, 1e-9)
	to(4, 37)
	near(t, "back down", p.Feet.Z, 0, 1e-9)
	to(30, 15)
	to(36, 4)
	to(80, 4)
	near(t, "landing", p.Feet.Z, 15, 1e-9)
	to(96, 5)
	to(96, 46)
	near(t, "perch", p.Feet.Z, 30, 1e-9)
	to(86, 46)
	for p.Grounded {
		g.Step([]Input{{Forward: 1, Run: true, Look: Degrees(270) - p.Face}})
	}
	for p.Bounces == 0 {
		g.Step([]Input{{}})
	}
	for p.Speed.Z > 0 {
		g.Step([]Input{{}})
	}
	near(t, "bounce from the perch", p.Peak, 15, 1e-3)
}

func TestBadMapsAreRefused(t *testing.T) {
	bad := map[string]Map{
		"empty":     {},
		"no width":  flat(Vec{}, Box(0, 0, 0, 5, 0, 5, grey)),
		"inside in": flat(Vec{}, Solid{Corners: []Point{{0, 20}, {10, 20}, {2, 22}, {0, 30}}, Top: 1}),
		"upside":    flat(Vec{}, Box(10, 10, 20, 20, 5, 1, grey)),
		"no number": flat(Vec{}, Box(10, 10, 20, 20, 0, math.NaN(), grey)),
		"steep":     flat(Vec{}, RampEast(10, 10, 12, 20, 0, 0, 9, grey)),
		"bad start": flat(Vec{}, Box(-5, -5, 5, 5, 0, 5, grey)),
	}
	for name, m := range bad {
		if _, err := NewWorld(m); err == nil {
			t.Errorf("%s: the map was taken", name)
		}
	}
	if _, err := NewGame(Only(flat(Vec{})), 1, 2); err == nil {
		t.Error("two players took one start")
	}
}

func BenchmarkStep(b *testing.B) {
	g := game(b, TestRoom(), 4)
	in := []Input{{Forward: 1, Run: true, Look: 90}, {Side: 1, Look: 50}, {Forward: -1, Jump: true}, {Forward: 1, Duck: true}}
	for b.Loop() {
		g.Step(in)
	}
}

// row is a land of plain rooms in a line, 20 feet long each, without end.
type row struct{ made *[]int }

func (r row) Area(n int) (Map, bool) {
	*r.made = append(*r.made, n)
	x := float64(n) * 20
	return Map{Name: "row", Solids: []Solid{Box(x, -5, x+20, 5, -1, 0, grey)}, Starts: []Start{{At: Vec{x + 10, 0, 0}}},
		Inside: Space{Vec{x + 2, -5, -1}, Vec{x + 20, 5, 9}}}, true
}

func TestAreasComeAndGo(t *testing.T) {
	var made []int
	g, err := NewGame(row{&made}, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	go5 := func(look Turn) {
		for range int(math.Round(96 / sprintSpeed * StepsPerSecond)) { // 96 feet.
			g.Step([]Input{{Forward: 1, Run: true, Look: look - g.Players[0].Face}})
			if n := len(g.Worlds()); n > 3 {
				t.Fatalf("%d areas kept at once", n)
			}
			if !g.Players[0].Grounded {
				t.Fatalf("ran off the edge at %+v", g.Players[0].Feet)
			}
		}
	}
	go5(Degrees(90))
	if g.Reached != 6 || g.Players[0].Area != 5 || g.area(0) != nil || g.area(6) == nil {
		t.Errorf("after 96 feet: reached %d, in %d, made %v", g.Reached, g.Players[0].Area, made)
	}
	go5(Degrees(270)) // Back the way we came: those areas are made again.
	if len(made) > 14 {
		t.Errorf("areas were made more often than they need be: %v", made)
	}
	if g.Reached != 6 || g.Players[0].Area != 0 || g.area(0) == nil {
		t.Errorf("back at the start: reached %d, in %d, made %v", g.Reached, g.Players[0].Area, made)
	}
}
