// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// The new-game screen (docs/plans/inner-life.md, step 10). Before a new town
// the player sized begins, the terminal shows what the seed made, as the
// simulation tells it. Typing regenerate draws another town from the next
// seed; any other command begins this one and is played as the first turn.
// From hard up there is no regenerating: the first town is the one you get.

const (
	regenerateWord = "regenerate"
	beginWord      = "begin"
)

// newGame reports whether starting now makes a new town rather than loading one.
func newGame(path string) bool {
	if path == "" {
		return true
	}
	_, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// chooseTown shows the preview and lets the player draw another town until
// they begin. It returns the seed to make the town with, and the first command
// when one was typed to begin.
func chooseTown(setup *simulation.TownSetup, scope simulation.Scope, seed int64, in *lineInput, out io.Writer, echo bool, took *time.Duration) (int64, string, error) {
	regenerate := !simulation.NoTakeBacks(setup.Difficulty)
	for {
		started := time.Now()
		c, err := setup.NewCoordinator(scope, seed)
		if err != nil {
			return seed, "", err
		}
		*took = time.Since(started)
		fmt.Fprintf(out, "A look at your town (seed %d)\n", seed)
		lines, note := c.Preview(), ""
		lines = append([]string{packSummary(c.Town())}, lines...)
		if !echo { // make_time.go
			lines = append([]string{"It took " + madeInWords(*took) + " to make."}, lines...)
		}
		for _, line := range lines {
			fmt.Fprintln(out, "  "+line)
		}
		if c.Town().Guide != "" {
			fmt.Fprintln(out, c.Town().MentorReminder())
			lines = append(lines, c.Town().MentorReminder())
		}
		setup.StartingJob = 0
		jobs := c.Town().StartingJobs()
		jobNotes := jobExplanations(c.Town(), jobs) // What each job's work is and how it plays.
		list := func() {
			fmt.Fprintln(out, "Choose a job with job NUMBER, type job none to apply later, or job seed to keep the town’s pick. Type shift in town to check your hours, and go to work to set off.")
			for i, label := range jobs {
				fmt.Fprintf(out, "  %d. %s\n", i+1, label)
			}
			if !regenerate {
				fmt.Fprintln(out, "There's no drawing another town at this difficulty: this is the one you get.")
			} else {
				fmt.Fprintln(out, "Type regenerate to draw another town, or any command to begin in this one.")
			}
			fmt.Fprintln(out)
		}
		if in.form == nil || in.typing { // The form lists the jobs itself.
			list()
		}
		menu := func() ([]menuChoice, *simulation.Scene, error) {
			return previewMenu(jobs, jobNotes, regenerate), nil, nil
		}
		for again := true; again; {
			again = false
			line, err := in.ask(func() *view.StartForm {
				return previewForm(seed, lines, jobs, jobNotes, setup.StartingJob, regenerate, note)
			}, menu, setup.Difficulty)
			if errors.Is(err, errTyping) {
				list()
				again = true
				continue
			}
			if errors.Is(err, errTimedOut) || errors.Is(err, io.EOF) {
				return seed, "", nil // The town's own pick of job, and play reads what comes next.
			}
			if err != nil {
				return seed, "", err
			}
			said := strings.ToLower(strings.TrimSpace(line))
			note = ""
			if arg, ok := strings.CutPrefix(said, pickJob); ok { // Ticked, and still looking.
				again = true
				if n, ok := startingJob(arg, jobs); ok {
					setup.StartingJob = n
					if n > 0 && jobNotes[n-1] != "" && !in.quiet() && in.form == nil {
						fmt.Fprintln(out, jobNotes[n-1]) // In the terminal; the page shows it under the jobs.
					}
				} else if note = "Choose a job from the list."; !in.quiet() {
					fmt.Fprintln(out, note)
				}
				continue
			}
			if echo || in.web != nil {
				if strings.HasPrefix(said, "job ") || said == beginWord || regenerate && said == regenerateWord {
					fmt.Fprintln(out, "> "+strings.TrimSpace(line)) // As the player typed it.
				}
			}
			if said == changeWord {
				if echo || in.web != nil {
					fmt.Fprintln(out, "> "+changeWord)
				}
				return seed, "", errChange
			}
			if said == beginWord {
				return seed, "", nil
			}
			if arg, ok := strings.CutPrefix(said, "job "); ok {
				n, ok := startingJob(arg, jobs)
				if !ok {
					note = "Choose a job from the list."
					fmt.Fprintln(out, note)
					again = true
					continue
				}
				setup.StartingJob = n
				return seed, "", nil
			}
			if !regenerate || said != regenerateWord {
				return seed, line, nil
			}
		}
		seed = simulation.NextSeed(seed)
	}
}

// previewMenu is the new-game screen's choices for Up and Down and the page.
func previewMenu(jobs, notes []string, regenerate bool) []menuChoice {
	choices := []menuChoice{{label: "Begin in this town", value: beginWord}}
	if len(jobs) > 0 {
		work := []menuChoice{{label: "The job the town picks", value: "job seed"}, {label: "No job yet: apply later", value: "job none"}}
		for i, label := range jobs {
			choice := menuChoice{label: label, value: "job " + strconv.Itoa(i+1)}
			if i < len(notes) && notes[i] != "" {
				choice = explained(label, choice.value, notes[i]) // What the work is, and how a shift plays.
			}
			work = append(work, choice)
		}
		choices = append(choices, menuChoice{label: "Choose a job and begin…", items: work})
	}
	if regenerate {
		choices = append(choices, menuChoice{label: "Draw another town", value: regenerateWord})
	}
	choices = append(choices, menuChoice{label: "Change the choices", value: changeWord})
	return append(choices, menuChoice{label: "Leave the game", value: "quit"})
}
