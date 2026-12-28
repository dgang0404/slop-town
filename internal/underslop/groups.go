// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
)

// meeting is one row of "How many slops turn up together" (docs/plans/mods.md):
// how many more grade 1 slops there are, and the chances in 1,000 of each grade
// being the strongest.
type meeting struct {
	extra  int
	grades [5]int
}

// The rows run from easy to super duper duper duper hard. The arcade has no
// difficulty to choose, so going deeper moves down them: ours.
var meetings = [...]meeting{
	{-1, [5]int{650, 240, 80, 25, 5}},
	{0, [5]int{550, 270, 120, 50, 10}},
	{1, [5]int{450, 290, 170, 70, 20}},
	{2, [5]int{400, 290, 200, 80, 30}},
	{3, [5]int{370, 290, 210, 100, 30}},
	{4, [5]int{340, 290, 220, 110, 40}},
	{5, [5]int{310, 280, 230, 130, 50}},
}

// From the same place: how many grade 1 slops come with each, before the extra,
// and the other guards by grade.
var (
	common = [5][2]int{{2, 4}, {2, 4}, {3, 5}, {4, 6}, {5, 7}}
	others = [5][]int{nil, nil, {2}, {2, 2}, {2, 2, 3}}
)

// Ours, to change after playing it.
const (
	areasPerRow   = 2    // Areas before moving down a row.
	placesPerLair = 5000 // Places to stand, of 4 square feet, for each group after the first.
	mostGroups    = 3
	mostInArea    = 30   // The most slops in one area.
	fromTheStart  = 80.0 // How far a group is from the way in, by foot, in feet.
	betweenLairs  = 60.0
	localShare    = 6 // In 10, how many are the area's own kind.
	callReach     = 50.0
	scoutReach    = 100.0 // For those whose trade is to raise the alarm.
)

// group is slops that turned up together.
type group struct {
	area   int
	number int // In its area.
	leader int // Its ID.
	at     Vec // Its lair.
	home   field
	order  order
	until  int64 // When the order ends.
	turn   int   // Which half has been sent out.
}

// order is what a leader has the rest doing.
type order int

const (
	noOrder  order = iota
	goRound        // Go round behind.
	comeBack       // Back to the lair, out of sight.
	byHalves       // Half go in while half stay by the leader.
)

// give is an order for so many steps.
func (g *Game) give(p *group, o order, steps int) { p.order, p.until = o, g.Steps+int64(steps) }

func (g *Game) groupOf(c *Creature) *group {
	for _, p := range g.groups {
		if p.area == c.Home && p.number == c.Group {
			return p
		}
	}
	return nil
}

func (g *Game) creature(id int) *Creature {
	for i := range g.Creatures {
		if c := &g.Creatures[i]; c.ID == id && c.Health > 0 {
			return c
		}
	}
	return nil
}

// company rolls what turns up together. Leader first, then guards, then the
// common ones.
func company(r *rand.Rand, row meeting, local Magic) []int {
	kind := func() Magic {
		if local != NoMagic && r.IntN(10) < localShare {
			return local
		}
		return Magic(1 + r.IntN(int(Slop)))
	}
	n, top := r.IntN(1000), 0
	for top < 4 && n >= row.grades[top] {
		n -= row.grades[top]
		top++
	}
	var out []int
	if top > 0 {
		out = append(out, breedOf(top+1, kind()))
	}
	for _, grade := range others[top] {
		out = append(out, breedOf(grade, kind()))
	}
	count := common[top][0] + r.IntN(common[top][1]-common[top][0]+1) + row.extra
	for range max(1, count) {
		out = append(out, breedOf(1, kind()))
	}
	return out
}

// hatch puts slops in each area that has just been made ready. What's there
// goes by the seed and the area alone, so an area come back to has the same
// slops but for those that have burst.
func (g *Game) hatch() {
	for _, l := range g.ground {
		if g.peopled[l.n] {
			continue
		}
		g.peopled[l.n] = true
		g.people(l, l.n)
	}
	for i := 0; i < len(g.groups); i++ {
		if g.area(g.groups[i].area) == nil {
			g.groups = append(g.groups[:i], g.groups[i+1:]...)
			i--
		}
	}
	for n := range g.peopled {
		if g.area(n) == nil {
			delete(g.peopled, n)
		}
	}
}

