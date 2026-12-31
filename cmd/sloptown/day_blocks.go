// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
)

// Getting through a day (docs/plans/town-clock.md). “plan work, friends, rest”
// says what each part of the day is for, and it plays, one ordinary command
// after another (internal/simulation/day_blocks.go). It stops for whatever
// needs the player, and for anything they type or press; “carry on” goes back
// to it.
type dayPlan struct {
	gameBlock   int
	playingGame bool
	effort      simulation.ShiftEffort
	blocks      []string // What's left, the first of them now.
	so          simulation.BlockSoFar
	begun       bool // The first has its end, and has been told.
	on          bool
	whole       bool        // The rest of the day was planned, not only this part.
	lately      string      // The last command, not told again when it follows itself.
	times       int         // How often it has.
	asked       func() bool // Whether the player wants the day back, looked at between minutes.
	speed       daySpeed
	minuteFrom  time.Time  // When the minute now passing began.
	unpaced     bool       // Nothing to watch: a night, or lines piped in.
	told        *blockTold // What the narrator has told of it.
}

const planWord = "plan"

const sameAgainMost = 40 // The same command so many times running gets nobody anywhere.

func (d *dayPlan) playing() bool { return d != nil && d.on && len(d.blocks) > 0 }

func (d *dayPlan) paused() bool { return d != nil && !d.on && len(d.blocks) > 0 }

// handedBack is whether a command under way should stop here for the player.
func (d *dayPlan) handedBack() bool {
	return d.playing() && d.asked != nil && d.hold(time.Now, time.Sleep) // day_pace.go
}

// planCommand answers a line about the day's plan, or says it isn't one.
func (s townSession) planCommand(out io.Writer, line string) (bool, error) {
	if s.day == nil {
		return false, nil
	}
	switch line {
	case "work", "work easy", "work hard", "work until something happens":
		town, scene, err := s.planScene()
		if err != nil {
			return true, err
		}
		if town == nil || len(town.WorkParts(scene)) == 0 || town.Entities[scene.ObserverID].Choice.Task != "" {
			return false, nil
		}
		if line == "work easy" || line == "work hard" {
			for _, p := range town.WorkParts(scene) {
				if p.Number > 0 {
					s.day.effort[p.Number-1] = strings.TrimPrefix(line, "work ")
				}
			}
		}
		line = "plan work"
	}
	switch {
	case line == "stop" && s.day.paused():
		*s.day = dayPlan{gameBlock: s.day.gameBlock, effort: s.day.effort, asked: s.day.asked, speed: s.day.speed}
		fmt.Fprintln(out, "The rest of the day's yours.")
		return true, nil
	case line == "carry on with the day" || line == "carry on" && s.day.paused() && (s.waits == nil || s.waits.task == "" && !s.waits.ok):
		if !s.day.paused() {
			fmt.Fprintln(out, "There's no plan to carry on with. “plan” shows what you could do today.")
			return true, nil
		}
		s.day.resume(s)
		return true, nil
	case line != planWord && !strings.HasPrefix(line, planWord+" "):
		return false, nil
	}
	town, scene, err := s.planScene()
	if err != nil || town == nil {
		return true, err
	}
	if strings.HasPrefix(line, "plan game ") {
		s.day.setGame(out, line, town.WorkParts(scene))
		return true, nil
	}
	if strings.HasPrefix(line, "plan effort ") {
		s.day.setEffort(out, line, town.WorkParts(scene))
		return true, nil
	}
	can := town.DayBlocks(scene)
	picked, err := simulation.ParseBlocks(strings.TrimPrefix(line, planWord))
	if err != nil {
		fmt.Fprintln(out, err.Error()+".")
		return true, nil
	}
	if len(picked) == 0 {
		fmt.Fprintf(out, "What's the day for? You can plan %s.\nType one, such as “plan %s”, or one for each part of the day, such as “plan %s, %s”. Type anything to stop, and “carry on” to go back to it.\n",
			strings.Join(can, ", "), can[0], can[0], can[len(can)-2])
		return true, nil
	}
	ends := len(town.PartEnds(scene))
	if last := picked[len(picked)-1]; last == simulation.BlockSleep {
		ends++ // The night comes after the day's parts.
	}
	if len(picked) > max(ends, 1) {
		fmt.Fprintf(out, "There's only room today for %d: morning, afternoon and evening, then sleep.\n", max(ends, 1))
		return true, nil
	}
	*s.day = dayPlan{gameBlock: s.day.gameBlock, effort: s.day.effort, blocks: picked, on: true, whole: len(picked) > 1, asked: s.day.asked, speed: s.day.speed, minuteFrom: time.Now()}
	return true, nil
}

var blockNotes = map[string]string{
	simulation.BlockWork:     "there and through your shift",
	simulation.BlockBuilding: "go after go, while there's light and something to build with",
	simulation.BlockFriends:  "go and find somebody you know; the talking is yours",
	simulation.BlockHobby:    "at home, for this part of the day",
	simulation.BlockRest:     "a book, a hobby, or a while somewhere you like",
	simulation.BlockSleep:    "home to bed until you wake",
}

