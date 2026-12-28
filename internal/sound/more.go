// SPDX-License-Identifier: GPL-3.0-or-later
package sound

import (
	"math"
	"math/rand/v2"
)

// More of a town's sounds (owner, 28 December 2026: "these sounds are all good, we
// just need more").
func init() {
	Kinds = append(Kinds,
		Kind{"cat", "A cat", "A cat miaows.", false, .5, cat},
		Kind{"cock", "A cock crowing", "A cock crows.", false, .55, cock},
		Kind{"hens", "Hens", "Hens are clucking.", true, .4, hens},
		Kind{"pigeons", "Pigeons", "Pigeons are cooing.", true, .4, pigeons},
		Kind{"crows", "Crows", "Crows are calling.", true, .5, func(r *rand.Rand) []float64 { return callers(r, 3, 2.6, crow) }},
		Kind{"gulls", "Gulls", "Gulls are crying overhead.", true, .45, func(r *rand.Rand) []float64 { return callers(r, 3, 2.8, gull) }},
		Kind{"owl", "An owl", "An owl hoots.", false, .5, owl},
		Kind{"ducks", "Ducks", "Ducks are quacking.", true, .45, func(r *rand.Rand) []float64 { return callers(r, 3, 2.2, quack) }},
		Kind{"frogs", "Frogs", "Frogs are croaking.", true, .4, func(r *rand.Rand) []float64 { return callers(r, 6, 1.1, croak) }},
		Kind{"sheep", "Sheep", "Sheep are bleating.", true, .45, func(r *rand.Rand) []float64 { return callers(r, 3, 3.4, bleat) }},
		Kind{"cow", "A cow", "A cow lows.", false, .55, cow},
		Kind{"bees", "Bees", "Bees are humming about.", true, .3, bees},
		Kind{"leaves", "Leaves in the wind", "The leaves are rustling.", true, .4, leaves},
		Kind{"thunder", "Thunder", "Thunder rolls.", false, .8, thunder},
		Kind{"sea", "The sea", "Waves are breaking.", true, .5, sea},
		Kind{"steps-snow", "Footsteps in snow", "Somebody crunches by in the snow.", true, .4, func(r *rand.Rand) []float64 { return crunching(r, 1.7, 2300) }},
		Kind{"steps-gravel", "Footsteps on gravel", "Somebody crunches by on the gravel.", true, .5, func(r *rand.Rand) []float64 { return crunching(r, 1.9, 4200) }},
		Kind{"steps-puddles", "Footsteps in the wet", "Somebody splashes by.", true, .45, splashing},
		Kind{"bicycle", "A bicycle bell", "A bicycle bell rings.", false, .45, bicycle},
		Kind{"train", "A steam train", "A train goes by.", false, .65, train},
		Kind{"whistle", "A train's whistle", "A train whistles.", false, .55, whistle},
		Kind{"foghorn", "A foghorn", "A foghorn sounds.", false, .6, foghorn},
		Kind{"clock", "A clock ticking", "A clock is ticking.", true, .3, clock},
		Kind{"fire", "A fire in the grate", "The fire crackles.", true, .4, fire},
		Kind{"kettle", "A kettle coming to the boil", "The kettle's boiling.", false, .4, kettle},
		Kind{"dishes", "Dishes", "Somebody's at the dishes.", true, .4, dishes},
		Kind{"knock", "A knock at the door", "Somebody knocks.", false, .55, knock},
		Kind{"sweeping", "Sweeping", "Somebody's sweeping.", true, .4, sweeping},
		Kind{"sawing", "Sawing", "Somebody's sawing.", true, .5, sawing},
		Kind{"anvil", "A smith at the anvil", "Somebody's hammering iron.", true, .5, anvil},
		Kind{"typing", "A typewriter", "Somebody's typing.", true, .4, typing},
		Kind{"till", "A shop's till", "The till rings.", false, .45, till},
		Kind{"shop-bell", "A shop door's bell", "The bell over the door rings.", false, .4, shopBell},
		Kind{"hand-bell", "A school bell", "A hand bell's being rung.", false, .55, handBell},
		Kind{"clapping", "Clapping", "People are clapping.", true, .5, clapping},
		Kind{"fireworks", "Fireworks", "Fireworks go off.", false, .7, fireworks},
		Kind{"hum", "A street of the future", "Everything hums a little.", true, .3, hum},
		Kind{"glider", "Something gliding by", "Something glides by with hardly a sound.", false, .45, glider},
		Kind{"chime", "An announcement's chime", "A chime sounds.", false, .4, chime},
	)
}