// people puts an area's slops in it, for so many areas down.
func (g *Game) people(l loaded, deep int) {
	r := rand.New(rand.NewPCG(uint64(g.Seed), 0x9e0000+uint64(l.n)))
	n := l.world.ways
	m := &l.world.Map
	if m.Slopless {
		return
	}
	var lairs []Lair
	lairs = append(lairs, m.Lairs...)
	open := 0
	for _, d := range n.entry.far {
		if d < unreached {
			open++
		}
	}
	want := min(mostGroups, 1+deep, 1+open/placesPerLair) // The first area is gentle.
	for tries := 0; open > 0 && len(lairs) < want && tries < 400; tries++ {
		p := int32(r.IntN(len(n.z)))
		// A step on level ground is 5 for 2 feet.
		if d := n.entry.far[p]; d == unreached || float64(d)*.4 < fromTheStart || !n.roomy(p) {
			continue
		}
		at, apart := n.pos(p), true
		for _, o := range lairs {
			apart = apart && o.At.sub(at).length() > betweenLairs
		}
		if apart && m.Inside.holds(at) {
			lairs = append(lairs, Lair{Start: Start{At: at, Face: Turn(r.IntN(int(fullTurn)))}})
		}
	}
	row := meetings[min(deep/areasPerRow, len(meetings)-1)]
	index := 0
	for number, lair := range lairs {
		var who []int
		for _, name := range lair.Slops {
			if b := BreedNamed(name); b >= 0 {
				who = append(who, b)
			}
		}
		if len(lair.Slops) == 0 {
			who = company(r, row, m.Leans)
		}
		home := n.at(lair.At)
		if len(who) > 0 && Breeds[who[0]].Grade == 5 { // A boss lives where there's room for it.
			for _, near := range n.around(home, 1500) {
				if n.spacious(near, &Breeds[who[0]]) {
					home, lair.At = near, n.pos(near)
					break
				}
			}
		}
		p := &group{area: l.n, number: number, at: lair.At}
		p.home.begin(n, home, nil)
		g.groups = append(g.groups, p)
		spots := n.around(home, 700)
		for i, b := range who {
			if index >= mostInArea {
				return
			}
			bit := uint64(1) << index
			index++
			at := g.placeFor(n, r, spots, lair.At, i, len(who), Breeds[b].Grade)
			if c := g.member(l.n, bit); c != nil && i == 0 {
				p.leader = c.ID
			}
			if g.burstIn[l.n]&bit != 0 || g.member(l.n, bit) != nil || math.IsInf(at.Z, 0) {
				continue
			}
			g.nextID++
			c := Creature{Fighter: standAt(Start{At: at, Face: lair.Face}), Home: l.n, Group: number, Breed: b, bit: bit, post: at, was: at, spot: at}
			c.become(b)
			c.ID, c.Area = g.nextID, l.n
			if i == 0 {
				p.leader = c.ID
			}
			g.Creatures = append(g.Creatures, c)
			g.gather()
		}
	}
}

// member is one of an area's slops, if it's still about: it may have wandered off
// while its area was dropped.
func (g *Game) member(area int, bit uint64) *Creature {
	for i := range g.Creatures {
		if c := &g.Creatures[i]; c.Home == area && c.bit == bit {
			return c
		}
	}
	return nil
}

