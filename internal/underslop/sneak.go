// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Sneaking is slow, low and quiet, and being noticed is a check and never a
// fixed distance (docs/plans/mods.md, "Sneaking in the underslop"). Whenever the
// sneaker or a slop goes a stride, the slop rolls its perception against the
// sneaker's coordination. It's easier the nearer it is, the more it faces them
// and the more of them it can see, and harder if they keep still, stop now and
// then or use cover. A spell, a blow or a landing gives them away. The speed is
// the owner's ("a good stealth speed", 27 December 2026); the numbers of the
// check are ours, to change after playing it.
const (
	sneakHeight = 4.5
	sneakEye    = 4.1
	sneakStride = 3.0 // Feet for each roll.

	sneakTarget  = 21 // What the roll has to come to, before the sneaker's coordination.
	sneakStill   = 4  // Added to it when they aren't moving.
	sneakClearly = 5  // Over by this much, and it sees them for sure.
	sneakFacing  = 10 // The most that facing them adds. Nothing with its back turned.
	sneakCover   = 2  // Taken off for each third of them it can't see.
	sneakUnseen  = 4  // Taken off for only hearing them, which it can't from any further than:
	sneakHeard   = 10.0

	// After this many strides without stopping each stride adds 1, up to the most,
	// until they stop for the rest.
	sneakSteady = 5
	sneakMost   = 3
	sneakRest   = StepsPerSecond

	// waryFor is how long a suspicious slop stops and looks. Another good roll in
	// that time and it has them.
	waryFor = 4 * StepsPerSecond
	// knowsFor is how long a slop that can't see someone for sure still would if
	// they came back into view.
	knowsFor = 2 * StepsPerSecond
	thudFor  = StepsPerSecond / 4
	thudDrop = 1.5
)

// nearness is what each distance in feet adds to a slop's roll.
var nearness = [...]struct {
	feet float64
	adds int
}{{5, 6}, {10, 4}, {20, 1}, {30, -3}, {50, -7}, {75, -11}, {noticeReach, -15}}

// noticing is a slop's side of it, for each player.
type noticing struct {
	wary  int   // Steps left of suspicion.
	where Vec   // What it's looking at.
	knew  int64 // The step it last had them for sure, and nought for never.
}

// Sneaking says whether they're keeping low and quiet.
func (p *Fighter) Sneaking() bool { return p.sneaks && p.Grounded }

// knows says whether a slop has noticed a player for sure and not lost them.
func (g *Game) knows(c *Creature, i int) bool {
	n := &c.noticing[i]
	return n.knew > 0 && g.Steps-n.knew < knowsFor
}

// inSight is how many thirds of a player a slop has a clear line to.
func (g *Game) inSight(c *Creature, p *Fighter) int {
	thirds := 0
	for _, up := range []float64{.95, .55, .15} {
		if g.sees(c.eyeAt(), p.Feet.add(Vec{0, 0, p.Height * up})) {
			thirds++
		}
	}
	return thirds
}

// strides counts how far everyone has gone, and has the slops roll for whoever
// is sneaking. If neither has moved, nothing changes.
func (g *Game) strides() {
	anyone := false
	for i := range g.Players {
		p := &g.Players[i]
		p.stepped = false
		if !p.Sneaking() || p.Health <= 0 {
			p.strode, p.strides = 0, 0
			continue
		}
		anyone = true
		if d := math.Hypot(p.Speed.X, p.Speed.Y) * dt; d > 0 {
			p.kept = 0
			if p.strode += d; p.strode >= sneakStride {
				p.strode -= sneakStride
				p.strides++
				p.stepped = true
			}
		} else if p.kept++; p.kept >= sneakRest {
			p.strides = 0
		}
	}
	for i := range g.Creatures {
		c := &g.Creatures[i]
		c.stepped = false
		if c.strode += math.Hypot(c.Speed.X, c.Speed.Y) * dt; c.strode >= sneakStride {
			c.strode, c.stepped = 0, true
		}
		for k := range c.noticing {
			down(&c.noticing[k].wary)
		}
	}
	if !anyone || g.quiet {
		return
	}
	for i := range g.Players {
		p := &g.Players[i]
		if p.Health <= 0 || !p.Sneaking() {
			continue
		}
		for j := range g.Creatures {
			if c := &g.Creatures[j]; c.Health > 0 && (p.stepped || c.stepped) && !g.knows(c, i) {
				g.spot(c, i)
			}
		}
	}
}

// spot is one roll of a slop's perception against somebody sneaking.
func (g *Game) spot(c *Creature, i int) {
	p, n := &g.Players[i], &c.noticing[i]
	gap := p.Feet.sub(c.Feet).length()
	if gap > noticeReach {
		return
	}
	thirds := g.inSight(c, p)
	if thirds == 0 && gap > sneakHeard {
		return
	}
	adds := c.Stats.Perception / 2
	for _, near := range nearness {
		if gap <= near.feet {
			adds += near.adds
			break
		}
	}
	if thirds == 0 {
		adds -= sneakUnseen
	} else {
		off := math.Abs(float64(c.bearing(p.Feet))) / float64(fullTurn/2) // 0 dead ahead, 1 behind.
		adds += int(math.Round(sneakFacing*(1-off))) - sneakCover*(3-thirds)
	}
	adds += max(0, min(sneakMost, p.strides-sneakSteady))
	target := sneakTarget + p.Stats.Coordination/2
	if !p.stepped {
		target += sneakStill
	}
	switch over := g.roll() + adds - target; {
	case over < 0:
	case over >= sneakClearly || n.wary > 0:
		n.knew = g.Steps
	default:
		n.wary, n.where = waryFor, p.Feet
	}
}

// suspects gives the place a slop with nobody to go for has stopped to look at.
func (c *Creature) suspects() (Vec, bool) {
	for i := range c.noticing {
		if n := &c.noticing[i]; n.wary > 0 {
			return n.where, true
		}
	}
	return Vec{}, false
}

// How noticed a player is.
const (
	Unnoticed = iota
	Suspected
	Noticed
)

// Notice is how noticed a player is by the slops, for the eye on the screen.
func (g *Game) Notice(i int) int {
	most := Unnoticed
	for j := range g.Creatures {
		c := &g.Creatures[j]
		if c.Health <= 0 {
			continue
		}
		if c.awake && c.prey == i && g.Steps-c.noticed < knowsFor {
			return Noticed
		}
		if c.noticing[i].wary > 0 {
			most = Suspected
		}
	}
	return most
}

// Faces says whether a player has a slop in sight, near enough to matter.
func (g *Game) Faces(i int) bool {
	p := &g.Players[i]
	for j := range g.Creatures {
		c := &g.Creatures[j]
		if to := c.eyeAt().sub(p.eyeAt()); c.Health > 0 && to.length() < facesNear && within(p.bearing(c.Feet), frontWidth) && g.sees(p.eyeAt(), c.eyeAt()) {
			return true
		}
	}
	return false
}

const facesNear = 70.0 // Feet. Ours.

// A first blow from someone unnoticed is reckoned as the town's is
// (internal/simulation/brawl_unseen.go): as easy to land as from a flank and
// counted once with it, with no guard up in time, and half as much harm again.
const unseenHarder = 3 // Halves.

// unnoticed says whether somebody hadn't noticed anyone at a step, or since.
func (g *Game) unnoticed(o *Fighter, step int64) bool {
	c := g.creature(o.ID)
	return c != nil && (!c.awake || c.woke > step)
}