// call is one noise out of a throat: how high it is as it goes, from 0 to 1, where
// the mouth rings, and how much breath is in it.
func call(mix []float64, r *rand.Rand, at, long float64, high func(t float64) float64, mouth []band, breath, loud float64) {
	start, n, turn := int(at*Rate), int(long*Rate), 0.0
	for j := range n {
		if start+j >= len(mix) {
			return
		}
		t := float64(j) / float64(n)
		turn += high(t) / Rate
		turn -= math.Floor(turn)
		v, sum := 1-2*turn+(r.Float64()*2-1)*breath, 0.0
		for i := range mouth {
			sum += mouth[i].next(v)
		}
		mix[start+j] += sum * loud * math.Sqrt(math.Sin(math.Pi*t))
	}
}

// hiss is a rush of air or water about a pitch, louder and softer as shape says.
func hiss(mix []float64, r *rand.Rand, at, long, hz, narrow, loud float64, shape func(t float64) float64) {
	start, n := int(at*Rate), int(long*Rate)
	air := band{hz: hz, narrow: narrow}
	for j := range n {
		if start+j >= len(mix) {
			return
		}
		mix[start+j] += air.next(r.Float64()*2-1) * loud * shape(float64(j)/float64(n))
	}
}

func upAndDown(t float64) float64 { return math.Sin(math.Pi * t) }

// callers is so many animals, each calling every so often for as long as a loop is.
func callers(r *rand.Rand, many int, every float64, one func(mix []float64, r *rand.Rand, at, size, loud float64) float64) []float64 {
	mix := seconds(loopLong)
	for range many {
		size, near := between(r, .85, 1.2), between(r, .3, 1)
		for at := between(r, 0, every); at < loopLong-1; {
			for range 1 + r.IntN(3) {
				at += one(mix, r, at, size, near) + between(r, .06, .2)
			}
			at += between(r, every*.5, every*1.6)
		}
	}
	return mix
}

func crow(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
	long := between(r, .28, .42)
	call(mix, r, at, long, func(t float64) float64 { return 480 * size * (1.05 - .2*t) }, []band{{hz: 1250 * size, narrow: 2.5}, {hz: 1900 * size, narrow: 4}}, 1.4, loud)
	return long
}

func gull(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
	long := between(r, .3, .6)
	call(mix, r, at, long, func(t float64) float64 { return 820 * size * (1 + .55*math.Sin(math.Pi*math.Pow(t, .6))) }, []band{{hz: 1700 * size, narrow: 2}, {hz: 3100 * size, narrow: 4}}, .35, loud)
	return long
}

func quack(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
	long := between(r, .13, .22)
	call(mix, r, at, long, func(t float64) float64 { return 260 * size * (1.1 - .25*t) }, []band{{hz: 1150 * size, narrow: 5}, {hz: 2300 * size, narrow: 6}}, .5, loud)
	return long
}

func croak(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
	long := between(r, .25, .5)
	call(mix, r, at, long, func(float64) float64 { return 42 * size }, []band{{hz: 520 * size, narrow: 7}, {hz: 1300 * size, narrow: 8}}, .15, loud)
	return long
}

func bleat(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
	long := between(r, .7, 1.2)
	call(mix, r, at, long, func(t float64) float64 {
		return 330 * size * (1.05 - .15*t) * (1 + .09*math.Sin(2*math.Pi*9*t*long))
	}, []band{{hz: 750 * size, narrow: 4}, {hz: 1650 * size, narrow: 5}}, .25, loud)
	return long
}

func cat(r *rand.Rand) []float64 {
	mix, size := seconds(1.6), between(r, .85, 1.25)
	long := between(r, .7, 1.1)
	mouth := []band{{hz: 900 * size, narrow: 3}, {hz: 2100 * size, narrow: 5}}
	call(mix, r, .05, long, func(t float64) float64 {
		mouth[0].hz = size * (700 + 700*math.Sin(math.Pi*t)) // It opens and shuts.
		return 560 * size * (1 + .3*math.Sin(math.Pi*math.Pow(t, .7)) - .15*t)
	}, mouth, .12, 1)
	return mix
}

