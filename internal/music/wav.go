// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"math"
	"slices"

	"github.com/dgang0404/slop-town/internal/sound"
)

// Rate is how many samples there are in a second.
const Rate = sound.Rate

// WAV is a piece played once through, as a sound file in memory that any browser
// or loudspeaker library can play from any point in it. The same piece always comes
// out the same.
func (p *Piece) WAV() ([]byte, error) { return p.Played("", 0, 0) }

// Played is a piece as somebody plays it on an instrument of their own, or on what
// it was written for if none's named, with their slips (playing.go).
func (p *Piece) Played(own string, slips int, seed uint64) ([]byte, error) {
	notes, _, long, err := p.Notes()
	if err != nil {
		return nil, err
	}
	if own == Sung { // singing.go
		return mixed(tune(notes, Hand{Slips: slips, Seed: seed}, 0), []Part{{Name: Sung, On: sungOn(seed)}}, long), nil
	}
	notes = Slips(notes, slips, seed)
	parts := slices.Clone(p.Parts)
	for _, o := range OwnInstruments {
		for i := range parts {
			if o.Name == own {
				parts[i].On = o.On
			}
		}
	}
	return mixed(notes, parts, long), nil
}

// mixed is the notes of a piece, sounded.
func mixed(notes []Note, parts []Part, long int32) []byte {
	mix := make([]float64, int(float64(long)*Tick*Rate)+Rate) // A second for the last notes to die away.
	type key struct {
		on    Instrument
		pitch int32
	}
	const lets = Rate * 3 / 20 // How long a note takes to stop once it's let go.
	longest, struck := map[key]int32{}, map[key][]float32{}
	for _, n := range notes {
		k := key{parts[n.Part].On, n.Pitch}
		longest[k] = max(longest[k], n.Long)
	}
	for k, most := range longest {
		struck[k] = strike(k.on, int(k.pitch), float64(most)*Tick+float64(lets)/Rate)
	}
	for _, n := range notes {
		at := int(float64(n.At) * Tick * Rate)
		held := int(float64(n.Long) * Tick * Rate)
		loud := math.Pow(float64(n.Loud)/127, 1.4) * .5
		for i, v := range struck[key{parts[n.Part].On, n.Pitch}] {
			if i >= held+lets || at+i >= len(mix) {
				break
			}
			fade := loud
			if i > held { // Let go of.
				fade *= 1 - float64(i-held)/float64(lets)
			}
			mix[at+i] += float64(v) * fade
		}
	}
	return sound.File(mix, .8)
}
