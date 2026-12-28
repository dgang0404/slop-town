// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"math"
	"math/rand/v2"
	"testing"
)

// Every era's house keeps to its plot, has its eyes, and can be got into.
// TestEveryAreaCanBeWalked goes round the insides.
func TestHousesKeepToTheirPlots(t *testing.T) {
	for i := range Eras {
		e := &Eras[i]
		for seed := range uint64(40) {
			const half = 12
			h := House(e, half, 0, looks[City], rand.New(rand.NewPCG(seed, 1)))
			if len(h.Eyes) < 2 || len(h.Trim) == 0 {
				t.Fatalf("%s: %d eyes and %d pieces of trim", e.Name, len(h.Eyes), len(h.Trim))
			}
			for _, s := range h.Solids {
				in := false // In the doorway, from the ground to its top.
				for _, p := range s.Corners {
					if max(math.Abs(p.X), math.Abs(p.Y)) > half+2 {
						t.Fatalf("%s: seed %d: a wall at %v is off its plot", e.Name, seed, p)
					}
					in = in || p.X > 0 && math.Abs(p.Y) < doorWide/2-.1 && s.Bottom < doorTall-.1
				}
				if in && s.Colour == e.Wall {
					t.Errorf("%s: seed %d: %v is in the doorway", e.Name, seed, s)
				}
			}
		}
	}
}

// No two houses side by side are of the same era, and a city mixes several.
func TestNeighboursAreFromOtherEras(t *testing.T) {
	houses, alike := 0, 0
	for seed := range int64(60) {
		u := NewUnderslop(seed)
		p := u.planOf(0)
		if !p.city {
			continue
		}
		b := build(p, true, u.chance(0, 1))
		seen := map[int]bool{}
		for i, h := range b.built {
			houses++
			seen[h.era] = true
			for _, o := range b.built[:i] {
				if h.era == o.era && math.Hypot(h.x-o.x, h.y-o.y) < 1.5*square {
					alike++
				}
			}
		}
		if len(b.built) >= 6 && len(seen) < 4 {
			t.Errorf("seed %d: %d houses from only %d eras", seed, len(b.built), len(seen))
		}
	}
	t.Logf("%d houses, %d pairs alike side by side", houses, alike)
	if alike*50 > houses {
		t.Error("too many alike")
	}
}