func cock(r *rand.Rand) []float64 {
	mix, size, at := seconds(2.8), between(r, .9, 1.15), .05
	for _, part := range [][3]float64{{.16, 600, 680}, {.2, 820, 900}, {.17, 760, 820}, {1.15, 980, 620}} {
		call(mix, r, at, part[0], func(t float64) float64 { return size * (part[1] + (part[2]-part[1])*t*t) }, []band{{hz: 1500 * size, narrow: 2}, {hz: 2700 * size, narrow: 3}}, .4, 1)
		at += part[0] + .05
	}
	return mix
}

func hens(r *rand.Rand) []float64 {
	return callers(r, 4, 1.3, func(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
		long := between(r, .06, .13)
		if r.IntN(9) == 0 {
			long = between(r, .3, .45) // Now and then one has something to say.
		}
		call(mix, r, at, long, func(t float64) float64 { return 420 * size * (.9 + .5*t) }, []band{{hz: 1100 * size, narrow: 3}, {hz: 2000 * size, narrow: 5}}, .3, loud)
		return long
	})
}

func pigeons(r *rand.Rand) []float64 {
	return callers(r, 3, 3.2, func(mix []float64, r *rand.Rand, at, size, loud float64) float64 {
		was := at
		for _, long := range []float64{.22, .55, .3} {
			hz := 390 * size
			tone(mix, at, long, hz, hz*between(r, .96, 1.08), loud, .15)
			at += long + .06
		}
		return at - was
	})
}

func owl(r *rand.Rand) []float64 {
	mix, hz, at := seconds(4), between(r, 330, 430), .1
	for i, long := range []float64{.55, .2, .2, .9} {
		tone(mix, at, long, hz*1.03, hz*.95, 1, .08)
		if at += long + .12; i == 0 {
			at += .6
		}
	}
	return mix
}

func cow(r *rand.Rand) []float64 {
	mix, size := seconds(2.4), between(r, .85, 1.15)
	mouth := []band{{hz: 320, narrow: 3}, {hz: 900, narrow: 5}}
	call(mix, r, .05, between(r, 1.5, 2.1), func(t float64) float64 {
		mouth[0].hz = size * (280 + 330*math.Sin(math.Pi*math.Pow(t, 1.3)))
		return 128 * size * (.9 + .25*math.Sin(math.Pi*t))
	}, mouth, .15, 1)
	return mix
}

func bees(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for range 6 {
		hz, turn, near := between(r, 185, 255), 0.0, between(r, .3, 1)
		a, b, round := between(r, 0, 6), between(r, 0, 6), float64(1+r.IntN(3))
		wing := band{hz: 700, narrow: 1.2}
		for i := range mix {
			t := float64(i) / Rate * 2 * math.Pi / (loopLong - .5)
			turn += hz * (1 + .07*math.Sin(round*2*t+a)) / Rate
			turn -= math.Floor(turn)
			come := .5 + .5*math.Sin(round*t+b)
			mix[i] += wing.next(1-2*turn) * near * come * come
		}
	}
	return mix
}

func leaves(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	a, b := between(r, 0, 6), between(r, 0, 6)
	soft := band{hz: 4300, narrow: .7}
	for i := range mix {
		t := float64(i) / Rate * 2 * math.Pi / (loopLong - .5)
		gust := .45 + .3*math.Sin(2*t+a) + .25*math.Sin(5*t+b)
		mix[i] = soft.next(r.Float64()*2-1) * gust * gust
	}
	for range 40 * loopLong {
		thud(mix, r, between(r, 0, loopLong), between(r, 2500, 6500), 4, .004, between(r, .02, .16))
	}
	return mix
}

func thunder(r *rand.Rand) []float64 {
	mix := seconds(8)
	if r.IntN(2) == 0 { // Close enough to crack.
		for range 14 {
			thud(mix, r, between(r, .05, .4), between(r, 500, 2200), .8, between(r, .02, .07), between(r, .5, 1.6))
		}
	}
	for range 26 {
		at := .2 + 5*math.Pow(r.Float64(), 1.6)
		thud(mix, r, at, between(r, 38, 130), 1.2, between(r, .25, .9), between(r, .8, 3)*(1-at/7))
	}
	return mix
}

