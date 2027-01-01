// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Several streets (docs/plans/big-town.md, step 1). A town too big for one
// street has side streets: the main street is laid as before, up to
// mainStreetRows rows, and side streets branch off it, and off each other.
// The seed decides where each opens, which of the four ways it runs, how long
// it is, what it's called and who lives where (owner, 26 December 2026: the
// town map "needs to be more random"). They're laid on one sheet with the
// main street, so no two streets cross. Each is a floor of its own, three
// squares across: the walk between a row of plots on each side, numbered
// from the junction. People on different streets don't see each other.
//
// A town that fits on one street has none.
const (
	mainStreetRows    = 12 // The most rows the main street runs before side streets branch off.
	leastSidePlots    = 3  // The fewest plots on each side of a side street, unless that's all the town still needs.
	mostSidePlots     = 14 // The most, in a town that doesn't need longer ones to fit.
	mostSideStreets   = 24 // Past about this many they grow longer instead.
	mostDeep          = 3  // How many side streets one can be from the main street, itself counted.
	mostOffSideStreet = 2  // How many side streets open off one side street.
)

// SideStreet is one street branching off the main street.
type SideStreet struct {
	Name    string // The ID of its name, from the street names list.
	FloorID string
	Cells   [][]TownCell // Plots flank the walk. Older streets have just one lane.
	Corner  CellPosition // The square it opens from, on the main street or another side street: a plot left open.
	West    bool         // For a street with no Way: it runs west from the main street, or east.
	Way     Direction    `json:",omitempty"` // The way it runs from its corner. Towns made before 26 December 2026 have none.
}

// upAndDown reports whether the street runs north or south.
func (s *SideStreet) upAndDown() bool { return s.Way == North || s.Way == South }

// long is how many squares of walk it has, its mouth included.
func (s *SideStreet) long() int {
	if s.upAndDown() {
		return len(s.Cells)
	}
	return len(s.Cells[1])
}

func (s *SideStreet) centre() int {
	if s.upAndDown() {
		return len(s.Cells[0]) / 2
	}
	return len(s.Cells) / 2
}

// walkAt is the walk's square so many along from the mouth.
func (s *SideStreet) walkAt(k int) CellPosition {
	switch s.away() {
	case South:
		return CellPosition{FloorID: s.FloorID, X: s.centre(), Y: k}
	case North:
		return CellPosition{FloorID: s.FloorID, X: s.centre(), Y: s.long() - 1 - k}
	case West:
		return CellPosition{FloorID: s.FloorID, X: s.long() - 1 - k, Y: s.centre()}
	}
	return CellPosition{FloorID: s.FloorID, X: k, Y: s.centre()}
}

// isWalk reports whether a square of its floor is its walk.
func (s *SideStreet) isWalk(at CellPosition) bool {
	across := at.Y
	if s.upAndDown() {
		across = at.X
	}
	return across > 0 && across < 2*s.centre()
}

// mouth is the side street's square at the junction.
func (s *SideStreet) mouth() CellPosition { return s.walkAt(0) }

// away is the direction that leads from its corner into it.
func (s *SideStreet) away() Direction {
	switch {
	case s.Way != "":
		return s.Way
	case s.West:
		return West
	}
	return East
}

// back is the direction that leads from its mouth onto the street it opens off.
func (s *SideStreet) back() Direction { return turnRound(s.away()) }

// stepFrom is the square one step away in a direction: a neighbouring
// square, or across a junction between streets.
func (b *Town) stepFrom(at CellPosition, dir Direction) (CellPosition, bool) {
	if dir == Up || dir == Down {
		return b.stairStep(at, dir) // stairs.go
	}
	next, ok := at.neighbor(dir)
	if !ok {
		return next, false
	}
	if t := b.Trail; t != nil { // Off the street's far end, onto the trail (trail.go).
		switch {
		case at == t.Corner && dir == t.Way:
			return t.mouth(), true
		case at == t.mouth() && dir == t.back():
			return t.Corner, true
		}
	}
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		switch {
		case at == s.Corner && dir == s.away():
			return s.mouth(), true
		case at == s.mouth() && dir == s.back():
			return s.Corner, true
		}
	}
	return next, true
}

