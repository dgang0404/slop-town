// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Street plans (varied layouts, piece 4, 17 December 2026). The main street
// is drawn from a plan, not fixed columns: the head of the street, an open
// square of roomHeight rows where the table stands, and a walk that leaves
// it in straight runs. A plot is a front door beside the walk and the walk
// square in front of it. Where doors may go follows one rule, whatever the
// shape: a door is a square off the walk, next to just one walk square, its
// front, and no other door's square. A walk square whose two sides both
// take a door is a station; corners and crossings, where they can't, have
// none. Stations are numbered along the walk: the walker's right odd, the
// left even, so a street running south has odd numbers on the west side, as
// streets always have here. The street grows at its far end, which always
// runs on south, so earlier squares and numbers never move.

// streetRun is a straight stretch of walk: from its first square, one way,
// for so many squares, or on and on (0) for the last.
type streetRun struct {
	from CellPosition
	way  Direction
	long int
}

// streetPlan is the main street laid out for so many stations.
type streetPlan struct {
	head          [2]int          // The head of the street's west edge and width.
	walk          []CellPosition  // Every walk square past the head, in order along the street.
	open          map[[2]int]bool // The walk squares up to the last station.
	stations      []int           // Each station's square, by its place in walk.
	plots         []plot          // Two to a station: the right side's, then the left's.
	width, height int
}

// headWidth is the head of the street's width, in squares.
const headWidth = roomWidth

// StreetShape is how the main street runs, drawn by the seed and saved:
// straight down from the head of the street; bent, running south, then
// east for a stretch, then south again; or with a crossroads, a cross
// street running out both ways before the street goes on south.
type StreetShape struct {
	Kind  string `json:",omitempty"` // One of streetShapes; "" is straight.
	Turn  int    `json:",omitempty"` // Squares south of the head before it bends or crosses.
	Reach int    `json:",omitempty"` // How far it runs east, or each arm of the crossing runs.
}

const (
	straightStreet = "straight"
	bentStreet     = "bent"
	crossStreet    = "crossroads"
)

// streetShapes are the shapes a main street can take.
var streetShapes = []string{straightStreet, bentStreet, crossStreet}

// Each shape's lengths are a seeded pick within these ranges, in squares.
const (
	leastTurn, mostTurn   = 1, 4
	leastReach, mostReach = 3, 6
)

// drawStreetShape is the seed's pick of the street's shape.
func (b *Town) drawStreetShape() StreetShape {
	kind := streetShapes[seededSample(b.Seed, "street/shape", 0)%uint64(len(streetShapes))]
	if kind == straightStreet {
		return StreetShape{Kind: kind}
	}
	return StreetShape{Kind: kind,
		Turn:  leastTurn + int(seededSample(b.Seed, "street/shape/turn", 0)%uint64(mostTurn-leastTurn+1)),
		Reach: leastReach + int(seededSample(b.Seed, "street/shape/reach", 0)%uint64(mostReach-leastReach+1))}
}

// validShape checks a saved shape against the ranges.
func (s StreetShape) valid() bool {
	switch s.Kind {
	case "", straightStreet:
		return s.Turn == 0 && s.Reach == 0
	case bentStreet, crossStreet:
		return s.Turn >= leastTurn && s.Turn <= mostTurn && s.Reach >= leastReach && s.Reach <= mostReach
	}
	return false
}

// headOffset is how far east the head of the street stands: room for a
// crossing's west arm.
func (s StreetShape) headOffset() int {
	if s.Kind == crossStreet {
		return s.Reach
	}
	return 0
}

