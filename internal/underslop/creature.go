// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Creature is a slop. It fights and moves by the same rules as a player: each
// step it only chooses its keys, by what it and its friends have seen and heard.
type Creature struct {
	Fighter
	Breed int // Which of Breeds it is.
	Home  int // The area it came from, and its group there.
	Group int
	bit   uint64 // Its own mark among its area's slops.
	post  Vec    // Where it waits.

	awake    bool
	noticing [MaxPlayers]noticing
	prey     int   // The player it's after.
	woke     int64 // When it last noticed someone after nobody.
	noticed  int64 // When it last saw or heard them itself, or was called.
	sees     bool
	open     bool    // It can walk straight to them.
	gap      float64 // How far they are.

	thought  int // Steps before it thinks about casting again.
	timer    int // Steps before its next trick.
	state    int // How far through its trick it is.
	resting  int // Steps left of keeping back.
	rested   bool
	changed  bool // A boss changes its ways once, at half health.
	leaping  int  // Steps left to aim a teleport at spot.
	flitting int  // Steps left to get to spot.
	spot     Vec
	patient  int // The ID of a friend to heal.
	winding  bool
	still    int // How long its prey has kept still.

	hopping bool // It's in the air, on its way up to over.
	over    Vec

	stuck int
	was   Vec
	aside int // Steps left of going round something.
	left  bool
	back  bool
}

// How they notice and look for people. The plan gives the manner and not these
// numbers; they're ours.
const (
	noticeReach  = 100.0
	ambushReach  = 18.0
	hearFight    = 60.0 // A spell, a blow or fire's speed is heard this far, through walls.
	hearSprint   = 30.0
	hearMoving   = 12.0                // Nobody hears someone who is ducking.
	keepLooking  = 20 * StepsPerSecond // After they were last noticed by anyone.
	lookEvery    = 6                   // Steps between looks, for speed.
	leash        = 45.0                // How far those who keep to a place go from it.
	sprintFrom   = 25.0                // Fire's speed is used for further than this.
	castReach    = 70.0
	flatOutFrom  = 40.0 // Further off than this, fire slops go flat out.
	chargeFrom   = 45.0
	chargeWait   = 45 // The warning before a Behemoth's charge.
	nerveNeeded  = 9
	slowestTurn  = Turn(900)  // At most 300 degrees a second, to aim.
	runningTurn  = Turn(4096) // Quicker on the way somewhere, to keep to narrow ways.
	facingEnough = Turn(1200)
)

// lowRoom is the least room a slop needs over it, in feet. Ours.
const lowRoom = 3.0

// become makes a new slop one of the thirty.
func (c *Creature) become(breed int) {
	b := &Breeds[breed]
	c.Breed = breed
	c.arm(b.Stats, b.health(), b.health(), b.Magic)
	c.Slop, c.steady, c.Grade = true, true, b.Grade
	c.Tall, c.Girth = b.Tall, b.Girth
	// A body goes through any way a player can: a big one only looks bigger, and
	// is hit where it looks. Nor does a small one squeeze in under stairs, where
	// there's no way on.
	c.Stand, c.EyeUp = max(lowRoom, min(b.Tall, standHeight)), min(b.Tall, standHeight)*.9
	c.Height, c.Eye = c.Stand, c.EyeUp
	c.Reach = fistReach + max(0, b.Girth-bodyRadius)
}

// drawIn has a boss squeeze itself in where there isn't room for all of it: by a
// wall, through a door or under a low roof. It's hit where it's drawn, so it's a
// smaller mark meanwhile. It swells out again more slowly.
func (g *Game) drawIn(c *Creature) {
	b, at := &Breeds[c.Breed], c.Feet
	round, up := b.Girth, b.Tall
	for _, l := range g.ground {
		for _, n := range g.find.solids(l.world, at.X-b.Girth, at.Y-b.Girth, at.X+b.Girth, at.Y+b.Girth) {
			s := &l.world.Map.Solids[n]
			x, y, _, _, away := s.nearest(at.X, at.Y)
			switch {
			case away >= round || s.Bottom >= at.Z+up:
			case s.Bottom >= at.Z+standHeight-hair:
				up = s.Bottom - at.Z
			case s.topAt(x, y) > at.Z+2: // It sits over anything lower.
				round = max(away, bodyRadius)
			}
		}
	}
	const swells = .3
	c.Girth, c.Tall = min(round, c.Girth+swells), min(up, c.Tall+swells)
}

// spacious says whether a boss has room to be all its size at a place.
func (n *ways) spacious(p int32, b *Breed) bool {
	if float64(n.head[p]) < b.Tall+1 {
		return false
	}
	row := []int32{p}
	for range int(math.Ceil(b.Girth / n.size)) {
		var next []int32
		for _, at := range row {
			if !n.roomy(at) {
				return false
			}
			next = append(next, n.link[at][:]...)
		}
		row = next
	}
	return true
}

