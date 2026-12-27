// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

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
	open          map[[2]int]bool // The walk squares up to the last station, and the patch.
	patch         map[[2]int]bool // A square's or green's open ground the walk goes round, if any.
	river         [2]int          // The river's first and last rows, if there is one; {0, -1} if not.
	climb         [2]int          // The hill's climb, first and last rows, one level a row; {0, -1} if none.
	middle        map[[2]int]bool // The walk's own squares, not its pavements.
	stations      []int           // Each station's square, by its place in walk: where its second plot's door is.
	plots         []plot          // Two to a station, numbered in order along the walk, each walk square's right side first.
	width, height int
}

// headWidth is the head of the street's width, in squares.
const headWidth = roomWidth

// StreetShape is how the main street runs, drawn by the seed and saved:
// straight down from the head of the street; bent, running south, then
// east or west for a stretch, then south again; winding, bent so two or three
// times; with a crossroads, a cross street
// running out both ways before the street goes on south; or round a square
// or a green, open ground to one side of the street that the walk goes round, with
// homes and shops facing it from outside, before the street goes on south.
type StreetShape struct {
	Kind  string `json:",omitempty"` // One of streetShapes; "" is straight.
	Flip  bool   `json:",omitempty"` // It bends west, or its square lies west of it, not east.
	Leave int    `json:",omitempty"` // Squares east of its usual place that the walk leaves the head of the street.
	Bends []int  `json:",omitempty"` // A winding street's stretches in turn: so many squares south, then so many east, or west below 0, and so on.
	Turn  int    `json:",omitempty"` // Squares south of the head before it bends, crosses or meets the square.
	Reach int    `json:",omitempty"` // How far it runs east, each arm of the crossing runs, or the square's walk runs east.
	Depth int    `json:",omitempty"` // How far the square's walk runs south, for a square or green.
	Width int    `json:",omitempty"` // One of streetWidths: a lane, or a roadway with a pavement either side.
	River int    `json:",omitempty"` // Squares down the street's last stretch to a river across the town, or 0 for none.
	Wide  int    `json:",omitempty"` // How many squares across the river is.
	Hill  int    `json:",omitempty"` // Squares on past the square and the river to the foot of a hill, or 0 for none.
	Rise  int    `json:",omitempty"` // How many levels the street climbs, one a row.
}

// Where a river crosses the street, and how wide it is, are seeded picks
// within these ranges, in squares; whether a town has one at all is a
// seeded pick too.
const (
	leastRiver, mostRiver = 2, 5
	leastWide, mostWide   = 1, 2
	leastHill, mostHill   = 1, 4
	leastRise, mostRise   = 1, 3
)

// streetWidths are how wide a main street can be, in squares: a lane one
// walk wide with doors either side, or a roadway with a pavement either
// side, the doors opening off the pavements.
var streetWidths = []int{1, 3}

// side is how far a door stands from the middle of the street.
func (s StreetShape) side() int { return (max(s.Width, 1) + 1) / 2 }

// round is how far the walk round a square runs east and south: round the
// square's own ground and the pavements either side of the walk.
func (s StreetShape) round() (int, int) {
	return s.Reach + 2*(s.side()-1), s.Depth + 2*(s.side()-1)
}

const (
	straightStreet = "straight"
	bentStreet     = "bent"
	windingStreet  = "winding" // Bent two or three times, either way.
	crossStreet    = "crossroads"
	squareStreet   = "square" // Paved.
	greenStreet    = "green"  // Grass.
)

// streetShapes are the shapes a main street can take.
var streetShapes = []string{straightStreet, bentStreet, windingStreet, crossStreet, squareStreet, greenStreet}

// Each shape's lengths are a seeded pick within these ranges, in squares.
const (
	leastTurn, mostTurn   = 1, 4
	leastReach, mostReach = 3, 6
	leastDepth, mostDepth = 3, 5
	leastBends, mostBends = 2, 3
	leastDown, mostDown   = 2, 6 // South between two bends; one more at least where there are pavements.
	leastSide, mostSide   = 3, 9 // East or west between two bends.
	mostLeave             = 2
)

