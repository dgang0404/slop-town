// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// The two bounces that take some doing, both the owner's (27 December 2026):
// "when you fall you should be able to jump to trampoline jump", and off a wall
// at fire's speed "it needs to take you the other way and automatically switch
// you to looking the way you got bounced". The numbers are ours, to change after
// playing it. The plain bounce off the ground is in fall.
const (
	springEarly  = 9    // Steps before landing that a press still counts: 0.15 seconds.
	springLate   = 6    // And after it.
	springMost   = 48.0 // The highest one goes, enough for any roof, unless the plain bounce is higher.
	springClear  = 6.0  // And never nearer than this to the top of the highest thing there is.
	springSquash = 1.6  // How far the eye dips, in feet.

	// A runner thrown off a wall keeps this much of their speed, and is never
	// slower than a sprint. A slop is thrown back as it always was.
	pingBack     = .9
	pingBackSlop = .5
	pingSteps    = StepsPerSecond / 3
	pingRun      = 3.0  // Feet run freely before a wall throws you back again.
	pingInto     = 11.0 // Any less straight at a wall slides along it.
	pingLeast    = 8.0  // Any slower afterwards is no throw.
	pingSteer    = 4.0  // How hard a thrown runner can steer.
	pingLift     = 1.0  // How high it lifts them, in feet.
	// Throws this few steps apart are close together. After two of those the view
	// stops turning and half the speed goes, so that nobody's shaken about in a
	// corner or a narrow way.
	pingClose = StepsPerSecond / 2
	pingShake = 2
	pingCalm  = StepsPerSecond * 3 / 2 // Without another for this long, the view turns again.

	swingFor  = StepsPerSecond / 5     // How long the view takes to turn.
	swingFrom = Turn(65536 * 40 / 360) // Less of a change than this and it stays.
)

// springs keeps an eye on the jump key for a bounce that's well timed: pressed a
// little before landing, or a little after, or held.
func (g *Game) springs(p *Fighter, in Input) {
	down(&p.pressed)
	pressed := in.Jump && !p.last.Jump
	p.holds = in.Jump
	if p.Flying() {
		p.pressed, p.late = 0, 0
		return
	}
	if pressed && p.late > 0 && !p.Grounded {
		p.Speed.Z += p.lift
		p.late = 0
		g.sprung(p)
		return
	}
	if pressed {
		p.pressed = springEarly + 1
	}
	down(&p.late)
}

// spring is how fast someone goes up from landing after a drop: by the plain
// bounce, which they get anyway, and by jumping with it, which is the speed of
// the bounce and of a jump together.
func (g *Game) spring(p *Fighter, drop float64) (plain, timed float64) {
	plain = math.Sqrt(2 * gravity * drop * bounceBack)
	most := springMost
	if w := g.area(p.Area); w != nil {
		most = min(most, w.highest-springClear-p.Feet.Z)
	}
	timed = min(plain+math.Sqrt(2*gravity*jumpHeight), math.Sqrt(2*gravity*max(0, most)))
	return plain, max(plain, timed)
}

func (g *Game) sprung(p *Fighter) {
	p.pressed = 0
	p.Eye = max(.5, p.Eye-springSquash)
	g.show(sight{what: sightSpring, at: p.Feet.add(Vec{0, 0, .1})})
}

// pingOff throws someone running with fire's speed back off a wall, the way a
// ball would go, and turns them to look that way if they like it to. Without that
// speed a wall is only a wall.
func (g *Game) pingOff(p *Fighter, nx, ny float64) {
	into := -(p.Speed.X*nx + p.Speed.Y*ny)
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	run := p.free
	p.free = 0
	soon := p.thrown > pingCalm-pingClose
	back := pingBack
	if p.Slop || soon && p.throws >= pingShake {
		back = pingBackSlop
	}
	if !p.racing() || p.dodging > 0 || into <= pingInto || run < pingRun || speed*back <= pingLeast {
		if p.ping > 0 || p.coasting() && into > 0 { // Along it, then.
			p.Speed.X, p.Speed.Y, p.ping = p.Speed.X+into*nx, p.Speed.Y+into*ny, 0
		}
		return
	}
	if soon {
		p.throws++
	} else if p.thrown == 0 || p.throws <= pingShake {
		p.throws = 1
	}
	p.thrown = pingCalm
	was := p.Speed
	x, y := p.Speed.X+2*into*nx, p.Speed.Y+2*into*ny
	l := math.Hypot(x, y)
	if speed *= back; back == pingBack {
		speed = max(speed, min(l, sprintSpeed))
	}
	p.Speed.X, p.Speed.Y, p.ping = x/l*speed, y/l*speed, pingSteps
	if p.Slop {
		return
	}
	if p.Grounded {
		p.Grounded, p.Peak, p.Bounces = false, p.Feet.Z, 0
		p.Speed.Z = math.Sqrt(2 * gravity * pingLift)
	}
	g.show(sight{what: sightSpring, at: p.Feet.add(Vec{-nx * .8, -ny * .8, 3}), from: Vec{nx, ny, 0}})
	p.swing = 0
	if !p.follows || p.throws > pingShake {
		return
	}
	heading := func(v Vec) Turn { return Turn(math.Round(math.Atan2(v.X, v.Y) / (2 * math.Pi) * float64(fullTurn))) }
	to := heading(p.Speed)
	if turn := shortest(to - heading(was)); turn < swingFrom && turn > -swingFrom {
		return
	}
	p.swingBy, p.swing = shortest(to-p.Face), swingFor
}

// shortest is a turn by the shorter way round.
func shortest(t Turn) Turn { return (t+fullTurn/2)&(fullTurn-1) - fullTurn/2 }

// swung is how much of a turn of the view has been made, with so many steps of it
// left: gently off and gently to rest.
func (p *Fighter) swung(left float64) float64 {
	k := 1 - left/swingFor
	return float64(p.swingBy) * k * k * (3 - 2*k)
}

// swingOn turns the view a step further. The mouse turns it as well.
func (p *Fighter) swingOn() {
	if p.swing > 0 {
		was := math.Round(p.swung(float64(p.swing)))
		p.swing--
		p.Face = (p.Face + Turn(math.Round(p.swung(float64(p.swing)))-was)) & (fullTurn - 1)
	}
}
