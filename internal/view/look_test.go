// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A square says who and what is on it, people and their numbers first, and
// offers to examine only what the character may. Nothing out of sight is told.
func TestLooks(t *testing.T) {
	thing := func(ref, name, kind, state string) simulation.ObservedThing {
		return simulation.ObservedThing{Ref: ref, Name: name, Kind: kind, State: state}
	}
	squares := simulation.SquareView{Squares: [][]simulation.ObservedSquare{{
		{InSight: true, Things: []simulation.ObservedThing{thing("e1", "egg", "item", ""), thing("e2", "egg", "item", ""), thing("d", "painted door", "door", "open"), thing("p", "porter", "actor", "sitting")}},
		{InSight: false, Things: []simulation.ObservedThing{thing("x", "secret", "item", "")}},
		{InSight: true},
	}}}
	examine := func(name string) simulation.ActionOption {
		return simulation.ActionOption{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: name}}
	}
	got := Looks(squares, []simulation.MapTag{{Tag: "2", Ref: "p", Name: "porter"}}, []simulation.ActionOption{examine("porter"), examine("egg"), examine("secret")})
	if len(got) != 1 || got[0].Text != "2 porter, sitting · painted door, open · egg (×2)" {
		t.Fatal(got)
	}
	if !slices.Equal(got[0].Things, []string{"porter", "painted door", "egg"}) {
		t.Fatal(got[0].Things)
	}
	if c := got[0].Examine; len(c) != 2 || c[0] != (Closer{"p", "porter", "2"}) || c[1].Target != "e1" {
		t.Fatal(c)
	}
}