// roundOpen reports whether the street goes round open ground.
func (s StreetShape) roundOpen() bool { return s.Kind == squareStreet || s.Kind == greenStreet }

// drawStreetShape is the seed's pick of the street's shape.
func (b *Town) drawStreetShape() StreetShape {
	kind := streetShapes[seededSample(b.Seed, "street/shape", 0)%uint64(len(streetShapes))]
	width := streetWidths[seededSample(b.Seed, "street/width", 0)%uint64(len(streetWidths))]
	draw := func(what string, least, most int) int {
		return least + int(seededSample(b.Seed, "street/shape/"+what, 0)%uint64(most-least+1))
	}
	leave := draw("leave", 0, mostLeave)
	switch kind {
	case straightStreet:
		return StreetShape{Kind: kind, Width: width, Leave: leave}.withRiver(b.Seed).withHill(b.Seed)
	case windingStreet:
		s := StreetShape{Kind: kind, Width: width, Leave: leave}
		for i := range draw("bends", leastBends, mostBends) {
			side := draw(fmt.Sprint("side/", i), leastSide, mostSide)
			if draw(fmt.Sprint("west/", i), 0, 1) == 1 {
				side = -side
			}
			s.Bends = append(s.Bends, draw(fmt.Sprint("down/", i), leastDown+s.side()-1, mostDown), side)
		}
		return s.withRiver(b.Seed).withHill(b.Seed)
	}
	s := StreetShape{Kind: kind, Width: width, Leave: leave, Flip: kind != crossStreet && draw("flip", 0, 1) == 1,
		Turn:  leastTurn + int(seededSample(b.Seed, "street/shape/turn", 0)%uint64(mostTurn-leastTurn+1)),
		Reach: leastReach + int(seededSample(b.Seed, "street/shape/reach", 0)%uint64(mostReach-leastReach+1))}
	if s.roundOpen() {
		s.Depth = leastDepth + int(seededSample(b.Seed, "street/shape/depth", 0)%uint64(mostDepth-leastDepth+1))
	}
	return s.withRiver(b.Seed).withHill(b.Seed)
}

// withHill is the shape with the seed's hill, if the town has one.
func (s StreetShape) withHill(seed int64) StreetShape {
	if seededSample(seed, "street/hill", 0)%2 == 0 {
		return s
	}
	s.Hill = leastHill + int(seededSample(seed, "street/hill/at", 0)%uint64(mostHill-leastHill+1))
	s.Rise = leastRise + int(seededSample(seed, "street/hill/rise", 0)%uint64(mostRise-leastRise+1))
	return s
}

// hillRows are the first and last rows of the climb, counted from the
// start of the street's last stretch: past the square and the river, if
// any; ok is false for a town with no hill.
func (s StreetShape) hillRows() (first, last int, ok bool) {
	if s.Hill == 0 {
		return 0, 0, false
	}
	first = s.Hill
	if s.roundOpen() {
		_, south := s.round()
		first += south
	}
	if _, river, ok := s.riverRows(); ok {
		first = river + 1 + s.Hill // The far bank first.
	}
	return first, first + s.Rise - 1, true
}

// withRiver is the shape with the seed's river, if the town has one.
func (s StreetShape) withRiver(seed int64) StreetShape {
	if seededSample(seed, "street/river", 0)%2 == 0 {
		return s
	}
	s.River = leastRiver + int(seededSample(seed, "street/river/at", 0)%uint64(mostRiver-leastRiver+1))
	s.Wide = leastWide + int(seededSample(seed, "street/river/wide", 0)%uint64(mostWide-leastWide+1))
	return s
}

// riverRows are the first and last rows of the river, counted from the
// start of the street's last stretch; ok is false for a town with none.
func (s StreetShape) riverRows() (first, last int, ok bool) {
	if s.River == 0 {
		return 0, 0, false
	}
	first = s.River
	if s.roundOpen() {
		_, south := s.round()
		first += south // Below the square, not beside it.
	}
	return first, first + s.Wide - 1, true
}

