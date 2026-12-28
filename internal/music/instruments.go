// SPDX-License-Identifier: GPL-3.0-or-later
package music

import "math"

// Instrument is one of the four things the music is played on.
type Instrument int

const (
	Keys  Instrument = iota // Struck, like a piano.
	Pluck                   // A plucked string.
	Bow                     // Strings.
	Horn                    // Something blown, and dark.
	instruments
)

// Instruments is how many there are.
const Instruments = int(instruments)

// noteLong is how long a note can last, in seconds. Hardly any are longer.
const noteLong = 1.8

// strike is one note of an instrument, by its number: 60 is middle C and 12 more is
// twice as high.
func strike(on Instrument, number int) []float32 {
	hz := 440 * math.Pow(2, float64(number-69)/12)
	mix := make([]float64, int(noteLong*Rate))
	partials := []struct{ fades, attack, bright float64 }{Keys: {2.2, .003, 1.5}, Pluck: {5, .002, 1.15}, Bow: {.5, .045, 1.25}, Horn: {.7, .05, 1.9}}[on]
	for k := 1; k <= 12 && hz*float64(k) < Rate*.42; k++ {
		n := float64(k)
		loud := math.Pow(n, -partials.bright)
		if on == Keys && k == 7 {
			continue
		}
		stretch := 1.0
		if on == Keys || on == Pluck { // Strings that are let ring go a little sharp higher up.
			stretch = math.Sqrt(1 + .0003*n*n)
		}
		// High notes and high parts of a note die away sooner.
		fades := partials.fades * (.6 + hz/900) * (.7 + .3*n)
		// Each part goes round by a fixed turn a sample, which is far quicker than
		// working out every sine, and a page makes these while it's drawing.
		sin, cos := 0.0, 1.0
		ds, dc := math.Sincos(2 * math.Pi * hz * n * stretch / Rate)
		left, fade := loud, math.Exp(-fades/Rate)
		shut, opens := 1.0, math.Exp(-18/n/Rate)
		for i := range mix {
			sin, cos = sin*dc+cos*ds, cos*dc-sin*ds
			swell := min(1, float64(i)/Rate/partials.attack)
			if on == Horn { // It opens up as it's blown.
				swell *= 1 - shut
				shut *= opens
			}
			mix[i] += sin * left * swell
			left *= fade
		}
	}
	if on == Bow { // A slight waver, once it has started.
		for i := range mix {
			t := float64(i) / Rate
			mix[i] *= 1 + .12*math.Sin(2*math.Pi*5.5*t)*min(1, t*4)
		}
	}
	return levelled(mix, .5)
}

// levelled brings a sound to its loudness, with no click at either end.
func levelled(mix []float64, peak float64) []float32 {
	most := 0.0
	for _, v := range mix {
		most = max(most, math.Abs(v))
	}
	out := make([]float32, len(mix))
	if most == 0 {
		return out
	}
	const soft = Rate / 500
	for i, v := range mix {
		edge := min(1, float64(i)/soft, float64(len(mix)-1-i)/soft)
		out[i] = float32(v / most * peak * edge)
	}
	return out
}
