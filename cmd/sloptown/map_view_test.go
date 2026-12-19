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