// validShape checks a saved shape against the ranges.
func (s StreetShape) valid() bool {
	if s.Width != 0 && !slices.Contains(streetWidths, s.Width) {
		return false
	}
	if s.River != 0 || s.Wide != 0 {
		if s.River < leastRiver || s.River > mostRiver || s.Wide < leastWide || s.Wide > mostWide {
			return false
		}
	}
	if s.Hill != 0 || s.Rise != 0 {
		if s.Hill < leastHill || s.Hill > mostHill || s.Rise < leastRise || s.Rise > mostRise {
			return false
		}
	}
	if s.Leave < 0 || s.Leave > mostLeave || s.Flip && s.Kind != bentStreet && !s.roundOpen() || len(s.Bends) > 0 != (s.Kind == windingStreet) {
		return false
	}
	switch s.Kind {
	case windingStreet:
		if s.Turn != 0 || s.Reach != 0 || s.Depth != 0 || len(s.Bends)%2 != 0 || len(s.Bends) < 2*leastBends || len(s.Bends) > 2*mostBends {
			return false
		}
		for i := 0; i < len(s.Bends); i += 2 {
			if down, side := s.Bends[i], max(s.Bends[i+1], -s.Bends[i+1]); down < leastDown || down > mostDown || side < leastSide || side > mostSide {
				return false
			}
		}
		return true
	case "", straightStreet:
		return s.Turn == 0 && s.Reach == 0 && s.Depth == 0
	case bentStreet, crossStreet:
		return s.Turn >= leastTurn && s.Turn <= mostTurn && s.Reach >= leastReach && s.Reach <= mostReach && s.Depth == 0
	case squareStreet, greenStreet:
		return s.Turn >= leastTurn && s.Turn <= mostTurn && s.Reach >= leastReach && s.Reach <= mostReach && s.Depth >= leastDepth && s.Depth <= mostDepth
	}
	return false
}

// headOffset is how far east the head of the street stands: room for
// whatever of the street runs west of it, and for the west pavement's doors.
func (s StreetShape) headOffset() int {
	west := 0 // How far west of where it leaves the head the walk ever goes.
	switch {
	case s.Kind == windingStreet:
		for x, i := 0, 1; i < len(s.Bends); i += 2 {
			x += s.Bends[i]
			west = max(west, -x)
		}
	case s.Kind == crossStreet, s.Kind == bentStreet && s.Flip:
		west = s.Reach
	case s.roundOpen() && s.Flip:
		west, _ = s.round()
	}
	if west > 0 && s.Kind != crossStreet {
		west = max(0, west-s.Leave)
	}
	return west + s.side() - 1
}

// streetRuns are the runs of the town's street, in order. The last runs on.
func (b *Town) streetRuns() []streetRun {
	s := b.StreetShape
	x := s.headOffset() + 1 + s.Leave
	at := func(x, y int) CellPosition { return CellPosition{FloorID: b.FloorID, X: x, Y: y} }
	out, home, sign := East, West, 1 // Out to the far side of a bend or square, and home again.
	if s.Flip {
		out, home, sign = West, East, -1
	}
	switch s.Kind {
	case bentStreet:
		turnY := roomHeight + s.Turn
		return []streetRun{
			{from: at(x, roomHeight), way: South, long: s.Turn},
			{from: at(x, turnY), way: out, long: s.Reach},
			{from: at(x+sign*s.Reach, turnY), way: South}}
	case windingStreet:
		var runs []streetRun
		y := roomHeight
		for i := 0; i < len(s.Bends); i += 2 {
			down, side, way := s.Bends[i], s.Bends[i+1], East
			if side < 0 {
				way = West
			}
			runs = append(runs, streetRun{from: at(x, y), way: South, long: down}, streetRun{from: at(x, y+down), way: way, long: max(side, -side)})
			x, y = x+side, y+down
		}
		return append(runs, streetRun{from: at(x, y), way: South})
	case crossStreet:
		crossY := roomHeight + s.Turn
		return []streetRun{
			{from: at(x, roomHeight), way: South, long: s.Turn},
			{from: at(x+1, crossY), way: East, long: s.Reach},
			{from: at(x-1, crossY), way: West, long: s.Reach},
			{from: at(x, crossY), way: South}}
	case squareStreet, greenStreet:
		// Along the square's north side, down its far side and back along
		// its south side; the street itself runs on down its near side.
		reach, south := s.round()
		top, bottom := roomHeight+s.Turn, roomHeight+s.Turn+south
		far := x + sign*reach
		return []streetRun{
			{from: at(x, roomHeight), way: South, long: s.Turn},
			{from: at(x+sign, top), way: out, long: reach},
			{from: at(far, top+1), way: South, long: south - 1},
			{from: at(far, bottom), way: home, long: reach},
			{from: at(x, top), way: South}}
	}
	return []streetRun{{from: at(x, roomHeight), way: South}}
}

