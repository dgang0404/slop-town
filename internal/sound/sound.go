// SPDX-License-Identifier: GPL-3.0-or-later

// Package sound makes the sounds of a town out of numbers: birds, footsteps,
// voices, weather, bells and what goes by (docs/plans/sound.md). Nothing is
// recorded. A sound is made from its kind and a seed, so a town always sounds the
// same and two towns differ. What can be heard, and from where, is the
// simulation's to say; this package only makes the noise.
package sound

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand/v2"
)

// Rate is how many samples there are in a second.
const Rate = 24000

// Kind is one sort of sound.
type Kind struct {
	ID, Name string
	Words    string  // What it's told as when sound is off.
	Loops    bool    // It goes on, and its end runs into its beginning.
	Loud     float64 // Beside the others, up to 1.
	make     func(r *rand.Rand) []float64
}

// Kinds are all there are.
var Kinds = []Kind{
	{"birds", "Birds", "Birds are singing.", true, .45, func(r *rand.Rand) []float64 { return birds(r, 3, 14, .5) }},
	{"dawn", "Birds at dawn", "The birds are all singing at once.", true, .5, func(r *rand.Rand) []float64 { return birds(r, 7, 14, 1.6) }},
	{"crickets", "Crickets at night", "Crickets are going in the grass.", true, .25, crickets},
	{"steps-stone", "Footsteps on the pavement", "Somebody's footsteps go by.", true, .5, func(r *rand.Rand) []float64 { return steps(r, 1.9, .9) }},
	{"steps-soft", "Footsteps on grass", "Somebody walks by on the grass.", true, .4, func(r *rand.Rand) []float64 { return steps(r, 1.8, .15) }},
	{"steps-run", "Somebody running", "Somebody runs by.", true, .6, func(r *rand.Rand) []float64 { return steps(r, 3, .75) }},
	{"voices-few", "Two or three people talking", "People are talking close by.", true, .4, func(r *rand.Rand) []float64 { return voices(r, 2) }},
	{"voices-many", "A busy room", "The place is full of talk.", true, .5, func(r *rand.Rand) []float64 { return voices(r, 9) }},
	{"rain", "Rain", "It's raining.", true, .4, func(r *rand.Rand) []float64 { return rain(r, 60, .35) }},
	{"rain-hard", "Heavy rain", "The rain is coming down hard.", true, .65, func(r *rand.Rand) []float64 { return rain(r, 260, .8) }},
	{"wind", "Wind", "The wind is getting up.", true, .45, wind},
	{"bell", "The town bell", "The bell strikes.", false, .7, bell},
	{"tram", "A tram's bell", "A tram rings its bell.", false, .5, tram},
	{"cart", "A horse and cart", "A horse and cart goes by.", false, .55, cart},
	{"motor", "A motor going by", "Something with a motor goes by.", false, .55, motor},
	{"dog", "A dog barking", "A dog barks.", false, .6, dog},
	{"hammering", "Hammering", "Somebody's hammering.", true, .6, hammering},
	{"door", "A door", "A door shuts.", false, .55, door},
	{"water", "Running water", "Water is running.", true, .35, water},
}

// Named is the kind with an ID, or nil.
func Named(id string) *Kind {
	for i := range Kinds {
		if Kinds[i].ID == id {
			return &Kinds[i]
		}
	}
	return nil
}

// WAV is one of these, as a sound file in memory.
func (k *Kind) WAV(seed uint64) []byte {
	mix := k.make(rand.New(rand.NewPCG(seed, 0x51)))
	if k.Loops {
		mix = joined(mix)
	} else {
		softEnds(mix)
	}
	return File(mix, k.Loud)
}

// File is a sound file of some samples, made as loud as most, up to 1.
func File(mix []float64, most float64) []byte {
	top, middle := 0.0, 0.0
	for _, v := range mix {
		middle += v / float64(len(mix))
	}
	for _, v := range mix {
		top = max(top, math.Abs(v-middle))
	}
	if top == 0 {
		top = 1
	}
	pcm := make([]int16, len(mix))
	for i, v := range mix {
		pcm[i] = int16((v - middle) / top * most * math.MaxInt16)
	}
	var out bytes.Buffer
	size := uint32(2 * len(pcm))
	for _, part := range []any{
		[]byte("RIFF"), 36 + size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1),
		uint32(Rate), uint32(2 * Rate), uint16(2), uint16(16), []byte("data"), size, pcm,
	} {
		binary.Write(&out, binary.LittleEndian, part) // Never fails: it's all in memory.
	}
	return out.Bytes()
}

// joined runs the last half second into the first, so that a loop has no seam.
func joined(mix []float64) []float64 {
	n := Rate / 2
	keep := len(mix) - n
	for i := range n {
		t := float64(i) / float64(n)
		mix[i] = mix[i]*math.Sqrt(t) + mix[keep+i]*math.Sqrt(1-t)
	}
	return mix[:keep]
}

func softEnds(mix []float64) {
	n := min(Rate/100, len(mix)/2)
	for i := range n {
		t := float64(i) / float64(n)
		mix[i] *= t
		mix[len(mix)-1-i] *= t
	}
}