// sideStreetOn is the side street on this floor, or nil.
func (b *Town) sideStreetOn(floor string) *SideStreet {
	for i := range b.SideStreets {
		if b.SideStreets[i].FloorID == floor {
			return &b.SideStreets[i]
		}
	}
	return nil
}

// outdoors reports whether a square is out in the town: the corner, the main
// street, a side street or the trail out of town.
func (b *Town) outdoors(at CellPosition) bool {
	return at.FloorID == b.FloorID || b.sideStreetOn(at.FloorID) != nil || b.onTrail(at)
}

// frontDoorway reports whether a square is a plot's doorway on a street,
// as opposed to the walk or a junction. On a bend two doorways can stand side
// by side, and nobody's way leads through them.
func (b *Town) frontDoorway(at CellPosition) bool {
	if s := b.sideStreetOn(at.FloorID); s != nil {
		if s.isWalk(at) {
			return false
		}
	} else if at.FloorID != b.FloorID || b.streetPlan(b.streetStations()).isWalk(at) {
		return false
	}
	return !b.junctionAt(at)
}

// junctionAt reports whether a side street opens from this square.
func (b *Town) junctionAt(at CellPosition) bool {
	return slices.ContainsFunc(b.SideStreets, func(s SideStreet) bool { return s.Corner == at })
}

// streetNameOn is the name of the street a square is on.
func (b *Town) streetNameOn(at CellPosition) string {
	if b.Trail != nil && at.FloorID == b.Trail.FloorID {
		return b.trailName() // trail.go
	}
	if s := b.sideStreetOn(at.FloorID); s != nil {
		return b.sideStreetName(s.Name)
	}
	return b.StreetName()
}

// sideStreetNames are more names for side streets only, so the main
// street's draw from the first list stays as it was. A pack's street names
// replace both.
var sideStreetNames = []NameEntry{
	{ID: "hollyhock-lane", Name: "Hollyhock Lane"}, {ID: "gooseberry-row", Name: "Gooseberry Row"}, {ID: "kettle-street", Name: "Kettle Street"},
	{ID: "button-lane", Name: "Button Lane"}, {ID: "lantern-row", Name: "Lantern Row"}, {ID: "biscuit-street", Name: "Biscuit Street"},
	{ID: "peppercorn-lane", Name: "Peppercorn Lane"}, {ID: "clover-close", Name: "Clover Close"}, {ID: "inkwell-street", Name: "Inkwell Street"},
	{ID: "candlewick-row", Name: "Candlewick Row"}, {ID: "saffron-lane", Name: "Saffron Lane"}, {ID: "copperpot-street", Name: "Copperpot Street"},
	{ID: "quill-lane", Name: "Quill Lane"}, {ID: "treacle-row", Name: "Treacle Row"}, {ID: "thistle-street", Name: "Thistle Street"},
	{ID: "nutmeg-lane", Name: "Nutmeg Lane"}, {ID: "bobbin-row", Name: "Bobbin Row"}, {ID: "hazelnut-street", Name: "Hazelnut Street"},
	{ID: "ladle-lane", Name: "Ladle Lane"}, {ID: "lavender-row", Name: "Lavender Row"}, {ID: "cobble-street", Name: "Cobble Street"},
	{ID: "wicker-lane", Name: "Wicker Lane"}, {ID: "plum-row", Name: "Plum Row"}, {ID: "acorn-street", Name: "Acorn Street"},
}

// sideNamePrefixes name a side street after another when the names run
// out: “Back Puddle Lane”, “Little Crumpet Street”.
var sideNamePrefixes = []string{"Back", "Little", "Upper", "Lower"}

// sideStreetNameList is every name a side street can take.
func (b *Town) sideStreetNameList() []NameEntry {
	names := slices.Clone(b.streetNameList())
	prefixes := sideNamePrefixes
	if b.region() == regionMidwest {
		prefixes = midwestNamePrefixes // region.go
	}
	if b.Content == nil || len(b.Content.StreetNames) == 0 {
		names = append(names, regional(b, sideStreetNames, sideStreetNames, midwestSideStreetNames)...)
	}
	for _, prefix := range prefixes {
		for _, n := range b.streetNameList() {
			names = append(names, NameEntry{ID: strings.ToLower(prefix) + "-" + n.ID, Name: prefix + " " + n.Name})
		}
	}
	return names
}