// rightOf and leftOf are the squares to a walker's right and left.
func rightOf(at CellPosition, way Direction) CellPosition {
	turn := map[Direction]Direction{North: East, East: South, South: West, West: North}[way]
	next, _ := at.neighbor(turn)
	return next
}

// pavements are a walk square and the street's width either side of it.
func pavements(at CellPosition, way Direction, side int) []CellPosition {
	squares := []CellPosition{at}
	right, left := at, at
	for range side - 1 {
		right, left = rightOf(right, way), leftOf(left, way)
		squares = append(squares, right, left)
	}
	return squares
}

func leftOf(at CellPosition, way Direction) CellPosition {
	turn := map[Direction]Direction{North: West, West: South, South: East, East: North}[way]
	next, _ := at.neighbor(turn)
	return next
}

// openGround is the square's or green's ground inside the walk round it, or
// nothing for a street that goes round none.
func (b *Town) openGround() map[[2]int]bool {
	s := b.StreetShape
	if !s.roundOpen() {
		return nil
	}
	x, top := s.headOffset()+1+s.Leave, roomHeight+s.Turn
	reach, south := s.round()
	if s.Flip {
		x -= reach
	}
	ground := map[[2]int]bool{}
	for gx := x + s.side(); gx <= x+reach-s.side(); gx++ {
		for gy := top + s.side(); gy <= top+south-s.side(); gy++ {
			ground[[2]int{gx, gy}] = true
		}
	}
	return ground
}

// riverLines are what someone on the main street makes of the river: that
// they're on the bridge, or where the nearest of it they can see is.
func (b *Town) riverLines(at CellPosition, visible cellMask) []string {
	plan := b.streetPlan(b.streetStations())
	if plan.onBridge(at) {
		return []string{b.phrase("scene-on-bridge", "You are on the bridge over the river.")}
	}
	var near CellPosition
	best := -1
	for y := plan.river[0]; y <= plan.river[1] && y < len(visible); y++ {
		for x := range visible[y] {
			if w := (CellPosition{FloorID: at.FloorID, X: x, Y: y}); visible[y][x] && b.cellAt(w).Water {
				if d := chebyshev(at, w); best < 0 || d < best {
					near, best = w, d
				}
			}
		}
	}
	if best < 0 {
		return nil
	}
	to := "to the " + locationBearing(at, near)
	return []string{b.fillPhrase("scene-river-seen", "You see the river "+to+".", map[string]string{"to": to})}
}

