// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The trail out of town (owner, 25 December 2026, by the question tool: "a
// trail out of town"; travel.md, hiking). A path leads off the street's far
// end into an outdoor floor of its own and runs a seeded way to the town's
// edge, the shore or the wall (closed_in.go), so a hike is walked minute by
// minute like any other walk. Its squares are the street's: outdoors, under
// the town's sky and weather. The sites at the edge of town (the wood, the
// quarry) stand along it, and the same rules hold on it for everyone.

// Trail is the path out of town: three squares across, the path down the
// middle, running from its mouth by the street's end to the town's edge.
type Trail struct {
	FloorID string
	Cells   [][]TownCell
	Corner  CellPosition // The square on the street it opens from: its far end, or near it.
	Way     Direction    // From the corner onto the trail, and on along it.
}

var trailLong = seededNumber{"trail long", 24, 40} // Squares from the street's end to the edge.

var trailPhraseIDs = []string{"trail-name", "trail-here", "trail-go-out", "trail-start", "trail-end", "trail-from-street",
	"trail-along-island", "trail-along-walled-city", "trail-along-valley", "trail-along-oasis",
	"trail-along-forest", "trail-along-lake", "trail-along-crater", "trail-along-end-of-the-line"}

// along is how far the trail runs.
func (t *Trail) along() int {
	if t.Way == North || t.Way == South {
		return len(t.Cells)
	}
	return len(t.Cells[0])
}

// square is the path's square this many steps from the mouth.
func (t *Trail) square(step int) CellPosition {
	n := t.along()
	switch t.Way {
	case South:
		return CellPosition{FloorID: t.FloorID, X: 1, Y: step}
	case North:
		return CellPosition{FloorID: t.FloorID, X: 1, Y: n - 1 - step}
	case East:
		return CellPosition{FloorID: t.FloorID, X: step, Y: 1}
	}
	return CellPosition{FloorID: t.FloorID, X: n - 1 - step, Y: 1}
}

func (t *Trail) mouth() CellPosition { return t.square(0) }
func (t *Trail) far() CellPosition   { return t.square(t.along() - 1) }

// back is the way from the mouth onto the street.
func (t *Trail) back() Direction { return turnRound(t.Way) }

func turnRound(d Direction) Direction {
	return map[Direction]Direction{North: South, South: North, East: West, West: East}[d]
}

// onTrail reports whether a square is on the trail.
func (b *Town) onTrail(at CellPosition) bool { return b.Trail != nil && at.FloorID == b.Trail.FloorID }

// layTrail lays the trail off the street's far end, the way nothing else
// opens: off the town's ground, or through a wall with no door in it. Where
// the very end has no such way (a street that turns back on itself), it
// opens from the nearest walk square back along the street that has. A town
// that isn't closed in, or has nowhere for it, has none.
func (b *Town) layTrail() {
	if b.ClosedIn == nil || b.streetEnd().FloorID == "" {
		return
	}
	doors := map[CellPosition]bool{}
	for _, p := range b.allPlots() {
		doors[p.door] = true
	}
	for _, s := range b.SideStreets {
		doors[s.Corner] = true
	}
	plan := b.streetPlan(b.streetStations())
	last := slices.Index(plan.walk, b.streetEnd())
	steps := map[Direction][2]int{South: {0, 1}, East: {1, 0}, West: {-1, 0}, North: {0, -1}}
	for i := last; i >= 0; i-- {
		end := plan.walk[i]
		for _, way := range []Direction{South, East, West, North} {
			x, y := end.X+steps[way][0], end.Y+steps[way][1]
			at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			inside := y >= 0 && y < len(b.Cells) && x >= 0 && x < len(b.Cells[y])
			if inside && (!b.Cells[y][x].Wall || doors[at] || b.Cells[y][x].Water) {
				continue
			}
			if _, door := b.doorAt(at); door {
				continue
			}
			b.Trail = b.newTrail(end, way)
			b.placeTrailSites(b.Trail) // trail_sites.go
			return
		}
	}
}

// newTrail is the trail, opening from a square on the street.
func (b *Town) newTrail(from CellPosition, way Direction) *Trail {
	n := b.number(trailLong)
	t := &Trail{FloorID: b.StreetID + "-trail", Corner: from, Way: way}
	if way == North || way == South {
		t.Cells = newCellsWide(n, 3)
	} else {
		t.Cells = newCellsWide(3, n)
	}
	for y := range t.Cells {
		for x := range t.Cells[y] {
			t.Cells[y][x] = TownCell{SpaceID: b.StreetID, Wall: true}
		}
	}
	for k := range n {
		at := t.square(k)
		t.Cells[at.Y][at.X].Wall = false
	}
	return t
}

// validTrail checks the trail: from the street's end, the path walkable
// and the rest wall, on a closed-in town.
func (b *Town) validTrail() error {
	t := b.Trail
	if t == nil {
		if b.trailSiteCount() > 0 {
			return fmt.Errorf("sites at the edge of town with no trail")
		}
		return nil
	}
	if b.ClosedIn == nil || !slices.Contains(b.streetPlan(b.streetStations()).walk, t.Corner) || t.FloorID != b.StreetID+"-trail" || turnRound(t.Way) == "" || len(t.Cells) == 0 {
		return fmt.Errorf("invalid trail")
	}
	path, err := b.validTrailSites() // The sites' ways in (trail_sites.go).
	if err != nil {
		return err
	}
	for k := range t.along() {
		path[t.square(k)] = true
	}
	for y, row := range t.Cells {
		for x, cell := range row {
			if at := (CellPosition{FloorID: t.FloorID, X: x, Y: y}); cell.SpaceID != b.StreetID || cell.Wall == path[at] {
				return fmt.Errorf("invalid trail square (%d,%d)", x, y)
			}
		}
	}
	return nil
}

// trailAlong is what's beside the path on this stretch, by the town's edge:
// the same on a stretch each time it's walked, a different line further on.
func (b *Town) trailAlong(at CellPosition) string {
	if b.ClosedIn == nil {
		return ""
	}
	id := "trail-along-" + b.ClosedIn.ID
	return b.lineAt(id, "", nil, wordMoment{key: fmt.Sprint("trail/", (at.X+at.Y)/trailStretch)})
}

const trailStretch = 6 // Squares of the path that share a line (docs/plans/fixed-numbers.md).

// trailName is what the trail is called: the path out of town.
func (b *Town) trailName() string { return b.phrase("trail-name", "the path out of town") }

// trailLines are what someone on the trail, or at its mouth on the street,
// is told of it.
func (b *Town) trailLines(at CellPosition) (first string, more []string) {
	t := b.Trail
	if t == nil {
		return "", nil
	}
	vars := map[string]string{"trail": b.trailName(), "edge": b.townEdge(), "street": b.StreetName(), "way": string(t.Way)}
	if at == t.Corner {
		return "", []string{b.fillPhrase("trail-from-street", "A path leads off {way} from here, out of town towards {edge}.", vars)}
	}
	if !b.onTrail(at) {
		return "", nil
	}
	first = b.fillPhrase("trail-here", "You are on {trail}.", vars)
	if weather := b.trailWeather(at, b.now); weather != "" {
		defer func() { more = append(more, weather) }() // After what's beside the path (hiking.go).
	}
	switch at {
	case t.mouth():
		more = append(more, b.fillPhrase("trail-start", "Behind you, the path comes out on {street}.", vars))
	case t.far():
		more = append(more, b.fillPhrase("trail-end", "The path ends here, at {edge}.", vars))
	default:
		if along := b.trailAlong(at); along != "" {
			more = append(more, along)
		}
	}
	return first, more
}