// look is what a slop sees and hears of the players, and whom it picks.
func (g *Game) look(c *Creature) {
	b := &Breeds[c.Breed]
	c.sees, c.open = false, false
	pick, best := -1, math.Inf(1)
	for i := range g.Players {
		p := &g.Players[i]
		if p.Health <= 0 {
			continue
		}
		gap := p.Feet.sub(c.Feet).length()
		seen := gap < noticeReach && (!p.Sneaking() || g.knows(c, i)) && g.sees(c.eyeAt(), p.eyeAt())
		heard := gap < p.loud() || c.Struck > 0 && gap < noticeReach
		if !c.awake && b.trade == ambushes && gap > ambushReach && c.Struck == 0 {
			continue // It lets them come.
		}
		if !seen && !heard {
			continue
		}
		c.noticing[i].knew = max(1, g.Steps)
		g.notice(i)
		if !seen {
			gap += 40
		}
		if gap -= g.fancies(c, b, i); gap < best {
			pick, best, c.sees = i, gap, seen
		}
	}
	if pick < 0 {
		return
	}
	if !c.awake {
		c.woke = g.Steps
		c.awake, c.thought, c.state = true, StepsPerSecond/2, 0 // A moment to take it in.
		c.prey = pick
		reach := callReach
		if b.trade == scouts || b.trade == stands {
			reach = scoutReach
		}
		g.wake(c, reach)
	}
	c.prey, c.noticed = pick, g.Steps
	if c.sees {
		if w := g.area(c.Area); w != nil {
			from, to := w.ways.at(c.Feet), w.ways.at(g.Players[pick].Feet)
			c.open = from >= 0 && to >= 0 && w.ways.straight(from, to)
		}
	}
}

// fancies is how many feet nearer a player seems to a slop with a taste for
// them.
func (g *Game) fancies(c *Creature, b *Breed, i int) float64 {
	p := &g.Players[i]
	want := func(yes bool, feet float64) float64 {
		if yes {
			return feet
		}
		return 0
	}
	hurt := p.Health*2 <= p.MaxHealth
	switch b.trade {
	case chases:
		away := p.Speed.X*(p.Feet.X-c.Feet.X)+p.Speed.Y*(p.Feet.Y-c.Feet.Y) > 0
		return want(hurt, 25) + want(away, 10)
	case executes:
		return want(hurt, 50)
	case disrupts:
		return want(p.Magic == Slop || p.Guarding, 35)
	case breaks:
		return want(p.Guarding, 30) + want(p.Magic == Ice, 15)
	case times:
		return want(p.Magic == Gas, 30)
	case hunts: // Whoever is furthest from their friends.
		alone := 40.0
		for j := range g.Players {
			if j != i && g.Players[j].Health > 0 {
				alone = min(alone, g.Players[j].Feet.sub(p.Feet).length())
			}
		}
		return alone
	case coordinates, guards:
		if q := g.groupOf(c); q != nil {
			if l := g.creature(q.leader); l != nil {
				return max(0, 60-l.Feet.sub(p.Feet).length())
			}
		}
	}
	return 0
}

// goal is where a slop is making for.
type goal int

const (
	stay goal = iota
	toPrey
	toBehind
	toHome
	toSpot
	awayFromPrey
)

// think chooses a slop's keys for a step.
func (g *Game) think(c *Creature) Input {
	for _, t := range []*int{&c.thought, &c.timer, &c.resting, &c.flitting} {
		down(t)
	}
	if !g.quiet && (g.Steps+int64(c.ID))%lookEvery == 0 {
		g.look(c)
	}
	p := g.groupOf(c)
	if p == nil {
		p = &group{at: c.post}
	}
	if !c.awake {
		if at, ok := c.suspects(); ok { // It stops to look.
			look, tilt := c.turnTo(at.add(Vec{0, 0, 3}))
			return Input{Look: look / 2, Tilt: tilt / 2}
		}
		return g.wait(c, p)
	}
	prey, t := &g.Players[c.prey], &g.tracks[c.prey]
	if prey.Health <= 0 || g.Steps-max(t.since, c.noticed) > keepLooking || t.area != c.Area && !c.sees {
		c.awake, c.winding, c.leaping = false, false, 0
		return Input{LetGo: true}
	}
	c.gap = prey.Feet.sub(c.Feet).length()
	if c.leaping > 0 {
		return g.leap(c)
	}
	b := &Breeds[c.Breed]
	if b.Grade == 5 && !c.changed && c.Health*2 <= c.MaxHealth {
		c.changed = true
		g.changeWays(c, b, p)
	}

	to := g.plot(c, b, p, prey)
	var in Input
	if c.leaping > 0 {
		return g.leap(c)
	}
	g.travel(c, b, p, prey, to, &in)
	g.attack(c, b, p, prey, to, &in)
	return in
}