// hillStepMessage is a step's words: up or down the hill's steps or steep
// lane where the step climbs or drops, or the usual words.
func (b *Town) hillStepMessage(from, dest CellPosition, dir Direction) string {
	if from.FloorID != b.FloorID || dest.FloorID != b.FloorID || b.cellAt(from).Level == b.cellAt(dest).Level {
		return b.stepMoveMessage(dir)
	}
	up, steps := b.cellAt(dest).Level > b.cellAt(from).Level, b.cellAt(dest).Steps || b.cellAt(from).Steps
	switch {
	case up && steps:
		return b.phrase("spatial-climb-steps", "You climb the steps.")
	case up:
		return b.phrase("spatial-climb-lane", "You walk up the steep lane.")
	case steps:
		return b.phrase("spatial-descend-steps", "You go down the steps.")
	}
	return b.phrase("spatial-descend-lane", "You walk down the steep lane.")
}

// hillLine is where someone on the hill's climb is, or "".
func (b *Town) hillLine(at CellPosition) string {
	plan := b.streetPlan(b.streetStations())
	switch {
	case plan.steps(at):
		return b.phrase("scene-on-steps", "You are on the steps up the hill.")
	case plan.steep(at):
		return b.phrase("scene-on-steep-lane", "You are on a steep lane up the hill.")
	}
	return ""
}

// openGroundLine is where someone standing on the square or green is.
func (b *Town) openGroundLine() string {
	if b.StreetShape.Kind == greenStreet {
		return b.phrase("scene-on-green", "You are on the green.")
	}
	return b.phrase("scene-in-square", "You are in the square.")
}

