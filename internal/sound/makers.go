// SPDX-License-Identifier: GPL-3.0-or-later
package sound

import (
	"math"
	"math/rand/v2"
)

const loopLong = 14 // Seconds a sound that goes on takes to come round.

func seconds(s float64) []float64 { return make([]float64, int(s*Rate)) }

func between(r *rand.Rand, low, high float64) float64 { return low + r.Float64()*(high-low) }

// tone adds a note whose pitch slides from one place to another and that swells
// and dies away over its length.
func tone(mix []float64, at, long, from, to, loud, buzz float64) {
	start, n, turn := int(at*Rate), int(long*Rate), 0.0
	for i := range n {
		if start+i >= len(mix) {
			return
		}
		t := float64(i) / float64(n)
		turn += 2 * math.Pi * (from + (to-from)*t) / Rate
		mix[start+i] += (math.Sin(turn) + buzz*math.Sin(2*turn)) * loud * math.Sin(math.Pi*t)
	}
}

// ring adds something struck: parts that each die away in their own time.
func ring(mix []float64, at, hz, loud float64, parts [][3]float64) {
	start := int(at * Rate)
	for _, p := range parts { // How high, how loud, how many seconds it lasts.
		for i := start; i < len(mix); i++ {
			t := float64(i-start) / Rate
			if t > p[2]*5 {
				break
			}
			mix[i] += math.Sin(2*math.Pi*hz*p[0]*t) * p[1] * loud * math.Exp(-t/p[2]) * min(1, t*800)
		}
	}
}

// band lets through what's near a pitch, and less of the rest the narrower it is.
type band struct{ low, mid, hz, narrow float64 }

func (b *band) next(v float64) float64 {
	f := 2 * math.Sin(math.Pi*min(b.hz, Rate/6)/Rate)
	b.low += f * b.mid
	b.mid += f * (v - b.low - b.mid/b.narrow)
	return b.mid
}

// thud adds a knock: noise about a pitch that's gone almost at once.
func thud(mix []float64, r *rand.Rand, at, hz, narrow, long, loud float64) {
	b, start := band{hz: hz, narrow: narrow}, int(at*Rate)
	for i := range int(long * 6 * Rate) {
		if start+i >= len(mix) {
			return
		}
		t := float64(i) / Rate
		mix[start+i] += b.next(r.Float64()*2-1) * loud * math.Exp(-t/long) * min(1, t*1500)
	}
}

// birds are a few sorts, each with a call of its own that it keeps to.
func birds(r *rand.Rand, sorts int, long, often float64) []float64 {
	mix := seconds(long + .5)
	for range sorts {
		type chirp struct{ after, long, from, to float64 }
		var call []chirp
		hz := between(r, 2100, 5200)
		switch r.IntN(4) {
		case 0: // The same note again and again.
			c := chirp{between(r, .1, .18), between(r, .05, .09), hz, hz * between(r, .8, 1.25)}
			for range 4 + r.IntN(6) {
				call = append(call, c)
			}
		case 1: // Two notes, high and low.
			for range 2 + r.IntN(2) {
				call = append(call, chirp{.24, .16, hz, hz * .98}, chirp{.3, .2, hz * .78, hz * .76})
			}
		case 2: // A run of notes, no two the same.
			for range 6 + r.IntN(7) {
				from := hz * between(r, .75, 1.35)
				call = append(call, chirp{between(r, .08, .2), between(r, .05, .14), from, from * between(r, .75, 1.3)})
			}
		default: // A trill, falling.
			for i := range 10 + r.IntN(10) {
				call = append(call, chirp{.045, .035, hz * (1 - float64(i)*.012), hz * (.93 - float64(i)*.012)})
			}
		}
		near := between(r, .25, 1)
		for at := between(r, 0, 4/often); at < long-1; at += between(r, 2.5, 7) / often {
			when, tired := at, between(r, .7, 1)
			for _, c := range call {
				tone(mix, when, c.long, c.from, c.to, near*tired*between(r, .8, 1), .08)
				when += c.after
			}
		}
	}
	return mix
}

func crickets(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for range 5 {
		hz, near, every := between(r, 3900, 5200), between(r, .3, 1), between(r, .55, .95)
		for at := between(r, 0, .5); at < loopLong; at += every * between(r, .95, 1.05) {
			for i := range 3 {
				tone(mix, at+float64(i)*.045, .032, hz, hz, near, 0)
			}
		}
	}
	return mix
}

