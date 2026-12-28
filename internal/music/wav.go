// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"math"

	"github.com/dgang0404/slop-town/internal/sound"
)

// Rate is how many samples there are in a second.
const Rate = sound.Rate

// WAV is a piece played once through, as a sound file in memory that any browser
// or loudspeaker library can play from any point in it. The same piece always comes
// out the same.
func (p *Piece) WAV() ([]byte, error) {
	notes, _, long, err := p.Notes()
	if err != nil {
		return nil, err
	}
	mix := make([]float64, int(float64(long)*Tick*Rate)+Rate) // A second for the last notes to die away.
	type key struct{ on, pitch int32 }
	struck := map[key][]float32{}
	for _, n := range notes {
		k := key{n.On, n.Pitch}
		if struck[k] == nil {
			struck[k] = strike(Instrument(n.On), int(n.Pitch))
		}
		at := int(float64(n.At) * Tick * Rate)
		held, lets := int(float64(n.Long)*Tick*Rate), Rate*3/20
		loud := math.Pow(float64(n.Loud)/127, 1.4) * .5
		for i, v := range struck[k] {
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
	return sound.File(mix, .8), nil
}
