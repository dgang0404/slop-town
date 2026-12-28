// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "github.com/dgang0404/slop-town/internal/simulation"

// anotherGo readies the next go of a day's building, when the last is done and
// there's another to have (building_all_day.go).
func (s townSession) anotherGo(cmd *townCommand) bool {
	if cmd.Action != simulation.ActionBuild || cmd.Args.Body != "all day" || cmd.receipt != nil {
		return false
	}
	town := sessionTown(s)
	if town == nil {
		return false
	}
	if !cmd.allDay {
		cmd.allDay, cmd.hurt = true, town.Entities[s.player].Hurt
	}
	scene, err := s.observe()
	if err != nil {
		return false
	}
	more, said := town.BuildsOn(scene, cmd.hurt)
	if said != "" && s.tell != nil {
		s.tell(said)
	}
	cmd.continuation = false
	return more
}
