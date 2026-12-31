// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// The town already saves the job, the game and any outstanding request.
// These are the player's instructions at the prompt, never a second copy
// of the world or an action to submit automatically on load.
type savedActivity struct {
	Player, AskedBy, Question string
	Tick                      int64
	Blocks                    []string
	Begun, Whole, PlayingGame bool
	Progress                  simulation.BlockSoFar
	Effort                    simulation.ShiftEffort
	GameBlock                 int
	Minutes                   int
	Until, Task               string
	Game                      bool
}

const activityKey = "paused-activity"

// Save at a decision, not on every minute of a long command. A morning
// copy made mid-command must not inherit an earlier prompt's instructions.
func (s townSession) keepActivity(last *string, cmd townCommand) error {
	path := s.currentSave()
	if path == "" || s.waits == nil {
		return nil
	}
	d, w := s.day, s.waits
	raw := ""
	if d.paused() || d.gameBlock != 0 || d.effort != (simulation.ShiftEffort{}) || w.ok || w.task != "" {
		town, tick, err := storage.ReadTownAt(path, s.scope)
		if err != nil {
			return err
		}
		a := savedActivity{Player: s.player, Tick: tick, Effort: d.effort, GameBlock: d.gameBlock, Task: w.task, Game: w.game}
		if d.paused() {
			a.Blocks, a.Begun, a.Whole, a.PlayingGame, a.Progress = d.blocks, d.begun, d.whole, d.playingGame, d.so
		}
		if d.paused() && slices.ContainsFunc(cmd.speech.options, func(o promptOption) bool { return o.line.Intent == "answer_bond" }) {
			a.AskedBy = cmd.target.ref
		}
		if d.paused() && s.narrator != nil {
			// Keep the words with the prompt, including across a second
			// reopen before the player has answered.
			for _, i := range s.narrator.previous.Interrupted {
				if i.NeedsReply && (i.Who == a.AskedBy || i.Who == town.Entities[s.player].HandAsk) {
					a.Question = i.Line
					break
				}
			}
			var old savedActivity
			if a.Question == "" && json.Unmarshal([]byte(*last), &old) == nil && old.Tick == tick && old.AskedBy == a.AskedBy && old.Player == a.Player {
				a.Question = old.Question
			}
		}
		if w.ok {
			a.Minutes, a.Until = w.args.Minutes, w.args.Until
		}
		data, err := json.Marshal(a)
		if err != nil {
			return err
		}
		raw = string(data)
	}
	if raw == *last {
		return nil
	}
	if err := storage.SetViewSetting(path, activityKey, raw); err != nil {
		return err
	}
	*last = raw
	return nil
}

func (s townSession) restoreActivity(out io.Writer, cmd *townCommand) (string, error) {
	d := s.day
	*d = dayPlan{speed: d.speed, asked: d.asked}
	if s.waits == nil {
		return "", nil
	}
	*s.waits = waitLeft{}
	path := s.currentSave()
	if path == "" {
		return "", nil
	}
	raw, err := storage.ViewSetting(path, activityKey)
	if err != nil || raw == "" {
		return "", err
	}
	_, tick, err := storage.ReadTownAt(path, s.scope)
	if err != nil {
		return "", err
	}
	var a savedActivity
	if json.Unmarshal([]byte(raw), &a) != nil || a.Player != s.player || a.Tick != tick {
		return raw, nil
	}
	blocks, err := simulation.ParseBlocks(strings.Join(a.Blocks, ","))
	if err != nil || !slices.Equal(blocks, a.Blocks) {
		return raw, nil
	}
	d.blocks, d.begun, d.whole, d.playingGame, d.so = blocks, a.Begun, a.Whole, a.PlayingGame, a.Progress
	d.gameBlock, d.effort = a.GameBlock, a.Effort
	w := s.waits
	if a.Task != "" {
		if _, _, err := parsePlayAction(a.Task, strings.ToLower(a.Task)); err == nil {
			w.task, w.game = a.Task, a.Game
		}
	}
	w.args.Minutes, w.args.Until = a.Minutes, a.Until
	w.ok = a.Minutes > 0 || a.Until != ""
	if w.ok {
		fmt.Fprintln(out, "Type “keep waiting” to finish the wait.")
	} else if w.task != "" {
		fmt.Fprintln(out, "Type “carry on” to pick up where you left off.")
	}
	if d.paused() {
		fmt.Fprintf(out, "Type “carry on with the day” to return to %s, or “stop” to drop the plan.\n", simulation.BlockWords(blocks[0]))
	}
	if d.paused() && a.Question != "" {
		fmt.Fprintln(out, a.Question)
	}
	if a.AskedBy != "" && d.paused() {
		scene, err := s.observe()
		if err != nil {
			return "", err
		}
		for _, target := range scene.Targets {
			if target.Ref == a.AskedBy {
				if a.Question == "" {
					fmt.Fprintf(out, "%s is waiting for an answer.\n", target.Name)
				}
				*cmd = s.cameToTalk(out, simulation.Result{Observation: scene.Observation, TalkWith: target.Ref}, "")
				break
			}
		}
	}
	return raw, nil
}
