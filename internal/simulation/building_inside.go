// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Your own rooms, with the building pack (docs/plans/mods.md, "Your own rooms";
// the owner, 28 December 2026). A house gets bigger with every room of its
// design. Whoever's building takes a layout or an empty floor, and puts up or
// takes out inner walls a square at a time: freely until the walls go up, and
// afterwards at an hour each. Whatever's drawn, the whole floor can be walked to.
//
// A layout is the ground floor's rows, joined by "/": “#” is wall and “.” floor.
// The door is at the first square and, in a taller house, the stairs at the next.
const (
	insideWorked = "inside_worked"

	insideWide = 4 // Squares across a house, and one more for every room.
	insideDeep = 3 // Squares front to back, and one more for every room.

	insideOpen = "open"
	insideSide = "side"
	insideBack = "back"
	insideHall = "hall"

	insideInRow = 3 // The most rooms one behind another, or side by side.
	knockWork   = "knock "
	screenWork  = "partition "
)

var insideKinds = []string{insideOpen, insideSide, insideBack, insideHall}

var insideIDs = []string{"inside-open", "inside-side", "inside-back", "inside-hall", "inside-up", "inside-out", "inside-title", "inside-knocked", "inside-screened",
	"fail-inside-square", "fail-inside-door", "fail-inside-cut", "fail-inside-begun", "fail-inside-there", "fail-inside-full"}

func (p BuildPlan) insideSize() (wide, deep int) { return insideWide + p.Rooms, insideDeep + p.Rooms }

// layout is one of the ready-made insides, for a house of this size.
func (p BuildPlan) layout(kind string) string {
	wide, deep := p.insideSize()
	rows := make([][]byte, deep)
	for y := range rows {
		rows[y] = []byte(strings.Repeat(".", wide))
	}
	downstairs := p.Rooms
	if downstairs > 2 {
		downstairs-- // One's upstairs.
	}
	across := func(y int, gaps ...int) {
		for x := range wide {
			if !slices.Contains(gaps, x) {
				rows[y][x] = '#'
			}
		}
	}
	n := min(downstairs, insideInRow)
	switch {
	case downstairs == 1:
	case kind == insideSide:
		for i := 1; i < n; i++ {
			gap := (deep - 1) * (i % 2) // One way in at the back, the next at the front.
			for y := range deep {
				if y != gap {
					rows[y][wide*i/n] = '#'
				}
			}
		}
	case kind == insideBack:
		for i := 1; i < n; i++ {
			across(deep*i/n, (wide-1)*(i%2))
		}
	case kind == insideHall:
		n = downstairs - 1 // The hall's one of them.
		var ways []int
		for i := range n {
			ways = append(ways, wide*i/n+min(i, 1))
		}
		across(1, ways...)
		for i := 1; i < n; i++ {
			for y := 1; y < deep; y++ {
				rows[y][wide*i/n] = '#'
			}
		}
	}
	return joinRows(rows)
}

func joinRows(rows [][]byte) string {
	var out []string
	for _, row := range rows {
		out = append(out, string(row))
	}
	return strings.Join(out, "/")
}

// inside is how it's laid out, side by side where nobody's said.
func (p BuildPlan) inside() string {
	if p.Inside == "" {
		return p.layout(insideSide)
	}
	return p.Inside
}