func sea(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	low := band{hz: 260, narrow: .7}
	for i := range mix {
		mix[i] = low.next(r.Float64()*2-1) * .18
	}
	for at := .2; at < loopLong-3.5; at += between(r, 3.2, 4.6) {
		loud := between(r, .6, 1)
		hiss(mix, r, at, 3.4, 500, .6, loud, func(t float64) float64 { return math.Pow(t, 2) * math.Pow(1-t, .8) * 4 })
		hiss(mix, r, at+1.6, 3.2, 3000, .6, loud*.5, func(t float64) float64 { return math.Pow(t, .5) * math.Pow(1-t, 2) * 2.4 }) // It runs back down the beach.
	}
	return mix
}

func crunching(r *rand.Rand, pace, hz float64) []float64 {
	mix := seconds(loopLong)
	for at := .2; at < loopLong-.6; at += between(r, .95, 1.05) / pace {
		for range 26 {
			thud(mix, r, at+between(r, 0, .16), hz*between(r, .6, 1.4), 2.5, between(r, .003, .012), between(r, .2, 1))
		}
		thud(mix, r, at, 140, 2, .03, .8)
	}
	return mix
}

func splashing(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for at := .2; at < loopLong-.6; at += between(r, .5, .58) {
		hiss(mix, r, at, .2, 1900, .7, .9, func(t float64) float64 { return math.Pow(1-t, 3) })
		for range 6 {
			hz := between(r, 600, 1700)
			tone(mix, at+between(r, .03, .24), between(r, .015, .04), hz, hz*1.5, between(r, .1, .35), 0)
		}
	}
	return mix
}

func bicycle(r *rand.Rand) []float64 {
	mix, hz := seconds(1.8), between(r, 1900, 2600)
	for i := range 2 {
		for j := range 5 {
			ring(mix, .03+float64(i)*.42+float64(j)*.045, hz*(1+.004*float64(j%2)), .8, [][3]float64{{1, 1, .28}, {2.7, .4, .12}})
		}
	}
	return mix
}

func train(r *rand.Rand) []float64 {
	const long = 11
	mix := seconds(long)
	puff := between(r, .24, .3)
	for i, at := 0, .05; at < long-.4; i, at = i+1, at+puff { // Every fourth is the loud one.
		loud := .55
		if i%4 == 0 {
			loud = 1
		}
		hiss(mix, r, at, puff*.95, 620, .6, loud, func(t float64) float64 { return math.Pow(1-t, 2.2) })
	}
	for at := .1; at < long-.3; at += .62 { // The joins in the rails.
		for _, late := range []float64{0, .11} {
			thud(mix, r, at+late, 260, 4, .02, 1.2)
			thud(mix, r, at+late, 1900, 6, .006, .4)
		}
	}
	for i := range mix {
		mix[i] *= passing(float64(i)/Rate, long)
	}
	return mix
}

func whistle(r *rand.Rand) []float64 {
	mix, hz := seconds(3.4), between(r, 430, 560)
	for _, blow := range [][2]float64{{.05, .7}, {.95, 2}} {
		for _, pipe := range []float64{1, 1.26, 1.5} {
			tone(mix, blow[0], blow[1], hz*pipe*.985, hz*pipe, .5, .25)
		}
		hiss(mix, r, blow[0], blow[1], 2600, .6, .3, upAndDown)
	}
	return mix
}

func foghorn(r *rand.Rand) []float64 {
	mix, hz := seconds(5.5), between(r, 78, 112)
	call(mix, r, .1, 3.2, func(float64) float64 { return hz }, []band{{hz: hz * 2, narrow: 2}, {hz: hz * 5, narrow: 3}}, .08, 1)
	call(mix, r, 3.3, 1.2, func(float64) float64 { return hz * .67 }, []band{{hz: hz * 1.4, narrow: 2}, {hz: hz * 4, narrow: 3}}, .08, 1)
	return mix
}

func clock(r *rand.Rand) []float64 {
	mix, hz := seconds(10.5), between(r, 1500, 2600)
	for i := range 20 {
		thud(mix, r, float64(i)*.5+.05, hz*[]float64{1, .82}[i%2], 9, .007, 1)
		thud(mix, r, float64(i)*.5+.05, 320, 5, .015, .5)
	}
	return mix
}

