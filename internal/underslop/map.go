// SPDX-License-Identifier: GPL-3.0-or-later

// Package underslop is the engine for first-person play
// (docs/plans/arcade-underslop.md). It walks one to four players round a map
// in fixed steps and draws what each of them sees in flat colour. It
// knows nothing of the town, the page or saves: the map is handed to it, and
// so is every step's input.
//
// Distances are in feet, x runs east, y runs north and z runs up.
package underslop

import (
	"errors"
	"fmt"
	"math"
)

// Point is a place seen from straight above.
type Point struct{ X, Y float64 }

// Vec is a place or a direction in the room.
type Vec struct{ X, Y, Z float64 }

func (a Vec) add(b Vec) Vec               { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec) sub(b Vec) Vec               { return Vec{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec) scale(s float64) Vec         { return Vec{a.X * s, a.Y * s, a.Z * s} }
func (a Vec) dot(b Vec) float64           { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec) length() float64             { return math.Sqrt(a.dot(a)) }
func (a Vec) toward(b Vec, t float64) Vec { return a.add(b.sub(a).scale(t)) }

// Colour is the colour of a solid.
type Colour struct{ R, G, B uint8 }

// Solid is one solid piece of a map: a flat shape with corners, seen from
// above, standing from Bottom up to Top. Everything is made of these: floors,
// walls at any angle, pillars, stairs, low cover, a street, or a roof. The top
// may slope, which makes a ramp.
type Solid struct {
	// Corners go round the shape either way. The shape must bulge outward
	// at every corner; make an L from two solids.
	Corners []Point
	Bottom  float64
	// Top is the height at the first corner. SlopeX and SlopeY are how much
	// it rises for each foot east and north.
	Top            float64
	SlopeX, SlopeY float64
	Colour         Colour
}

func (s *Solid) topAt(x, y float64) float64 {
	return s.Top + (x-s.Corners[0].X)*s.SlopeX + (y-s.Corners[0].Y)*s.SlopeY
}

func (s *Solid) sloped() bool { return s.SlopeX != 0 || s.SlopeY != 0 }

// Mark is a line painted on a floor or wall. It blocks nothing.
type Mark struct {
	From, To Vec
	Colour   Colour
}

// Eye is a dim glowing window that looks like a narrowed eye. Now and then it
// opens and turns to whoever is near.
type Eye struct {
	At         Vec  // Its middle.
	Face       Turn // The way it looks out.
	Wide, High float64
	// Slant is how much higher its right end is than its left for each foot, as
	// it's seen from in front.
	Slant  float64
	Colour Colour
}

// Start is where a player begins, standing, and which way they face.
type Start struct {
	At   Vec
	Face Turn
}

// Lair is where a group of slops waits. With no names given, who's there is up
// to chance.
type Lair struct {
	Start
	Slops []string
}

// Map is a whole place to walk round. The engine doesn't mind who made it.
type Map struct {
	Name   string
	Solids []Solid
	Marks  []Mark
	Starts []Start
	// Trim is what's seen and never felt, and Eyes are what watches.
	Trim []Fill
	Eyes []Eye
	// Lairs are where groups of slops wait. The engine finds places for more of
	// them if there's room, unless the map is to have none at all.
	Lairs    []Lair
	Slopless bool
	// Leans is the magic most of its slops have, if any.
	Leans Magic
	// Air is the colour that far things fade towards. None is a dark green.
	Air Colour
	// Inside is the space that counts as being in this area, when it's one of
	// several. A passage that leads to it is best left out.
	Inside Space
}

// Box is a solid with square corners, from one corner to the opposite one.
func Box(x0, y0, x1, y1, bottom, top float64, c Colour) Solid {
	return Solid{Corners: []Point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, Bottom: bottom, Top: top, Colour: c}
}

// RampEast is a box whose top runs from one height at its west side to
// another at its east side.
func RampEast(x0, y0, x1, y1, bottom, west, east float64, c Colour) Solid {
	s := Box(x0, y0, x1, y1, bottom, west, c)
	s.SlopeX = (east - west) / (x1 - x0)
	return s
}

// RampNorth is a box whose top runs from one height at its south side to
// another at its north side.
func RampNorth(x0, y0, x1, y1, bottom, south, north float64, c Colour) Solid {
	s := Box(x0, y0, x1, y1, bottom, south, c)
	s.SlopeY = (north - south) / (y1 - y0)
	return s
}

// Pillar is an upright post with the given number of sides.
func Pillar(x, y, radius float64, sides int, bottom, top float64, c Colour) Solid {
	s := Solid{Bottom: bottom, Top: top, Colour: c}
	for i := range sides {
		a := 2 * math.Pi * (float64(i) + 0.5) / float64(sides)
		s.Corners = append(s.Corners, Point{x + radius*math.Cos(a), y + radius*math.Sin(a)})
	}
	return s
}

// Wall is an upright slab of the given thickness along a line, at any angle.
func Wall(from, to Point, thick, bottom, top float64, c Colour) Solid {
	dx, dy := to.X-from.X, to.Y-from.Y
	l := math.Hypot(dx, dy)
	nx, ny := -dy/l*thick/2, dx/l*thick/2
	return Solid{Corners: []Point{
		{from.X - nx, from.Y - ny}, {to.X - nx, to.Y - ny}, {to.X + nx, to.Y + ny}, {from.X + nx, from.Y + ny},
	}, Bottom: bottom, Top: top, Colour: c}
}

const (
	// maxCorners keeps the drawing's working space fixed. Ours, not the plan's.
	maxCorners = 16
	// maxSlope is the steepest ramp a map may hold, one foot up for each foot
	// along. Walking up and down ramps is only sure to work up to here. Ours,
	// not the plan's.
	maxSlope = 1.0
	// maxReach keeps a map's numbers small enough to stay exact. Ours, not the
	// plan's; it is about 1,900 miles each way.
	maxReach = 10_000_000.0
)

func finite(vs ...float64) bool {
	for _, v := range vs {
		if !(math.Abs(v) <= maxReach) {
			return false
		}
	}
	return true
}

// tidy checks a solid from outside and returns a copy whose corners go
// anticlockwise.
func (s Solid) tidy() (Solid, error) {
	n := len(s.Corners)
	if n < 3 || n > maxCorners {
		return s, fmt.Errorf("it has %d corners, not 3 to %d", n, maxCorners)
	}
	if !finite(s.Bottom, s.Top, s.SlopeX, s.SlopeY) {
		return s, errors.New("a height is out of range")
	}
	if math.Hypot(s.SlopeX, s.SlopeY) > maxSlope+1e-9 {
		return s, errors.New("its top is too steep")
	}
	area := 0.0
	for i, p := range s.Corners {
		if !finite(p.X, p.Y) {
			return s, errors.New("a corner is out of range")
		}
		q := s.Corners[(i+1)%n]
		area += p.X*q.Y - q.X*p.Y
	}
	c := make([]Point, n)
	copy(c, s.Corners)
	if area < 0 { // Turn it round, keeping the first corner first.
		for i := 1; i < n; i++ {
			c[i] = s.Corners[n-i]
		}
	}
	if math.Abs(area) < 1e-6 {
		return s, errors.New("it has no width")
	}
	s.Corners = c
	for i, p := range c {
		q, r := c[(i+1)%n], c[(i+2)%n]
		if math.Hypot(q.X-p.X, q.Y-p.Y) < 1e-6 {
			return s, errors.New("two corners are in the same place")
		}
		if (q.X-p.X)*(r.Y-q.Y)-(q.Y-p.Y)*(r.X-q.X) < -1e-9 {
			return s, errors.New("it bends inward")
		}
		if s.topAt(p.X, p.Y) < s.Bottom-1e-9 {
			return s, errors.New("its top is below its bottom")
		}
	}
	return s, nil
}