// wait is what a slop does with nobody about: go back to its place, and look
// round.
func (g *Game) wait(c *Creature, p *group) Input {
	var in Input
	w := g.area(c.Area)
	if w == nil {
		return in
	}
	at := w.ways.at(c.Feet)
	if away := c.post.sub(c.Feet); away.length() > 4 && at >= 0 {
		if post := w.ways.at(c.post); post >= 0 && w.ways.straight(at, post) {
			g.steer(c, &in, away, true)
			return in
		}
		if dir, hop, ok := wayBy(&p.home, w.ways, at, c.Feet); ok && c.Feet.sub(p.at).length() > 6 {
			g.steer(c, &in, dir, true)
			in.Jump = hop
			g.unstick(c, &in)
			return in
		}
		c.post = c.Feet // It'll do here.
	}
	if Breeds[c.Breed].trade == stands {
		// To and fro, seeing about.
		round := (g.Steps + int64(c.ID)*37) % 480
		if round < 180 {
			dir := Vec{0, 1, 0}
			if (g.Steps+int64(c.ID)*37)/480%2 == 0 {
				dir = Vec{0, -1, 0}
			}
			if c.post.sub(c.Feet).length() < 3.5 {
				g.steer(c, &in, dir, true)
				in.Run = false
				return in
			}
		}
	}
	in.Look = 60
	return in
}

// changeWays is a boss's one change of tactics, at half health (docs/plans/
// mods.md, "How many slops turn up together").
func (g *Game) changeWays(c *Creature, b *Breed, p *group) {
	g.wake(c, scoutReach)
	switch b.trade {
	case holds, broods:
		g.give(p, comeBack, 5*StepsPerSecond)
	case beckons:
		g.give(p, comeBack, 5*StepsPerSecond)
		c.resting = 5 * StepsPerSecond
	case charges:
		c.state, c.timer = 0, 0
	}
}

