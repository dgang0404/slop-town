// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// A walk from the page is several turns and one command: its line is printed
// once, and again only for a new command (owner's playtest, 19 December 2026).
func TestAWalkFromThePageIsToldOnce(t *testing.T) {
	var out bytes.Buffer
	var told []bool
	count := new(int64)
	walking := true
	src := mapSource{out: &out, turns: count, read: &mapRead{}, act: func(cmd townCommand) (simulation.Result, error) {
		*count++
		told = append(told, cmd.continuation)
		return simulation.Result{Status: "accepted", ContinueWalk: walking}, nil
	}, town: func() *simulation.Town { return &simulation.Town{} }}
	walk := simulation.Proposal{Action: simulation.ActionApproach, Args: simulation.ActionArgs{Target: "planter"}}
	src.Submit(walk, "walk to planter")
	if _, err := src.live(); err != nil { // The page reads the town between steps.
		t.Fatal(err)
	}
	walking = false
	src.Submit(walk, "walk to planter")
	src.Submit(walk, "walk to planter")
	if got := strings.Count(out.String(), "> walk to planter"); got != 2 || !slices.Equal(told, []bool{false, true, false}) {
		t.Fatal(got, told)
	}
}

func TestMapWalkCommands(t *testing.T) {
	for _, tc := range []struct {
		line   string
		kind   simulation.ActionKind
		target string
	}{
		{"walk to the music stand", simulation.ActionApproach, "music stand"},
		{"walk to the door", simulation.ActionApproach, "door"},
		{"walk to 3", simulation.ActionApproach, "3"},
		{"go to the music-room", simulation.ActionGoInto, "town/music-room"},
		{"walk into the music-room", simulation.ActionGoInto, "town/music-room"},
		{"walk to work", simulation.ActionGoInto, "town/work"},
	} {
		kind, args, err := parsePlayAction(tc.line, tc.line)
		if err != nil || kind != tc.kind || args.Target != tc.target {
			t.Errorf("%q gave %v %q (%v)", tc.line, kind, args.Target, err)
		}
	}
}
