// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
)

// The rules' numbers. Those marked "plan" are in docs/plans/mods.md, under
// "Movement and melee in both views" and "Trampoline landings".
const (
	jumpHeight = 4.0  // Plan: a jump rises 4 feet above where it began.
	gravity    = 32.0 // Plan: falling speeds up by 32 feet per second squared.
	bounceBack = 0.5  // Plan: a bounce rises half the distance just fallen.
	settleDrop = 4.0  // Plan: a drop of 4 feet or less just lands.
	// MaxPlayers is how many can play at once. Plan: "Built for one to four".
	MaxPlayers = 4
)

// The numbers the plan doesn't give. These are ours, chosen to suit the plan's
// speeds, and are free to change after playing it.
const (
	// StepsPerSecond is the fixed step the rules run at, whatever the frame rate.
	StepsPerSecond = 60
	bodyRadius     = 1.0
	standHeight    = 6.0
	standEye       = 5.5
	duckHeight     = 3.0
	duckEye        = 2.6
	stepUp         = 1.5               // The tallest stair walked up or down without a jump.
	eyeSpeed       = 12.0              // How fast the eye rises and sinks when ducking or on stairs.
	maxTilt        = quarterTurn - 182 // Straight up or down, less one degree.
	lostBelow      = 50.0              // Falling this far under a map puts you back at your start.
)

const (
	dt       = 1.0 / StepsPerSecond
	hair     = 1e-6 // Rounding allowed when two heights should be the same.
	mostMove = bodyRadius / 2
)

// Turn is an angle in 65536ths of a full turn, clockwise from north when it's
// a direction to face and upward when it's a tilt. Whole numbers keep every
// computer's answer the same.
type Turn int32

const (
	fullTurn    Turn = 1 << 16
	quarterTurn Turn = fullTurn / 4
)

// Degrees makes a Turn.
func Degrees(d float64) Turn { return Turn(math.Round(d * float64(fullTurn) / 360)) }

func (t Turn) sincos() (float64, float64) {
	return math.Sincos(float64(t) * (2 * math.Pi / float64(fullTurn)))
}

// Input is what one player asks for in one step.
type Input struct {
	// Forward and Side are 1, 0 or -1: forward or back, right or left.
	Forward, Side int8
	Run           bool
	Jump          bool
	Duck          bool
	Sneak         bool // For as long as it's on.
	Cast          bool // One spell for each press.
	// Swing is held to ready a blow and let go to strike.
	Swing bool
	Guard bool // Held.
	Dodge bool
	// Power uses the power of the magic in hand. The teleport is aimed while
	// it's held and happens when it's let go.
	Power bool
	// LetGo drops a readied blow or an aimed teleport without doing it, as after
	// a pause.
	LetGo bool
	// Magic changes to a kind of magic, and Next to the next of the six in the
	// ring's keys. NoMagic is no change.
	Magic Magic
	Next  bool
	// DrinkHealth and DrinkShield open a potion.
	DrinkHealth, DrinkShield bool
	// Follows has the view turn the way a wall throws them, for as long as it's on.
	Follows bool
	// Look and Tilt are how far to turn right and up since the last step.
	Look, Tilt Turn
}

// Fighter is anyone in the game, player or slop: where they are and what
// they're doing. The same rules hold for them all.
type Fighter struct {
	Feet   Vec // The middle of the ground under them.
	Speed  Vec // In feet a second.
	Face   Turn
	Tilt   Turn
	Height float64 // How tall they are now, less when ducking.
	Stand  float64 // How tall they are standing, and where their eye is then.
	EyeUp  float64
	// Tall and Girth are what can be hit: how tall they look, and how far from
	// the middle to the side.
	Tall, Girth float64
	Eye         float64 // How high their eye is above their feet.
	Grounded    bool
	Ducking     bool
	// Peak is the highest the feet have been since leaving the ground, so a
	// landing knows how far they fell.
	Peak float64
	// Bounces counts the bounces since they last stood still on the ground.
	Bounces int
	// Area is the number of the area they're in.
	Area int
	Combat
	// sneaks is whether they're sneaking now, stepped whether they went a stride
	// this step, strode how far they are through the next, strides how many since
	// they last stopped for a while, and kept how long they've stopped.
	sneaks, stepped bool
	strode          float64
	strides, kept   int
	thud            int   // Steps left of the noise of a landing.
	last            Input // The step before, to tell a press from a hold.
	// free is how far they've gone since anything was last in the way.
	free float64
	// ping is how many steps are left of being thrown back off a wall.
	ping int
	// thrown counts down from one of those, and throws is how many there have been close
	// together. The view turns by swingBy, with so many steps left in swing, if
	// follows is on.
	thrown  int
	throws  int
	swingBy Turn
	swing   int
	follows bool
	// For a well-timed jump on landing: steps left of a press that's waiting for
	// it, whether the key is down, and for how long after a plain bounce a press
	// still adds lift.
	pressed, late int
	holds         bool
	lift          float64
}

