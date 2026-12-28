// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Faint lines on every wall, so that it's plain a wall is there and how close
// it is (the owner, 27 December 2026). They're finer near the eye, so that even
// with a nose against the wall there's something to see, and there are none far
// off, where the wall's edges are enough. The sizes are ours.
var gridSizes = [...]struct{ gap, reach float64 }{{1, 3}, {2, 8}, {4, 24}, {8, 60}}

const gridBright = 0.3 // Next to the wall's own edges.

// grid draws the lines on the sides of a solid that face the eye.
func (r *Renderer) grid(t *standing, solids, own int) {
	farthest := gridSizes[len(gridSizes)-1].reach
	if t.close > farthest {
		return
	}
	for i := range t.low {
		off := t.over[i]
		if off <= 0 || off >= farthest {
			continue
		}
		// Places on the wall are so far along it and so high. Along is counted from
		// the middle of the world, so the lines of neighbours meet.
		a, b := t.low[i], t.low[(i+1)%len(t.low)]
		highA, highB := t.high[i].Z, t.high[(i+1)%len(t.low)].Z
		way := b.sub(a)
		way = way.scale(1 / way.length())
		if way.X < -1e-9 || way.X < 1e-9 && way.Y < 0 {
			a, b, highA, highB, way = b, a, highB, highA, way.scale(-1)
		}
		from, to, eye := way.dot(a), way.dot(b), way.dot(r.eye)
		at := func(along, z float64) Vec {
			v := a.add(way.scale(along - from))
			v.Z = z
			return v
		}
		slope := (highB - highA) / (to - from)
		for n, size := range gridSizes {
			if off >= size.reach {
				continue
			}
			c := t.colour.dimmed(gridBright * min(1, 2*(1-off/size.reach)))
			x0, x1 := max(from, eye-size.reach), min(to, eye+size.reach)
			z0, z1 := max(a.Z, r.eye.Z-size.reach), min(max(highA, highB), r.eye.Z+size.reach)
			if x0 >= x1 || z0 >= z1 {
				continue
			}
			// The lines a wider gap already draws are left to it.
			step, first := size.gap, 0.0
			if n < len(gridSizes)-1 {
				step, first = 2*size.gap, size.gap
			}
			for x := math.Ceil((x0-first)/step)*step + first; x < x1; x += step {
				if top := min(z1, highA+slope*(x-from)); x > from-.01 && x < to-.01 && top > z0 {
					r.line(at(x, z0), at(x, top), c, solids, own)
				}
			}
			for z := math.Ceil((z0-first)/step)*step + first; z < z1; z += step {
				if z < a.Z+.01 {
					continue
				}
				l, h := x0, x1 // Only as far as the top is above it.
				if slope > 0 {
					l = max(l, from+(z-highA)/slope)
				} else if slope < 0 {
					h = min(h, from+(z-highA)/slope)
				} else if z > highA-.01 {
					continue
				}
				if l < h {
					r.line(at(l, z), at(h, z), c, solids, own)
				}
			}
		}
	}
}

// dimmed is a colour part of the way from the background.
func (c Colour) dimmed(k float64) Colour {
	mix := func(from, to uint8) uint8 { return uint8(float64(from) + (float64(to)-float64(from))*k) }
	return Colour{mix(ground.R, c.R), mix(ground.G, c.G), mix(ground.B, c.B)}
}