// plot is each trade's own way of fighting: it says where to go now, and may
// give the others an order or get ready to teleport.
func (g *Game) plot(c *Creature, b *Breed, p *group, prey *Fighter) goal {
	leads := p.leader == c.ID
	if math.Hypot(prey.Speed.X, prey.Speed.Y) < 1 {
		c.still++
	} else {
		c.still = 0
	}
	if c.resting > 0 {
		return toHome
	}
	if !leads && b.trade != ambushes {
		if l := g.creature(p.leader); l != nil {
			switch Breeds[l.Breed].trade {
			case besieges: // The hurt go back once for a rest.
				if c.Health*2 <= c.MaxHealth && !c.rested {
					c.rested, c.resting = true, 3*StepsPerSecond
					return toHome
				}
			case lures: // They wait where they are for whoever follows it.
				if c.gap > 30 && l.awake && c.Struck == 0 && g.Steps-c.noticed < 10*StepsPerSecond {
					return stay
				}
			}
		}
		if g.Steps < p.until {
			switch p.order {
			case comeBack:
				return toHome
			case goRound:
				return toBehind
			case byHalves:
				if c.ID%2 != p.turn && c.gap > 15 {
					return toHome
				}
			}
		}
	}
	band := toPrey
	if b.far > 0 && c.sees {
		switch {
		case c.gap < b.near:
			band = awayFromPrey
		case c.gap <= b.far:
			band = stay
		}
	}
	home := c.Feet.sub(p.at).length()
	keepsTo := func() goal { // Fights near its place, and goes back to it.
		if home > leash || prey.Feet.sub(p.at).length() > leash && c.gap > 12 {
			if home < 6 {
				return stay
			}
			return toHome
		}
		return band
	}

	switch b.trade {
	case harasses:
		if c.gap < 14 && c.sees && c.timer == 0 {
			c.timer = 90
			g.aimLeap(c, prey.Feet, b.near, b.far, false)
		}
	case leadsRound:
		return toBehind
	case disrupts, conquers:
		if b.trade == conquers && !c.changed && c.gap > 20 {
			return toPrey
		}
		return toBehind
	case perches:
		if c.flitting > 0 {
			return toSpot
		}
	case headsOff:
		if speed := math.Hypot(prey.Speed.X, prey.Speed.Y); speed > 4 && c.gap > 15 && c.sees && c.timer == 0 {
			c.timer = 120
			g.aimLeap(c, prey.Feet.add(Vec{prey.Speed.X, prey.Speed.Y, 0}.scale(1.2)), 0, 5, false)
		}
	case lures:
		if c.state == 0 && (c.gap < 9 || c.Struck > 0) {
			c.state, c.timer = 1, 200
		} else if c.state == 1 && c.timer == 0 {
			c.state = 0
		}
		if c.state == 1 {
			if home < 6 {
				return stay
			}
			return toHome
		}
	case stands:
		return keepsTo()
	case holds:
		if g.Steps >= p.until {
			p.turn = 1 - p.turn
			g.give(p, byHalves, 8*StepsPerSecond)
		}
		return keepsTo()
	case broods:
		return keepsTo()
	case guards:
		l := g.creature(p.leader)
		if l == nil || leads {
			return toPrey
		}
		to := prey.Feet.sub(l.Feet)
		if d := to.length(); d > 6 {
			c.spot = l.Feet.add(to.scale(4.5 / d))
			return toSpot
		}
	case breaks:
		if c.gap > 10 && c.sees && c.timer == 0 {
			c.timer = 150
			g.aimLeap(c, prey.Feet, 3, 9, false)
		}
	case executes:
		if prey.Health*2 <= prey.MaxHealth && c.gap > 8 && c.sees && c.timer == 0 {
			c.timer = 120
			sin, cos := prey.Face.sincos()
			g.aimLeap(c, prey.Feet.sub(Vec{sin * 4, cos * 4, 0}), 0, 3, false)
		}
	case redirects:
		if c.still > 90 && c.sees && g.Steps >= p.until {
			g.give(p, goRound, 5*StepsPerSecond)
			g.show(sight{what: sightCall, magic: c.Magic, at: c.Feet.add(Vec{0, 0, c.Tall + 1})})
		}
	case fallsBack:
		if c.flitting > 0 {
			return toSpot
		}
		if (c.gap < b.near || c.Struck > 0) && c.timer == 0 {
			c.timer = 120
			if g.findHidden(c, prey) {
				c.flitting = 3 * StepsPerSecond
				return toSpot
			}
		}
	case gathers:
		if c.state == 0 {
			if q := g.sleepers(c); q != nil && c.gap > 15 {
				if q.at.sub(c.Feet).length() < 14 {
					g.wake(c, callReach)
					c.state = 1
				} else {
					c.spot = q.at
					return toSpot
				}
			} else {
				c.state = 1
			}
		}
	case oversees:
		if c.timer == 0 && c.sees {
			c.timer = 4 * StepsPerSecond
			centre, near, far := prey.Feet, b.near, b.far
			if c.changed { // It wants a partner for its casting.
				for i := range g.Creatures {
					if o := &g.Creatures[i]; o.Health > 0 && (o.Magic == Water || o.Magic == Ice) && o.Group == c.Group && o.Home == c.Home {
						centre, near, far = o.Feet, 3, 15
						break
					}
				}
			}
			g.aimLeap(c, centre, near, far, true)
		}
	case charges:
		switch c.state {
		case 0:
			if c.sees && c.open && c.gap < chargeFrom && (c.timer == 0 || c.changed) {
				c.state, c.timer = 1, chargeWait
			}
		case 1:
			if c.timer == 0 {
				c.state, c.timer = 2, 2*StepsPerSecond
			}
			return stay
		case 2:
			if c.timer == 0 {
				c.state, c.timer = 0, 90
			}
		}
	case beckons:
		if c.timer == 0 {
			c.timer = 12 * StepsPerSecond
			if c.state++; c.state > 1 { // Not as soon as it wakes.
				g.give(p, comeBack, 4*StepsPerSecond)
				g.show(sight{what: sightCall, magic: c.Magic, at: c.Feet.add(Vec{0, 0, c.Tall + 1})})
			}
		}
	}
	return band
}

// sleepers is the nearest other group in the area with everyone still waiting.
func (g *Game) sleepers(c *Creature) *group {
	var best *group
	for _, q := range g.groups {
		if q.area != c.Area || q.number == c.Group && q.area == c.Home || !q.home.done {
			continue
		}
		waiting := false
		for i := range g.Creatures {
			if o := &g.Creatures[i]; o.Home == q.area && o.Group == q.number && o.Health > 0 {
				waiting = !o.awake
				if o.awake {
					break
				}
			}
		}
		if waiting && (best == nil || q.at.sub(c.Feet).length() < best.at.sub(c.Feet).length()) {
			best = q
		}
	}
	return best
}

// aimLeap picks a place to teleport to, so far from somewhere and in plain
// sight, and starts aiming. The rules for landing are a player's.
func (g *Game) aimLeap(c *Creature, centre Vec, near, far float64, high bool) {
	w := g.area(c.Area)
	if c.powerWait > 0 || w == nil {
		return
	}
	eye := c.eyeAt()
	found, best := false, math.Inf(-1)
	for range 12 {
		sin, cos := math.Sincos(g.dice.Float64() * 2 * math.Pi)
		d := near + g.dice.Float64()*(far-near)
		v := centre.add(Vec{sin * d, cos * d, 0})
		if high {
			v.Z += 14
		}
		p := w.ways.at(v)
		if p < 0 || w.ways.entry.far[p] == unreached {
			continue
		}
		v = w.ways.pos(p)
		if v.sub(c.Feet).length() > teleportReach-5 || v.Z > eye.Z-1 && !high || !g.sees(eye, v.add(Vec{0, 0, .3})) || !g.fits(&c.Fighter, v.X, v.Y, v.Z, standHeight) {
			continue
		}
		worth := 0.0
		if high {
			worth = v.Z
		}
		if !found || worth > best {
			found, best, c.spot = true, worth, v
		}
		if !high {
			break
		}
	}
	if found {
		c.leaping = 50
	}
}