// Game is one go. The same land, seed and inputs always give the same game.
// Everyone in a browser runs the same WebAssembly, so rounding is the same for
// them all; a build for another kind of processor may round the last digit
// another way.
type Game struct {
	// Seed is for everything drawn by chance.
	Seed    int64
	Steps   int64
	Players []Fighter
	// Reached is how many areas anyone has come into, the first included. An
	// area is reached when someone's feet are first past its entrance; the
	// passage leading to it doesn't count.
	Reached int
	// Err says why an area couldn't be made ready. The game shouldn't go on.
	Err error

	// Creatures are the slops about, and Beaten is how many have been burst.
	Creatures []Creature
	Beaten    int
	// Over says every player is out of health.
	Over bool

	land   Land
	ground []loaded // In order, the areas near anyone.
	ahead  []loaded // Areas made ready early, or kept a little longer.
	making *maker
	ended  bool // There are no more areas further on.
	worlds []*World
	find   finder
	close  []*Solid
	bodies []*Fighter // Everyone who takes up room.
	dice   *rand.Rand
	shots  []shot
	casts  []volley
	nextID int
	sights []sight
	groups []*group
	quiet  bool    // The slops take no notice of anyone.
	tracks []track // Where each player was last noticed.
	// peopled are the areas with their slops put in, and burstIn marks which of
	// each area's have burst.
	peopled  map[int]bool
	burstIn  map[int]uint64
	slopCast [kindsOfMagic]int64 // When a slop last threw each kind.
	points   int
}

// NewGame puts one to four players at the starts of a land's first area.
func NewGame(land Land, seed int64, players int) (*Game, error) {
	return newGame(land, seed, players, nil)
}

// newGame can be handed the first area already made.
func newGame(land Land, seed int64, players int, ready *World) (*Game, error) {
	if players < 1 || players > MaxPlayers {
		return nil, fmt.Errorf("%d players, not 1 to %d", players, MaxPlayers)
	}
	g := &Game{Seed: seed, Reached: 1, land: land, Players: make([]Fighter, players),
		dice: newDice(seed), tracks: make([]track, players), peopled: map[int]bool{}, burstIn: map[int]uint64{}}
	if ready != nil {
		g.ahead = []loaded{{0, ready}}
	}
	if err := g.makeReady(); err != nil {
		return nil, err
	}
	first := g.area(0)
	if first == nil {
		return nil, errors.New("the land has no first area")
	}
	starts := first.Map.Starts
	if len(starts) < players {
		return nil, fmt.Errorf("the map %q has %d starts for %d players", first.Map.Name, len(starts), players)
	}
	g.Players = g.Players[:0]
	for i := range players {
		s := starts[i]
		g.gather()
		if !g.fits(nil, s.At.X, s.At.Y, s.At.Z, standHeight) {
			return nil, fmt.Errorf("start %d of the map %q is on top of another", i, first.Map.Name)
		}
		p := newPlayer(s)
		g.nextID++
		p.ID = g.nextID
		g.Players = append(g.Players, p)
	}
	g.gather()
	g.hatch()
	return g, nil
}

// Points for the score, settled for now in docs/plans/arcade-underslop.md as
// something for each slop and each new area. The sizes are ours.
const (
	slopPoints = 10 // Grade 1; it doubles with each grade.
	areaPoints = 10
)

// Score is the points so far.
func (g *Game) Score() int { return g.points + (g.Reached-1)*areaPoints }

func newDice(seed int64) *rand.Rand { return rand.New(rand.NewPCG(uint64(seed), 0x510b)) }

func newPlayer(s Start) Fighter {
	p := standAt(s)
	p.arm(arcadeStats, playerHealth, playerShield, Fire)
	p.Hold(Sword)
	p.HealthPotions, p.ShieldPotions = healthPotions, shieldPotions
	return p
}

func standAt(s Start) Fighter {
	return Fighter{Feet: s.At, Face: s.Face & (fullTurn - 1), Height: standHeight, Eye: standEye, Stand: standHeight, EyeUp: standEye, Tall: standHeight, Girth: bodyRadius, Peak: s.At.Z, Grounded: true}
}

