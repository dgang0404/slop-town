// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

type promptOption struct {
	label, ref string
	words      string // What's said, when the menu shows something else: “Whatever seems worth saying” (talk_topics.go).
	line       simulation.SpeechLine
	group      string // The submenu the line sits under, such as “Tell them about…” (talk_groups.go).
	careful    bool   // A way of asking whose words can be chosen first (careful_talk.go).
	flip       bool   // A word to flip in the line being shaped: line has the next word, back the one before.
	back       simulation.SpeechLine
	again      bool // Back from shaping a line to everything that could be said.
}

type promptChoice struct {
	phrase       string
	ref          string
	options      []promptOption
	number       int
	repeatNumber int
	more         string // How to see every line, when these are only the few that fit best.
	told         bool   // The conversation's how-to was already given: follow-ups show only the choices (docs/plans/terminal.md, step 4).
	opened       string // The submenu the player opened, whose lines are shown (talk_groups.go).
}

// Both nouns come from the same actor view. An answer selects the reference
// that was displayed even if another session has since moved an object.
type townCommand struct {
	simulation.Proposal
	target, container, speech promptChoice
	receipt                   *simulation.Receipt
	continuation              bool
	allDay                    bool // A day's building, begun when they were this hurt (all_day.go).
	hurt                      int
	said                      []simulation.SpeechLine // What has been said in this conversation, for the short menu.
}

func (s townSession) command(action simulation.ActionKind, args simulation.ActionArgs, last string) (townCommand, string, error) {
	if s.recall != nil {
		receipt, err := s.recall()
		if err != nil {
			return townCommand{}, "", err
		}
		if cmd, ok := recordedCommand(receipt, action, args, last); ok {
			return cmd, "", nil
		}
	}
	var scene simulation.Scene
	if args.Target != "" {
		var err error
		scene, err = s.observe()
		if err != nil {
			return townCommand{}, "", err
		}
	}
	cmd, rejection := prepareCommand(action, args, scene, s.liveTown(), last)
	return cmd, rejection, nil
}

// A replayed transcript uses the original answer numbers. The prompt never
// needs names or positions from the historical scene.
func recordedCommand(r *simulation.Receipt, action simulation.ActionKind, args simulation.ActionArgs, last string) (townCommand, bool) {
	if r == nil || r.Proposal.Action != action || r.Proposal.Args.Body != args.Body {
		return townCommand{}, false
	}
	p := r.Proposal
	cmd := townCommand{Proposal: p, receipt: r}
	if input := r.Input; input != nil {
		if action == simulation.ActionSpeak && input.LineChoice == 0 && p.Args.Speech != args.Speech {
			return townCommand{}, false
		}
		if args.Speech != (simulation.SpeechLine{}) && input.LineChoice != 0 {
			return townCommand{}, false
		}
		if input.Target != args.Target || input.Container != args.Container ||
			(args.Target == "it" && last != p.Args.Target) || (args.Container == "it" && last != p.Args.Container) {
			return townCommand{}, false
		}
		cmd.target = promptChoice{phrase: args.Target, ref: p.Args.Target, repeatNumber: input.TargetChoice}
		cmd.container = promptChoice{phrase: args.Container, ref: p.Args.Container, repeatNumber: input.ContainerChoice}
		cmd.speech = promptChoice{phrase: "what to say", repeatNumber: input.LineChoice}
		return cmd, true
	}
	// Older reference receipts only record the resolved objects. Leave them
	// to the normal visible-choice and exact-proposal retry paths.
	return cmd, (p.ByName || args.Target == "") && p.Args == args
}

func (cmd *townCommand) input() *simulation.CommandInput {
	if cmd.ByName || cmd.target.phrase == "" {
		return nil
	}
	return &simulation.CommandInput{Target: cmd.target.phrase, Container: cmd.container.phrase,
		TargetChoice: cmd.target.number, ContainerChoice: cmd.container.number, LineChoice: cmd.speech.number}
}

