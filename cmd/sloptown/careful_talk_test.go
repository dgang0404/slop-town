// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A way of asking can be shaped before it's said: its words flip on and back
// in the talk menu, and what is said is the line as it stands.
func TestChoosingWordsInTalk(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // High slot resolution, whatever this computer's is.
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	for _, n := range []int{7, 11, 15} {
		setup := measureSetup(n)
		setup.Difficulty = simulation.Easy
		c, err := setup.NewCoordinator(scope, int64(n))
		if err != nil {
			t.Fatal(err)
		}
		s := townSession{player: player, narrator: &turnNarrator{}, liveTown: c.Town,
			dialogue: func(listener string) ([]simulation.DialogueChoice, error) { return c.DialogueChoices(player, listener) }}
		for turn := range 400 {
			for _, ref := range talkable(c, player) {
				cmd := townCommand{target: promptChoice{ref: ref}}
				cmd.Action = simulation.ActionSpeak
				if err := s.openTalk(&cmd); err != nil {
					t.Fatal(err)
				}
				at := -1
				for i, o := range cmd.speech.options {
					if o.careful && at < 0 {
						at = i
					}
				}
				if at < 0 {
					continue
				}
				var out bytes.Buffer
				first := cmd.speech.options[at]
				if !s.shape(&out, &cmd, first, false) || len(cmd.speech.options) < 3 || !cmd.speech.options[1].flip {
					t.Fatal(cmd.speech.options)
				}
				before := cmd.speech.options[0].line.Words
				flip := cmd.speech.options[1]
				s.shape(&out, &cmd, flip, false)
				after := cmd.speech.options[0].line.Words
				if after == before || !strings.Contains(out.String(), "Say it: “"+after+"”") {
					t.Fatal(before, after, out.String())
				}
				s.shape(&out, &cmd, cmd.speech.options[1], true) // Back again.
				if cmd.speech.options[0].line.Words != before {
					t.Fatal("back gave", cmd.speech.options[0].line.Words, "not", before)
				}
				menu, _, err := s.menu(cmd)
				if err != nil || menu[1].back != "2"+flipBack || menu[1].value != "2" || !menu[1].stay {
					t.Fatal(err, menu)
				}
				p := simulation.Proposal{Scope: scope, Version: 1, RequestID: "say-" + strconv.Itoa(turn), Action: simulation.ActionSpeak,
					Args: simulation.ActionArgs{Target: ref, Speech: cmd.speech.options[0].line}}
				if r := c.Submit(player, p); r.Status != "accepted" || !strings.Contains(r.Message, before) {
					t.Fatal(r.Status, r.Message, before)
				}
				return
			}
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: strconv.Itoa(turn), Action: simulation.ActionWait}
			if scene, err := c.Scene(player); err == nil { // To work, where the others are.
				if options, err := c.AvailableActions(player); err == nil {
					if got, ok := toWork(scene, c.Town(), options); ok {
						if action, args, err := parseTownAction(strings.Fields(got.value)); err == nil {
							p.Action, p.Args = action, args
						}
					}
				}
			}
			c.Submit(player, p)
		}
	}
	t.Fatal("nobody to choose words for")
}

// talkable are the people the player could talk to now.
func talkable(c *simulation.Coordinator, player string) []string {
	options, err := c.AvailableActions(player)
	if err != nil {
		return nil
	}
	town := c.Town()
	var refs []string
	for _, o := range options {
		if o.Action != simulation.ActionSpeak {
			continue
		}
		for id, e := range town.Entities {
			if e.Name == o.Args.Target && id != player && !slices.Contains(refs, id) {
				refs = append(refs, id)
			}
		}
	}
	return refs
}

// Slot resolution sets how many words can be flipped in talk.
func TestSlotResolution(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c := simulation.CarefulLine{Line: simulation.SpeechLine{Words: "a b"}, Slots: []simulation.CarefulSlot{{Word: "a"}, {Word: "b"}}}
	for level, want := range map[string]int{resolutionHigh: 2, resolutionMedium: 1, resolutionLow: 0} {
		if _, err := saveResolution(level); err != nil {
			t.Fatal(err)
		}
		flips := 0
		for _, o := range shapingOptions(c) {
			if o.flip {
				flips++
			}
		}
		if flips != want || slotResolution() != level {
			t.Error(level, flips)
		}
	}
	if said := (townSession{}).setResolution("slot resolution sideways"); !strings.Contains(said, "high, medium or low") {
		t.Fatal(said)
	}
}