// leap aims a teleport at the spot chosen and takes it. The turn it takes to
// aim is the warning.
func (g *Game) leap(c *Creature) Input {
	var in Input
	c.leaping--
	in.Look, in.Tilt = c.turnTo(c.spot.add(Vec{0, 0, .1}))
	in.Power = true
	if c.Aiming && c.CanLand && c.Landing.sub(c.spot).length() < 3 {
		in.Power, in.Look, in.Tilt, c.leaping = false, 0, 0, 0
	} else if c.leaping == 0 {
		in.Power, in.LetGo = false, true
	}
	return in
}

// findHidden looks for somewhere to walk straight to, out of the prey's sight.
func (g *Game) findHidden(c *Creature, prey *Fighter) bool {
	w := g.area(c.Area)
	if w == nil {
		return false
	}
	from := w.ways.at(c.Feet)
	near := w.ways.around(from, 500)
	for range 16 {
		if len(near) == 0 {
			return false
		}
		p := near[g.dice.IntN(len(near))]
		at := w.ways.pos(p)
		if d := at.sub(prey.Feet).length(); d < c.gap || at.sub(c.Feet).length() < 6 {
			continue
		}
		if !g.sees(prey.eyeAt(), at.add(Vec{0, 0, 4})) && w.ways.straight(from, p) {
			c.spot = at
			return true
		}
	}
	return false
}

// wayBy is which way to go by a set of ways.
func wayBy(f *field, w *ways, at int32, feet Vec) (dir Vec, hop, ok bool) {
	if !f.done || f.ways != w || at < 0 || f.far[at] == unreached {
		return Vec{}, false, false
	}
	to, hop := f.next(at)
	if to == at {
		return Vec{}, false, false
	}
	if !hop && w.pos(to).Z > feet.Z-stepUp { // Look one further, to cut corners less.
		if on, hop2 := f.next(to); !hop2 && w.straight(at, on) {
			to = on
		}
	}
	return w.pos(to).sub(feet), hop, true
}