// placeFor finds a member of a group somewhere to wait: the leader at the lair,
// guards close by, and the common ones scattered along the ways to it.
func (g *Game) placeFor(n *ways, r *rand.Rand, spots []int32, lair Vec, i, of, grade int) Vec {
	if i == 0 && g.fits(nil, lair.X, lair.Y, lair.Z, standHeight) {
		return lair
	}
	if len(spots) > 0 {
		from, to := 1, min(len(spots), 60)
		if grade == 1 && of > 1 {
			to = len(spots)
		}
		for range 60 {
			if at := n.pos(spots[min(len(spots)-1, from+r.IntN(to))]); g.fits(nil, at.X, at.Y, at.Z, standHeight) {
				return at
			}
		}
	}
	return Vec{0, 0, math.Inf(-1)}
}

// roomy says whether there are places all round one, all on the level.
func (n *ways) roomy(p int32) bool {
	for _, to := range n.link[p] {
		if to < 0 || math.Abs(float64(n.z[to]-n.z[p])) > .1 {
			return false
		}
	}
	return true
}

// level counts the places round one that are on the level with it.
func (n *ways) level(p int32) int {
	count := 0
	for _, to := range n.link[p] {
		if to >= 0 && math.Abs(float64(n.z[to]-n.z[p])) < .1 {
			count++
		}
	}
	return count
}

// around lists the places nearest one that can walk to it and back, nearest
// first.
func (n *ways) around(p int32, most int) []int32 {
	if p < 0 {
		return nil
	}
	out := []int32{p}
	seen := map[int32]bool{p: true}
	for i := 0; i < len(out) && len(out) < most; i++ {
		for k, to := range n.link[out[i]] {
			if to >= 0 && !seen[to] && n.hop[out[i]]>>k&1 == 0 && n.link[to][(k+4)%8] == out[i] {
				seen[to] = true
				out = append(out, to)
			}
		}
	}
	return out
}

// sweep takes away slops that have burst, or been left far behind.
func (g *Game) sweep() {
	kept := g.Creatures[:0]
	for _, c := range g.Creatures {
		if c.Health <= 0 {
			g.burstIn[c.Home] |= c.bit
		} else if g.area(c.Area) != nil {
			kept = append(kept, c)
		}
	}
	g.Creatures = kept
}

// wake has a slop's friends within earshot come too.
func (g *Game) wake(c *Creature, reach float64) {
	g.show(sight{what: sightCall, magic: c.Magic, at: c.Feet.add(Vec{0, 0, c.Tall + .6})})
	for i := range g.Creatures {
		o := &g.Creatures[i]
		if o != c && !o.awake && o.Health > 0 && Breeds[o.Breed].trade != ambushes && o.Feet.sub(c.Feet).length() < reach {
			o.awake, o.prey, o.noticed = true, c.prey, g.Steps
			o.thought, o.woke = 20, g.Steps
		}
	}
}

// track is where a player was last noticed, by any slop, and the ways there.
// Slops work together against outsiders (docs/plans/mods.md, "Nests and growing
// up"), so those after someone all know it.
type track struct {
	at    Vec
	since int64 // When they were last noticed, and nought for never.
	area  int
	// Where slops make for: place, unless nobody can walk there, as on a roof with
	// no stairs. Then it's somewhere near that they can see it from, and it's out
	// of their reach.
	place, goal int32
	in          *ways
	outOfReach  bool
	looked      int64
	// Two sets of ways, straight there and round behind, each with the last
	// finished one and the one being worked out.
	ready, making [2]field
}

const (
	straightThere = 0
	roundBehind   = 1
	// placesPerStep is the most places filled in for slops' ways in a step, all
	// together. Ours, for speed.
	placesPerStep = 1200
)

func (g *Game) notice(i int) {
	p, t := &g.Players[i], &g.tracks[i]
	if g.area(p.Area) != nil {
		t.at, t.since, t.area = p.Feet, g.Steps, p.Area
	}
}

const (
	lookoutReach   = 60.0               // Ours. Less than a slop's spells go.
	lookoutNear    = 5.0                // So close to it they stop, and not before, to leave the way clear.
	lookoutEvery   = 2                  // Squares between the places tried.
	lookoutCramped = 10.0               // How much further they'd go for each side that's clear as well.
	lookoutAgain   = StepsPerSecond / 2 // Steps before looking for another.
)