// sideStreetName is the name a side street's name ID stands for, or "".
func (b *Town) sideStreetName(id string) string {
	for _, n := range b.sideStreetNameList() {
		if n.ID == id {
			return n.Name
		}
	}
	return ""
}

// needsSideStreets reports how many plots don't fit on the main street.
func needsSideStreets(plots int) int { return max(0, plots-2*mainStreetRows) }

// sidePlots are the plots on a side street, numbered from the junction: odd
// on the north or west side, even on the south or east. A plot another side
// street opens from is among them, as on the main street.
func sidePlots(s *SideStreet) []plot {
	var plots []plot
	sides := [2]Direction{North, South}
	if s.upAndDown() {
		sides = [2]Direction{West, East}
	}
	for k := range s.long() - 1 {
		centre := s.walkAt(k + 1)
		for i, side := range sides {
			front := centre
			for range s.centre() - 1 {
				front, _ = front.neighbor(side)
			}
			door, _ := front.neighbor(side)
			plots = append(plots, plot{door: door, front: front, along: centre, number: 2*k + 1 + i})
		}
	}
	return plots
}

// newSideStreet lays out a side street with this many plots on each side.
func (b *Town) newSideStreet(n, plots int, corner CellPosition, way Direction, name string) SideStreet {
	height, width := 5, 1+plots
	if way == North || way == South {
		height, width = width, height
	}
	s := SideStreet{Name: name, FloorID: fmt.Sprintf("%s-%d", b.StreetID, n+1), Corner: corner, West: way == West, Way: way, Cells: newCellsWide(height, width)}
	for y := range height {
		for x := range width {
			s.Cells[y][x] = TownCell{SpaceID: b.StreetID, Wall: !s.isWalk(CellPosition{FloorID: s.FloorID, X: x, Y: y})}
		}
	}
	return s
}

// newCellsWide makes an empty floor plan of any width.
func newCellsWide(height, width int) [][]TownCell {
	cells := make([][]TownCell, height)
	for y := range cells {
		cells[y] = make([]TownCell, width)
	}
	return cells
}

// along is the square so many on from another, one way.
func along(at [2]int, way Direction, by int) [2]int {
	d := map[Direction][2]int{North: {0, -1}, South: {0, 1}, East: {1, 0}, West: {-1, 0}}[way]
	return [2]int{at[0] + d[0]*by, at[1] + d[1]*by}
}

// wayOf is the way a plot's door lies from the square in front of it.
func wayOf(p plot) Direction {
	for _, way := range []Direction{North, East, South, West} {
		if n, ok := p.front.neighbor(way); ok && n == p.door {
			return way
		}
	}
	return ""
}

// sheetOf is where a square of a street lies on the one sheet the streets are
// laid on: the main street's own squares, and north or west of them below 0.
// It's false for a square of another floor.
func (b *Town) sheetOf(at CellPosition) ([2]int, bool) {
	if at.FloorID == b.FloorID {
		return [2]int{at.X, at.Y}, true
	}
	s := b.sideStreetOn(at.FloorID)
	if s == nil {
		return [2]int{}, false
	}
	corner, ok := b.sheetOf(s.Corner) // An earlier street: it was there to open off.
	mouth, m := along(corner, s.away(), 1), s.mouth()
	return [2]int{mouth[0] + at.X - m.X, mouth[1] + at.Y - m.Y}, ok
}

// opensOff is the square a side street, or the trail, opens from, and how
// many steps it is there from a square on it; false on the main street.
func (b *Town) opensOff(at CellPosition) (CellPosition, int, bool) {
	if s := b.sideStreetOn(at.FloorID); s != nil {
		return s.Corner, manhattanDistance(at, s.mouth()) + 1, true
	}
	if t := b.Trail; t != nil && at.FloorID == t.FloorID {
		return t.Corner, manhattanDistance(at, t.mouth()) + 1, true
	}
	return at, 0, false
}

