// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// How fast everyone goes, in feet a second. "Walking speed is way too slow",
// "always fast", and with fire's power "it should be like speed racer" (the
// owner, 27 December 2026). The first two are what was agreed then; the rest is
// ours, to change after playing it.
const (
	moveSpeed   = 14.0
	sprintSpeed = 20.0
	sneakSpeed  = 5.0 // "The speed I was walking at was a good stealth speed." Ducking is as slow.
	// raceSpeed is what fire's speed builds up to, and raceSprint is with the
	// sprint on. How quickly it gets there, how hard it can turn, which makes the
	// turns sweep, and how hard it brakes are in feet a second, each second.
	raceSpeed  = 52.0
	raceSprint = 60.0
	raceGain   = 45.0
	raceTurn   = 150.0
	raceBrake  = 110.0
	// A slop goes by its Coordination: one with 2 runs at about 11, one with 4 at
	// about 14, and one with 8 at about 19. So a quick one catches anyone who isn't
	// sprinting, a slow one never does, and only fire's speed catches a sprint.
	slopRun      = 8.0
	slopRunEach  = 1.4
	slopRace     = 1.6 // Fire's speed for a slop, which has to find its way: this many times.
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
		if p.racing() {
			k *= slopRace
		}
		return k
	}
	switch {
	case p.Height < p.Stand || p.sneaks:
		return k * sneakSpeed
	case p.racing() && sprint:
		return k * raceSprint
	case p.racing():
		return k * raceSpeed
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

// streaks are the lines that fly past at the edges of the picture at fire's
// speed.
func (r *Renderer) streaks(p *Fighter, steps int64, wide float64, line func(x0, y0, x1, y1, bright float64, c Colour)) {
	rush := p.Rush()
	if rush <= 0 {
		return
	}
	for i := range 44 {
		a := (float64(i) + .7*jag(i)) * 2 * math.Pi / 44
		sin, cos := math.Sincos(a)
		// Each flies outwards from its own place, over and over.
		k := math.Mod(float64(steps)*.045+float64(i)*.618, 1)
		from := .72 + .5*k // 1 is the edge of the picture, at the middle of each side.
		to := from + (.12+.3*k)*rush
		for n := range 3 { // Each is a thin wedge.
			b := a + float64(n-1)*.006
			line(cos*from*wide, sin*from/2, math.Cos(b)*to*wide, math.Sin(b)*to/2, rush*(.55+.45*k), Fire.Colour())
		}
	}
}
