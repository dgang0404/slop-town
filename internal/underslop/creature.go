// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Creature is a slop. It fights and moves by the same rules as a player: each
// step it only chooses its keys, by what it can see.
type Creature struct {
	Fighter
	Home int // The area whose lair it came from.

	awake    bool
	prey     int // The ID of whom it's after.
	lastSeen Vec
	lost     int // Steps since it saw them.
	stuck    int
	was      Vec
	aside    int // Steps left of going round something.
	left     bool
	thought  int // Steps before it thinks about attacking again.
	winding  bool
}

// The Pursuer, grade 1, fire: docs/plans/mods.md, "First stat choices for all 30
// slops" and "How much practice a slop gives". It sprints after people, and can
// be drawn round a corner and faced alone.
var pursuer = Stats{Strength: 4, Intellect: 2, Coordination: 4, Perception: 2, Fighting: 1, Magic: 0}

const gradeOne = 3 // Its health, and its shield.

// How it behaves. The plan gives its manner and not these numbers; they're ours.
const (
	noticeReach = 100.0
	giveUp      = 6 * StepsPerSecond // How long it looks for someone it can't see.
	sprintFrom  = 25.0               // It uses fire's speed for further than this.
	throwFrom   = 8.0                // It throws fire from between these.
	throwTo     = 60.0
)

// hatch puts a slop at the lair of each area that hasn't had its slop beaten.
func (g *Game) hatch() {
	for _, l := range g.ground {
		if g.done[l.n] || len(l.world.Map.Lairs) == 0 {
			continue
		}
		out := false
		for i := range g.Creatures {
			out = out || g.Creatures[i].Home == l.n
		}
		s := l.world.Map.Lairs[0]
		if out || !g.fits(nil, s.At.X, s.At.Y, s.At.Z, standHeight) {
			continue
		}
		g.nextID++
		c := Creature{Fighter: standAt(s), Home: l.n, was: s.At}
		c.arm(pursuer, gradeOne, gradeOne, Fire)
		c.ID, c.Slop, c.Area = g.nextID, true, l.n
		g.Creatures = append(g.Creatures, c)
	}
}

// sweep takes away slops that have burst, or been left far behind.
func (g *Game) sweep() {
	kept := g.Creatures[:0]
	for _, c := range g.Creatures {
		if c.Health <= 0 {
			g.done[c.Home] = true
		} else if g.area(c.Area) != nil {
			kept = append(kept, c)
		}
	}
	g.Creatures = kept
}

// think chooses a slop's keys for a step.
func (g *Game) think(c *Creature) Input {
	var in Input
	var prey *Fighter
	best := noticeReach
	for i := range g.Players {
		p := &g.Players[i]
		if d := p.Feet.sub(c.Feet).length(); p.Health > 0 && d < best && g.sees(c.eyeAt(), p.eyeAt()) {
			best, prey = d, p
		}
	}
	down(&c.thought)
	if prey != nil {
		if !c.awake {
			c.thought = StepsPerSecond / 2 // A moment to take it in.
		}
		c.awake, c.prey, c.lastSeen, c.lost = true, prey.ID, prey.Feet, 0
	} else if c.awake {
		if c.lost++; c.lost > giveUp {
			c.awake, c.winding = false, false
		}
	}
	if !c.awake {
		in.Look = 60 // Idling: it looks slowly about.
		return in
	}

	aim := c.lastSeen.add(Vec{0, 0, 3})
	if prey != nil {
		aim = prey.Feet.add(Vec{0, 0, prey.Height * .6})
	}
	d := aim.sub(c.eyeAt())
	flat := math.Hypot(d.X, d.Y)
	facing := Turn(math.Round(math.Atan2(d.X, d.Y) / (2 * math.Pi) * float64(fullTurn)))
	in.Tilt = Turn(math.Round(math.Atan2(d.Z, flat)/(2*math.Pi)*float64(fullTurn))) - c.Tilt
	turn := (facing-c.Face+fullTurn/2)&(fullTurn-1) - fullTurn/2
	in.Look = max(-900, min(900, turn)) // At most 300 degrees a second.

	reach := math.Inf(1)
	if prey != nil {
		reach = prey.Feet.sub(c.Feet).length()
	}
	if reach > c.Reach*.85 && (prey != nil || flat > 1.5) {
		in.Forward, in.Run = 1, true
	}
	if prey == nil && flat <= 1.5 {
		in.Look = 400 // Where did they go?
	}

	// Going nowhere, or about to go over an edge it couldn't jump back up: go
	// round one side, and then the other if that's no good either.
	if in.Forward != 0 {
		moved := c.Feet.sub(c.was).length() > 1
		if moved {
			c.was, c.stuck = c.Feet, 0
		} else {
			c.stuck++
		}
		blocked := c.stuck > StepsPerSecond/3
		if c.aside > 0 {
			if blocked || g.edgeAhead(c, facing+c.sideways(), aim.Z) {
				c.left, c.aside, c.stuck = !c.left, 60, 0
			}
		} else if blocked || g.edgeAhead(c, facing, aim.Z) {
			c.aside, c.stuck = 45, 0
			in.Jump = blocked
		}
	}
	if c.aside > 0 {
		c.aside--
		in.Forward, in.Side = 0, 1
		if c.left {
			in.Side = -1
		}
		in.Jump = in.Jump || c.stuck == 10
	}
	if prey == nil {
		return in
	}

	straight := within(turn, 1200)
	if best > sprintFrom && straight && c.powerLeft == 0 && c.powerWait == 0 {
		in.Power = !c.last.Power
	}
	// A heavy blow is held for half a second, which gives warning.
	if c.winding {
		in.Swing = c.Held < heavySteps
		c.winding = in.Swing
		return in
	}
	if c.attackWait > 0 || c.thought > 0 || !straight {
		return in
	}
	if reach <= c.Reach {
		if g.dice.IntN(3) == 0 {
			in.Swing, c.winding = true, true
		} else {
			in.Swing = !c.last.Swing
		}
	} else if best > throwFrom && best < throwTo {
		c.thought = StepsPerSecond
		in.Cast = c.Shield > 0 && g.dice.IntN(3) == 0
	}
	return in
}

func (c *Creature) sideways() Turn {
	if c.left {
		return -quarterTurn
	}
	return quarterTurn
}

// edgeAhead says whether a slop on the ground would soon run over an edge too
// high to jump back up, when whoever it's after isn't down there.
func (g *Game) edgeAhead(c *Creature, way Turn, aim float64) bool {
	if !c.Grounded {
		return false
	}
	sin, cos := way.sincos()
	f := Fighter{Feet: Vec{c.Feet.X + 3*sin, c.Feet.Y + 3*cos, c.Feet.Z}, Height: standHeight, Grounded: true}
	z, _ := g.floor(&f, stepUp)
	return z < c.Feet.Z-jumpHeight && aim > z+standHeight+1
}
