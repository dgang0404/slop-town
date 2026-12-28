// SPDX-License-Identifier: GPL-3.0-or-later

// Package maps makes places for the first-person engine to walk round. It uses
// the engine only as anyone outside it would: it hands over solids, lines and
// starting places, and nothing else.
package maps

import (
	"math/rand/v2"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// Kind is the kind of slop an area belongs to. It shows only in the area's
// shapes and its colours.
type Kind int

// The six kinds of area (docs/plans/mods.md, "Different vibes for different
// areas").
const (
	Hot       Kind = iota // Fire: vents and cinders.
	Flooded               // Water: tunnels with sunken channels.
	Frozen                // Ice: caverns of shards.
	Crackling             // Electric: old workings.
	Foggy                 // Gas: deep sumps.
	City                  // Slop: a slop city.
	kinds
)

var kindNames = [kinds]string{"hot vents", "flooded tunnels", "frozen caverns", "crackling workings", "foggy sumps", "slop city"}

// leans is the magic most slops have in each kind of area.
var leans = [kinds]underslop.Magic{underslop.Fire, underslop.Water, underslop.Ice, underslop.Electric, underslop.Gas, underslop.Slop}

func (k Kind) String() string { return kindNames[k] }

// look is an area's colours: strong, but none as bright as a slop, so that slops
// stand out. Air is what far things fade into. What leads up is gold everywhere.
type look struct {
	wall, floor, line, rise, post, cover, ledge, air underslop.Colour
}

var looks = [kinds]look{
	Hot: {wall: c(0xb8, 0x43, 0x2a), floor: c(0x54, 0x30, 0x2e), line: c(0xc4, 0x54, 0x1c), rise: c(0xd8, 0x9a, 0x3a),
		post: c(0x8a, 0x2c, 0x3c), cover: c(0xd0, 0x7a, 0x3c), ledge: c(0xc4, 0x58, 0x3f), air: c(0x2a, 0x0f, 0x0e)},
	Flooded: {wall: c(0x2c, 0x66, 0xb4), floor: c(0x1c, 0x56, 0x76), line: c(0x2f, 0x88, 0xa8), rise: c(0xd8, 0xa8, 0x48),
		post: c(0x28, 0x4f, 0x9c), cover: c(0x3a, 0x9c, 0xa4), ledge: c(0x2a, 0x8c, 0xc0), air: c(0x08, 0x18, 0x2c)},
	Frozen: {wall: c(0x5a, 0x82, 0xac), floor: c(0x70, 0x98, 0xb0), line: c(0xa0, 0xc8, 0xdc), rise: c(0xd8, 0xb0, 0x58),
		post: c(0x3c, 0x6a, 0x9c), cover: c(0x7a, 0x8c, 0xc4), ledge: c(0x4a, 0xa8, 0xb0), air: c(0x14, 0x26, 0x34)},
	Crackling: {wall: c(0xa0, 0x8a, 0x24), floor: c(0x4c, 0x46, 0x36), line: c(0xa8, 0x92, 0x2c), rise: c(0xd4, 0x7c, 0x30),
		post: c(0xa8, 0x70, 0x2c), cover: c(0x7c, 0x88, 0x40), ledge: c(0x90, 0xa4, 0x30), air: c(0x22, 0x1d, 0x08)},
	Foggy: {wall: c(0x3a, 0x88, 0x48), floor: c(0x4a, 0x5c, 0x2e), line: c(0x34, 0x44, 0x1f), rise: c(0xd0, 0xb0, 0x48),
		post: c(0x2c, 0x74, 0x64), cover: c(0x78, 0x98, 0x3c), ledge: c(0x2e, 0x9c, 0x78), air: c(0x0a, 0x22, 0x14)},
	City: {wall: c(0x88, 0x50, 0xac), floor: c(0x3c, 0x3a, 0x68), line: c(0x2b, 0x29, 0x50), rise: c(0xd8, 0xa8, 0x50),
		post: c(0xb0, 0x4a, 0x90), cover: c(0x64, 0x60, 0xb8), ledge: c(0x3e, 0x88, 0xac), air: c(0x1c, 0x0e, 0x28)},
}

func c(r, g, b uint8) underslop.Colour { return underslop.Colour{R: r, G: g, B: b} }

// Everything is laid out on squares of 40 feet. A lane 12 feet wide runs
// through the middle of every square each way and is never shut, so wherever
// two squares join you can walk from one to the other. What stands in the way
// goes in the blocks between the lanes. That's how every map can be walked
// from end to end. The sizes are ours: the plan asks for wide halls, big rooms
// often, height for flyers and several storeys, and gives no measurements.
const (
	square   = 40.0
	lane     = 12.0
	block    = (square - lane) / 2 // From a wall to the lane.
	doorHigh = 10.0
	storey   = 24.0 // From one cave floor to the next.
	slab     = 2.0  // How thick the floor between them is.
	deep     = 10.0 // How far the solid ground goes below the lowest floor.
	pitDeep  = 6.0
	passage  = 48.0 // How long the way from one area to the next is.
	passWide = 16.0
)

// side is one of the four ways out of a square.
type side int

const (
	east side = iota
	north
	west
	south
)

func (s side) step() (dx, dy int) {
	return [4]int{1, 0, -1, 0}[s], [4]int{0, 1, 0, -1}[s]
}

func (s side) opposite() side { return (s + 2) % 4 }

// plan is what's settled about an area before its insides: enough to know
// where the next one goes.
type plan struct {
	kind      Kind
	city      bool
	wide, far int // In squares, east and north.
	storeys   int
	at        underslop.Vec // The south-west corner, on the top floor.
	// The way in is always the south-west square, on the top floor: from the
	// west if the last area went on eastward, or from the south.
	in      side
	drop    float64 // How far down the passage to here goes.
	out     side    // East or north, on the lowest floor.
	outAt   int     // Which square along that side.
	inLevel float64
	exitAt  underslop.Vec // The middle of the way out, at its floor.
}

// Underslop is the Underslop for a seed: a chain of areas with no last one,
// each made when it's asked for. The same seed always gives the same one.
type Underslop struct {
	seed  uint64
	plans []plan
}

// NewUnderslop makes the Underslop for a seed.
func NewUnderslop(seed int64) *Underslop { return &Underslop{seed: uint64(seed)} }

// chance is the numbers drawn for one area, always the same for it.
func (u *Underslop) chance(n int, salt uint64) *rand.Rand {
	return rand.New(rand.NewPCG(u.seed, uint64(n)<<8|salt))
}

// planOf works out an area's plan. Each goes east or north of the last, never
// back, so no two areas ever share the same ground.
func (u *Underslop) planOf(n int) plan {
	for len(u.plans) <= n {
		i := len(u.plans)
		r := u.chance(i, 0)
		var p plan
		p.in = west
		for {
			p.kind = Kind(r.IntN(int(kinds)))
			if i == 0 || p.kind != u.plans[i-1].kind {
				break
			}
		}
		p.city = p.kind == City
		p.storeys = 1
		caves := map[Kind]int{Hot: 5, Flooded: 2, Frozen: 9, Crackling: 1, Foggy: 6}[p.kind] // In 10.
		switch {
		case p.city:
			p.wide, p.far = 4+r.IntN(3), 4+r.IntN(3)
		case r.IntN(10) < caves:
			p.wide, p.far, p.storeys = 3+r.IntN(2), 3+r.IntN(2), 2+r.IntN(2)
		default:
			p.wide, p.far = 4+r.IntN(3), 4+r.IntN(3)
		}
		if i > 0 {
			last := u.plans[i-1]
			p.in = last.out.opposite()
			p.drop = float64(r.IntN(6)) * 4
			corner := last.exitAt
			if p.in == west {
				corner.X += passage
				corner.Y -= square / 2
			} else {
				corner.Y += passage
				corner.X -= square / 2
			}
			corner.Z -= p.drop
			p.at = corner
		}
		p.out = side(r.IntN(2))
		along := p.far
		if p.out == north {
			along = p.wide
		}
		p.outAt = r.IntN(along)
		if along > 2 {
			p.outAt = 1 + r.IntN(along-1)
		}
		floor := p.at.Z - float64(p.storeys-1)*storey
		if p.out == east {
			p.exitAt = underslop.Vec{X: p.at.X + float64(p.wide)*square, Y: p.at.Y + (float64(p.outAt)+.5)*square, Z: floor}
		} else {
			p.exitAt = underslop.Vec{X: p.at.X + (float64(p.outAt)+.5)*square, Y: p.at.Y + float64(p.far)*square, Z: floor}
		}
		u.plans = append(u.plans, p)
	}
	return u.plans[n]
}

// Area makes one area, with the passage that leads to it.
func (u *Underslop) Area(n int) (underslop.Map, bool) {
	if n < 0 {
		return underslop.Map{}, false
	}
	p := u.planOf(n)
	b := build(p, n == 0, u.chance(n, 1))
	return b.m, true
}
