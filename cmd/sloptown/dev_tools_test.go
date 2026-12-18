// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// The first developer tools work from the command line (roadmap step 3): a
// day played with nobody at the keys, the chain of causes behind one of its
// talks, and a notebook as it stood at the end of that day.
func TestTheFirstDeveloperTools(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "run.sqlite")
	sloptown := func(args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, errs.String())
		}
		return out.String()
	}
	played := sloptown("run", "-days", "1", "-town", "village", "-db", path)
	if !strings.Contains(played, "Day 1 (to day 2, 5:00):") || !strings.Contains(played, "actor_waited 1440") {
		t.Fatal(played)
	}

	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	events, err := storage.TownEvents(path, scope, 0)
	if err != nil {
		t.Fatal(err)
	}
	var talk simulation.Event
	for _, e := range events {
		if e.Kind == "actors_conversed" && e.Payload.Target != "" {
			talk = e
		}
	}
	if talk.Sequence == 0 {
		t.Fatal("nobody talked all day")
	}
	why := sloptown("why", "-db", path, "-event", strings.TrimPrefix(talk.ID, "town/main/"))
	if !strings.Contains(why, "It came of, in its turn:") || !strings.Contains(why, talk.Payload.Target) {
		t.Fatal(why)
	}

	then := sloptown("notebook", "-db", path, "-actor", talk.ActorID, "-day", "1")
	now := sloptown("notebook", "-db", path, "-actor", talk.ActorID)
	if !strings.Contains(then, "As it stood at the end of day 1.") || strings.Count(then, "\n") > strings.Count(now, "\n")+1 {
		t.Fatal(then, now)
	}
}
