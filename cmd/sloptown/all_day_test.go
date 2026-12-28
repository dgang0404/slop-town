// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
)

// One “build all day” is as many goes as there are loads for, each an hour of
// ordinary minutes, and says why it stopped.
func TestBuildAllDay(t *testing.T) {
	t.Parallel()
	pack, err := content.Compose([]string{filepath.Join("..", "..", "content", "building")})
	if err != nil {
		t.Fatal(err)
	}
	const player = "town/player"
	setup := measureSetup(60)
	setup.Content = pack
	c, err := setup.NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	var told []string
	minutes, goes, sent := 0, 0, 0
	s := townSession{player: player, liveTown: c.Town, tell: func(line string) { told = append(told, line) }}
	s.observe = func() (simulation.Scene, error) { return c.Scene(player) }
	s.act = func(cmd townCommand) (simulation.Result, error) {
		minutes++
		sent++
		if cmd.Action == simulation.ActionBuild && !cmd.continuation {
			goes++
		}
		p := cmd.Proposal
		p.Scope, p.Version, p.RequestID = simulation.Scope{WorldID: "town", TimelineID: "main"}, 1, fmt.Sprint("all-day-", sent)
		r := c.Submit(player, p)
		return r, nil
	}
	town := c.Town()
	out := town.Homes[0].Outside
	me := town.Entities[player]
	me.Placement = simulation.Placement{Cell: out}
	town.Entities[player] = me
	wait := townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait, Args: simulation.ActionArgs{Until: "10:00"}}}
	for range 40 {
		if r, err := s.execute(wait); err != nil || r.Status != "accepted" {
			t.Fatal(r, err)
		}
		if scene, err := c.Scene(player); err != nil {
			t.Fatal(err)
		} else if !strings.HasPrefix(scene.Clock, "7") && !strings.HasPrefix(scene.Clock, "8") {
			break
		}
	}
	town = c.Town()
	if town.Council == nil {
		t.Fatal("no council")
	}
	const loads = 3
	at := town.Entities[player].Placement.Cell
	council := *town.Council
	council.Builds = []simulation.Build{{Asker: player, Door: at, Plan: simulation.BuildPlan{Walls: "brick", Rooms: 1}, Asked: 1, Given: 1, Loads: loads}}
	town.Council = &council
	minutes, goes = 0, 0
	typed := 0
	for c.Town().Council.Builds[0].Loads > 0 {
		if typed++; typed > 30 {
			t.Fatal("never got through three loads", c.Town().Council.Builds[0])
		}
		r, err := s.execute(townCommand{Proposal: simulation.Proposal{Action: simulation.ActionBuild, Args: simulation.ActionArgs{Body: "all day"}}})
		if err != nil || r.Status != "accepted" {
			t.Fatal(r, err)
		}
	}
	t.Log(typed, "typed for", loads, "goes and", minutes, "minutes:", told)
	if minutes < (loads-1)*50 {
		t.Fatal("the hours were skipped")
	}
	if typed >= loads || len(told) == 0 {
		t.Fatal("no easier than a go at a time, or never said why it stopped")
	}
}
