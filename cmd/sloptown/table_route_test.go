// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// savedTown is the town these arguments make, saved after the input.
func savedTown(t *testing.T, input string, args ...string) simulation.Town {
	t.Helper()
	path := filepath.Join(t.TempDir(), "route.sqlite")
	playSave(t, path, input, args...)
	return townIn(t, path)
}

// townIn is the town as a save holds it now.
func townIn(t *testing.T, path string) simulation.Town {
	t.Helper()
	db := openBakeDB(t, path)
	defer db.Close()
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	return save.Town
}

// toTable is the moves, one a line, from where the player starts to a square
// beside the street's table: the player starts on their workplace's
// doorstep, wherever the seed put it (varied layouts, piece 1), and the
// table may be out of sight from there. The way keeps to the street's open
// squares, off doors and walls.
func toTable(t *testing.T, args ...string) string {
	t.Helper()
	return toThing(t, "quit\n", "town/clerk", beside, args...)
}

// nearTable is the moves to two squares up the street from the table: in
// sight, and a walk away.
func nearTable(t *testing.T, args ...string) string {
	t.Helper()
	return toThing(t, "quit\n", "town/clerk", twoUp, args...)
}

// How far from the thing a way ends: beside it, or two squares off, out of
// reach (and in sight, on an open stretch of street).
func beside(dx, dy int) bool { return abs(dx)+abs(dy) == 1 }
func twoOff(dx, dy int) bool { return max(abs(dx), abs(dy)) == 2 }

// twoUp is two squares off, level with the table or up the street from it,
// where nothing stands between.
func twoUp(dx, dy int) bool { return twoOff(dx, dy) && dy <= 0 }

// toThing is the moves, after the input, from where the player is to a
// square beside a thing on the main street. In a large town the player may
// start on a side street, so the input can first walk them to the main
// street ("go to the field").
func toThing(t *testing.T, input, id string, end func(dx, dy int) bool, args ...string) string {
	t.Helper()
	town := savedTown(t, input, args...)
	out, from := outOfDoors(town)
	return out + route(t, town, from, town.Entities[id].Placement.Cell, end)
}

// outOfDoors is "go out" when the player is at home, as on the first
// morning (varied layouts, piece 1c), and where they then stand.
func outOfDoors(town simulation.Town) (string, simulation.CellPosition) {
	at := town.Entities["town/player"].Placement.Cell
	if town.Home != nil && at.FloorID == town.Home.FloorID {
		return "go out\n", town.Home.Outside
	}
	if town.Home != nil && town.Home.OtherFloorID != "" && at.FloorID == town.Home.OtherFloorID {
		return "go out\ngo out\n", town.Home.Outside // Down the stairs first.
	}
	return "", at
}

// toThingIn is the moves from where the player is in a save to beside a
// thing on the main street.
func toThingIn(t *testing.T, path, id string) string {
	t.Helper()
	town := townIn(t, path)
	out, from := outOfDoors(town)
	return out + route(t, town, from, town.Entities[id].Placement.Cell, beside)
}

// route is the moves from one square of the main street to where the end
// says, measured from another.
func route(t *testing.T, town simulation.Town, from, to simulation.CellPosition, end func(dx, dy int) bool) string {
	t.Helper()
	if from.FloorID != town.FloorID || to.FloorID != town.FloorID {
		t.Fatal("the player and the place aren't both on the main street", from, to)
	}
	open := openSquares(town)
	type step struct {
		x, y  int
		moves []string
	}
	seen := map[[2]int]bool{{from.X, from.Y}: true}
	queue := []step{{from.X, from.Y, nil}}
	for i := 0; i < len(queue); i++ {
		if end(queue[i].x-to.X, queue[i].y-to.Y) {
			if len(queue[i].moves) == 0 {
				return ""
			}
			return strings.Join(queue[i].moves, "\n") + "\n"
		}
		for _, w := range ways {
			x, y := queue[i].x+w.dx, queue[i].y+w.dy
			if seen[[2]int{x, y}] || !open(x, y) {
				continue
			}
			seen[[2]int{x, y}] = true
			queue = append(queue, step{x, y, append(append([]string(nil), queue[i].moves...), w.name)})
		}
	}
	t.Fatal("no way along the street", from, to)
	return ""
}

// ways are the four moves.
var ways = []struct {
	name, back string
	dx, dy     int
}{{"north", "south", 0, -1}, {"east", "west", 1, 0}, {"south", "north", 0, 1}, {"west", "east", -1, 0}}

// openSquares is whether a square of the main street can be walked: not a
// wall, and not a door into somewhere.
func openSquares(town simulation.Town) func(x, y int) bool {
	door := map[[2]int]bool{}
	for _, e := range town.Entities {
		if e.Kind == simulation.Door && e.Placement.Cell.FloorID == town.FloorID {
			door[[2]int{e.Placement.Cell.X, e.Placement.Cell.Y}] = true
		}
	}
	return func(x, y int) bool {
		return y >= 0 && y < len(town.Cells) && x >= 0 && x < len(town.Cells[y]) && !town.Cells[y][x].Wall && !door[[2]int{x, y}]
	}
}

// paceLine is a walk of three squares one way from the start and three back,
// the first way along the street that has them, whatever the seed's street
// looks like (varied layouts).
func paceLine(t *testing.T, args ...string) string {
	t.Helper()
	town := savedTown(t, "quit\n", args...)
	out, at := outOfDoors(town)
	if at.FloorID != town.FloorID {
		t.Fatal("the player doesn't start on the main street", at)
	}
	open := openSquares(town)
	for _, w := range ways {
		if open(at.X+w.dx, at.Y+w.dy) && open(at.X+2*w.dx, at.Y+2*w.dy) && open(at.X+3*w.dx, at.Y+3*w.dy) {
			return out + strings.Repeat(w.name+"\n", 3) + strings.Repeat(w.back+"\n", 3)
		}
	}
	t.Fatal("no three open squares in a line from", at)
	return ""
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