// planMenu is the same to pick from: the rest of this part of the day on one
// thing, or going back to what was planned.
func (s townSession) planMenu(scene simulation.Scene) (out []menuChoice) {
	town := sessionTown(s)
	if town == nil || scene.ObserverID == "" {
		return nil
	}
	for _, block := range town.DayBlocks(scene) {
		if block == simulation.BlockWork && s.day != nil {
			out = append(out, s.shiftMenu(town, scene, town.WorkParts(scene)))
			continue
		}
		out = append(out, explained(capitalized(simulation.BlockWords(block)), planWord+" "+block, blockNotes[block]))
	}
	return append(out, menuChoice{label: "The whole day…" + noteMark + "you type a few, such as work, friends, sleep", value: planWord + " ", ask: "What for, in order"})
}

func (s townSession) planScene() (*simulation.Town, simulation.Scene, error) {
	scene, err := s.observe()
	return sessionTown(s), scene, err
}

func (d *dayPlan) resume(s townSession) {
	d.on = true
	d.so.Failed = nil // What wouldn't work then may now.
	if town := sessionTown(s); town != nil {
		d.so.Hurt = town.Entities[s.player].Hurt
	}
}

// pause hands the day back, and says how to go on.
func (d *dayPlan) pause(out io.Writer) {
	d.on = false
	fmt.Fprintf(out, "(“carry on” goes back to %s.)\n", simulation.BlockWords(d.blocks[0]))
}

// playDay takes the plan's next command. It gives a question to answer, if
// that's what stopped it.
func (s townSession) playDay(out io.Writer, last string) (townCommand, error) {
	d := s.day
	town, scene, err := s.planScene()
	if err != nil || town == nil {
		d.on = false
		return townCommand{}, err
	}
	if !d.begun {
		d.begun = true
		if s.narrator != nil {
			s.narrator.block = blockTold{quiet: overhearAgain}
		}
		d.so = simulation.BlockSoFar{GameBlock: d.gameBlock, Effort: d.effort, Hurt: town.Entities[s.player].Hurt}
		if ends := town.PartEnds(scene); len(ends) > 0 {
			if d.whole || d.blocks[0] != simulation.BlockSleep {
				d.so.Until = ends[d.part(len(ends))]
			}
		}
	}
	if s.web != nil {
		s.web.shiftTitle = ""
		if d.blocks[0] == simulation.BlockWork {
			s.web.shiftTitle = s.clock.words(d.shiftTitle(town, scene))
		}
	}
	step := town.NextInBlock(scene, d.blocks[0], d.so)
	if step.Say != "" {
		// Planned work waits one last minute for payroll. Show the
		// balance now, without treating tips or purchases as wages.
		finalWait := simulation.BlockStep{Action: simulation.ActionWait}
		if step.Over && d.blocks[0] == simulation.BlockWork && d.lately == finalWait.Key() {
			if balance := town.MoneyWords(s.player); balance != "" {
				step.Say += " " + balance
			}
		}
		s.tell(step.Say)
	}
	switch {
	case step.Over:
		d.next(out)
		return townCommand{}, nil
	case step.With != "":
		d.failed("with/" + step.With) // Once: talking to them or not is the player's.
		cmd := s.cameToTalk(out, simulation.Result{Observation: scene.Observation, TalkWith: step.With}, last)
		if cmd.question() != nil {
			d.on = false
		}
		return cmd, nil
	case step.Asks:
		d.so.Hungry = d.so.Hungry || step.Say != ""
		d.pause(out)
		return townCommand{}, nil
	}
	p := simulation.Proposal{Action: step.Action, Args: step.Args}
	if s.narrator != nil {
		d.told = &s.narrator.block
	}
	// Quiet work and lunch still run every minute and check for input.
	d.unpaced = s.piped || step.Action == simulation.ActionSleep || d.blocks[0] == simulation.BlockWork && (step.Action == simulation.ActionWork || step.Action == simulation.ActionWait)
	again := step.Key() == d.lately
	if d.times++; !again {
		d.times = 0
	}
	if d.lately = step.Key(); d.times > sameAgainMost {
		d.lately = ""
		d.pause(out) // Getting nowhere: the player had better look.
		return townCommand{}, nil
	}
	if s.narrator != nil {
		s.narrator.inBlock = true
		s.narrator.walking = again // More of the same is told as going on with it.
		defer func() { s.narrator.inBlock = false }()
	}
	r, err := s.execute(townCommand{Proposal: p, target: promptChoice{ref: step.Args.Target}, continuation: again})
	if s.waits != nil {
		*s.waits = waitLeft{} // “carry on” is the day's now, not this command's.
	}
	switch {
	case err != nil:
		return townCommand{}, err
	case !d.on:
		d.pause(out) // They've stepped in.
		return townCommand{}, nil
	case r.Status != "accepted":
		d.failed(step.Key())
		return townCommand{}, nil
	case step.Action == simulation.ActionWork && step.Args.Stream == "game":
		d.on = false
		d.playingGame = true
		s.showGameWindow(out, false)
		return townCommand{}, nil
	case step.Action == simulation.ActionSleep && !r.ContinueWalk && !d.stopped(s):
		d.next(out)
		return townCommand{}, nil
	}
	if r.TalkWith != "" && s.matters(r.TalkWith) {
		cmd := s.cameToTalk(out, r, last)
		d.on = false
		return cmd, nil
	}
	if d.playing() && d.stopped(s) {
		d.pause(out)
	}
	return townCommand{}, nil
}

