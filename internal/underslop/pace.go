// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// How fast everyone goes, in feet a second. "Walking speed is way too slow",
// "always fast", and with fire's power "it should be like speed racer" (the
// owner, 27 December 2026), and later that day "the speed could be a little
// faster". They're ours, to change after playing it.
const (
	moveSpeed   = 17.0
	sprintSpeed = 25.0
	sneakSpeed  = 5.0 // "The speed I was walking at was a good stealth speed." Ducking is as slow.
	// Fire's speed has two gears: "maybe it's not that fast at first, it's still
	// pretty fast and it lasts longer, then you can hit E again to go to that super
	// fast mode" (the owner). The first goes at runSpeed, or runSprint with the
	// sprint on, and the second at raceSpeed or raceSprint. How quickly it gets there, how hard it can turn, which makes the
	// turns sweep, and how hard it brakes are in feet a second, each second.
	runSpeed   = 36.0
	runSprint  = 40.0
	raceSpeed  = 52.0
	raceSprint = 60.0
	raceGain   = 45.0
	raceTurn   = 150.0
	raceBrake  = 110.0
	// A slop goes by its Coordination: one with 2 runs at about 13, one with 4 at
	// about 17, and one with 8 at about 23. So a quick one catches anyone who isn't
	// sprinting, a slow one never does, and only fire's speed catches a sprint.
	slopRun      = 9.7
	slopRunEach  = 1.7
	slopRush     = 1.35 // Fire's speed for a slop, which has to find its way: this many times.
	slopRace     = 1.6  // And in its second gear.
	slopWalkPart = .5
)

// Being thrown off walls at fire's speed. That it's by half is from
// docs/plans/mods.md, "Trampoline landings"; the rest is ours. The throw is
// short, so there's speed again for the next wall.
const (
	pingBack  = .5
	pingSteps = StepsPerSecond / 3
	pingRun   = 3.0  // Feet run freely before a wall throws you back again.
	pingInto  = 11.0 // Any less straight at a wall slides along it.
	pingLeast = 8.0  // Any slower afterwards is no throw.
	pingSteer = 4.0  // How hard a thrown runner can steer.
)

// racing says whether fire's speed is on.
func (p *Fighter) racing() bool { return p.Magic == Fire && p.powerLeft > 0 }

// coasting says whether a player has speed to build up or lose, and doesn't just
// go as fast as the keys say.
func (p *Fighter) coasting() bool {
	return !p.Slop && p.dodging == 0 && (p.racing() || math.Hypot(p.Speed.X, p.Speed.Y) > sprintSpeed+1)
}

// quickest is how fast they go with the keys as they are.
func (p *Fighter) quickest(sprint bool) float64 {
	k := 1.0
	if p.Chilled > 0 {
		k = .75
	}
	if p.Slop {
		k *= slopRun + slopRunEach*float64(p.Stats.Coordination)
		if !sprint || p.Ducking {
			return k * slopWalkPart
		}
		if p.racing() && p.FlatOut {
			k *= slopRace
		} else if p.racing() {
			k *= slopRush
		}
		return k
	}
	switch {
	case p.Height < p.Stand || p.sneaks:
		return k * sneakSpeed
	case p.racing() && p.FlatOut && sprint:
		return k * raceSprint
	case p.racing() && p.FlatOut:
		return k * raceSpeed
	case p.racing() && sprint:
		return k * runSprint
	case p.racing():
		return k * runSpeed
	case sprint:
		return k * sprintSpeed
	}
	return k * moveSpeed
}

// race brings the speed of someone with fire's power towards what they'd like,
// building up, sweeping round and braking over a moment. It's also how they
// slow down when the power ends.
func (p *Fighter) race(wish Vec) {
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	if speed < .5 {
		if l := math.Hypot(wish.X, wish.Y); l > 0 { // Off the mark.
			k := min(1, moveSpeed/l)
			p.Speed.X, p.Speed.Y = wish.X*k, wish.Y*k
		} else {
			p.Speed.X, p.Speed.Y = 0, 0
		}
		return
	}
	ax, ay := p.Speed.X/speed, p.Speed.Y/speed
	dx, dy := wish.X-p.Speed.X, wish.Y-p.Speed.Y
	along, across := dx*ax+dy*ay, dy*ax-dx*ay
	along = max(-raceBrake*dt, min(raceGain*dt, along))
	across = max(-raceTurn*dt, min(raceTurn*dt, across))
	p.Speed.X += along*ax - across*ay
	p.Speed.Y += along*ay + across*ax
}

// loud is how far off someone can be heard.
func (p *Fighter) loud() float64 {
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	switch {
	case p.Swung > 0 || p.castWait > castPause/2 || speed > sprintSpeed+1:
		return hearFight
	case speed > moveSpeed+1 || p.thud > 0:
		return hearSprint
	case speed > sneakSpeed+.5:
		return hearMoving
	}
	return 0
}

// Rush is how much the world should seem to fly by: nothing up to a sprint, and
// 1 at the most fire's speed gives.
func (p *Fighter) Rush() float64 {
	return max(0, min(1, (math.Hypot(p.Speed.X, p.Speed.Y)-sprintSpeed)/(raceSprint-sprintSpeed)))
}

// streaks fly past at the edges of the picture at fire's speed.
func (f *front) streaks(p *Fighter, steps int64) {
	rush := p.Rush()
	if rush <= 0 {
		return
	}
	for i := range 44 {
		a := (float64(i) + .7*jag(i)) * 2 * math.Pi / 44
		// Each flies outwards from its own place, over and over.
		k := math.Mod(float64(steps)*.045+float64(i)*.618, 1)
		from := .72 + .5*k // 1 is the edge of the picture, at the middle of each side.
		to := from + (.12+.3*k)*rush
		at := func(a, far float64) Point { return Point{math.Cos(a) * far * f.wide, math.Sin(a) * far / 2} }
		f.shape(Fire.Colour(), rush*(.35+.35*k), at(a, from), at(a-.007, to), at(a+.007, to))
	}
}