func prepareCommand(action simulation.ActionKind, args simulation.ActionArgs, scene simulation.Scene, town *simulation.Town, last string) (townCommand, string) {
	if action == simulation.ActionGoInto || action == simulation.ActionTravel {
		// A place to go into is named, not picked from what is in view.
		return townCommand{Proposal: simulation.Proposal{Action: action, Args: args}, target: promptChoice{ref: args.Target}}, ""
	}
	if action == simulation.ActionAskTable {
		// The table is not one target. The phrase keeps the line choice in the receipt.
		return townCommand{Proposal: simulation.Proposal{Action: action}, target: promptChoice{phrase: args.Target}}, ""
	}
	cmd := townCommand{Proposal: simulation.Proposal{Action: action, Args: args, ByName: args.Target != "" && action != simulation.ActionSpeak}}
	match := func(phrase string) promptChoice {
		n := promptChoice{phrase: phrase}
		if phrase == "it" {
			n.ref = last
		} else {
			matches := scene.MatchingTargets(phrase)
			if action == simulation.ActionPost {
				matches = scene.MailBook.MatchingTargets(phrase, action)
			}
			if action == simulation.ActionCall {
				matches = scene.PhoneBook.MatchingTargets(phrase, action)
			}
			for _, t := range matches {
				location := scene.ChoiceLocation(town, t.Ref)
				if action == simulation.ActionPost {
					location = "at " + scene.MailBook.Details[t.Ref]
				}
				if action == simulation.ActionCall {
					location = "on " + scene.PhoneBook.Details[t.Ref]
				}
				n.options = append(n.options, promptOption{ref: t.Ref, label: t.Name + " " + location})
			}
			if len(n.options) > 1 && town.CountsAlike() && usesWhatYouCarry(action) && phrase == args.Target {
				// Eating or dropping a nugget egg means the one in hand, not one in the coop (counted.go).
				var carried []promptOption
				for _, o := range n.options {
					if scene.Details[o.ref].Holder == scene.ObserverID {
						carried = append(carried, o)
					}
				}
				if len(carried) > 0 {
					n.options = carried
				}
			}
			if len(n.options) > 1 && town.CountsAlike() {
				// Identical things in one place are one choice (counted.go).
				var kept []promptOption
				for _, o := range n.options {
					if !slices.ContainsFunc(kept, func(k promptOption) bool { return k.label == o.label }) {
						kept = append(kept, o)
					}
				}
				n.options = kept
			}
			if len(n.options) == 1 {
				n.ref, n.options = n.options[0].ref, n.options[:1] // Identical things in one place: any will do (counted.go).
			}
		}
		return n
	}
	cmd.target, cmd.container = match(args.Target), match(args.Container)
	for _, n := range []promptChoice{cmd.target, cmd.container} {
		if n.phrase == "it" {
			if n.ref == "" {
				return townCommand{}, "Name the object you mean by “it”."
			}
			cmd.ByName = false
		}
		if len(n.options) > 1 {
			cmd.ByName = false
		}
	}
	if !cmd.ByName {
		for _, n := range []promptChoice{cmd.target, cmd.container} {
			if n.phrase != "" && n.ref == "" && len(n.options) == 0 {
				if town != nil {
					return townCommand{}, town.NotInSightMessage()
				}
				return townCommand{}, "You can't reach that target."
			}
		}
	}
	return cmd, ""
}

func (cmd *townCommand) question() *promptChoice {
	for _, n := range []*promptChoice{&cmd.target, &cmd.container, &cmd.speech} {
		if n.number == 0 && (len(n.options) > 1 || n.repeatNumber > 0) {
			return n
		}
	}
	return nil
}

func (cmd *townCommand) prompt(out io.Writer, n *promptChoice) {
	if n == &cmd.speech && n.told {
		// A follow-up: the reply above, then the choices, with nothing between
		// (docs/plans/terminal.md, step 4). ? or help shows the how-to again.
		n.printOptions(out)
		return
	}
	if n == &cmd.speech {
		n.told = true
	}
	cmd.fullPrompt(out, n)
}

// fullPrompt is the question, the choices and how to answer: on entering a
// conversation, and when the player asks with ? or help.
func (cmd *townCommand) fullPrompt(out io.Writer, n *promptChoice) {
	if n.repeatNumber > 0 {
		fmt.Fprintf(out, "Repeat your original choice number for %s, or type cancel.\n", n.phrase)
		return
	}
	// The question, the choices, then how to answer, under the choices
	// where the eye is (owner request, 2 December 2026).
	if n == &cmd.speech {
		fmt.Fprintln(out, "What do you say?")
	} else {
		fmt.Fprintf(out, "Which %s do you mean?\n", n.phrase)
	}
	n.printOptions(out)
	if n == &cmd.speech && n.more != "" {
		fmt.Fprintln(out, n.more)
	}
	if n == &cmd.speech {
		fmt.Fprintln(out, "Enter a number, or type bye to end the conversation. Any other command ends it too.")
	} else {
		fmt.Fprintln(out, "Enter a number or type cancel.")
	}
}