// steps are somebody's own: each foot falls a little differently, heel then toe.
func steps(r *rand.Rand, pace, hard float64) []float64 {
	mix := seconds(8.5)
	heel := between(r, 110, 190) * (1 + hard)
	left := between(r, .9, 1.1)
	for i, at := 0, .1; at < 8.4; i++ {
		loud, hz := between(r, .8, 1), heel*between(r, .94, 1.06)
		if i%2 == 0 {
			hz *= left
		}
		thud(mix, r, at, hz, 2.5, .02, loud)
		thud(mix, r, at, 900+2600*hard, 1.2, .006+.03*(1-hard), loud*(.12+.3*hard))
		thud(mix, r, at+.075*1.9/pace, 700+1800*hard, 1.2, .012+.03*(1-hard), loud*.16)
		at += between(r, .97, 1.03) / pace
	}
	return mix
}

// voices are people talking with no words in it: each has a pitch and a pace, says
// a few syllables and leaves off for somebody else.
func voices(r *rand.Rand, people int) []float64 {
	mix := seconds(loopLong)
	vowels := [][2]float64{{730, 1090}, {530, 1840}, {390, 1990}, {570, 840}, {440, 1020}, {640, 1190}, {300, 870}}
	for range people {
		pitch, size, near := between(r, 85, 215), between(r, .92, 1.15), between(r, .35, 1)
		one, two := band{narrow: 7}, band{narrow: 9}
		turn, at := 0.0, between(r, 0, 2.5)
		for at < loopLong-.3 {
			said := 3 + r.IntN(11)
			high := pitch * between(r, 1, 1.25)
			for i := range said { // It falls towards the end of what they're saying.
				long := between(r, .1, .23)
				v := vowels[r.IntN(len(vowels))]
				one.hz, two.hz = v[0]*size, v[1]*size
				from, to := high*(1.08-.25*float64(i)/float64(said)), high*(1.02-.25*float64(i+1)/float64(said))
				start, n := int(at*Rate), int(long*Rate)
				for j := range n {
					if start+j >= len(mix) {
						break
					}
					t := float64(j) / float64(n)
					turn += (from + (to-from)*t) / Rate
					turn -= math.Floor(turn)
					throat := 1 - 2*turn + (r.Float64()*2-1)*.12
					mix[start+j] += (one.next(throat) + .45*two.next(throat)) * near * math.Sqrt(math.Sin(math.Pi*t))
				}
				at += long * between(r, .95, 1.15)
			}
			at += between(r, .4, 3.2)
		}
	}
	return mix
}

func rain(r *rand.Rand, drops int, hiss float64) []float64 {
	mix := seconds(loopLong)
	soft := band{hz: 2600, narrow: .6}
	for i := range mix {
		mix[i] = soft.next(r.Float64()*2-1) * hiss * .3
	}
	for range drops * loopLong {
		hz := between(r, 1100, 4200)
		thud(mix, r, between(r, 0, loopLong), hz, 5, between(r, .002, .007), between(r, .1, .9))
	}
	return mix
}

func wind(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	low, whistle := band{hz: 300, narrow: 1.2}, band{hz: 600, narrow: 14}
	a, b := between(r, 0, 6), between(r, 0, 6)
	for i := range mix {
		t := float64(i) / Rate * 2 * math.Pi / (loopLong - .5) // Its gusts come round with the loop.
		gust := .5 + .3*math.Sin(2*t+a) + .2*math.Sin(5*t+b)
		low.hz, whistle.hz = 160+420*gust, 420+520*gust
		v := r.Float64()*2 - 1
		mix[i] = low.next(v)*gust + whistle.next(v)*gust*gust*.05
	}
	return mix
}

func bell(r *rand.Rand) []float64 {
	mix, hz := seconds(9), between(r, 210, 420)
	parts := [][3]float64{{.5, .5, 3.2}, {1, 1, 2.2}, {1.19, .55, 1.7}, {1.5, .4, 1.3}, {2, .65, 1.1}, {2.51, .3, .7}, {3.01, .25, .5}, {4.1, .2, .3}}
	for i := range 3 {
		ring(mix, .02+float64(i)*2.1, hz, 1, parts)
	}
	return mix
}