// travel turns a goal into the keys that go there, the slop's own way.
func (g *Game) travel(c *Creature, b *Breed, p *group, prey *Fighter, to goal, in *Input) {
	w := g.area(c.Area)
	if w == nil {
		return
	}
	at := w.ways.at(c.Feet)
	t := &g.tracks[c.prey]
	straight := prey.Feet.sub(c.Feet)
	var dir Vec
	hop, onWay := false, false
	flying := c.Flying()
	round := int(g.Steps) + c.ID*13 // So that no two are in step.

	switch to {
	case toPrey, toBehind:
		if t.outOfReach && t.in == w.ways && c.sees && !flying && w.ways.pos(t.goal).sub(c.Feet).length() < lookoutNear {
			break // It can't get any nearer, so it fights from here.
		}
		k := straightThere
		if to == toBehind {
			k = roundBehind
		}
		switch {
		case c.sees && (flying || c.open && (to == toPrey || c.gap < 7)):
			dir = straight
		default:
			dir, hop, onWay = wayBy(&t.ready[k], w.ways, at, c.Feet)
			if !onWay && k == roundBehind {
				dir, hop, onWay = wayBy(&t.ready[straightThere], w.ways, at, c.Feet)
			}
			if !onWay && c.sees {
				dir = straight
			}
		}
		if c.sees && c.gap <= c.Reach*.8 {
			dir = Vec{}
		}
	case toHome:
		if c.Feet.sub(p.at).length() > 6 {
			dir, hop, onWay = wayBy(&p.home, w.ways, at, c.Feet)
		}
	case toSpot:
		dir = c.spot.sub(c.Feet)
		if math.Hypot(dir.X, dir.Y) < 2 {
			dir, c.flitting = Vec{}, 0
		} else if spot := w.ways.at(c.spot); !flying && at >= 0 && spot >= 0 && !w.ways.straight(at, spot) {
			// Somewhere further: only another group's lair is.
			for _, q := range g.groups {
				if q.area == c.Area && q.at == c.spot {
					dir, hop, onWay = wayBy(&q.home, w.ways, at, c.Feet)
				}
			}
		}
	case awayFromPrey:
		dir = straight.scale(-1)
	case stay:
		if b.gait.circle > 0 && c.sees && c.gap < castReach {
			dir = Vec{straight.Y, -straight.X, 0}
			if round/b.gait.circle%2 == 0 {
				dir = dir.scale(-1)
			}
		}
	}

	// A short one can walk in under the edge it means to hop onto. It comes out
	// from under it first.
	if hop && onWay && c.Grounded && at >= 0 && g.ceiling(&c.Fighter) < c.Feet.Z+dir.Z+c.Height {
		if out := w.ways.pos(at).sub(c.Feet); math.Hypot(out.X, out.Y) > .2 {
			dir, hop = out, false
		}
	}

	// Someone jumping up keeps going for where they jumped to until they land.
	if c.Grounded || flying {
		c.hopping = hop && onWay
		if c.hopping {
			c.over = c.Feet.add(dir)
		}
	} else if c.hopping {
		dir, hop, onWay = c.over.sub(c.Feet), false, true
	}

	moving := dir.X != 0 || dir.Y != 0
	charging := b.trade == charges && c.state == 2
	if cycle := b.gait.goes + b.gait.stops; cycle > 0 && round%cycle >= b.gait.goes && c.gap > c.Reach && !onWay && to != toHome {
		moving = false
	}
	// Face the prey while it's in sight and near, and otherwise the way ahead.
	facePrey := c.sees && (c.gap < 40 || !moving) && to != toHome
	if facePrey {
		in.Look, in.Tilt = c.turnTo(c.aimAt(prey))
	}
	if moving {
		if b.gait.weave > 0 && c.sees && !onWay && c.gap > 7 {
			sin, cos := math.Sincos(math.Pi / 4)
			if round/b.gait.weave%2 == 0 {
				sin = -sin
			}
			dir = Vec{dir.X*cos - dir.Y*sin, dir.X*sin + dir.Y*cos, dir.Z}
		}
		if !flying && !onWay && to != toSpot && c.edge(w.ways, at, dir) {
			moving = false // It won't back or circle over an edge.
		}
	}
	if moving {
		g.steer(c, in, dir, !facePrey)
		in.Run = charging || b.gait.runs == 0 || c.gap < b.gait.runs || to == toHome || to == awayFromPrey || c.gap > 60
		if b.gait.hop > 0 && c.Grounded && round%b.gait.hop == 0 && !onWay {
			hop = true
		}
		in.Jump = hop && !c.last.Jump
		g.unstick(c, in)
	}

	// The powers: gas flies, and fire runs.
	switch c.Magic {
	case Gas:
		if !flying && c.powerWait == 0 && c.powerLeft == 0 {
			in.Power = !c.last.Power
		}
		if flying {
			in.Jump, in.Duck = false, false
			floor, head := c.Feet.Z, mostHead
			if at >= 0 {
				floor, head = float64(w.ways.z[at]), float64(w.ways.head[at])
			}
			want := floor + b.gait.high
			if c.sees && prey.Feet.Z+b.gait.high > want {
				want = prey.Feet.Z + b.gait.high
			}
			if !c.sees || onWay {
				want = floor + 3 // Low enough for the doorways.
			}
			if b.trade == hunts && c.sees && c.gap < 40 && !g.covered(prey.eyeAt().add(Vec{0, 0, 12}), prey) {
				want = prey.Feet.Z + .5 // It dives on someone in the open.
			}
			want = max(floor+2.5, min(want, floor+head-c.Height-1))
			if b.trade == hunts && want == floor+2.5 && c.gap < 12 {
				want = floor
			}
			if c.Feet.Z < want-.5 {
				in.Jump = true
			} else if c.Feet.Z > want+.5 {
				in.Duck = true
			}
		}
	case Fire:
		far := c.gap > sprintFrom || to == toHome || to == toBehind && c.gap > 12
		switch {
		case !moving || !in.Run || c.powerWait > 0:
		case c.powerLeft == 0 && far, c.powerLeft > 0 && c.FlatOut != (c.gap > flatOutFrom):
			in.Power = !c.last.Power
		}
	}
}

// edge says whether going some way would soon be over a drop too high to jump
// back up.
func (c *Creature) edge(w *ways, at int32, dir Vec) bool {
	if !c.Grounded || at < 0 {
		return false
	}
	l := math.Hypot(dir.X, dir.Y)
	to := w.at(c.Feet.add(Vec{dir.X / l * 3.5, dir.Y / l * 3.5, 0}))
	return to < 0 || float64(w.z[to]) < c.Feet.Z-hopHeight
}