func (cmd *townCommand) proposal() simulation.Proposal {
	p := cmd.Proposal
	if !p.ByName {
		p.Args.Target, p.Args.Container = cmd.target.ref, cmd.container.ref
	} else if cmd.target.ref != "" {
		p.Observed = simulation.NameBindings{Target: cmd.target.ref, Container: cmd.container.ref}
	}
	return p
}

// maxFollowSteps caps one walk to someone, since the simulation keeps a
// walk going while the walker keeps pace with someone on the move.
const maxFollowSteps = 30

// A walk commits one step per request. Each receipt records whether this
// command should take another step, including when replaying a batch prefix.
func (s townSession) execute(cmd townCommand) (result simulation.Result, err error) {
	defer s.flushNotices()
	if path := s.currentSave(); path != "" { // A long command's turns are written together (storage/hold_turns.go).
		release := storage.HoldTurns(path)
		defer func() {
			if e := release(); err == nil {
				err = e
			}
		}()
	}
	steps := 0
	var last simulation.Result
	for {
		if s.real != nil && cmd.Action != simulation.ActionStopSong { // songs.go
			breaks := s.real.stops
			if steps > 0 {
				breaks = func() bool { return true }
			}
			var told io.Writer
			if s.out != nil && steps == 0 && !s.day.playing() {
				told = s.out
			}
			if !s.real.spend(!s.day.playing() && len(s.musicNow()) > 0, told, breaks) {
				if steps > 0 {
					s.waits.remember(cmd, last)
					return last, nil
				}
			}
		}
		r, err := s.act(cmd)
		last = r
		if s.real != nil && cmd.Action == simulation.ActionStopSong {
			s.real.heard = nil // It didn't come to its end.
		}
		if err == nil && r.Status == "accepted" && !r.ContinueWalk && s.anotherGo(&cmd) { // all_day.go
			continue
		}
		if err != nil || !r.ContinueWalk {
			s.waits.remember(cmd, r) // keep_waiting.go
			s.waits.rememberTask(cmd, r)
			return r, err
		}
		if steps++; cmd.Action == simulation.ActionApproach && steps >= maxFollowSteps {
			return r, nil // Still going: play says the walker stops following.
		}
		if s.day.handedBack() {
			return r, nil // Somebody's typed something, or the page has (day_blocks.go).
		}
		cmd.receipt = nil
		cmd.continuation = true
		cmd.Observed = simulation.NameBindings{}
		cmd.ByName = false
		if cmd.Action == simulation.ActionApproach {
			cmd.target.ref = r.SelectedTarget
		}
		if cmd.Action == simulation.ActionWait && cmd.Args.Minutes > 0 {
			cmd.Args.Minutes-- // A long wait counts down the turns left.
		}
	}
}

func (s townSession) loadLines(cmd *townCommand) error {
	choices, err := s.dialogue(cmd.target.ref)
	if err != nil {
		return err
	}
	cmd.speech = promptChoice{phrase: "what to say"}
	for _, choice := range choices {
		cmd.speech.options = append(cmd.speech.options, talkOption(choice))
	}
	return nil
}

// talkOption is a line to say as the menu offers it.
func talkOption(c simulation.DialogueChoice) promptOption {
	o := promptOption{label: c.Words, words: c.Words, line: c.Line, group: c.Group}
	if c.Label != "" {
		o.label = c.Label
	}
	return o
}

// asChoice is an option back as the line it came from.
func (o promptOption) asChoice() simulation.DialogueChoice {
	c := simulation.DialogueChoice{Line: o.line, Words: o.label, Group: o.group}
	if o.words != "" && o.words != o.label {
		c.Words, c.Label = o.words, o.label
	}
	return c
}

func (s townSession) loadTableLines(cmd *townCommand) error {
	choices, err := s.table()
	if err != nil {
		return err
	}
	cmd.speech = promptChoice{phrase: "what to say"}
	for _, choice := range choices {
		cmd.speech.options = append(cmd.speech.options, promptOption{label: choice.Words, line: choice.Line})
	}
	return nil
}

// openTalk loads what can be said to someone and folds a long list, for the
// start of a conversation.
func (s townSession) openTalk(cmd *townCommand) error {
	if err := s.loadLines(cmd); err != nil {
		return err
	}
	options := cmd.speech.options
	choices := make([]simulation.DialogueChoice, len(options))
	for i, o := range options {
		choices[i] = o.asChoice()
	}
	cmd.speech.options = cmd.speech.options[:0]
	for _, c := range sessionTown(s).OpeningChoices(choices) { // Under their acts, in the acts' order (opening_menu.go).
		cmd.speech.options = append(cmd.speech.options, talkOption(c))
	}
	s.addCareful(cmd)
	return nil
}

