// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The page's scene is put together from the terminal's, so what the page
// reads has to be carried over: without Things “Your things” was always empty.
func TestThePageKeepsItsThings(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	for _, level := range []string{simulation.Easy, simulation.Medium, simulation.Hard, "kinda-hard"} {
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
		if err != nil || len(got.Things) != len(scene.Things) || len(got.People) != len(scene.People) {
			t.Error(level, err, len(got.Things), len(scene.Things))
		}
	}
}