// gather lists everyone who takes up room: those still in the fight.
func (g *Game) gather() {
	g.bodies = g.bodies[:0]
	for i := range g.Players {
		if p := &g.Players[i]; p.Health > 0 {
			g.bodies = append(g.bodies, p)
		}
	}
	for i := range g.Creatures {
		if c := &g.Creatures[i]; c.Health > 0 {
			g.bodies = append(g.bodies, &c.Fighter)
		}
	}
}

// Step moves the game on by one fixed step, one input for each player in
// order. A missing input is a player doing nothing.
func (g *Game) Step(inputs []Input) {
	if g.Over {
		g.age()
		g.Steps++
		return
	}
	g.gather()
	for i := range g.Players {
		var in Input
		if i < len(inputs) {
			in = inputs[i]
		}
		if p := &g.Players[i]; p.Health > 0 {
			g.act(p, in)
			g.returnLost(p, i)
		}
	}
	for i := range g.Creatures {
		if c := &g.Creatures[i]; c.Health > 0 {
			g.act(&c.Fighter, g.think(c))
			if c.Grade == 5 && (g.Steps+int64(c.ID))%4 == 0 {
				g.drawIn(c)
			}
		}
	}
	g.strides()
	g.fly()
	g.age()
	g.arrive()
	g.sweep()
	g.findWays()
	g.prepare()
	g.Steps++
}

// act is one step for one fighter: what they do, then where they go.
func (g *Game) act(p *Fighter, in Input) {
	p.Face, p.Tilt = turned(p, in.Look, in.Tilt)
	p.follows = in.Follows
	p.swingOn()
	down(&p.thrown)
	g.fight(p, in)
	g.move(p, in)
	p.last = in
}

// returnLost puts someone who has fallen out of the world back at the start of
// their area, no worse off. It shouldn't be possible to.
func (g *Game) returnLost(p *Fighter, i int) {
	if here := g.area(p.Area); here != nil && p.Feet.Z < g.lowest()-lostBelow && i < len(here.Map.Starts) {
		s := standAt(here.Map.Starts[i])
		p.Feet, p.Speed, p.Peak, p.Grounded, p.Bounces = s.Feet, Vec{}, s.Peak, true, 0
	}
}

func turned(p *Fighter, look, tilt Turn) (Turn, Turn) {
	return (p.Face + look) & (fullTurn - 1), max(-maxTilt, min(maxTilt, p.Tilt+tilt))
}

func (g *Game) move(p *Fighter, in Input) {
	g.springs(p, in)
	jump := p.pressed > 0 && p.Grounded && !p.Flying()

	// Duck on the ground only, and stand again as soon as there's room.
	p.sneaks = in.Sneak && !p.Flying()
	if low := min(sneakHeight, p.Stand); in.Duck && p.Grounded && !jump && !p.Flying() {
		p.Ducking, p.Height = true, min(duckHeight, p.Stand)
	} else if p.sneaks && p.Grounded && !jump && g.fits(p, p.Feet.X, p.Feet.Y, p.Feet.Z, low) {
		p.Ducking, p.Height = false, low
	} else if p.Height < p.Stand && g.fits(p, p.Feet.X, p.Feet.Y, p.Feet.Z, p.Stand) {
		p.Ducking, p.Height = false, p.Stand
	}

	// Steering works in the air too. With no key held there, keep going.
	f, s := float64(sign(in.Forward)), float64(sign(in.Side))
	var wish Vec
	if f != 0 || s != 0 {
		speed := p.quickest(in.Run) / math.Sqrt(f*f+s*s)
		sin, cos := p.Face.sincos()
		wish = Vec{(sin*f + cos*s) * speed, (cos*f - sin*s) * speed, 0}
	}
	switch {
	case p.dodging > 0:
		p.dodging-- // The speed was set as it began.
		if p.dodging == 0 {
			p.Speed.X, p.Speed.Y = 0, 0
		}
	case p.ping > 0:
		if p.ping--; p.swing == 0 { // Until the view is round, the keys mean the old way.
			g.steerPing(p, wish)
		}
	case p.coasting():
		if wish != (Vec{}) || p.Grounded {
			p.race(wish)
		}
	case wish != Vec{} || p.Grounded || p.Flying():
		p.Speed.X, p.Speed.Y = wish.X, wish.Y
	}

	if jump {
		p.pressed = 0
		p.Grounded, p.Peak, p.Bounces = false, p.Feet.Z, 0
		p.Speed.Z = math.Sqrt(2 * gravity * jumpHeight)
	}

	before := p.Feet
	if p.Flying() {
		g.hover(p, in)
	} else {
		g.across(p)
		if p.Grounded {
			g.keepToGround(p, before)
		} else {
			g.fall(p, before)
		}
	}

	eye := p.EyeUp
	if p.Ducking {
		eye = duckEye
	} else if p.Height < p.Stand {
		eye = sneakEye
	}
	if p.Grounded {
		// A stair moves the feet at once, and the eye follows smoothly.
		p.Eye -= p.Feet.Z - before.Z
	}
	most := eyeSpeed * dt
	p.Eye += max(-most, min(most, eye-p.Eye))
	p.Eye = max(0.5, min(p.Height-0.1, p.Eye))
}

