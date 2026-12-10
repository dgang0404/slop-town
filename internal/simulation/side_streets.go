// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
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
	sideStreetVersion = 254
	mainStreetRows    = 12 // The most rows the main street runs before side streets branch off.
	sideStreetPlots   = 12 // The most plots on each side of a side street.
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
	next, ok := at.neighbor(dir)
	if !ok {
		return next, false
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
// street or a side street.
func (b *Town) outdoors(at CellPosition) bool {
	return at.FloorID == b.FloorID || b.sideStreetOn(at.FloorID) != nil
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
	if at.FloorID != b.FloorID || at.Y < roomHeight || at.X == streetWalk {
		return false
	}
	return !slices.ContainsFunc(b.SideStreets, func(s SideStreet) bool { return s.Corner == at })
}

// streetNameOn is the name of the street a square is on.
func (b *Town) streetNameOn(at CellPosition) string {
	if s := b.sideStreetOn(at.FloorID); s != nil {
		for _, n := range b.streetNameList() {
			if n.ID == s.Name {
				return n.Name
			}
		}
		return ""
	}
	return b.StreetName()
}

// needsSideStreets reports how many plots don't fit on the main street.
func needsSideStreets(plots int) int { return max(0, plots-2*mainStreetRows) }

// sidePlots are the plots on a side street, numbered from the junction.
func sidePlots(s *SideStreet) []plot {
	var plots []plot
	width := len(s.Cells[1])
	for k := range width - 1 {
		x := k + 1
		if s.West {
			x = width - 2 - k
		}
		plots = append(plots,
			plot{CellPosition{FloorID: s.FloorID, X: x, Y: 0}, 2*k + 1},
			plot{CellPosition{FloorID: s.FloorID, X: x, Y: 2}, 2*k + 2})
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
	main := mainPlots(b.FloorID, mainStreetRows)
	extra := needsSideStreets(need)
	if extra == 0 {
		return main
	}
	count := 0
	for left := extra; left > 0; left -= 2 * sideStreetPlots {
		count++
	}
	// Each junction uses up a plot on the main street, which then has to go
	// somewhere else.
	for extra+count > count*2*sideStreetPlots {
		count++
	}
	extra += count
	names := b.streetNameList()
	used := map[string]bool{b.Street: true}
	var free []plot
	junctions := map[int]bool{}
	for k := range count {
		corner := main[len(main)-1-k]
		junctions[corner.number] = true
		b.Cells[corner.door.Y][corner.door.X].Wall = false
		name := ""
		for try := uint64(0); try < uint64(len(names))*4; try++ {
			if n := names[seededSample(b.Seed, fmt.Sprintf("street/side-name/%d", k), try)%uint64(len(names))]; !used[n.ID] {
				name = n.ID
				break
			}
		}
		used[name] = true
		plots := min(extra, 2*sideStreetPlots)
		extra -= plots
		s := b.newSideStreet(k, plots, corner.door, corner.door.X == westPlots, name)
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

// validSideStreets checks the side streets: only from sideStreetVersion, in
// a town too big for one street, each opening from an open plot on the main
// street, its squares the street's, walls but for the walk and its doors.
func (b *Town) validSideStreets(doors map[CellPosition]bool) error {
	if len(b.SideStreets) == 0 {
		return nil
	}
	if b.ContentVersion < sideStreetVersion || b.streetRows() != mainStreetRows {
		return fmt.Errorf("side streets in a town that doesn't need them")
	}
	names := map[string]bool{b.Street: true}
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		if s.FloorID != fmt.Sprintf("%s-%d", b.StreetID, i+1) || names[s.Name] || b.streetNameOn(CellPosition{FloorID: s.FloorID}) == "" ||
			len(s.Cells) != 3 || len(s.Cells[1]) < 2 || s.Corner.FloorID != b.FloorID || s.Corner.Y < roomHeight ||
			s.West != (s.Corner.X == westPlots) || s.Corner.X != westPlots && s.Corner.X != eastPlots || !b.isFloorCell(s.Corner) {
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