func fire(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	low := band{hz: 210, narrow: .8}
	for i := range mix {
		mix[i] = low.next(r.Float64()*2-1) * .13
	}
	for range 11 * loopLong {
		loud := math.Pow(r.Float64(), 3)
		thud(mix, r, between(r, 0, loopLong), between(r, 900, 5200), 3, between(r, .002, .012), .08+1.3*loud)
	}
	return mix
}

func kettle(r *rand.Rand) []float64 {
	const long = 7
	mix, hz := seconds(long), between(r, 1500, 2000)
	hiss(mix, r, 0, long, 700, .7, .5, func(t float64) float64 { return t * math.Min(1, (1-t)*8) })
	start, turn := int(2.6*Rate), 0.0
	for i := start; i < len(mix); i++ {
		t := float64(i-start) / float64(len(mix)-start)
		turn += hz * (.75 + .3*math.Min(1, t*2.2) + .006*math.Sin(2*math.Pi*17*t)) / Rate
		mix[i] += math.Sin(2*math.Pi*turn) * .45 * math.Min(1, t*2) * math.Min(1, (1-t)*8)
	}
	return mix
}

func dishes(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for at := .2; at < loopLong-1.2; at += between(r, .25, 1.4) {
		hz := between(r, 1300, 3400)
		ring(mix, at, hz, between(r, .15, .7), [][3]float64{{1, 1, .09}, {1.83, .6, .06}, {2.71, .4, .03}})
		thud(mix, r, at, hz*.4, 3, .01, .3)
	}
	for range 7 {
		hiss(mix, r, between(r, 0, loopLong-1.5), between(r, .4, 1.1), 1000, .8, .16, upAndDown)
	}
	return mix
}

func knock(r *rand.Rand) []float64 {
	mix, hz, at := seconds(1.7), between(r, 190, 330), .05
	for range 3 + r.IntN(2) {
		thud(mix, r, at, hz, 5, .035, 1)
		thud(mix, r, at, hz*3.1, 4, .01, .4)
		at += between(r, .19, .25)
	}
	return mix
}

func sweeping(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for i, at := 0, .1; at < loopLong-.8; i, at = i+1, at+between(r, .62, .78) {
		hiss(mix, r, at, .45, []float64{3300, 2500}[i%2], .7, .8, func(t float64) float64 { return math.Pow(t, .6) * (1 - t) * 2 })
	}
	return mix
}

func sawing(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for i, at := 0, .1; at < loopLong-.7; i, at = i+1, at+.46 {
		if i%16 > 12 { // A breather.
			continue
		}
		hz, teeth := []float64{900, 1350}[i%2], between(r, 105, 125)
		start, wood := int(at*Rate), band{hz: hz, narrow: 1.6}
		for j := range int(.4 * Rate) {
			t := float64(j) / (.4 * Rate)
			bite := .35 + .65*math.Abs(math.Sin(math.Pi*teeth*t*.4))
			mix[start+j] += wood.next(r.Float64()*2-1) * bite * math.Sin(math.Pi*t)
		}
	}
	return mix
}

func anvil(r *rand.Rand) []float64 {
	mix, hz := seconds(loopLong), between(r, 900, 1300)
	for at := .15; at < loopLong-1.6; at += between(r, .9, 1.5) {
		for i := range 2 + r.IntN(3) {
			loud := 1.0
			if i%2 == 1 { // The hammer bounces beside the work.
				loud = .35
			}
			ring(mix, at, hz, loud, [][3]float64{{1, 1, .35}, {1.52, .7, .22}, {2.68, .6, .14}, {4.1, .35, .07}})
			thud(mix, r, at, 380, 2, .012, loud*.8)
			at += between(r, .3, .38)
		}
	}
	return mix
}

func typing(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	line := 0
	for at := .1; at < loopLong-1.4; line++ {
		thud(mix, r, at, between(r, 1500, 2300), 3, .008, between(r, .7, 1))
		thud(mix, r, at+.012, 420, 3, .012, .6)
		at += between(r, .09, .24)
		if line > 0 && line%28 == 0 { // The end of a line.
			ring(mix, at, 2650, .7, [][3]float64{{1, 1, .3}, {2.4, .3, .1}})
			hiss(mix, r, at+.35, .4, 1500, 1.2, .5, upAndDown)
			thud(mix, r, at+.75, 300, 2, .03, 1)
			at += 1
		}
	}
	return mix
}

