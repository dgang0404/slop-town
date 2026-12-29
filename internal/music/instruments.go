// SPDX-License-Identifier: GPL-3.0-or-later
package music

import "math"

// Instrument is something the music is played on.
type Instrument int

const (
	Keys        Instrument = iota // Struck, like a piano.
	Pluck                         // A plucked string.
	Bow                           // Strings.
	Horn                          // Something blown, and dark.
	Harpsichord                   // Keys that pluck.
	Organ
	Pipe // A flute or a recorder.
	Reed // A clarinet or an oboe.
	Brass
	Voice // Sung, with no words.
	Box   // A music box.
	Hum   // Sung with the mouth shut.
	instruments
)

// Instruments is how many there are.
const Instruments = int(instruments)

// timbre is what makes an instrument sound like itself: how soon a note fades and
// starts, how quickly its higher parts fall off, whether it rings on as a struck or
// plucked thing does, and how much it wavers.
type timbre struct {
	fades, attack, bright float64
	rings                 bool
	wavers                float64
}

var timbres = [instruments]timbre{
	Keys:        {2.2, .003, 1.5, true, 0},
	Pluck:       {5, .002, 1.15, true, 0},
	Bow:         {.5, .045, 1.25, false, .12},
	Horn:        {.7, .05, 1.9, false, 0},
	Harpsichord: {3.5, .002, .85, true, 0},
	Organ:       {.02, .03, 1, false, 0},
	Pipe:        {.25, .05, 2.6, false, .06},
	Reed:        {.25, .03, 1.2, false, .03},
	Brass:       {.4, .035, 1.15, false, .02},
	Voice:       {.2, .08, .9, false, .1},
	Box:         {2.6, .001, 1.2, true, 0},
	Hum:         {.2, .07, 2.3, false, .08},
}

// part is how loud and how high the nth part of a note is, before it falls off, and
// 0 for a part this instrument hasn't got.
func (on Instrument) part(k int, hz float64) (loud, high float64) {
	n := float64(k)
	loud, high = math.Pow(n, -timbres[on].bright), n
	switch on {
	case Keys:
		if k == 7 {
			return 0, 0
		}
		high = n * math.Sqrt(1+.0003*n*n) // Strings that are let ring go a little sharp higher up.
	case Pluck, Harpsichord:
		high = n * math.Sqrt(1+.0003*n*n)
	case Organ:
		if k&(k-1) != 0 { // Its pipes are each twice as high as the last.
			return 0, 0
		}
	case Reed:
		if k%2 == 0 {
			loud *= .15
		}
	case Voice: // An "ah": louder near where a mouth rings.
		at := hz * n
		loud *= .08 + math.Exp(-math.Pow((at-700)/260, 2)) + .6*math.Exp(-math.Pow((at-1150)/300, 2)) + .2*math.Exp(-math.Pow((at-2800)/500, 2))
	case Box: // A steel tooth, not a string.
		if k > 3 {
			return 0, 0
		}
		high = [...]float64{1, 6.27, 17.55}[k-1]
		loud = [...]float64{1, .22, .06}[k-1]
	}
	return loud, high
}

// strike is one note of an instrument, so many seconds long, by its number: 60 is
// middle C and 12 more is twice as high.
func strike(on Instrument, number int, seconds float64) []float32 {
	hz := 440 * math.Pow(2, float64(number-69)/12)
	mix := make([]float64, int(seconds*Rate))
	is := timbres[on]
	for k := 1; k <= 16; k++ {
		n := float64(k)
		loud, high := on.part(k, hz)
		if loud == 0 || hz*high >= Rate*.42 {
			continue
		}
		// High notes and high parts of a note die away sooner.
		fades := is.fades * (.6 + hz/900) * (.7 + .3*n)
		if !is.rings { // Somebody's keeping it going.
			fades = min(fades, is.fades*2)
		}
		// Each part goes round by a fixed turn a sample, which is far quicker than
		// working out every sine.
		sin, cos := 0.0, 1.0
		ds, dc := math.Sincos(2 * math.Pi * hz * high / Rate)
		left, fade := loud, math.Exp(-fades/Rate)
		shut, opens := 1.0, math.Exp(-18/n/Rate)
		for i := range mix {
			sin, cos = sin*dc+cos*ds, cos*dc-sin*ds
			swell := min(1, float64(i)/Rate/is.attack)
			if on == Horn || on == Brass || on == Voice && k > 1 { // It opens up as it's blown, or sung: "la".
				swell *= 1 - shut
				shut *= opens
			}
			mix[i] += sin * left * swell
			left *= fade
		}
	}
	if is.wavers > 0 { // Slightly, once it has started.
		for i := range mix {
			t := float64(i) / Rate
			mix[i] *= 1 + is.wavers*math.Sin(2*math.Pi*5.5*t)*min(1, t*4)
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
