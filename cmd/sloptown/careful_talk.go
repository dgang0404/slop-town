// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Choosing your words carefully (owner, 20 December 2026;
// docs/plans/richer-words.md). Each way of asking with words that can change
// is offered again under “Choose your words carefully…”. Choosing one shows
// the line with a row for each word: Enter or Right flips it on, Left back
// (a typed “3-”), and “Say it” says the line as it stands. The simulation
// checks the words, and how they suit the listener changes how it lands.

const (
	carefulGroup = "Choose your words carefully…"
	flipBack     = "-" // After a number: the word before.
)

// addCareful offers the ways of asking that can be shaped.
func (s townSession) addCareful(cmd *townCommand) {
	town := sessionTown(s)
	if town == nil || slotsShown(1) == 0 { // Low slot resolution: nothing to flip (resolution.go).
		return
	}
	var careful []promptOption
	for _, o := range cmd.speech.options {
		if o.careful || o.line.Tone != "gently" && o.line.Tone != "bluntly" && o.line.Tone != "teasing" {
			continue
		}
		line := o.line
		line.Words = o.label
		if c, ok := town.Careful(s.player, cmd.target.ref, line); ok {
			group := carefulGroup
			if within(o.group, alreadyAsked) {
				group = alreadyAsked + simulation.GroupStep + carefulGroup
			}
			careful = append(careful, promptOption{label: o.label, line: c.Line, group: group, careful: true})
		}
	}
	cmd.speech.options = append(cmd.speech.options, careful...)
}

// shape answers a choice while a line is being shaped, and reports whether
// it did: the conversation waits for the next choice.
func (s townSession) shape(out io.Writer, cmd *townCommand, chosen promptOption, back bool) bool {
	if chosen.again {
		if s.openTalk(cmd) == nil {
			cmd.speech.opened = ""
			cmd.prompt(out, &cmd.speech)
		}
		return true
	}
	if !chosen.careful && !chosen.flip {
		return false
	}
	line := chosen.line
	if back {
		line = chosen.back
	}
	town := sessionTown(s)
	if town == nil {
		return false
	}
	c, ok := town.Careful(s.player, cmd.target.ref, line)
	if !ok {
		fmt.Fprintln(out, "Those words don't fit any more. Choose again.")
		chosen.again = true
		return s.shape(out, cmd, chosen, false)
	}
	cmd.speech.options = shapingOptions(c)
	cmd.speech.opened = ""
	if chosen.careful { // How, once, as shaping begins.
		fmt.Fprintln(out, "Choose a word to flip it to the next one, or type its number and - for the one before; Left and Right do the same. Then say it.")
	}
	cmd.speech.printOptions(out)
	return true
}

// shapingOptions are the line as it stands, to say, and its words to flip.
func shapingOptions(c simulation.CarefulLine) []promptOption {
	options := []promptOption{{label: "Say it: “" + c.Line.Words + "”", line: c.Line}}
	for _, slot := range c.Slots[:slotsShown(len(c.Slots))] { // The main word first (resolution.go).
		options = append(options, promptOption{label: fmt.Sprintf("‹ %s ›  another word, of %d", slot.Word, slot.Of), line: slot.On, back: slot.Back, flip: true})
	}
	return append(options, promptOption{label: "Something else to say…", again: true})
}
