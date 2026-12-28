// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"math/rand/v2"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// Street is a small made-up street under an open sky, with houses either side
// to walk into. It's nothing to do with the Underslop: it stands in for a
// town's own streets, which will be handed to the engine the same way.
func Street() underslop.Map {
	l := look{wall: c(0xb0, 0x8c, 0x60), floor: c(0x54, 0x5c, 0x60), line: c(0xc8, 0xc0, 0xa0), rise: c(0xd8, 0xa0, 0x40),
		post: c(0x48, 0x88, 0x50), cover: c(0x78, 0x54, 0x38), ledge: c(0xa8, 0x50, 0x44), air: c(0x38, 0x54, 0x80)}
	b := &builder{look: l, r: rand.New(rand.NewPCG(1, 1))}
	b.m.Name, b.m.Air = "a made-up street", l.air

	// The ground, with cliffs round it too high to bounce over.
	b.box(rect{0, 0, 240, 116}, -2, 0, l.floor)
	b.box(rect{-2, -2, 242, 0}, -2, 60, l.wall)
	b.box(rect{-2, 116, 242, 118}, -2, 60, l.wall)
	b.box(rect{-2, 0, 0, 116}, -2, 60, l.wall)
	b.box(rect{240, 0, 242, 116}, -2, 60, l.wall)

	// Pavements half a foot high, broken by a side street, and the houses.
	for _, r := range []rect{{0, 38, 110, 46}, {130, 38, 240, 46}, {0, 70, 110, 78}, {130, 70, 240, 78}} {
		b.box(r, 0, .5, l.floor)
	}
	for i, x := range []float64{20, 52, 84, 156, 188, 220} {
		b.house(rect{x - 12, 14, x + 12, 38}, 0, int(north), 1+i%3, houseStyle(i%int(houseStyles)))
		b.house(rect{x - 12, 78, x + 12, 102}, 0, int(south), 1+(i+1)%3, houseStyle((i+1)%int(houseStyles)))
	}
	for x := 8.0; x < 240; x += 32 { // Trees and lamp posts.
		if x > 108 && x < 132 {
			continue
		}
		b.add(underslop.Pillar(x, 44, .4, 6, .5, 10, l.cover), underslop.Pillar(x, 72, .5, 6, .5, 8, l.post), underslop.Pillar(x, 72, 3, 7, 8, 15, l.post))
	}
	for x := 4.0; x < 240; x += 12 { // The line down the road.
		b.mark(x, 58, x+6, 58, 0, l.line)
	}
	for _, x := range []float64{110, 130} {
		b.mark(x, 0, x, 116, 0, l.line)
	}
	for i := range underslop.MaxPlayers {
		b.m.Starts = append(b.m.Starts, underslop.Start{At: underslop.Vec{X: 6 + 3*float64(i), Y: 58}, Face: underslop.Degrees(90)})
	}
	b.m.Lairs = []underslop.Lair{{Start: underslop.Start{At: underslop.Vec{X: 210, Y: 58}, Face: underslop.Degrees(270)}}}
	return b.m
}
