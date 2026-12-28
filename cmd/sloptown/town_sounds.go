// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/sound"
	"github.com/dgang0404/slop-town/internal/view"
)

// ears keep what the player heard last, so that whoever has moved since is heard
// walking (internal/simulation/sounds.go).
type ears struct {
	turn  int64
	begun bool
	stood map[string]simulation.CellPosition
	heard []view.Sound
}

// listen is what can be heard from where the player is, worked out once a turn and
// only while sound's on, with the words that say it.
func (e *ears) listen(s townSession) func(int64) []view.Sound {
	return func(turn int64) []view.Sound {
		if readStyle().Sound != "on" {
			e.begun = false
			return nil
		}
		if e.begun && turn == e.turn {
			return e.heard
		}
		town := sessionTown(s)
		scene, err := s.observe()
		if err != nil || town == nil {
			return nil
		}
		e.begun, e.turn, e.heard = true, turn, nil
		var heard []simulation.HeardSound
		heard, e.stood = town.SoundsIn(scene, e.stood)
		for _, h := range heard {
			if k := sound.Named(h.Kind); k != nil {
				e.heard = append(e.heard, view.Sound{HeardSound: h, Words: k.Words, Loops: k.Loops})
			}
		}
		return e.heard
	}
}