// streetPlan lays the street out for this many stations.
func (b *Town) streetPlan(stations int) streetPlan {
	if p, ok := b.planCache[stations]; ok {
		return p
	}
	runs := b.streetRuns()
	head := [2]int{b.StreetShape.headOffset(), headWidth}
	var plan streetPlan
	_, closing := b.StreetShape.round()
	river := [2]int{0, -1}
	if first, last, ok := b.StreetShape.riverRows(); ok {
		from := runs[len(runs)-1].from.Y
		river = [2]int{from + first, from + last}
		closing = max(closing, last+2) // Over the bridge and onto the far bank.
	}
	climb := [2]int{0, -1}
	if first, last, ok := b.StreetShape.hillRows(); ok {
		from := runs[len(runs)-1].from.Y
		climb = [2]int{from + first, from + last}
		closing = max(closing, last+2) // Up the hill and onto its top.
	}
	// The last stretch is laid at least as far as it must be drawn.
	for extra := stations + 2 + closing; ; extra += stations + 2 {
		plan = layStreet(runs, head, b.openGround(), river, closing, b.StreetShape.side(), extra, stations)
		plan.climb = climb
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
func layStreet(runs []streetRun, head [2]int, patch map[[2]int]bool, river [2]int, closing, side, extra, want int) streetPlan {
	plan := streetPlan{head: head, patch: patch, river: river, middle: map[[2]int]bool{}}
	var ways []Direction
	open := map[[2]int]bool{}
	for k := range patch {
		open[k] = true // No door opens onto the square itself.
	}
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
			plan.middle[[2]int{at.X, at.Y}] = true
			ways = append(ways, r.way)
			for _, p := range pavements(at, r.way, side) {
				open[[2]int{p.X, p.Y}] = true
			}
			at, _ = at.neighbor(r.way)
		}
	}
	doors := map[[2]int]bool{}
	inHead := func(at CellPosition) bool {
		return at.Y >= 0 && at.Y < roomHeight && at.X >= head[0] && at.X < head[0]+head[1]
	}
	touchesHead := func(at CellPosition) bool {
		for _, way := range []Direction{North, East, South, West} {
			if n, _ := at.neighbor(way); inHead(n) {
				return true
			}
		}
		return false
	}
	fits := func(door, front CellPosition) bool {
		k := [2]int{door.X, door.Y}
		if door.X < 0 || door.Y < roomHeight || open[k] || doors[k] || plan.inRiver(door.Y) { // Not beside the head of the street, nor in the river.
			return false
		}
		if touchesHead(door) && !touchesHead(front) {
			return false // It would be a way from the head of the street through someone's door.
		}
		for _, way := range []Direction{North, East, South, West} {
			n, _ := door.neighbor(way)
			if n != front && open[[2]int{n.X, n.Y}] {
				return false // It would open on two stretches of walk.
			}
		}
		return true
	}
	// Doors go in order along the walk, each square's right side first, and
	// pair up into stations: on a straight street both sides of one square,
	// round a square or a bend the outer side of two squares in turn.
	for i, at := range plan.walk {
		for _, out := range []func(CellPosition, Direction) CellPosition{rightOf, leftOf} {
			front := at
			for range side - 1 {
				front = out(front, ways[i]) // Across the pavement.
			}
			door := out(front, ways[i])
			if len(plan.stations) == want || !fits(door, front) {
				continue
			}
			doors[[2]int{door.X, door.Y}] = true
			plan.plots = append(plan.plots, plot{door: door, front: front, along: at, number: len(plan.plots) + 1})
			if len(plan.plots)%2 == 0 {
				plan.stations = append(plan.stations, i)
			}
		}
	}
	plan.plots = plan.plots[:2*len(plan.stations)]
	plan.width, plan.height = head[0]+head[1], roomHeight
	plan.open = map[[2]int]bool{}
	if len(plan.stations) > 0 {
		// Every square of the runs before the last, and the last run's up
		// to the last station, or at least its first square past the bend
		// or crossing, so the street is seen to go on; round a square, at
		// least down its side, so the walk goes all the way round.
		upTo := min(max(plan.stations[len(plan.stations)-1], lastRun+max(1, closing)), len(plan.walk)-1)
		for i, at := range plan.walk[:upTo+1] {
			for _, p := range pavements(at, ways[i], side) {
				plan.open[[2]int{p.X, p.Y}] = true
				plan.width, plan.height = max(plan.width, p.X+2), max(plan.height, p.Y+1)
			}
		}
		for k := range patch {
			plan.open[k] = true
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

// inRiver reports whether a row is the river's.
func (p streetPlan) inRiver(y int) bool { return y >= p.river[0] && y <= p.river[1] }

// water reports whether a square of the main street is the river's: its
// rows, but for the bridge.
func (p streetPlan) water(at CellPosition) bool { return p.inRiver(at.Y) && !p.isWalk(at) }

// onBridge reports whether a square is on the bridge over the river.
func (p streetPlan) onBridge(at CellPosition) bool {
	return p.inRiver(at.Y) && p.open[[2]int{at.X, at.Y}]
}

// level is how high a row of the main street stands: 0 below the hill,
// one more a row up the climb, and the top's level past it.
func (p streetPlan) level(y int) int {
	if p.climb[1] < p.climb[0] || y < p.climb[0] {
		return 0
	}
	return min(y, p.climb[1]) - p.climb[0] + 1
}

// steps reports whether a square of the main street is steps up the hill:
// a pavement on the climb. The roadway, or a lane, climbs as a steep lane.
func (p streetPlan) steps(at CellPosition) bool {
	k := [2]int{at.X, at.Y}
	return at.Y >= p.climb[0] && at.Y <= p.climb[1] && p.open[k] && !p.middle[k]
}

// steep reports whether a square of the main street is on the climb.
func (p streetPlan) steep(at CellPosition) bool {
	return at.Y >= p.climb[0] && at.Y <= p.climb[1] && p.isWalk(at)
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

// streetStations is how many stations the main street has: one for each
// row of homes, a row for each public place, and the far row of the
// graveyard and the hall (town_services.go, council.go).
func (b *Town) streetStations() int { return b.streetRows() + b.publicRows() + b.endRows() }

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
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if b.Cells[y][x].SpaceID == "" { // Not laid yet.
				b.Cells[y][x] = TownCell{SpaceID: b.StreetID, Wall: !plan.isWalk(at)}
			}
			if b.Cells[y][x].SpaceID == b.StreetID {
				b.Cells[y][x].Water = plan.water(at) // The river runs right across the town.
				b.Cells[y][x].Level = plan.level(y)  // So does the hill.
				b.Cells[y][x].Steps = plan.steps(at)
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