// aimAt is where to throw a spell: the middle of someone, and for the cleverer
// slops where they'll be when it gets there.
func (c *Creature) aimAt(prey *Fighter) Vec {
	at := prey.Feet.add(Vec{0, 0, prey.Height * .6})
	if c.Grade >= 3 && c.gap > 8 {
		at = at.add(Vec{prey.Speed.X, prey.Speed.Y, 0}.scale(c.gap / max(shotSpeed*.8, flights[c.Magic].speed)))
	}
	if c.Magic == Gas && c.Grade >= 2 && prey.Grounded {
		at.Z = prey.Feet.Z + 1 // At their feet, so that it goes off by them even if they step aside.
	}
	return at
}

// castFrom is how near somebody has to be for a slop to throw a kind of magic at
// them. Ours, to suit how each flies.
func (m Magic) castFrom() float64 {
	switch m {
	case Fire:
		return 28
	case Gas:
		return 50
	case Electric:
		return noticeReach
	}
	return castReach
}

// turnTo is how far to turn and tilt this step to look at a place.
func (c *Fighter) turnTo(v Vec) (look, tilt Turn) {
	d := v.sub(c.eyeAt())
	flat := math.Hypot(d.X, d.Y)
	tilt = Turn(math.Round(math.Atan2(d.Z, flat)/(2*math.Pi)*float64(fullTurn))) - c.Tilt
	return max(-slowestTurn, min(slowestTurn, c.bearing(v))), max(-slowestTurn, min(slowestTurn, tilt))
}

// steer presses whichever of the eight ways is nearest to a direction, turning
// to face it too if there's nothing better to look at.
func (g *Game) steer(c *Creature, in *Input, dir Vec, face bool) {
	if dir.X == 0 && dir.Y == 0 {
		return
	}
	off := c.bearing(c.Feet.add(dir))
	if face {
		in.Look, in.Tilt = max(-runningTurn, min(runningTurn, off)), -c.Tilt
	}
	off -= in.Look
	eighth := int(math.Round(float64(off)/float64(fullTurn/8))) & 7
	in.Forward = [8]int8{1, 1, 0, -1, -1, -1, 0, 1}[eighth]
	in.Side = [8]int8{0, 1, 1, 1, 0, -1, -1, -1}[eighth]
	in.Run = true
}

// unstick has a slop that's getting nowhere hop, and go round one side and then
// the other, or back off. It gives friends in the way longer to move on, and never steps
// aside over an edge.
func (g *Game) unstick(c *Creature, in *Input) {
	if !c.Grounded && !c.Flying() {
		return // A hop that only bumps its head mustn't count as getting on.
	}
	if c.Feet.sub(c.was).length() > 1 {
		c.was, c.stuck = c.Feet, 0
	} else {
		c.stuck++
	}
	if c.stuck == StepsPerSecond/3 {
		for _, o := range g.bodies {
			if d := o.Feet.sub(c.Feet); o != &c.Fighter && o.Slop && d.length() < 3 {
				c.stuck = -StepsPerSecond / 2
			}
		}
	}
	if c.stuck > StepsPerSecond/3 {
		c.stuck, c.aside = 0, 12+g.dice.IntN(25)
		c.left, c.back = !c.left, g.dice.IntN(3) == 0
		in.Jump = c.Grounded
	}
	if c.aside > 0 {
		c.aside--
		f, s := -in.Side, in.Forward
		if c.left {
			f, s = in.Side, -in.Forward
		}
		if c.back { // From under something it can't get up past.
			f, s = -in.Forward, -in.Side
		}
		sin, cos := (c.Face + in.Look).sincos()
		way := Vec{sin*float64(f) + cos*float64(s), cos*float64(f) - sin*float64(s), 0}
		if w := g.area(c.Area); w != nil && c.edge(w.ways, w.ways.at(c.Feet), way) {
			c.aside = 0
			return
		}
		in.Forward, in.Side = f, s
	}
}