// streetSteps is about how many steps it is by street between two squares out
// of doors: along each side street to the one it opens off, until they meet.
// People set off for work and meetings by it.
func (b *Town) streetSteps(from, to CellPosition) int {
	type stop struct {
		at    CellPosition
		steps int
	}
	passed := map[string]stop{from.FloorID: {from, 0}}
	for at, steps := from, 0; ; {
		next, more, ok := b.opensOff(at)
		if !ok {
			break
		}
		at, steps = next, steps+more
		passed[at.FloorID] = stop{at, steps}
	}
	for at, steps := to, 0; ; {
		if met, ok := passed[at.FloorID]; ok {
			return met.steps + steps + b.alongStreet(met.at, at)
		}
		next, more, ok := b.opensOff(at)
		if !ok {
			return steps // Not a street.
		}
		at, steps = next, steps+more
	}
}

// alongStreet is about how many steps it is between two squares of one
// street. A winding main street is further than it looks.
func (b *Town) alongStreet(from, to CellPosition) int {
	straight := manhattanDistance(from, to)
	if from.FloorID != b.FloorID || b.StreetShape.Kind != windingStreet {
		return straight
	}
	walk := b.streetPlan(b.streetStations()).walk
	nearest := func(at CellPosition) (int, int) {
		best, far := 0, -1
		for i, w := range walk {
			if d := manhattanDistance(at, w); far < 0 || d < far {
				best, far = i, d
			}
		}
		return best, far
	}
	i, a := nearest(from)
	j, z := nearest(to)
	return max(straight, max(i, j)-min(i, j)+a+z)
}

// addSideStreets lays out the side streets a new town needs, and returns
// every plot in town where someone can live or trade, the main street's
// first. Each opens from a plot the seed picks, on the main street or a side
// street already laid, and runs away from the door there for a seeded length,
// as far as there's open ground.
func (b *Town) addSideStreets(need int) []plot {
	main := b.streetPlan(mainStreetRows).plots
	extra := needsSideStreets(need)
	if extra == 0 {
		return main
	}
	// What's taken: the main street and its doors, with room for it to grow at
	// its far end, and the river, right across the town.
	grown := b.streetPlan(mainStreetRows + 8)
	taken := map[[2]int]bool{}
	for y := range roomHeight {
		for x := range grown.head[1] {
			taken[[2]int{grown.head[0] + x, y}] = true
		}
	}
	for at := range grown.open {
		taken[at] = true
	}
	for _, p := range grown.plots {
		taken[[2]int{p.door.X, p.door.Y}] = true
	}
	clear := func(corner [2]int, way Direction, long int) bool {
		across := East
		if way == East || way == West {
			across = South
		}
		for k := 1; k <= long+1; k++ { // A square to spare at its end, and beside its doors.
			for side := -3; side <= 3; side++ {
				if at := along(along(corner, way, k), across, side); (k > 1 || side == 0) && (taken[at] || grown.inRiver(at[1])) {
					return false
				}
			}
		}
		return true
	}
	draw := func(what string, n, try int) int {
		return int(seededSample(b.Seed, "street/side/"+what, uint64(try)) % uint64(n))
	}
	// Longer streets in a town that would need too many.
	stretch := max(1, (2*extra+mostSideStreets*(leastSidePlots+mostSidePlots)-1)/(mostSideStreets*(leastSidePlots+mostSidePlots)))
	all := b.sideStreetNameList()
	names := all[:len(all)-len(sideNamePrefixes)*len(b.streetNameList())] // “Back Puddle Lane” only once the rest are taken.
	used := map[string]bool{b.Street: true}
	deep := map[string]int{b.FloorID: 0}
	off := map[string]int{}
	junctions := map[CellPosition]bool{}
	for try := 0; extra > 0; try++ {
		// A sheet too crowded for the usual rules lets streets open anywhere and
		// run as far as they can, so everyone has somewhere to live.
		crowded := try > 1000
		// Off the main street about half the time, or off a side street.
		from, floor := main, b.FloorID
		if n := len(b.SideStreets); n > 0 && draw("off", 2, try) == 0 {
			s := &b.SideStreets[draw("street", n, try)]
			from, floor = sidePlots(s), s.FloorID
			if !crowded && (deep[floor] >= mostDeep-1 || off[floor] >= mostOffSideStreet) {
				continue
			}
		}
		corner := from[draw("corner", len(from), try)]
		way := wayOf(corner)
		at, _ := b.sheetOf(corner.door)
		if junctions[corner.door] || way == "" {
			continue
		}
		long := (leastSidePlots + draw("long", mostSidePlots-leastSidePlots+1, try)) * stretch
		if crowded {
			long *= 4
		}
		long = min(long, (extra+2)/2)                                                            // The corner takes a plot too.
		for try < 20000 && long >= min(leastSidePlots, (extra+2)/2) && !clear(at, way, long+1) { // Past that, not even open ground is asked for: it never comes to it.
			long--
		}
		if long < min(leastSidePlots, (extra+2)/2) {
			continue
		}
		k := len(b.SideStreets)
		name := ""
		for t := uint64(0); t < uint64(len(names))*4; t++ {
			if n := names[seededSample(b.Seed, fmt.Sprintf("street/side-name/%d", k), t)%uint64(len(names))]; !used[n.ID] {
				name = n.ID
				break
			}
		}
		for i := 0; name == "" && i < len(all); i++ {
			if !used[all[i].ID] {
				name = all[i].ID // The seed's draws all taken: the first free one.
			}
		}
		if name == "" {
			break // More streets than there are names.
		}
		used[name] = true
		b.grid(floor)[corner.door.Y][corner.door.X].Wall = false
		junctions[corner.door] = true
		off[floor]++
		s := b.newSideStreet(k, long, corner.door, way, name)
		deep[s.FloorID] = deep[floor] + 1
		b.SideStreets = append(b.SideStreets, s)
		for i := 1; i <= long+1; i++ {
			for side := -2; side <= 2; side++ {
				across := East
				if way == East || way == West {
					across = South
				}
				taken[along(along(at, way, i), across, side)] = true
			}
		}
		extra -= 2*long - 1
	}
	var free []plot
	for _, p := range main {
		if !junctions[p.door] {
			free = append(free, p)
		}
	}
	for i := range b.SideStreets {
		for _, p := range sidePlots(&b.SideStreets[i]) {
			if !junctions[p.door] {
				free = append(free, p)
			}
		}
	}
	return free
}

