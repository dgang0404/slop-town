// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The page's scene is put together from the terminal's, so what the page
// reads has to be carried over: without QuickCommands easy and medium lost the
// menu beside the map, and without Things “Your things” was always empty.
func TestThePageKeepsItsMenuAndThings(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	for level, menu := range map[string]bool{simulation.Easy: true, simulation.Medium: true, simulation.Hard: false, "kinda-hard": true} {
		setup := measureSetup(7)
		setup.Difficulty = level
		c, err := setup.NewCoordinator(scope, 7)
		if err != nil {
			t.Fatal(err)
		}
		scene, err := c.Scene(player)
		if err != nil {
			t.Fatal(err)
		}
		src := mapSource{scope: scope, player: player, scene: &scene, town: c.Town, turns: new(int64), read: &mapRead{}}
		got, err := src.Scene()
		if got.You != scene.You || got.You.Name == "" || got.You.Age == 0 || got.You.Birthday == "" || got.Self.Weather != scene.Self.Weather {
			t.Errorf("%s: the page's top line: %+v, not %+v", level, got.You, scene.You)
		}
		if err != nil || got.QuickCommands != menu || len(got.Things) != len(scene.Things) || len(got.People) != len(scene.People) {
			t.Error(level, err, got.QuickCommands, len(got.Things), len(scene.Things))
		}
	}
}