// streetRuns are the runs of the town's street, in order. The last runs on.
func (b *Town) streetRuns() []streetRun {
	s := b.StreetShape
	x := s.headOffset() + 1
	at := func(x, y int) CellPosition { return CellPosition{FloorID: b.FloorID, X: x, Y: y} }
	switch s.Kind {
	case bentStreet:
		turnY := roomHeight + s.Turn
		return []streetRun{
			{from: at(x, roomHeight), way: South, long: s.Turn},
			{from: at(x, turnY), way: East, long: s.Reach},
			{from: at(x+s.Reach, turnY), way: South}}
	case crossStreet:
		crossY := roomHeight + s.Turn
		return []streetRun{
			{from: at(x, roomHeight), way: South, long: s.Turn},
			{from: at(x+1, crossY), way: East, long: s.Reach},
			{from: at(x-1, crossY), way: West, long: s.Reach},
			{from: at(x, crossY), way: South}}
	}
	return []streetRun{{from: at(x, roomHeight), way: South}}
}

// rightOf and leftOf are the squares to a walker's right and left.
func rightOf(at CellPosition, way Direction) CellPosition {
	turn := map[Direction]Direction{North: East, East: South, South: West, West: North}[way]
	next, _ := at.neighbor(turn)
	return next
}

func leftOf(at CellPosition, way Direction) CellPosition {
	turn := map[Direction]Direction{North: West, West: South, South: East, East: North}[way]
	next, _ := at.neighbor(turn)
	return next
}

// streetPlan lays the street out for this many stations.
func (b *Town) streetPlan(stations int) streetPlan {
	if p, ok := b.planCache[stations]; ok {
		return p
	}
	runs := b.streetRuns()
	head := [2]int{b.StreetShape.headOffset(), headWidth}
	var plan streetPlan
	for extra := stations + 2; ; extra += stations + 2 {
		plan = layStreet(runs, head, extra, stations)
		if len(plan.stations) >= stations {
			break
		}
	}
	if b.planCache == nil {
		b.planCache = map[int]streetPlan{}
	}
	b.planCache[stations] = plan
	return plan
}

// layStreet walks the runs, the last for extra squares, and finds the
// first so many stations. The squares past them are looked at too, so a door
// is never put where the walk will later come.
func layStreet(runs []streetRun, head [2]int, extra, want int) streetPlan {
	plan := streetPlan{head: head}
	var ways []Direction
	open := map[[2]int]bool{}
	lastRun := 0 // Where the last run's squares start in walk.
	for i, r := range runs {
		if i == len(runs)-1 {
			lastRun = len(plan.walk)
		}
		at, n := r.from, r.long
		if n == 0 {
			n = extra
		}
		for range n {
			plan.walk = append(plan.walk, at)
			ways = append(ways, r.way)
			open[[2]int{at.X, at.Y}] = true
			at, _ = at.neighbor(r.way)
		}
	}
	inHead := func(x, y int) bool { return y >= 0 && y < roomHeight && x >= head[0] && x < head[0]+head[1] }
	doors := map[[2]int]bool{}
	fits := func(door, front CellPosition) bool {
		k := [2]int{door.X, door.Y}
		if door.X < 0 || door.Y < 0 || open[k] || doors[k] || inHead(door.X, door.Y) {
			return false
		}
		for _, way := range []Direction{North, East, South, West} {
			n, _ := door.neighbor(way)
			if n != front && open[[2]int{n.X, n.Y}] {
				return false // It would open on two stretches of walk.
			}
		}
		return true
	}
	for i, at := range plan.walk {
		if len(plan.stations) == want {
			break
		}
		right, left := rightOf(at, ways[i]), leftOf(at, ways[i])
		if !fits(right, at) || !fits(left, at) {
			continue
		}
		k := len(plan.stations)
		doors[[2]int{right.X, right.Y}], doors[[2]int{left.X, left.Y}] = true, true
		plan.stations = append(plan.stations, i)
		plan.plots = append(plan.plots, plot{door: right, front: at, number: 2*k + 1}, plot{door: left, front: at, number: 2*k + 2})
	}
	plan.width, plan.height = head[0]+head[1], roomHeight
	plan.open = map[[2]int]bool{}
	if len(plan.stations) > 0 {
		// Every square of the runs before the last, and the last run's up
		// to the last station, or at least its first square past the bend
		// or crossing, so the street is seen to go on.
		upTo := min(max(plan.stations[len(plan.stations)-1], lastRun+1), len(plan.walk)-1)
		for _, at := range plan.walk[:upTo+1] {
			plan.open[[2]int{at.X, at.Y}] = true
			plan.width, plan.height = max(plan.width, at.X+2), max(plan.height, at.Y+1)
		}
		for _, p := range plan.plots {
			plan.width, plan.height = max(plan.width, p.door.X+1), max(plan.height, p.door.Y+1)
		}
	}
	return plan
}