func tram(r *rand.Rand) []float64 {
	mix, hz := seconds(2.4), between(r, 1050, 1500)
	parts := [][3]float64{{1, 1, .32}, {2.74, .5, .18}, {5.4, .25, .08}}
	ring(mix, .02, hz, 1, parts)
	ring(mix, .26, hz, .9, parts)
	return mix
}

// passing is how loud something is as it comes by and goes off again.
func passing(t, long float64) float64 {
	d := (t - long/2) / (long / 7)
	return 1 / (1 + d*d)
}

func cart(r *rand.Rand) []float64 {
	const long = 9
	mix := seconds(long)
	wheels := band{hz: 170, narrow: 1.3}
	for i := range mix {
		t := float64(i) / Rate
		mix[i] = wheels.next(r.Float64()*2-1) * .3 * (.7 + .3*math.Sin(2*math.Pi*2.3*t))
	}
	for at, i := .1, 0; at < long; i++ {
		thud(mix, r, at, 620+140*float64(i%4), 6, .014, 1.5)
		thud(mix, r, at, 1500, 3, .006, .6)
		at += []float64{.17, .2, .17, .22}[i%4]
	}
	for i := range mix {
		mix[i] *= passing(float64(i)/Rate, long)
	}
	return mix
}

func motor(r *rand.Rand) []float64 {
	const long = 6.5
	mix, hz, turn := seconds(long), between(r, 48, 85), 0.0
	tyres, body := band{hz: 800, narrow: .7}, band{hz: 260, narrow: 1.4}
	for i := range mix {
		t := float64(i) / Rate
		bend := 1 - .09*math.Tanh((t-long/2)*2.2) // Higher coming than going.
		turn += hz * bend / Rate
		turn -= math.Floor(turn)
		v := body.next(1-2*turn+(r.Float64()*2-1)*.2) + tyres.next(r.Float64()*2-1)*.35
		mix[i] = v * passing(t, long)
	}
	return mix
}

func dog(r *rand.Rand) []float64 {
	mix, hz := seconds(2.6), between(r, 260, 620)
	for i, at := 0, .05; i < 2+r.IntN(3); i++ {
		long := between(r, .11, .17)
		throat, turn := band{hz: hz * 2.6, narrow: 2.5}, 0.0
		start, n := int(at*Rate), int(long*Rate)
		for j := range n {
			t := float64(j) / float64(n)
			turn += hz * (.8 + .5*math.Sin(math.Pi*min(1, t*1.4))) / Rate
			turn -= math.Floor(turn)
			if start+j < len(mix) {
				mix[start+j] += throat.next(1-2*turn+(r.Float64()*2-1)*.7) * math.Pow(math.Sin(math.Pi*math.Sqrt(t)), .7)
			}
		}
		at += long + between(r, .16, .42)
	}
	return mix
}

func hammering(r *rand.Rand) []float64 {
	mix := seconds(10.5)
	wood := between(r, 380, 620)
	for at := .1; at < 10; at += between(r, .9, 2) {
		for i := range 3 + r.IntN(4) {
			hz := wood * (1 + .04*float64(i)) // A nail sounds higher the further in it goes.
			thud(mix, r, at, hz, 5, .03, 1)
			ring(mix, at, hz*4.3, .12, [][3]float64{{1, 1, .03}, {1.62, .6, .02}})
			at += between(r, .36, .44)
		}
	}
	return mix
}

func door(r *rand.Rand) []float64 {
	mix := seconds(1.6)
	hz := between(r, 330, 520)
	for i := range 9 { // The hinge.
		at := .05 + float64(i)*.055
		tone(mix, at, .05, hz*(1+.05*float64(i)), hz*(1.03+.05*float64(i)), .12, .6)
	}
	thud(mix, r, .75, 95, 3, .05, 2.6)
	thud(mix, r, .75, 420, 2, .02, .8)
	thud(mix, r, .81, 2300, 5, .006, .7) // The latch.
	return mix
}

func water(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	flow := band{hz: 900, narrow: .8}
	for i := range mix {
		mix[i] = flow.next(r.Float64()*2-1) * .22
	}
	for range 26 * loopLong {
		hz := between(r, 350, 1500)
		tone(mix, between(r, 0, loopLong), between(r, .02, .07), hz, hz*between(r, 1.1, 1.7), between(r, .1, .7), 0)
	}
	return mix
}