// attack is a slop's blows, spells, healing and guarding.
func (g *Game) attack(c *Creature, b *Breed, p *group, prey *Fighter, to goal, in *Input) {
	if b.Magic == Slop && g.tend(c, b, in) {
		return
	}
	if !c.sees {
		c.winding = false
		in.LetGo = c.Held > 0
		return
	}
	if b.trade == charges {
		// It holds its blow up through the charge, and strikes as it arrives.
		in.Swing = c.state > 0 && c.gap > c.Reach || c.state == 0 && c.gap <= c.Reach && !c.last.Swing
		if c.state == 2 && !in.Swing {
			c.state, c.timer = 0, 90
		}
		return
	}
	// A heavy blow is held for half a second, which gives warning.
	if c.winding {
		in.Swing = c.Held < heavySteps
		c.winding = in.Swing
		return
	}
	facing := within(c.bearing(prey.Feet), facingEnough)
	if c.gap <= c.Reach+(prey.Girth-bodyRadius) {
		if c.attackWait == 0 && c.thought < 60 && facing {
			if g.dice.IntN(3) == 0 {
				in.Swing, c.winding = true, true
			} else {
				in.Swing = !c.last.Swing
			}
			return
		}
	}
	if b.trade == guards || b.trade == holds || b.trade == stands || b.trade == besieges {
		// They guard between blows, which brings their shield back sooner.
		in.Guard = c.attackWait > 10 && c.gap < 14 || b.trade != besieges && to == stay && c.Shield*2 < c.MaxShield()
		if in.Guard {
			return
		}
	}
	if b.every == 0 || c.attackWait > 0 || !facing || c.gap > c.Magic.castFrom() || prey.Magic == Slop && c.Magic == Slop {
		return
	}
	ready := c.thought == 0
	// Two of them time a spell to go with a friend's.
	with := NoMagic
	if b.trade == coordinates {
		with = Water
	} else if b.trade == times {
		with = Gas
	}
	if with != NoMagic {
		if since := g.Steps - g.slopCast[with]; g.slopCast[with] > 0 && since < 30 {
			ready = c.thought < b.every/2
		}
	}
	if !ready || b.far == 0 && c.gap < 10 && c.Magic != Fire || c.Magic != Slop && c.Shield*3 <= c.MaxShield() {
		return // Its shield is what it throws with, so it keeps a third back.
	}
	in.Cast = !c.last.Cast
	if in.Cast {
		c.thought = b.every + g.dice.IntN(30)
		g.slopCast[c.Magic] = g.Steps
		if b.trade == perches && g.findPerch(c, prey, b) {
			c.flitting = 2 * StepsPerSecond
		}
	}
}

// findPerch picks somewhere else in sight of its prey to throw from.
func (g *Game) findPerch(c *Creature, prey *Fighter, b *Breed) bool {
	w := g.area(c.Area)
	for range 8 {
		sin, cos := math.Sincos(g.dice.Float64() * 2 * math.Pi)
		d := b.near + g.dice.Float64()*(b.far-b.near)
		v := prey.Feet.add(Vec{sin * d, cos * d, 6})
		if p := w.ways.at(v); p >= 0 {
			at := w.ways.pos(p).add(Vec{0, 0, b.gait.high})
			if at.sub(c.Feet).length() > 12 && g.sees(prey.eyeAt(), at) && g.sees(c.eyeAt(), at) {
				c.spot = at
				return true
			}
		}
	}
	return false
}

// tend is what slops with slop magic do for one another: shoot the hurt to heal
// them, and for some, blast.
func (g *Game) tend(c *Creature, b *Breed, in *Input) bool {
	doctor := b.trade == heals || b.trade == scavenges || b.trade == broods
	if (g.Steps+int64(c.ID))%30 == 0 {
		c.patient = 0
		worst := 0
		hurtNear := c.Health < c.MaxHealth
		for i := range g.Creatures {
			o := &g.Creatures[i]
			lost := o.MaxHealth - o.Health
			if o == c || o.Magic != Slop || o.Health <= 0 || lost == 0 {
				continue
			}
			d := o.Feet.sub(c.Feet).length()
			hurtNear = hurtNear || d < blastReach-2
			if lost > worst && (doctor || o.Health*2 <= o.MaxHealth) && d < castReach && g.sees(c.eyeAt(), o.eyeAt()) {
				worst, c.patient = lost, o.ID
			}
		}
		if (b.trade == commands || b.trade == broods) && c.powerWait == 0 && (hurtNear || c.sees && c.gap < blastReach-3) {
			in.Guard = true
			return true
		}
	}
	o := g.creature(c.patient)
	if o == nil || o.Health >= o.MaxHealth {
		c.patient = 0
		return false
	}
	look, tilt := c.turnTo(o.Feet.add(Vec{0, 0, o.Tall / 2}))
	in.Look, in.Tilt = look, tilt
	if c.attackWait == 0 && within(look, 600) && within(tilt, 600) {
		in.Cast = !c.last.Cast
	}
	return true
}

// loseHeart has those who see their leader burst stand or run, once each, by a
// roll (docs/plans/mods.md, "Enemy choices").
func (g *Game) loseHeart(leader *Fighter) {
	for _, p := range g.groups {
		if p.leader != leader.ID {
			continue
		}
		for i := range g.Creatures {
			c := &g.Creatures[i]
			if c.Home != p.area || c.Group != p.number || c.Health <= 0 || c.ID == leader.ID || !g.sees(c.eyeAt(), leader.eyeAt()) {
				continue
			}
			roll := g.roll() + c.Stats.Fighting
			if c.Health*2 <= c.MaxHealth {
				roll -= 4
			}
			for j := range g.Creatures {
				if o := &g.Creatures[j]; o.Health > 0 && o.ID != c.ID && o.Feet.sub(c.Feet).length() < 20 {
					roll++
				}
			}
			if roll < nerveNeeded {
				c.resting, c.winding = 5*StepsPerSecond, false
			}
		}
	}
}