// wholeFloor reports whether every open square can be walked to from the door.
func wholeFloor(rows []string) bool {
	open, seen := 0, map[[2]int]bool{{0, 0}: true}
	at := func(x, y int) bool { return y >= 0 && y < len(rows) && x >= 0 && x < len(rows[y]) && rows[y][x] != '#' }
	for _, row := range rows {
		open += len(row) - strings.Count(row, "#")
	}
	for queue := [][2]int{{0, 0}}; len(queue) > 0; queue = queue[1:] {
		x, y := queue[0][0], queue[0][1]
		for _, n := range [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}} {
			if at(n[0], n[1]) && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return at(0, 0) && len(seen) == open
}

// validInside reports whether a layout fits a house of this size.
func (p BuildPlan) validInside(inside string) bool {
	wide, deep := p.insideSize()
	rows := strings.Split(inside, "/")
	return len(rows) == deep && strings.Trim(inside, "#./") == "" && !slices.ContainsFunc(rows, func(row string) bool { return len(row) != wide }) &&
		(p.Rooms < 3 || rows[0][1] == '.') && strings.Contains(rows[deep-1], ".") && wholeFloor(rows)
}

// flipped is a layout with one square changed from floor to wall or back, and
// why it can't be, if it can't.
func (p BuildPlan) flipped(inside string, x, y int) (now, line, fallback string) {
	wide, deep := p.insideSize()
	rows := strings.Split(inside, "/")
	switch {
	case x < 0 || y < 0 || x >= wide || y >= deep || y >= len(rows) || x >= len(rows[y]):
		return "", "fail-inside-square", "That's off the edge of the drawing. Say how many squares along, and how many back, such as “council plan 3 2”."
	case y == 0 && (x == 0 || x == 1 && p.Rooms > 2):
		return "", "fail-inside-door", "The door and the stairs have to stay clear."
	}
	row := []byte(rows[y])
	if row[x] == '#' {
		row[x] = '.'
	} else {
		row[x] = '#'
	}
	rows[y] = string(row)
	if now = strings.Join(rows, "/"); !p.validInside(now) {
		return "", "fail-inside-cut", "Then there'd be no way through to part of it."
	}
	return now, "", ""
}

// wallsUp reports whether the walls have begun going up, so the drawing's done with.
func (b *Town) wallsUp(x *Build) bool { return x.Goes > 0 && b.stageAt(x.Plan, x.Goes).id != "ground" }

// planInside is changing the drawing of the inside. ok is false if that's not
// what was asked.
func (b *Town) planInside(id string, x *Build, rest string) (effect spatialEffect, no *actionFailure, ok bool) {
	along, back, square := strings.Cut(rest, " ")
	across, err1 := strconv.Atoi(along)
	down, err2 := strconv.Atoi(back)
	square = square && err1 == nil && err2 == nil
	if !square && !slices.Contains(insideKinds, rest) {
		return effect, nil, false
	}
	refuse := func(line, fallback string) (spatialEffect, *actionFailure, bool) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase(line, fallback)}, true
	}
	if b.wallsUp(x) {
		return refuse("fail-inside-begun", "The walls are going up. Once it's built, you can knock one through.")
	}
	now, said := "", ""
	if square {
		var line, fallback string
		if now, line, fallback = x.Plan.flipped(x.Plan.inside(), across-1, down-1); line != "" {
			return refuse(line, fallback)
		}
		said = b.phrase("inside-up", "You draw a bit of wall in.")
		if strings.Count(now, "#") < strings.Count(x.Plan.inside(), "#") {
			said = b.phrase("inside-out", "You rub a bit of wall out.")
		}
	} else {
		now = x.Plan.layout(rest)
		switch rest {
		case insideOpen:
			said = b.phrase("inside-open", "You rub out every wall inside. It's all one room, and yours to draw on.")
		case insideSide:
			said = b.phrase("inside-side", "You draw the rooms side by side.")
		case insideBack:
			said = b.phrase("inside-back", "You draw the rooms one behind another.")
		default:
			said = b.phrase("inside-hall", "You draw a hall along the front, with the rooms off it.")
		}
	}
	c := b.Council.clone()
	c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == id })].Plan.Inside = now
	effect, no = b.councilEffect(id, nil, c, said), nil
	return effect, no, true
}

