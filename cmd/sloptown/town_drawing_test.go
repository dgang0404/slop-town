// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Every place and the player are on the drawing whatever its width, a faint
// street stays faint, and nothing is wider than the terminal.
func TestTheDrawnTown(t *testing.T) {
	plan := simulation.TownPlan{Width: 60, Height: 50, You: simulation.PlanPosition{X: 1, Y: 1}}
	for y := range plan.Height {
		row := []byte(strings.Repeat(" ", plan.Width))
		row[1], row[2] = '.', '.'
		if y == 20 {
			row = []byte(strings.Repeat(" ", 3) + strings.Repeat(":", plan.Width-3))
		}
		plan.Rows = append(plan.Rows, string(row))
	}
	at := func(x, y int) simulation.PlanPosition { return simulation.PlanPosition{X: x, Y: y} }
	plan.Places = []simulation.PlanPlace{{PlanPosition: at(1, 1), Tag: "1", Kind: "your home"}, {PlanPosition: at(1, 2), Tag: "2", Kind: "business"},
		{PlanPosition: at(2, 2), Tag: "13", Kind: "business"}, {PlanPosition: at(1, 49), Kind: "field"}}
	for _, cols := range []int{0, 40, 120} {
		out := drawTown(plan, cols)
		drawing, key, _ := strings.Cut(out, "\n★ you")
		for _, mark := range []string{"★", "1", "2", "13", "F", "·", "."} {
			if !strings.Contains(drawing, mark) {
				t.Errorf("%d columns: no %s\n%s", cols, mark, out)
			}
		}
		for _, line := range strings.Split(drawing, "\n") {
			if n := utf8.RuneCountInString(line); cols > 0 && n > cols || n > mapWide+2 {
				t.Errorf("%d columns: a line %d wide", cols, n)
			}
		}
		if strings.Contains(drawing, "213") || strings.Contains(drawing, "113") || !strings.Contains(key, "F the sports field") || !strings.Contains(key, "faint") {
			t.Errorf("%d columns\n%s", cols, out)
		}
	}
	if drawTown(simulation.TownPlan{}, 80) != "" {
		t.Error("drew nothing at all")
	}
}

// The map is drawn above its list, and can be read in words alone.
func TestTheTownMapInWords(t *testing.T) {
	out := playSave(t, filepath.Join(t.TempDir(), "map.sqlite"), "job seed\ntown map\ntown map in words\nquit\n", "-seed", "42", "-town", "village", "-difficulty", "easy")
	_, drawn, _ := strings.Cut(out, "as you go.\n") // After the opening.
	drawn, words, _ := strings.Cut(drawn, "to go there.")
	if !strings.Contains(drawn, "★ you") || !strings.Contains(drawn, "The town\n") || strings.Contains(words, "★") || !strings.Contains(words, "The town\n") || !strings.Contains(words, "The sports field is at the far end") {
		t.Fatal(out)
	}
}