// steerPing turns someone thrown back off a wall toward where they'd like to
// go, without changing their speed.
func (g *Game) steerPing(p *Fighter, wish Vec) {
	speed, want := math.Hypot(p.Speed.X, p.Speed.Y), math.Hypot(wish.X, wish.Y)
	if want == 0 || speed == 0 {
		return
	}
	x := p.Speed.X/speed + wish.X/want*pingSteer*dt
	y := p.Speed.Y/speed + wish.Y/want*pingSteer*dt
	if l := math.Hypot(x, y); l > .01 {
		p.Speed.X, p.Speed.Y = x/l*speed, y/l*speed
	}
}

// hover is one step of gas flight. Going up or down shares the speed with going
// along, and with no key held it stays where it is.
func (g *Game) hover(p *Fighter, in Input) {
	along, up := p.quickest(in.Run), climbSpeed
	if p.Chilled > 0 {
		up *= .75
	}
	climb := 0.0
	if in.Jump {
		climb = up
	}
	if in.Duck {
		climb -= up
	}
	if climb != 0 && (p.Speed.X != 0 || p.Speed.Y != 0) && p.dodging == 0 {
		a, b := math.Hypot(p.Speed.X, p.Speed.Y)/along, 1.0
		share := 1 / math.Sqrt(a*a+b*b)
		p.Speed.X, p.Speed.Y, climb = p.Speed.X*share, p.Speed.Y*share, climb*share
	}
	p.Grounded, p.Speed.Z, p.Bounces = false, 0, 0
	g.across(p)
	if z, _ := g.floor(p, hair); z > p.Feet.Z && g.fits(p, p.Feet.X, p.Feet.Y, z, p.Height) {
		p.Feet.Z = z // Over ground that slopes up.
	}
	if climb > 0 {
		p.Feet.Z = max(p.Feet.Z, min(p.Feet.Z+climb*dt, g.ceiling(p)-p.Height))
	} else if climb < 0 {
		to := p.Feet.Z + climb*dt
		if z, _ := g.floor(p, hair); z >= to { // Down on the ground: landed.
			p.Feet.Z, p.Grounded = z, true
			p.endPower(false)
		} else {
			p.Feet.Z = to
		}
	}
	p.Peak = p.Feet.Z
}

func (g *Game) lowest() float64 {
	z := math.Inf(1)
	for _, l := range g.ground {
		z = min(z, l.world.lowest)
	}
	return z
}

func sign(v int8) int8 { return max(-1, min(1, v)) }

// across moves a player over the ground, sliding along whatever is in the way.
func (g *Game) across(p *Fighter) {
	mx, my := p.Speed.X*dt, p.Speed.Y*dt
	if p.Grounded {
		// Distance is measured along the path, so a ramp takes longer.
		if s := g.standingOn(p); s != nil && s.sloped() && (mx != 0 || my != 0) {
			rise := (mx*s.SlopeX + my*s.SlopeY) / math.Hypot(mx, my)
			slow := 1 / math.Sqrt(1+rise*rise)
			mx, my = mx*slow, my*slow
		}
	}
	parts := int(math.Ceil(math.Hypot(mx, my) / mostMove))
	for range parts {
		x, y := p.Feet.X+mx/float64(parts), p.Feet.Y+my/float64(parts)
		free := false
		wasX, wasY := p.Feet.X, p.Feet.Y
		var wx, wy, most float64
		for range 6 {
			nx, ny, deep, wall := g.deepest(p, x, y)
			if deep <= 0 {
				free = true
				break
			}
			if wall && deep > most {
				wx, wy, most = nx, ny, deep
			} else if into := -(p.Speed.X*nx + p.Speed.Y*ny); !wall && into > 0 && p.coasting() {
				p.Speed.X, p.Speed.Y = p.Speed.X+into*nx, p.Speed.Y+into*ny // Someone's in the way.
			}
			x, y = x+nx*(deep+1e-7), y+ny*(deep+1e-7)
		}
		if free {
			p.Feet.X, p.Feet.Y = x, y
		}
		if most > 0 {
			g.pingOff(p, wx, wy)
		} else {
			p.free += math.Hypot(p.Feet.X-wasX, p.Feet.Y-wasY)
		}
		if !free || p.ping == pingSteps {
			return
		}
	}
}

