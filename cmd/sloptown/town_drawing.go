// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The town map, drawn (docs/plans/travel.md): the streets as lines, the
// numbered places the character has been into, the sports field and where they
// are. The list under it says all of it in words, and "town map in words"
// leaves the drawing out, for a screen reader.
const (
	mapWide = 76 // The widest drawing, in a wider terminal or a file.
	mapTall = 22

	mapInWords = "town map in words"
)

// drawTown fits the plan into so many columns. Squares share a character when
// the town is larger than that, and a number always keeps a place of its own.
func drawTown(plan simulation.TownPlan, cols int) string {
	if plan.Width == 0 || plan.Height == 0 {
		return ""
	}
	if cols <= 0 || cols > mapWide {
		cols = mapWide
	}
	scale := func(size, room int) int { return max(1, (size+room-1)/room) }
	sx, sy := scale(plan.Width, max(10, cols-4)), scale(plan.Height, mapTall)
	w, h := (plan.Width+sx-1)/sx, (plan.Height+sy-1)/sy
	grid := make([][]rune, h)
	for y := range grid {
		grid[y] = []rune(strings.Repeat(" ", w+3)) // Room for a number pushed along at the edge.
	}
	for y, row := range plan.Rows {
		for x, c := range []byte(row) {
			at := &grid[y/sy][x/sx]
			switch {
			case c == '.':
				*at = '·'
			case c == ':' && *at == ' ':
				*at = '.'
			}
		}
	}
	// A place keeps the nearest free spot along its row, then up or down.
	taken := map[[2]int]bool{}
	put := func(p simulation.PlanPosition, text string) {
		if p.X < 0 || p.Y < 0 {
			return
		}
		r := []rune(text)
		x, y := p.X/sx, p.Y/sy
		free := func(x, y int) bool {
			if y < 0 || y >= h || x < 0 || x+len(r) > len(grid[y]) {
				return false
			}
			for i := -1; i <= len(r); i++ { // A gap, so that 1 beside 2 isn't 12.
				if taken[[2]int{x + i, y}] {
					return false
				}
			}
			return true
		}
		for far := 0; far < w+h; far++ {
			for dy := -far; dy <= far; dy++ {
				rest := far - max(dy, -dy)
				for _, dx := range []int{rest, -rest} {
					if free(x+dx, y+dy) {
						for i, c := range r {
							grid[y+dy][x+dx+i] = c
							taken[[2]int{x + dx + i, y + dy}] = true
						}
						return
					}
				}
			}
		}
	}
	put(plan.You, "★")
	for _, p := range plan.Places {
		switch {
		case p.Tag != "":
			put(p.PlanPosition, p.Tag)
		case p.Kind == "field":
			put(p.PlanPosition, "F")
		case p.Kind == "your home":
			put(p.PlanPosition, "H")
		}
	}
	var lines []string
	for _, row := range grid {
		lines = append(lines, strings.TrimRight("  "+string(row), " "))
	}
	key := "★ you"
	for _, p := range plan.Places {
		if p.Kind == "field" {
			key += " · F the sports field"
		}
		if p.Kind == "your home" && p.Tag == "" {
			key += " · H your home"
		}
	}
	if strings.Contains(strings.Join(plan.Rows, ""), ":") {
		key += "\nA faint street is one where you don't know any places yet."
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n") + "\n" + key
}

// showTownMap prints the map: the drawing, unless it's asked for in words,
// and then the list.
func (s townSession) showTownMap(out io.Writer, scene simulation.Scene, words bool) {
	if town := sessionTown(s); town != nil && scene.TownMap != nil && !words {
		if plan, err := town.TownPlan(s.player); err == nil {
			cols := 0
			if f, ok := terminalFile(out); ok {
				cols = columns(f)
			}
			fmt.Fprintln(out, drawTown(plan, cols))
		}
	}
	fmt.Fprintln(out, townMapText(scene))
}