// isWalk reports whether a square of the main street is open in the plan:
// the head of the street, or the walk up to its last station.
func (p streetPlan) isWalk(at CellPosition) bool {
	if at.Y >= 0 && at.Y < roomHeight && at.X >= p.head[0] && at.X < p.head[0]+p.head[1] {
		return true
	}
	return p.open[[2]int{at.X, at.Y}]
}

// end is the street's far end: the last station's square.
func (p streetPlan) end() CellPosition {
	if len(p.stations) == 0 {
		return CellPosition{}
	}
	return p.walk[p.stations[len(p.stations)-1]]
}

// stationSquare is a station's square on the walk.
func (p streetPlan) stationSquare(k int) CellPosition { return p.walk[p.stations[k]] }

// stationOf is the station whose square this is, or -1.
func (p streetPlan) stationOf(at CellPosition) int {
	for k := range p.stations {
		if p.stationSquare(k) == at {
			return k
		}
	}
	return -1
}

// shiftGround moves the head of the street east by so many squares, with
// whoever and whatever already stands on it: room for a crossing's west arm.
func (b *Town) shiftGround(by int) {
	if by == 0 {
		return
	}
	for y := range b.Cells {
		pad := make([]TownCell, by)
		for x := range pad {
			pad[x] = TownCell{SpaceID: b.StreetID, Wall: true}
		}
		b.Cells[y] = append(pad, b.Cells[y]...)
	}
	for id, e := range b.Entities {
		if e.Placement.HolderID == "" && e.Placement.Cell.FloorID == b.FloorID {
			e.Placement.Cell.X += by
			b.Entities[id] = e
		}
	}
	for i := range b.Homes {
		for _, at := range []*CellPosition{&b.Homes[i].Post, &b.Homes[i].Outside} {
			if at.FloorID == b.FloorID {
				at.X += by
			}
		}
	}
}

// junctionPlots are the main street's plots a side street can open from,
// last first: those on a stretch running north or south, whose doors face
// east or west.
func (b *Town) junctionPlots() []plot {
	var corners []plot
	plots := b.streetPlan(mainStreetRows).plots
	for i := len(plots) - 1; i >= 0; i-- {
		if p := plots[i]; p.door.Y == p.front.Y {
			corners = append(corners, p)
		}
	}
	return corners
}

// streetStations is how many stations the main street has: one for each
// row of homes, and the graveyard's (graveyard.go).
func (b *Town) streetStations() int { return b.streetRows() + b.graveyardRows() }

// growStreet lays the main street out to this many stations: the floor
// grows at its far end and takes the plan's squares there; what's already
// laid, doorways opened included, stays as it is.
func (b *Town) growStreet(stations int) {
	plan := b.streetPlan(stations)
	for len(b.Cells) < plan.height {
		b.Cells = append(b.Cells, nil)
	}
	for y := range b.Cells {
		for x := len(b.Cells[y]); x < plan.width; x++ {
			b.Cells[y] = append(b.Cells[y], TownCell{})
		}
		for x := range b.Cells[y] {
			if b.Cells[y][x].SpaceID == "" { // Not laid yet.
				b.Cells[y][x] = TownCell{SpaceID: b.StreetID, Wall: !plan.isWalk(CellPosition{FloorID: b.FloorID, X: x, Y: y})}
			}
		}
	}
	for y := range b.Cells { // Squares laid as wall at an end that has since grown into walk.
		for x := range b.Cells[y] {
			if at := (CellPosition{FloorID: b.FloorID, X: x, Y: y}); y >= roomHeight && plan.isWalk(at) {
				b.Cells[y][x].Wall = false
			}
		}
	}
}
