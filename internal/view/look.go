// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// SquareLook is what resting the pointer on a square of the map says: one line
// of what's plainly there, which costs no time, the things a click opens a
// menu for, and what can be looked at closely, which costs a turn
// (docs/plans/terminal.md, "Playing on the map").
type SquareLook struct {
	X       int      `json:"x"`
	Y       int      `json:"y"`
	Text    string   `json:"text"`
	Things  []string `json:"things"` // By the names the menu has them under (MenuItem.Of).
	Examine []Closer `json:"examine,omitempty"`
}

// Closer is one thing to examine. Tag is a person's number on the map.
type Closer struct {
	Target string `json:"target"`
	Label  string `json:"label"`
	Tag    string `json:"tag,omitempty"`
}

// Looks describes every square in sight with something on it, from what the
// character sees and may examine now. People come first, then doors.
func Looks(squares simulation.SquareView, people []simulation.MapTag, options []simulation.ActionOption) []SquareLook {
	tags := map[string]string{}
	for _, p := range people {
		tags[p.Ref] = p.Tag
	}
	examinable := map[string]bool{} // By name, as the choices give them.
	for _, o := range options {
		if o.Action == simulation.ActionExamine {
			examinable[o.Args.Target] = true
		}
	}
	rank := func(t simulation.ObservedThing) int {
		return map[string]int{"actor": 0, "door": 1}[t.Kind] + map[bool]int{true: 2}[t.Kind != "actor" && t.Kind != "door"]
	}
	var looks []SquareLook
	for y, row := range squares.Squares {
		for x, square := range row {
			if !square.InSight || len(square.Things) == 0 {
				continue
			}
			things := slices.Clone(square.Things)
			slices.SortStableFunc(things, func(a, b simulation.ObservedThing) int { return rank(a) - rank(b) })
			look := SquareLook{X: x, Y: y}
			var said []string
			count := map[string]int{}
			for _, t := range things {
				label := t.Name
				if t.Detail == simulation.DetailYou {
					label = "you"
					look.Things = append(look.Things, label)
				} else if tags[t.Ref] != "" {
					label = tags[t.Ref] + " " + label
				}
				if t.State != "" && t.State != simulation.StateStanding {
					label += ", " + strings.ReplaceAll(strings.Replace(t.State, "at_table", "at the table", 1), "_", " ")
				}
				onIt := x == squares.You.X && y == squares.You.Y
				if t.Kind == simulation.KindStairs && !onIt {
					// From further off a click walks there, like any open square.
				} else if t.Detail != simulation.DetailYou && !slices.Contains(look.Things, t.Name) {
					look.Things = append(look.Things, t.Name)
				}
				if count[label]++; count[label] == 1 {
					said = append(said, label)
				}
				if examinable[t.Name] && !slices.ContainsFunc(look.Examine, func(c Closer) bool { return c.Label == t.Name && tags[t.Ref] == "" }) {
					look.Examine = append(look.Examine, Closer{Target: t.Ref, Label: t.Name, Tag: tags[t.Ref]})
				}
			}
			for i, label := range said {
				if n := count[label]; n > 1 {
					said[i] = fmt.Sprintf("%s (×%d)", label, n)
				}
			}
			look.Text = strings.Join(said, " · ")
			looks = append(looks, look)
		}
	}
	return looks
}