// insideBoard is the drawing, for the game window, while it can be changed and
// whoever's building is at the hall or the plot; or nil.
func (b *Town) insideBoard(id string) *GameBoard {
	x := b.buildOf(id)
	if !b.builds() || x == nil || x.Given == 0 || x.finished() || b.wallsUp(x) || !b.atHall(id) && b.siteAt(id) != x {
		return nil
	}
	board := &GameBoard{Game: "rooms", Title: b.phrase("inside-title", "The plan of your house")}
	now := x.Plan.inside()
	for y, row := range strings.Split(now, "/") {
		var line []string
		for i := range len(row) {
			mark := string(row[i])
			switch {
			case y == 0 && i == 0:
				mark = "e"
			case y == 0 && i == 1 && x.Plan.Rooms > 2:
				mark = "u"
			}
			line = append(line, mark)
			if next, _, _ := x.Plan.flipped(now, i, y); next != "" {
				board.Moves = append(board.Moves, fmt.Sprint(i+1, " ", y+1))
			}
		}
		board.Rows = append(board.Rows, strings.Join(line, " "))
	}
	return board
}

// insideRows is a built house's ground floor.
func (h *Home) insideRows() []string { return strings.Split(h.Inside, "/") }

// insideWork is what somebody in the house they built can do to the walls beside
// them: knock one through, or put one up.
func (b *Town) insideWork(id string) (out []string) {
	for _, dir := range []Direction{North, East, South, West} {
		for _, work := range []string{knockWork, screenWork} {
			if _, line, _ := b.insideChange(id, work+string(dir)); line == "" {
				out = append(out, work+string(dir))
			}
		}
	}
	return out
}

// insideChange is the house as it would be, or why not.
func (b *Town) insideChange(id, what string) (now, line, fallback string) {
	h, x, at := b.builtBy(id), b.buildOf(id), b.Entities[id].Placement
	there := func() (string, string, string) {
		return "", "fail-inside-there", "You'd need to be downstairs in the house you built, beside where you want it."
	}
	if !b.builds() || h == nil || x == nil || at.HolderID != "" || at.Cell.FloorID != h.FloorID || b.ruined(h.Door) {
		return there()
	}
	knock := strings.HasPrefix(what, knockWork)
	way := Direction(strings.TrimPrefix(strings.TrimPrefix(what, knockWork), screenWork))
	if !slices.Contains([]Direction{North, East, South, West}, way) {
		return there()
	}
	to := step(at.Cell, way)
	rows := h.insideRows()
	if to.Y < 0 || to.Y >= len(rows) || to.X < 0 || to.X >= len(rows[to.Y]) || (rows[to.Y][to.X] == '#') != knock {
		return there()
	}
	if slices.ContainsFunc(b.Stairs, func(s Stair) bool { return s.Head == to || s.Foot == to }) {
		return "", "fail-inside-door", "The door and the stairs have to stay clear."
	}
	if !knock {
		for _, e := range b.Entities {
			if !e.Gone && e.Placement.HolderID == "" && e.Placement.Cell == to {
				return "", "fail-inside-full", "There's something in the way."
			}
		}
	}
	return x.Plan.flipped(h.Inside, to.X, to.Y)
}

// planInsideWork is an hour at an inner wall.
func (b *Town) planInsideWork(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	now, line, fallback := b.insideChange(id, what)
	if line != "" {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase(line, fallback)}
	}
	said := b.phrase("inside-screened", "You put up a frame and board it over, and there's a wall where there wasn't.")
	if strings.HasPrefix(what, knockWork) {
		said = b.phrase("inside-knocked", "You knock through, sweep up, and stand in the gap for a while. It's lighter already.")
	}
	actor.Seated, actor.HiddenBehind = false, ""
	actor.BusyWith, actor.BusyUntil = ActionBuild, b.now+b.minutesOf(id, buildTakes)-1
	return spatialEffect{kind: insideWorked, payload: EventPayload{Target: b.builtBy(id).Door, Body: now}, entityID: id, entity: actor, message: said}, nil
}

// changeInside is what comes of it (notebook.go).
func (b *Town) changeInside(door, inside string) {
	change := func(h *Home) {
		h.Inside = inside
		h.Cells = b.roomCells(h)
	}
	if b.Home != nil && b.Home.Door == door {
		own := *b.Home
		change(&own)
		b.Home = &own
	}
	b.Homes = slices.Clone(b.Homes)
	for i := range b.Homes {
		if b.Homes[i].Door == door {
			change(&b.Homes[i])
		}
	}
	b.floorCache = nil
}