// nearest is the closest point of a solid to a place, seen from above, with
// the way out of it and how far away its side is (negative when inside).
func (s *Solid) nearest(x, y float64) (cx, cy, nx, ny, away float64) {
	n := len(s.Corners)
	best, side := math.Inf(1), math.Inf(-1)
	for i, a := range s.Corners {
		b := s.Corners[(i+1)%n]
		ex, ey := b.X-a.X, b.Y-a.Y
		l := math.Hypot(ex, ey)
		if out := ((x-a.X)*ey - (y-a.Y)*ex) / l; out > side {
			side = out
			if out <= 0 {
				nx, ny = ey/l, -ex/l
			}
		}
		t := max(0, min(1, ((x-a.X)*ex+(y-a.Y)*ey)/(l*l)))
		px, py := a.X+ex*t, a.Y+ey*t
		if d := (x-px)*(x-px) + (y-py)*(y-py); d < best {
			best, cx, cy = d, px, py
		}
	}
	if side <= 0 {
		return x, y, nx, ny, side
	}
	away = math.Sqrt(best)
	if away > 0 {
		nx, ny = (x-cx)/away, (y-cy)/away
	}
	return cx, cy, nx, ny, away
}

// around lists the solids close enough to a place to matter to a body there.
func (g *Game) around(x, y float64) []*Solid {
	g.close = g.close[:0]
	for _, l := range g.ground {
		w := l.world
		if x+bodyRadius < w.x0 || y+bodyRadius < w.y0 || x-bodyRadius > w.x1 || y-bodyRadius > w.y1 {
			continue
		}
		for _, n := range g.find.solids(w, x-bodyRadius, y-bodyRadius, x+bodyRadius, y+bodyRadius) {
			g.close = append(g.close, &w.Map.Solids[n])
		}
	}
	return g.close
}

// deepest finds what a player's body would be furthest into at a place, and
// the way out, and whether it's part of the map. Low steps don't count, and nor does ground sloping up in front
// of someone landing on it.
func (g *Game) deepest(p *Fighter, x, y float64) (nx, ny, deep float64, wall bool) {
	for _, s := range g.around(x, y) {
		if s.Bottom >= p.Feet.Z+p.Height-hair {
			continue
		}
		cx, cy, ox, oy, away := s.nearest(x, y)
		over := hair
		if p.Grounded || s.sloped() {
			over = stepUp
		}
		if d := bodyRadius - away; d > deep && s.topAt(cx, cy) > p.Feet.Z+over {
			nx, ny, deep, wall = ox, oy, d, true
		}
	}
	// Plan: fighters occupy space and can't push one another aside.
	for _, o := range g.bodies {
		if o == p || o.Feet.Z >= p.Feet.Z+p.Height-hair || o.Feet.Z+o.Height <= p.Feet.Z+hair {
			continue
		}
		dx, dy := x-o.Feet.X, y-o.Feet.Y
		away := math.Hypot(dx, dy)
		if d := 2*bodyRadius - away; d > deep {
			if away == 0 {
				dx, away = 1, 1
			}
			nx, ny, deep, wall = dx/away, dy/away, d, false
		}
	}
	return nx, ny, deep, wall
}

// fits says whether a body of some height has room at a place.
func (g *Game) fits(p *Fighter, x, y, z, height float64) bool {
	for _, s := range g.around(x, y) {
		if s.Bottom >= z+height-hair {
			continue
		}
		if cx, cy, _, _, away := s.nearest(x, y); away < bodyRadius && s.topAt(cx, cy) > z+hair {
			return false
		}
	}
	for _, o := range g.bodies {
		if o != p && o.Feet.Z < z+height-hair && o.Feet.Z+o.Height > z+hair && math.Hypot(x-o.Feet.X, y-o.Feet.Y) < 2*bodyRadius {
			return false
		}
	}
	return true
}

