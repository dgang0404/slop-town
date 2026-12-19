// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The new-game screen (docs/plans/inner-life.md, step 10). Before a new town
// the player sized begins, the terminal shows what the seed made, as the
// simulation tells it. Typing regenerate draws another town from the next
// seed; any other command begins this one and is played as the first turn.
// From hard up there is no regenerating: the first town is the one you get.

const regenerateWord = "regenerate"

// newGame reports whether starting now makes a new town rather than loading one.
func newGame(path string) bool {
	if path == "" {
		return true
	}
	_, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// chooseTown shows the preview and lets the player draw another town until
// they begin. It returns the seed to make the town with, and what's left of
// the input, with the first command returned separately.
func chooseTown(setup *simulation.TownSetup, scope simulation.Scope, seed int64, in io.Reader, out io.Writer, echo bool) (int64, io.Reader, string, error) {
	r := bufio.NewReader(in)
	regenerate := !simulation.NoTakeBacks(setup.Difficulty)
	for {
		c, err := setup.NewCoordinator(scope, seed)
		if err != nil {
			return seed, in, "", err
		}
		fmt.Fprintf(out, "A look at your town (seed %d)\n", seed)
		for _, line := range c.Preview() {
			fmt.Fprintln(out, "  "+line)
		}
		if c.Town().Guide != "" {
			fmt.Fprintln(out, c.Town().MentorReminder())
		}
		jobs := c.Town().StartingJobs()
		fmt.Fprintln(out, "Choose a job with job NUMBER, type job none to apply later, or job seed to keep the town’s pick. Type shift in town to check your hours, and go to work to set off.")
		for i, label := range jobs {
			fmt.Fprintf(out, "  %d. %s\n", i+1, label)
		}
		if !regenerate {
			fmt.Fprintln(out, "There's no drawing another town at this difficulty: this is the one you get.")
			fmt.Fprintln(out)
		} else {
			fmt.Fprintln(out, "Type regenerate to draw another town, or any command to begin in this one.")
			fmt.Fprintln(out)
		}
		line, err, pending := previewLine(r, responseLimit(setup.Difficulty))
		if pending != nil {
			// Leave the incoming command for play. The normal response
			// timer can now advance the town while we wait for it.
			return seed, pending, "", nil
		}
		if arg, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(line)), "job "); ok {
			switch arg {
			case "none":
				setup.StartingJob = -1
			case "seed":
				setup.StartingJob = 0
			default:
				n, parseErr := strconv.Atoi(arg)
				if parseErr != nil || n < 1 || n > len(jobs) {
					fmt.Fprintln(out, "Choose a job from the list.")
					continue
				}
				setup.StartingJob = n
			}
			if r.Buffered() == 0 {
				return seed, in, "", nil
			}
			return seed, r, "", nil
		}
		if !regenerate || strings.TrimSpace(line) != regenerateWord || err != nil && line == "" {
			// A terminal in canonical mode reads a line at a time. Give play
			// the original file so its keyboard editor can take over.
			if r.Buffered() == 0 {
				return seed, in, line, nil
			}
			return seed, r, line, nil
		}
		if echo {
			fmt.Fprintln(out, "> "+strings.TrimSpace(line)) // As the player typed it.
		}
		seed = simulation.NextSeed(seed)
	}
}

// A timed preview gets one prompt to choose a job. If it expires, keep
// the seed's choice. Only one reader ever owns the input at a time.
func previewLine(r *bufio.Reader, limit time.Duration) (string, error, io.Reader) {
	if limit <= 0 {
		line, err := r.ReadString('\n')
		return line, err, nil
	}
	type result struct {
		line string
		err  error
	}
	read := make(chan result, 1)
	go func() { line, err := r.ReadString('\n'); read <- result{line, err} }()
	select {
	case p := <-read:
		return p.line, p.err, nil
	case <-time.After(limit):
		return "", nil, &pendingPreview{next: func() io.Reader {
			p := <-read
			return io.MultiReader(strings.NewReader(p.line), r)
		}}
	}
}

type pendingPreview struct {
	next func() io.Reader
	in   io.Reader
}

func (p *pendingPreview) Read(buf []byte) (int, error) {
	if p.in == nil {
		p.in = p.next()
		p.next = nil
	}
	return p.in.Read(buf)
}
