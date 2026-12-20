// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// Examining someone says who they are and how they look, since a look at a
// crowd leaves it out, and says it once.
func TestExaminingSaysWhoTheyAre(t *testing.T) {
	ada := simulation.ObservedTarget{Ref: "town/a", Name: "Ada Moss"}
	scene := simulation.Scene{Details: map[string]simulation.VisibleDetail{ada.Ref: {Label: ada.Name, State: "standing", Location: "to the north",
		Recognition: "The Ada Moss is a familiar face: the florist.", Expression: "The Ada Moss is smiling.", Calm: true}}}
	scene.Targets, scene.ActionTarget = []simulation.ObservedTarget{ada}, ada.Ref
	for name, before := range map[string]simulation.Scene{"as before": scene, "their face just changed": {}} {
		n := &turnNarrator{style: "brief", previous: before}
		var out strings.Builder
		turn := simulation.Turn{Scene: scene}
		turn.Message = "You find the Ada Moss standing."
		n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionExamine}}, turn)
		for _, want := range []string{"a familiar face: the florist.", "is smiling."} {
			if strings.Count(out.String(), want) != 1 {
				t.Fatalf("%s: %q not said once in %q", name, want, out.String())
			}
		}
	}
}

// The page tells the same short look as the terminal: its scene carries the
// details a crowd is shortened by.
func TestThePageSharesTheTerminalsLook(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := (simulation.TownSetup{Town: simulation.TownLarge, Difficulty: simulation.Easy}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	src := mapSource{scope: scope, player: player, scene: &scene, town: c.Town, turns: new(int64), read: &mapRead{}}
	page, err := src.Scene()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Details) == 0 || view.ShortText(page, true) != view.ShortText(scene, true) {
		t.Fatalf("page:\n%s\nterminal:\n%s", view.ShortText(page, true), view.ShortText(scene, true))
	}
}