// floor is the highest thing to stand on under a player, no more than reach
// above their feet, or minus infinity. Sloping ground may be a step higher.
func (g *Game) floor(p *Fighter, reach float64) (z float64, on *Solid) {
	z = math.Inf(-1)
	for _, s := range g.around(p.Feet.X, p.Feet.Y) {
		cx, cy, _, _, away := s.nearest(p.Feet.X, p.Feet.Y)
		if away >= bodyRadius {
			continue
		}
		most := reach
		if s.sloped() {
			most = stepUp
		}
		if top := s.topAt(cx, cy); top > z && top <= p.Feet.Z+most {
			z, on = top, s
		}
	}
	for _, o := range g.bodies {
		if top := o.Feet.Z + o.Height; o != p && top > z && top <= p.Feet.Z+reach && math.Hypot(p.Feet.X-o.Feet.X, p.Feet.Y-o.Feet.Y) < 2*bodyRadius {
			z, on = top, nil
		}
	}
	return z, on
}

func (g *Game) standingOn(p *Fighter) *Solid {
	_, on := g.floor(p, hair)
	return on
}

// ceiling is the lowest thing above a player's head.
func (g *Game) ceiling(p *Fighter) float64 {
	head := p.Feet.Z + p.Height - hair
	low := math.Inf(1)
	for _, s := range g.around(p.Feet.X, p.Feet.Y) {
		if s.Bottom >= head && s.Bottom < low {
			if _, _, _, _, away := s.nearest(p.Feet.X, p.Feet.Y); away < bodyRadius {
				low = s.Bottom
			}
		}
	}
	for _, o := range g.bodies {
		if o != p && o.Feet.Z >= head && math.Hypot(p.Feet.X-o.Feet.X, p.Feet.Y-o.Feet.Y) < 2*bodyRadius {
			low = min(low, o.Feet.Z)
		}
	}
	return low
}

// keepToGround takes someone walking up and down ramps and stairs, or lets
// them walk off an edge.
func (g *Game) keepToGround(p *Fighter, before Vec) {
	z, _ := g.floor(p, stepUp)
	if z > p.Feet.Z && !g.fits(p, p.Feet.X, p.Feet.Y, z, p.Height) {
		p.Feet = before // No headroom up there.
		z, _ = g.floor(p, hair)
	}
	if z < p.Feet.Z-stepUp {
		p.Grounded, p.Speed.Z, p.Peak, p.Bounces = false, 0, p.Feet.Z, 0
		g.fall(p, before)
		return
	}
	p.Feet.Z = z
}

// fall moves someone in the air up or down, and lands or bounces them.
// Before is where they were at the start of the step.
func (g *Game) fall(p *Fighter, before Vec) {
	from, speed := p.Feet.Z, p.Speed.Z
	to := from + speed*dt - gravity*dt*dt/2 // Exact for a steady pull.
	next := speed - gravity*dt
	if speed > 0 {
		// The top of the rise can come between two steps.
		top := to
		if next <= 0 {
			top = from + speed*speed/(2*gravity)
		}
		if roof := g.ceiling(p) - p.Height; top >= roof {
			// Plan: a low ceiling stops the rise, and the next bounce is
			// measured from the height reached.
			top, to, next = max(from, roof), max(from, roof), 0
		}
		p.Peak = max(p.Peak, top)
	}
	z, _ := g.floor(p, hair)
	if z < to || (next > 0 && z <= from) {
		p.Feet.Z, p.Speed.Z = to, next
		return
	}
	if z > from && !g.fits(p, p.Feet.X, p.Feet.Y, z, p.Height) {
		p.Feet = before // Wedged between a ramp and a low roof, or someone on their head.
		z = from
	}
	p.Feet.Z = z
	if next > 0 { // Rising along a ramp that rises faster.
		p.Speed.Z, p.Peak = next, max(p.Peak, z)
		return
	}
	drop := p.Peak - z
	if drop > thudDrop {
		p.thud = thudFor
	}
	p.Peak = z
	if drop <= settleDrop+hair {
		p.Grounded, p.Speed.Z, p.Bounces = true, 0, 0
		return
	}
	// Falling never hurts: up again, half as high as the drop.
	// Jumping with it goes higher.
	p.Bounces++
	plain, timed := g.spring(p, drop)
	p.Speed.Z = plain
	if timed <= plain {
		return
	}
	if p.pressed > 0 || p.holds {
		p.Speed.Z = timed
		g.sprung(p)
	} else {
		p.late, p.lift = springLate, timed-plain
	}
}