// Continue with the same person, even when a namesake has moved closer.
// A batch retry asks for the recorded number without redisplaying an old scene.
func (s townSession) nextExchange(last townCommand) (townCommand, error) {
	if sessionTown(s).TalkOver(last.Args.Speech) {
		return townCommand{}, nil // Goodbye said: the talk is over (talk_acts.go).
	}
	args := simulation.ActionArgs{Target: last.target.phrase}
	if s.recall != nil {
		r, err := s.recall()
		if err != nil {
			return townCommand{}, err
		}
		if r != nil {
			if next, ok := recordedCommand(r, simulation.ActionSpeak, args, last.target.ref); ok && next.target.ref == last.target.ref {
				next.target.repeatNumber = 0
				return next, nil
			}
			return townCommand{}, nil
		}
	}
	next := townCommand{Proposal: simulation.Proposal{Action: simulation.ActionSpeak, Args: args},
		target: promptChoice{phrase: last.target.phrase, ref: last.target.ref}}
	if err := s.loadLines(&next); err != nil {
		return townCommand{}, err
	}
	if len(next.speech.options) == 0 {
		return townCommand{}, nil
	}
	// After something is said, the few lines that fit best (short_menu.go).
	next.said = append(slices.Clone(last.said), last.Args.Speech)
	next.speech.told = last.speech.told // The same conversation: its how-to was given.
	if town := sessionTown(s); town != nil {
		choices := make([]simulation.DialogueChoice, len(next.speech.options))
		for i, o := range next.speech.options {
			choices[i] = o.asChoice()
		}
		if short := town.ShortChoices(s.player, last.target.ref, choices, next.said); len(short) < len(choices) {
			next.speech.options = next.speech.options[:0]
			for _, c := range short {
				next.speech.options = append(next.speech.options, talkOption(c))
			}
			// Under the follow-ups, the acts again, Ask…, Promise…, Joke or
			// tease…, each opening as at the start, and the other chat in
			// one more: the way back up, in the menu and by number (owner,
			// 26 December 2026).
			var rest []simulation.DialogueChoice
			for _, c := range choices {
				if !slices.ContainsFunc(short, func(k simulation.DialogueChoice) bool { return k.Line == c.Line && k.Words == c.Words }) {
					rest = append(rest, c)
				}
			}
			for _, c := range town.OpeningChoices(rest) {
				if c.Group == "" {
					c.Group = moreChat
				}
				next.speech.options = append(next.speech.options, talkOption(c))
			}
		}
	}
	s.addCareful(&next)
	return next, nil
}

// moreChat holds the chat lines a follow-up leaves out.
const moreChat = "Something else to chat about…"

// usesWhatYouCarry reports whether an action works on something in hand.
func usesWhatYouCarry(action simulation.ActionKind) bool {
	switch action {
	case simulation.ActionEat, simulation.ActionDrop, simulation.ActionDonate, simulation.ActionStallPut, simulation.ActionMend, simulation.ActionGive, simulation.ActionGift, simulation.ActionSell, simulation.ActionPut, simulation.ActionUse, simulation.ActionRead:
		return true
	}
	return false
}

// A number identifies a square. Keep the people from the displayed view
// together until the player says which one they meant.
func (s townSession) examineNumber(line string, scene *simulation.Scene) (townCommand, bool) {
	tag, ok := strings.CutPrefix(line, "examine ")
	if !ok || len(tag) != 1 || tag[0] < '1' || tag[0] > '9' {
		return townCommand{}, false
	}
	if scene == nil {
		if s.observe == nil {
			return townCommand{}, false
		}
		current, err := s.observe()
		if err != nil {
			return townCommand{}, false
		}
		scene = &current
	}
	target := promptChoice{phrase: "person at number " + tag}
	for _, p := range scene.People {
		if p.Tag != tag {
			continue
		}
		label := p.Name
		if p.State != "" {
			label += ", " + p.State
		}
		target.options = append(target.options, promptOption{ref: p.Ref, label: label})
	}
	if len(target.options) == 0 {
		return townCommand{}, false
	}
	if len(target.options) == 1 {
		target.ref = target.options[0].ref
	}
	return townCommand{Proposal: simulation.Proposal{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: tag}}, target: target}, true
}