func till(r *rand.Rand) []float64 {
	mix := seconds(1.7)
	for i := range 3 {
		thud(mix, r, .03+float64(i)*.07, 1300, 2, .009, .9)
	}
	ring(mix, .28, between(r, 1900, 2300), 1, [][3]float64{{1, 1, .42}, {2.76, .4, .2}})
	hiss(mix, r, .3, .28, 700, 1, .6, upAndDown)
	thud(mix, r, .6, 210, 2, .04, 1.2)
	return mix
}

func shopBell(r *rand.Rand) []float64 {
	mix, hz, at := seconds(1.8), between(r, 1700, 2500), .03
	for i := range 6 {
		ring(mix, at, hz*between(r, .995, 1.005), 1/float64(i+1), [][3]float64{{1, 1, .3}, {2.1, .5, .18}, {3.4, .25, .09}})
		at += .085 + .022*float64(i)
	}
	return mix
}

func handBell(r *rand.Rand) []float64 {
	mix, hz := seconds(4.4), between(r, 820, 1150)
	for i := range 13 {
		ring(mix, .03+float64(i)*.255+between(r, 0, .02), hz, []float64{1, .75}[i%2], [][3]float64{{1, 1, .5}, {2.05, .7, .3}, {3.2, .5, .16}, {5.1, .2, .06}})
	}
	return mix
}

func clapping(r *rand.Rand) []float64 {
	mix := seconds(loopLong)
	for range 22 {
		hz, every, near := between(r, 900, 2100), between(r, .2, .31), between(r, .2, .8)
		for at := between(r, 0, every); at < loopLong-.1; at += every * between(r, .94, 1.06) {
			thud(mix, r, at, hz, 1.6, .007, near)
		}
	}
	return mix
}

func fireworks(r *rand.Rand) []float64 {
	mix := seconds(8)
	for i := range 3 {
		at := .1 + float64(i)*between(r, 1.7, 2)
		hz := between(r, 700, 1000)
		tone(mix, at, .85, hz, hz*2.1, .12, .1)
		at += .95
		thud(mix, r, at, 75, 1, .22, 4)
		thud(mix, r, at, 500, .7, .06, 1.6)
		for range 90 {
			late := math.Pow(r.Float64(), 1.4) * 1.3
			thud(mix, r, at+.25+late, between(r, 2200, 6000), 3, .004, between(r, .1, .5)*(1.4-late))
		}
	}
	return mix
}

func hum(r *rand.Rand) []float64 {
	mix, low := seconds(loopLong), math.Round(between(r, 52, 70))
	round := float64(loopLong) - .5
	for i := range mix {
		t := float64(i) / Rate
		slow := .75 + .25*math.Sin(2*math.Pi*t*2/round)
		for k, loud := range []float64{1, .6, .1, .35, .05, .18} {
			mix[i] += math.Sin(2*math.Pi*low*float64(k+1)*t) * loud * slow
		}
	}
	for range 7 {
		hz := 440 * math.Pow(2, float64(r.IntN(12))/12)
		tone(mix, between(r, 0, loopLong-1), between(r, .05, .12), hz*2, hz*2, .16, 0)
	}
	return mix
}

func glider(r *rand.Rand) []float64 {
	const long = 6.0
	mix, hz, a, b := seconds(long), between(r, 150, 230), 0.0, 0.0
	air := band{hz: 1100, narrow: .9}
	for i := range mix {
		t := float64(i) / Rate
		bend := 1 - .12*math.Tanh((t-long/2)*1.8)
		a += hz * bend / Rate
		b += hz * 1.506 * bend / Rate
		mix[i] = (math.Sin(2*math.Pi*a) + .6*math.Sin(2*math.Pi*b) + air.next(r.Float64()*2-1)*.8) * passing(t, long)
	}
	return mix
}

func chime(r *rand.Rand) []float64 {
	mix, hz := seconds(3), between(r, 480, 640)
	for i, up := range [][]float64{{1, 1.26, 1.5}, {1.5, 1.26, 1}, {1, 1.5, 1.33}}[r.IntN(3)] {
		ring(mix, .03+float64(i)*.38, hz*up, .8, [][3]float64{{1, 1, .7}, {2, .25, .4}, {3, .08, .2}})
	}
	return mix
}