// part is which part of the day this block lasts to the end of. A whole day's
// plan fills the day, so one that's over early leaves more for the rest.
func (d *dayPlan) part(left int) int {
	if !d.whole {
		return 0
	}
	n := len(d.blocks)
	if d.blocks[n-1] == simulation.BlockSleep {
		n--
	}
	return min(max(0, left-n), left-1)
}

func (d *dayPlan) failed(key string) {
	if d.so.Failed == nil {
		d.so.Failed = map[string]bool{}
	}
	d.so.Failed[key] = true
}

// next begins the next part of the day, or ends the plan.
func (d *dayPlan) next(out io.Writer) {
	work := d.blocks[0] == simulation.BlockWork
	if work {
		d.effort, d.gameBlock = simulation.ShiftEffort{}, 0
	}
	d.blocks, d.begun = d.blocks[1:], false
	if len(d.blocks) == 0 {
		d.on = false
		if work {
			return // The shift already gave its own closing line.
		}
		fmt.Fprintln(out, "That's all you'd planned. “plan” is there for the rest.")
		return
	}
	fmt.Fprintf(out, "Next, %s.\n", simulation.BlockWords(d.blocks[0]))
}

func (s townSession) matters(who string) bool {
	if s.narrator != nil {
		for _, stop := range s.narrator.previous.Interrupted {
			if stop.Who == who && stop.NeedsReply {
				return true
			}
		}
	}
	town := sessionTown(s)
	return town != nil && town.StopsBlock(s.player, []simulation.Interruption{{By: simulation.StoppedByPerson, Who: who}})
}

// stopped is whether the last turn is one for the player.
func (d *dayPlan) stopped(s townSession) bool {
	town := sessionTown(s)
	return town == nil || s.narrator != nil && town.StopsBlock(s.player, s.narrator.previous.Interrupted)
}

// look sees whether anything's been typed or pressed, and answers the page
// meanwhile, without waiting. What was typed is kept for the prompt.
func (l *lineInput) look(menu menuSource) bool {
	var line string
	var err error
	switch {
	case l.keys != nil:
		line, _, err = l.keys(menu, false, justLooking)
	case l.web != nil:
		typed := l.typed
		if !l.echoing {
			typed = nil // Lines piped in are for afterwards.
		}
		line, err = lookNow(menu, nil, typed, l.web.Input, nil)
	default:
		return false
	}
	if line != "" {
		l.putBack(line)
	}
	return !errors.Is(err, errTimedOut)
}

// justLooking is a time limit that's up already: the prompt isn't drawn.
var justLooking = func() <-chan time.Time {
	up := make(chan time.Time)
	close(up)
	return up
}()

// lookNow takes what's waiting: a line, a key, or something the page asks for.
func lookNow(menu menuSource, keys <-chan keyboard.KeyEvent, typed <-chan string, events <-chan view.TerminalInput, saved *heldPrompt) (string, error) {
	for {
		select {
		case event := <-events:
			switch {
			case event.Menu != nil:
				event.Menu <- menuItems(menu)
			case event.Serve != nil:
				event.Serve()
			default:
				return event.Command, nil
			}
		case line, ok := <-typed:
			if !ok {
				return "", io.EOF
			}
			return line, nil
		case key := <-keys:
			if key.Rune != 0 && saved != nil {
				saved.draft = append(saved.draft, key.Rune) // The first letter of what they're typing.
			}
			return "", nil
		default:
			return "", errTimedOut
		}
	}
}

// blockTold is what a part of the day has told so far.
type blockTold struct {
	lines map[string]bool
	quiet int // Minutes since something overheard was told.
	words int // What's been said since the player last had time to read it.
}

const overhearAgain = 30 // Minutes of the town's.

var dominoMove = regexp.MustCompile(` plays \d-\d\.$| passes\.$`)

// goodBits is what's worth telling while a part of the day plays (owner, 28
// December 2026: "the good bits as they happen"): what they did and felt, once
// each, and now and then something overheard. What everybody else is up to is
// there for a look.
func (n *turnNarrator) goodBits(lines []string) (kept []string) {
	n.block.quiet++
	for _, line := range lines {
		plain := ansi.ReplaceAllString(line, "")
		overheard := strings.Contains(plain, " says to ")
		switch {
		case strings.HasSuffix(plain, "carry on?"), dominoMove.MatchString(plain), n.block.lines[plain], overheard && n.block.quiet < overhearAgain:
			continue
		case overheard:
			n.block.quiet = 0
		}
		if n.block.lines == nil {
			n.block.lines = map[string]bool{}
		}
		n.block.lines[plain] = true
		if strings.ContainsAny(plain, "“‘") {
			n.block.words += len(strings.Fields(plain))
		}
		kept = append(kept, line)
	}
	return kept
}
