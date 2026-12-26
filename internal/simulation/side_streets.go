// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Several streets (docs/plans/big-town.md, step 1). A town too big for one
// street has side streets: the main street runs south from the corner as
// before, up to mainStreetRows rows, and side streets branch off it, each
// running west or east from a junction on the main street. The seed decides
// which way each runs, what it's called and who lives where. Each side street
// is a floor of its own: three rows, the walk between a row of plots on each
// side, numbered from the junction, odd on the north side and even on the
// south. People on different streets don't see each other.
//
// A town that fits on one street keeps it exactly as before.
const (
	mainStreetRows  = 12 // The most rows the main street runs before side streets branch off.
	sideStreetPlots = 12 // The most plots on each side of a side street, until junctions run short.
	mostJunctions   = 16 // The most side streets off the main street; past it they grow longer.
)

// SideStreet is one street branching off the main street.
type SideStreet struct {
	Name    string // The ID of its name, from the street names list.
	FloorID string
	Cells   [][]TownCell // Three rows: plots on the north side, the walk, plots on the south side.
	Corner  CellPosition // The square on the main street it opens from: a plot left open.
	West    bool         // It runs west from the main street, or east.
}

// mouth is the side street's square at the junction.
func (s *SideStreet) mouth() CellPosition {
	x := 0
	if s.West {
		x = len(s.Cells[1]) - 1
	}
	return CellPosition{FloorID: s.FloorID, X: x, Y: 1}
}

// away is the direction that leads from the main street into it.
func (s *SideStreet) away() Direction {
	if s.West {
		return West
	}
	return East
}

// back is the direction that leads from its mouth onto the main street.
func (s *SideStreet) back() Direction {
	if s.West {
		return East
	}
	return West
}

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
// as opposed to the walk or a junction, in a town with side streets.
func (b *Town) frontDoorway(at CellPosition) bool {
	if len(b.SideStreets) == 0 {
		return false // A single street's routes never pass a doorway.
	}
	if s := b.sideStreetOn(at.FloorID); s != nil {
		return at.Y != 1
	}
	if at.FloorID != b.FloorID || b.streetPlan(b.streetStations()).isWalk(at) {
		return false
	}
	return !slices.ContainsFunc(b.SideStreets, func(s SideStreet) bool { return s.Corner == at })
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

// sideStreetCount is how many side streets take this many extra plots:
// each junction uses up a plot on the main street, which then has to go
// somewhere else. Past mostJunctions they grow longer instead (addSideStreets).
func sideStreetCount(extra int) int {
	count := 0
	for left := extra; left > 0; left -= 2 * sideStreetPlots {
		count++
	}
	for extra+count > count*2*sideStreetPlots {
		count++
	}
	return count
}

// sidePlots are the plots on a side street, numbered from the junction.
func sidePlots(s *SideStreet) []plot {
	var plots []plot
	width := len(s.Cells[1])
	for k := range width - 1 {
		x := k + 1
		if s.West {
			x = width - 2 - k
		}
		front := CellPosition{FloorID: s.FloorID, X: x, Y: 1}
		plots = append(plots,
			plot{door: CellPosition{FloorID: s.FloorID, X: x, Y: 0}, front: front, along: front, number: 2*k + 1},
			plot{door: CellPosition{FloorID: s.FloorID, X: x, Y: 2}, front: front, along: front, number: 2*k + 2})
	}
	return plots
}

// newSideStreet lays out a side street with room for this many plots.
func (b *Town) newSideStreet(n int, plots int, corner CellPosition, west bool, name string) SideStreet {
	width := 1 + (plots+1)/2
	s := SideStreet{Name: name, FloorID: fmt.Sprintf("%s-%d", b.StreetID, n+1), Corner: corner, West: west, Cells: newCellsWide(3, width)}
	for y := range 3 {
		for x := range width {
			s.Cells[y][x] = TownCell{SpaceID: b.StreetID, Wall: y != 1}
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

// addSideStreets lays out the side streets a new town needs, and returns
// every plot in town in house-number order, the main street's first. The
// junctions take the main street's lowest plots, from the far end up; the
// seed decides each side street's name and which way it runs.
func (b *Town) addSideStreets(need int) []plot {
	main := b.streetPlan(mainStreetRows).plots
	extra := needsSideStreets(need)
	if extra == 0 {
		return main
	}
	count := sideStreetCount(extra)
	long := sideStreetPlots
	if count > mostJunctions {
		// More side streets than the main street has room for: fewer,
		// longer ones instead. Smaller towns are laid out as before.
		count = mostJunctions
		long = (extra + count + 2*count - 1) / (2 * count)
	}
	extra += count
	all := b.sideStreetNameList()
	names := all[:len(all)-len(sideNamePrefixes)*len(b.streetNameList())] // “Back Puddle Lane” only once the rest are taken.
	used := map[string]bool{b.Street: true}
	var free []plot
	junctions := map[int]bool{}
	corners := b.junctionPlots()
	for k := range count {
		corner := corners[k]
		junctions[corner.number] = true
		b.Cells[corner.door.Y][corner.door.X].Wall = false
		name := ""
		for try := uint64(0); try < uint64(len(names))*4; try++ {
			if n := names[seededSample(b.Seed, fmt.Sprintf("street/side-name/%d", k), try)%uint64(len(names))]; !used[n.ID] {
				name = n.ID
				break
			}
		}
		for i := 0; name == "" && i < len(all); i++ {
			if !used[all[i].ID] {
				name = all[i].ID // The seed's draws all taken: the first free one.
			}
		}
		used[name] = true
		plots := min(extra, 2*long)
		extra -= plots
		s := b.newSideStreet(k, plots, corner.door, corner.door.X < corner.front.X, name)
		b.SideStreets = append(b.SideStreets, s)
	}
	for _, p := range main {
		if !junctions[p.number] {
			free = append(free, p)
		}
	}
	for i := range b.SideStreets {
		free = append(free, sidePlots(&b.SideStreets[i])...)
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
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		if s.FloorID != fmt.Sprintf("%s-%d", b.StreetID, i+1) || names[s.Name] || b.streetNameOn(CellPosition{FloorID: s.FloorID}) == "" ||
			len(s.Cells) != 3 || len(s.Cells[1]) < 2 || s.Corner.FloorID != b.FloorID || !b.isFloorCell(s.Corner) ||
			!slices.ContainsFunc(b.plots(), func(p plot) bool { // A plot on the main street, the street running away from it.
				return p.door == s.Corner && (p.front.Y == p.door.Y && s.West == (p.door.X < p.front.X))
			}) {
			return fmt.Errorf("invalid side street %q", s.FloorID)
		}
		names[s.Name] = true
		for y, row := range s.Cells {
			if len(row) != len(s.Cells[1]) {
				return fmt.Errorf("invalid side street %q", s.FloorID)
			}
			for x, cell := range row {
				at := CellPosition{FloorID: s.FloorID, X: x, Y: y}
				if cell.SpaceID != b.StreetID || cell.Wall != (y != 1 && !doors[at]) {
					return fmt.Errorf("invalid side street %q", s.FloorID)
				}
			}
		}
	}
	if slices.ContainsFunc(b.SideStreets[1:], func(s SideStreet) bool { return s.Corner == b.SideStreets[0].Corner }) {
		return fmt.Errorf("two side streets share a junction")
	}
	return nil
}
