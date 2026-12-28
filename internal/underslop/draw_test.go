// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"image"
	"image/png"
	"math/rand/v2"
	"os"
	"testing"
)

func lit(f *Frame, x, y int) bool {
	d := f.Dots[(y*f.Width+x)*4:]
	return d[0] != ground.R || d[1] != ground.G || d[2] != ground.B
}

func TestSolidsHideWhatIsBehind(t *testing.T) {
	look := func(more ...Solid) int {
		f := NewFrame(320, 200)
		new(Renderer).Draw([]*World{world(t, flat(Vec{Y: -50}, more...))}, Scene{}, Camera{Eye: Vec{0, 0, 5}}, f)
		n := 0
		for y := range f.Height {
			for x := range f.Width {
				if lit(f, x, y) {
					n++
				}
			}
		}
		return n
	}
	screen, behind := Box(-10, 10, 10, 11, 0, 8, grey), Box(-3, 20, 3, 24, 0, 6, grey)
	alone := look(screen)
	if with := look(screen, behind); with != alone {
		t.Errorf("a box behind a wall shows: %d dots, %d without it", with, alone)
	}
	if over := look(screen, Box(-3, 20, 3, 24, 0, 15, grey)); over <= alone {
		t.Error("a tower taller than the wall doesn't show")
	}
	// A wall in two pieces looks like a wall in one.
	if halves := look(Box(-10, 10, 0, 11, 0, 8, grey), Box(0, 10, 10, 11, 0, 8, grey)); halves != alone {
		t.Errorf("the join between two pieces shows: %d dots, %d for one piece", halves, alone)
	}
}

// Hard up against a bare wall there's still something to see, whatever the
// height and the way they look at it.
func TestABareWallShows(t *testing.T) {
	w := []*World{world(t, flat(Vec{Y: -50}, Box(-60, 10, 60, 11, 0, 40, grey)))}
	f, pen := NewFrame(320, 200), new(Renderer)
	for _, away := range []float64{1, 2, 5, 12, 40} {
		for _, along := range []float64{0, .5, 3.3} {
			for _, up := range []float64{3.4, 5.5, 20.5} {
				pen.Draw(w, Scene{}, Camera{Eye: Vec{along, 10 - away, up}}, f)
				n := 0
				for i := 0; i < len(f.Dots); i += 4 {
					if d := f.Dots[i:]; d[0] != ground.R || d[1] != ground.G || d[2] != ground.B {
						n++
					}
				}
				if n < 150 {
					t.Errorf("%.0f feet off, at %.1f and %.1f up, only %d dots are lit", away, along, up, n)
				}
			}
		}
	}
}

func TestDroppingHiddenThingsChangesNothing(t *testing.T) {
	for name, m := range map[string]Map{"room": TestRoom(), "blocks": town(8)} {
		w := []*World{world(t, m)}
		r := rand.New(rand.NewPCG(5, 5))
		quick, slow := NewFrame(480, 270), NewFrame(480, 270)
		for n := range 60 {
			cam := Camera{Eye: Vec{2 + 90*r.Float64(), 9 + 20*r.Float64(), 1 + 38*r.Float64()}, Face: Turn(r.IntN(65536)), Tilt: Turn(r.IntN(8000) - 4000)}
			new(Renderer).Draw(w, Scene{}, cam, quick)
			(&Renderer{keepHidden: true}).Draw(w, Scene{}, cam, slow)
			differ := 0
			for i := range quick.Dots {
				if d := int(quick.Dots[i]) - int(slow.Dots[i]); d > 8 || d < -8 {
					differ++
				}
			}
			if differ > 0 {
				t.Errorf("%s, picture %d: %d dots differ from %+v", name, n, differ, cam)
			}
		}
	}
}

func TestEveryPillarKeepsItsCorners(t *testing.T) {
	for sides := 3; sides <= maxCorners; sides++ {
		w := world(t, Map{Solids: []Solid{Pillar(0, 0, 2, sides, 0, 9, grey)}})
		if got := len(w.shapes[0].edges); got != sides*3 {
			t.Errorf("a pillar with %d sides has %d edges, not %d", sides, got, sides*3)
		}
	}
}

// town is a made-up spread of blocks, to time the drawing on something big.
func town(side int) Map {
	n := float64(side) * 40
	m := Map{Name: "blocks", Solids: []Solid{Box(-40, -40, n, n, -1, 0, grey)}, Starts: []Start{{}}}
	r := rand.New(rand.NewPCG(1, 1))
	for i := range side {
		for j := range side {
			x, y := float64(i)*40+8, float64(j)*40+8
			m.Solids = append(m.Solids, Box(x, y, x+24, y+24, 0, 10+20*r.Float64(), grey),
				Box(x+10, y-1, x+14, y, 0, 7, grey), Box(x+3, y-.5, x+7, y, 3, 6, grey), Box(x+17, y-.5, x+21, y, 3, 6, grey))
		}
	}
	return m
}

func benchmarkDraw(b *testing.B, m Map, eye Vec, width, height int) {
	w := world(b, m)
	f, r := NewFrame(width, height), new(Renderer)
	n := 0
	for b.Loop() {
		n++
		r.Draw([]*World{w}, Scene{}, Camera{Eye: eye, Face: Turn(n) * 257}, f)
	}
}

func BenchmarkRoom720(b *testing.B)  { benchmarkDraw(b, TestRoom(), Vec{30, 38, 5.5}, 1280, 720) }
func BenchmarkRoom1080(b *testing.B) { benchmarkDraw(b, TestRoom(), Vec{30, 38, 5.5}, 1920, 1080) }
func BenchmarkPerch1080(b *testing.B) {
	benchmarkDraw(b, TestRoom(), Vec{90, 46, 35.5}, 1920, 1080)
}
func BenchmarkTown1080(b *testing.B) { benchmarkDraw(b, town(50), Vec{1000, 1000, 5.5}, 1920, 1080) }
func BenchmarkTownRoof1080(b *testing.B) {
	benchmarkDraw(b, town(50), Vec{1000, 1000, 40}, 1920, 1080)
}

// TestPictures writes a few pictures to look at, when asked for a folder.
func TestPictures(t *testing.T) {
	dir := os.Getenv("UNDERSLOP_PICTURES")
	if dir == "" {
		t.Skip("set UNDERSLOP_PICTURES to a folder to write them")
	}
	w := world(t, TestRoom())
	for name, c := range map[string]Camera{
		"start": {Eye: Vec{30, 38, 5.5}, Face: Degrees(80), Tilt: 0}, "perch": {Eye: Vec{90, 46, 35.5}, Face: Degrees(262), Tilt: Degrees(-20)},
		"corner": {Eye: Vec{30, 24, 5.5}, Face: Degrees(240), Tilt: 0}, "pillars": {Eye: Vec{36, 60, 5.5}, Face: Degrees(80), Tilt: Degrees(5)},
		"stairs": {Eye: Vec{20, 40, 5.5}, Face: Degrees(310), Tilt: Degrees(5)},
	} {
		f := NewFrame(1280, 720)
		new(Renderer).Draw([]*World{w}, Scene{Solids: Figure(Vec{44, 47, 0}, standHeight, playerColours[1])}, c, f)
		out, err := os.Create(dir + "/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(out, &image.NRGBA{Pix: f.Dots, Stride: f.Width * 4, Rect: image.Rect(0, 0, f.Width, f.Height)}); err != nil {
			t.Fatal(err)
		}
		out.Close()
	}
}
