// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// The thirty to look at outside a go, each as it's drawn in one.

// does is what each of the thirty does in a fight, in plain words, in the order of
// Breeds. It says what its trade really has it do.
var doesInFights = [len(Breeds)]string{
	"Hops straight at you, usually with others.",
	"Keeps off, high up, and calls the others from further away.",
	"Hides behind things and keeps still until you're close, then jumps out.",
	"Shoots from afar, and leaps away when you come close.",
	"Hangs back and heals the other slop-magic slops.",
	"Runs you down. It goes first for whoever is hurt or running away.",

	"Races round behind you while its pack comes at you from in front.",
	"Shoots, then flies somewhere else before it shoots again.",
	"Leaps in front of you when you run.",
	"Comes close, then backs off to its friends, hoping you'll follow.",
	"Walks to and fro at its post, calls the others, and guards with its shield.",
	"Sneaks round behind whoever is healing or guarding.",

	"Keeps its distance, and throws ice just after a water slop has thrown.",
	"Stays between you and its leader.",
	"Heals the other slop-magic slops, the worst hurt first.",
	"Follows from above, and dives on you when you're out in the open.",
	"Leaps past whatever you hide behind, to whoever guards the most.",
	"Throws fire just after a gas slop has thrown gas.",

	"Lets off a blast that hurts you and heals the slop-magic slops near it.",
	"Watches from high up. If you keep still, it sends the others round behind you.",
	"Leads the others in, and sends the hurt ones back for a rest.",
	"Fights from one hiding place, then falls back to the next.",
	"Runs to fetch the next group, then comes back with them.",
	"Leaps behind whoever is badly hurt.",

	"Keeps to its lair and guards, and sends its slops out half at a time.",
	"Keeps to its lair, heals its slops, and blasts whoever comes near.",
	"Sprints round behind you while the others come at you.",
	"Leaps from one high place to the next, and throws from there.",
	"Stops to gather itself, then charges straight at you. Step aside.",
	"Watches from high up and calls the others back to hide, so that you'll follow.",
}

// Does is what a slop does in a fight, in a line for the player.
func (b *Breed) Does() string {
	for i := range Breeds {
		if Breeds[i].Name == b.Name {
			return doesInFights[i]
		}
	}
	return ""
}

// Spot is somewhere in a picture to show a slop: the middle of its feet, and how
// much room it has. The picture goes from -1 to 1 each way, right and up.
type Spot struct {
	Breed            int
	X, Y, Wide, High float64
	Face             Turn // Nought faces out of the picture.
}

const (
	galleryFar  = 100.0 // Feet from the eye. Ours: far enough that none is seen from the side.
	galleryView = 32.0  // Degrees from the top of the picture to the bottom.
)

// Gallery is a picture of slops in their places, all going on the spot in their
// own ways, each as big as it fits.
func Gallery(spots []Spot, step int64, aspect float64) (Camera, Scene) {
	var s Scene
	cam := Camera{Wide: (galleryView - viewHeight) / widest}
	half := galleryFar * math.Tan(galleryView*math.Pi/360)
	for n, q := range spots {
		if q.Breed < 0 || q.Breed >= len(Breeds) {
			continue
		}
		var c Creature
		c.become(q.Breed)
		c.ID, c.Grounded = n, true
		c.Face = (fullTurn/2 + q.Face) & (fullTurn - 1)
		sin, cos := c.Face.sincos()
		c.Speed = Vec{sin * 5, cos * 5, 0}

		round, top := extent(q.Breed)
		size := min(q.High*half/top, q.Wide*half*aspect/2/round)
		at := Vec{q.X * half * aspect, galleryFar, q.Y * half}
		for _, p := range carried([]Pose{pose(&c, Vec{}, step, Vec{})}, &c, Vec{}, step, Vec{}) {
			for i := range p.Turn {
				p.Turn[i] *= float32(size)
			}
			p.Turn[3] += float32(at.X)
			p.Turn[7] += float32(at.Y)
			p.Turn[11] += float32(at.Z)
			s.Slops = append(s.Slops, p)
		}
		for _, o := range added(nil, &c, Vec{}, step) {
			for i, v := range o.Corners {
				o.Corners[i] = Point{at.X + v.X*size, at.Y + v.Y*size}
			}
			o.Bottom, o.Top = at.Z+o.Bottom*size, at.Z+o.Top*size
			s.Solids = append(s.Solids, o)
		}
	}
	return cam, s
}

var extents [len(Breeds)][2]float64

// extent is how far a slop reaches from its middle and how high, whichever way
// it's turned, with what it carries.
func extent(breed int) (round, top float64) {
	if e := extents[breed]; e[1] > 0 {
		return e[0], e[1]
	}
	var c Creature
	c.become(breed)
	c.Grounded, c.Speed = true, Vec{0, 5, 0}
	for step := int64(0); step < 120; step += 15 {
		for _, p := range carried([]Pose{pose(&c, Vec{}, step, Vec{})}, &c, Vec{}, step, Vec{}) {
			for _, k := range Model(int(p.Model)) {
				v := p.place(&k)
				round, top = max(round, math.Hypot(v.X, v.Y)), max(top, v.Z)
			}
		}
		for _, o := range added(nil, &c, Vec{}, step) {
			for _, v := range o.Corners {
				round = max(round, math.Hypot(v.X, v.Y))
			}
			top = max(top, o.Top)
		}
	}
	extents[breed] = [2]float64{round, top}
	return round, top
}

const (
	namedWithin = 90.0               // Feet a slop's name can be read from. Ours, as are the next two.
	namedAfter  = StepsPerSecond / 2 // Looking straight at it for this long,
	namedFor    = StepsPerSecond / 2 // and for this long after looking away.
)

// lookedAt is the ID of the slop a player is looking straight at, or 0. Only what's
// in plain sight counts, so it gives away nothing that's hiding.
func (g *Game) lookedAt(p *Fighter) int {
	eye := p.eyeAt()
	sin, cos := p.Face.sincos()
	st, ct := p.Tilt.sincos()
	way := Vec{sin * ct, cos * ct, st}
	id, best := 0, namedWithin
	for i := range g.Creatures {
		c := &g.Creatures[i]
		mid := c.Feet.add(Vec{0, 0, c.Tall / 2})
		to := mid.sub(eye)
		far := to.dot(way)
		if c.Health <= 0 || far <= 0 || far >= best {
			continue
		}
		off := way.scale(far).sub(to)
		if math.Hypot(off.X, off.Y) <= c.Girth+.5 && math.Abs(off.Z) <= c.Tall/2+.5 && (g.sees(eye, mid) || g.sees(eye, c.eyeAt())) {
			id, best = c.ID, far
		}
	}
	return id
}

// name keeps up with whom the player at this screen is looking at.
func (c *Clock) name() {
	id := c.Game.lookedAt(&c.Game.Players[c.Me])
	if id != c.looking {
		c.looking, c.looked = id, 0
	}
	if c.looked++; id != 0 && c.looked >= namedAfter {
		c.named, c.lost = id, namedFor
	} else if c.lost > 0 {
		c.lost--
	}
}

// Named is the breed of the slop the player has been looking straight at for a
// moment, or -1.
func (c *Clock) Named() int {
	if o := c.Game.creature(c.named); o != nil && o.Health > 0 && c.lost > 0 {
		return o.Breed
	}
	return -1
}