// lookout finds somewhere near that slops can walk to with a clear view of
// somewhere they can't, best with room for a few of them. Failing that it's the
// nearest place to it.
func (g *Game) lookout(n *ways, place int32) int32 {
	at := n.pos(place)
	i, j := int(n.square[place])%n.across, int(n.square[place])/n.across
	type spot struct {
		p   int32
		far float64
	}
	var spots []spot
	reach := int(lookoutReach/n.size) / lookoutEvery
	for y := -reach; y <= reach; y++ {
		for x := -reach; x <= reach; x++ {
			for p, end := n.in(i+x*lookoutEvery, j+y*lookoutEvery); p < end; p++ {
				if far := n.pos(p).sub(at).length(); n.reached[p] && far < lookoutReach && n.level(p) >= 5 {
					spots = append(spots, spot{p, far})
				}
			}
		}
	}
	if len(spots) == 0 {
		return place
	}
	slices.SortFunc(spots, func(a, b spot) int { return cmp.Or(cmp.Compare(a.far, b.far), cmp.Compare(a.p, b.p)) })
	best, least := spots[0].p, math.Inf(1)
	for _, s := range spots {
		if s.far >= least {
			break
		}
		view := func(d Vec) bool { return g.sees(n.pos(s.p).add(d), at.add(Vec{0, 0, standEye})) }
		if !view(lookoutRoom[0]) {
			continue
		}
		cost := s.far
		for _, d := range lookoutRoom[1:] {
			if !view(d) || !g.sees(n.pos(s.p).add(lookoutRoom[0]), n.pos(s.p).add(d)) {
				cost += lookoutCramped
			}
		}
		if cost < least {
			best, least = s.p, cost
		}
	}
	return best
}

// lookoutRoom is where the slops round a place would look from, the middle one
// first. The shortest has to see from there too.
var lookoutRoom = [...]Vec{{0, 0, 1.8}, {5, 0, 1.8}, {-5, 0, 1.8}, {0, 5, 1.8}, {0, -5, 1.8}}

// findWays keeps the ways to everyone being chased up to date, a little each
// step.
func (g *Game) findWays() {
	left, chased := placesPerStep, 0
	for i := range g.tracks {
		if t := &g.tracks[i]; t.since > 0 && g.Steps-t.since <= keepLooking {
			chased++
		}
	}
	for _, p := range g.groups {
		if !p.home.done {
			p.home.work(p.home.ways, left/2)
			left /= 2
			break
		}
	}
	for i := range g.tracks {
		t := &g.tracks[i]
		w := g.area(t.area)
		if t.since == 0 || w == nil || g.Steps-t.since > keepLooking {
			continue
		}
		place := w.ways.at(t.at)
		if place < 0 {
			continue
		}
		if t.in != w.ways || place != t.place && (!t.outOfReach || g.Steps-t.looked >= lookoutAgain) {
			t.place, t.goal, t.in, t.outOfReach = place, place, w.ways, !w.ways.reached[place]
			if t.outOfReach {
				t.looked = g.Steps
				t.goal = g.lookout(w.ways, place)
			}
		}
		goal := t.goal
		for k := range t.making {
			f := &t.making[k]
			// Whoever it is may have turned round, so the way behind them is looked for
			// again every second.
			if f.ways != w.ways || f.done && (f.goal != goal || k == roundBehind && g.Steps%StepsPerSecond == 0) {
				var s *shun
				if k == roundBehind {
					p := &g.Players[i]
					x, y := p.Face.sincos()
					s = &shun{true, t.at, x, y}
				}
				f.begin(w.ways, goal, s)
			}
			if !f.done && f.work(w.ways, left/(2*chased)) {
				// Keep the one just finished; its room is used again next time.
				t.ready[k], t.making[k] = t.making[k], t.ready[k]
				t.making[k].ways, t.making[k].goal, t.making[k].done = t.ready[k].ways, t.ready[k].goal, true
			}
		}
	}
}

// Rouse has every slop know where every player is, for tests.
