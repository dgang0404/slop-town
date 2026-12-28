// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"math/rand/v2"
)

// Tour is a view that drifts slowly about near the start of a game that hasn't
// begun, for behind the opening screen. Nothing in the game moves on for it. It
// goes out to one place after another and back, never far, so that it doesn't
// give away the way out. All the numbers are ours.
type Tour struct {
	n     *ways
	r     *rand.Rand
	spots []int32 // Where it can go out to.
	line  []Vec   // The way it's on now, a foot at a time, at eye height.
	along float64
	face  float64 // In degrees.
	time  float64
	eye   Vec
}

const (
	tourSpeed = 5.0 // Feet a second: a stroll.
	tourNear  = 30.0
	tourFar   = 110.0
	tourAhead = 14.0 // It looks at where it will be this many feet on.
	tourTurn  = 40.0 // Degrees a second at most.
)

// NewTour starts from the game's first player.
func NewTour(g *Game, seed int64) *Tour {
	p := &g.Players[0]
	t := &Tour{r: rand.New(rand.NewPCG(uint64(seed), 31)), eye: p.eyeAt(), face: float64(p.Face) * 360 / float64(fullTurn)}
	if w := g.area(p.Area); w != nil && w.ways != nil {
		t.n = w.ways
		for i, d := range t.n.entry.far {
			if away := float64(d) * .4; d != unreached && away > tourNear && away < tourFar && t.n.roomy(int32(i)) {
				t.spots = append(t.spots, int32(i))
			}
		}
	}
	t.plan()
	return t
}

// plan finds a way out to somewhere and back again.
func (t *Tour) plan() {
	t.line, t.along = t.line[:0], 0
	if len(t.spots) == 0 {
		return
	}
	at := t.spots[t.r.IntN(len(t.spots))]
	var back []Vec // From there to the start, by the ways everything has to it.
	for range 1000 {
		back = append(back, t.n.pos(at).add(Vec{0, 0, standEye}))
		to, _ := t.n.entry.next(at)
		if to == at {
			break
		}
		at = to
	}
	var points []Vec
	for i := len(back) - 1; i >= 0; i-- {
		points = append(points, back[i])
	}
	points = append(points, back...)
	var feet []Vec
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		for k := range max(1, int(b.sub(a).length()+.5)) {
			feet = append(feet, a.toward(b, float64(k)/max(1, b.sub(a).length())))
		}
	}
	const smooth = 4 // Corners and steps are rounded off over so many feet each way.
	for i := range feet {
		var sum Vec
		count := 0.0
		for k := max(0, i-smooth); k <= min(len(feet)-1, i+smooth); k++ {
			sum, count = sum.add(feet[k]), count+1
		}
		t.line = append(t.line, sum.scale(1/count))
	}
}

func (t *Tour) place(along float64) Vec {
	along = max(0, min(along, float64(len(t.line)-1)))
	i := int(along)
	if i+1 >= len(t.line) {
		return t.line[len(t.line)-1]
	}
	return t.line[i].toward(t.line[i+1], along-float64(i))
}

// Advance drifts on by so many seconds.
func (t *Tour) Advance(seconds float64) {
	seconds = max(0, min(seconds, .25))
	t.time += seconds
	if len(t.line) < 2 { // Nowhere to go: it looks round.
		t.face += 4 * seconds
		return
	}
	if t.along += tourSpeed * seconds; t.along > float64(len(t.line)-1) {
		t.plan()
	}
	if to := t.place(t.along).sub(t.eye); to.length() > 0 {
		t.eye = t.eye.add(to.scale(min(3*seconds, 1.6*tourSpeed*seconds/to.length())))
	}
	if to := t.place(t.along + tourAhead).sub(t.eye); math.Hypot(to.X, to.Y) > 2 {
		want := math.Remainder(math.Atan2(to.X, to.Y)*180/math.Pi-t.face, 360)
		most := tourTurn * seconds
		t.face += max(-most, min(most, want*1.5*seconds))
	}
}

// Camera is what the drifting view sees.
func (t *Tour) Camera() Camera {
	return Camera{Eye: t.eye, Face: Degrees(math.Mod(t.face+360000, 360))}
}

// Steps is how far on the slops' small movements are. They breathe, but stay.
func (t *Tour) Steps() int64 { return int64(t.time * StepsPerSecond) }