// validSideStreets checks the side streets: only in a sized town, in
// a town too big for one street, each opening from an open plot on the main
// street, its squares the street's, walls but for the walk and its doors.
func (b *Town) validSideStreets(doors map[CellPosition]bool) error {
	if len(b.SideStreets) == 0 {
		return nil
	}
	if b.streetRows() != mainStreetRows {
		return fmt.Errorf("side streets in a town that doesn't need them")
	}
	names := map[string]bool{b.Street: true}
	corners := map[CellPosition]bool{}
	from := b.plots() // Every plot laid so far: the main street's, then each side street's in turn.
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		bad := fmt.Errorf("invalid side street %q", s.FloorID)
		if s.Way != "" && (along([2]int{}, s.Way, 1) == [2]int{} || s.West != (s.Way == West)) || len(s.Cells) < 2 {
			return bad
		}
		height, width := len(s.Cells), len(s.Cells[0])
		if s.upAndDown() && width != 3 && width != 5 || !s.upAndDown() && ((height != 3 && height != 5) || width < 2) {
			return bad
		}
		if s.FloorID != fmt.Sprintf("%s-%d", b.StreetID, i+1) || names[s.Name] || b.streetNameOn(CellPosition{FloorID: s.FloorID}) == "" || !b.isFloorCell(s.Corner) ||
			!slices.ContainsFunc(from, func(p plot) bool { return p.door == s.Corner && wayOf(p) == s.away() }) { // A plot, the street running away from it.
			return bad
		}
		if corners[s.Corner] {
			return fmt.Errorf("two side streets share a junction")
		}
		names[s.Name], corners[s.Corner] = true, true
		for y, row := range s.Cells {
			if len(row) != width {
				return bad
			}
			for x, cell := range row {
				at := CellPosition{FloorID: s.FloorID, X: x, Y: y}
				if cell.SpaceID != b.StreetID || cell.Wall != (!s.isWalk(at) && !doors[at]) {
					return bad
				}
			}
		}
		from = append(from, sidePlots(s)...)
	}
	return nil
}
