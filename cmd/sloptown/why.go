// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// runWhy is a developer tool (roadmap step 3): the chain of causes behind
// one saved event (causes.go). It reads a save and changes nothing.
func runWhy(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown why", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "town", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	sequence := flags.Uint64("event", 0, "the event's number in the save, as the notebook and journal give it")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || *sequence == 0 || !scope.Valid() {
		flags.Usage()
		return 2
	}
	town, err := storage.ReadTown(*path, scope)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	history, err := storage.TownEvents(*path, scope, 0)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	causes, err := town.CausesOf(history, *sequence)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	w := why{town}
	fmt.Fprintf(stdout, "Event %d, %s: %s.\n", *sequence, w.when(causes.Event.Tick), w.event(causes.Event))
	if why := causes.Event.Payload.Shadow; why != nil {
		for i, r := range []simulation.ShadowReading{why.Speaker, why.Listener} {
			if !r.Shows {
				continue
			}
			id := causes.Event.ActorID
			if i != 0 {
				id = causes.Event.Payload.Target
			}
			fmt.Fprintf(stdout, "  %s · %s %d, %s. Chance %d in %d, rolled %d.\n", w.name(id), r.Name, r.Strength, r.Cause, r.Chance, r.OutOf, r.Roll)
		}
	}
	if len(causes.Turn) > 0 {
		fmt.Fprintln(stdout, "It came of, in its turn:")
		for _, e := range causes.Turn {
			fmt.Fprintf(stdout, "  event %d: %s.\n", e.Sequence, w.event(e))
		}
	}
	target := causes.Event.Payload.Target
	if target == "" {
		return 0
	}
	if len(causes.Knew) == 0 {
		fmt.Fprintf(stdout, "%s's notebook held nothing about %s before it.\n", w.name(causes.Event.ActorID), w.name(target))
		return 0
	}
	fmt.Fprintf(stdout, "What %s knew of %s before it:\n", w.name(causes.Event.ActorID), w.name(target))
	for _, k := range causes.Knew {
		feeling := ""
		if k.Entry.Feeling != "" {
			feeling = fmt.Sprintf(" (felt %s, %d of 10)", k.Entry.Feeling, k.Entry.Strength)
		}
		fmt.Fprintf(stdout, "  %s, event %d: %s%s.\n", w.when(k.Entry.Tick), k.Entry.SourceSequence, w.entry(k.Entry), feeling)
		if len(k.Via) == 0 {
			continue
		}
		names := make([]string, len(k.Via))
		for i, id := range k.Via {
			names[i] = w.name(id)
		}
		fmt.Fprintf(stdout, "    passed on by %s; %s saw or heard it at %s, event %d: %s.\n",
			strings.Join(names, ", then "), w.name(k.Witness), w.when(k.Fact.Tick), k.Fact.SourceSequence, w.entry(k.Fact))
	}
	return 0
}

// why words a save's records for the why command.
type why struct{ town *simulation.Town }

func (w why) name(id string) string {
	if e, ok := w.town.Entities[id]; ok && e.Name != "" {
		return e.Name + " (" + id + ")"
	}
	return id
}

func (w why) when(tick int64) string {
	if day := w.town.ClockDay(tick); day > 0 {
		return fmt.Sprintf("day %d at %s", day, clockText(w.town.ClockMinute(tick)))
	}
	return fmt.Sprintf("tick %d", tick)
}

func (w why) event(e simulation.Event) string {
	text := w.name(e.ActorID) + ": " + e.Kind
	if e.Payload.Target != "" {
		text += ", " + w.name(e.Payload.Target)
	}
	return text
}

func (w why) entry(e simulation.NotebookEntry) string {
	text := w.name(e.Subject) + " " + string(e.Action)
	if e.Target != "" {
		text += " " + w.name(e.Target)
	}
	return text
}
