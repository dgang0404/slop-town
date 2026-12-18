// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// Actor inspection is read-only and separate from the player's workplace session.
func runActorInspection(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", "existing SQLite save")
	world := flags.String("world", "town", "saved world")
	timeline := flags.String("timeline", "main", "saved timeline")
	actor := flags.String("actor", "", "full actor ID")
	day := flags.Int64("day", 0, "with notebook, show it as it stood at the end of this town day; needs a checkpoint from that day or before (sloptown checkpoint, or a save played by sloptown run)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	scope := simulation.Scope{WorldID: *world, TimelineID: *timeline}
	if flags.NArg() != 0 || *path == "" || *actor == "" || !scope.Valid() {
		flags.Usage()
		return 2
	}
	if command == "profile" {
		percent, err := storage.TownRestPreference(*path, scope, *actor)
		liking, trust, likingErr := storage.TownRelationships(*path, scope, *actor)
		traits, _ := storage.TownTraits(*path, scope, *actor)
		if err != nil && len(liking) == 0 && len(trust) == 0 && len(traits) == 0 {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if likingErr != nil {
			fmt.Fprintln(stderr, likingErr)
			return 1
		}
		fmt.Fprintf(stdout, "Profile of %s (timeline %s)\n", *actor, *timeline)
		if name, role, subj, obj, _, err := storage.TownPlayerIdentity(*path, scope, *actor); err == nil {
			fmt.Fprintf(stdout, "You are %s, a %s. Pronouns: %s/%s.\n", name, role, subj, obj)
		}
		if identity, attraction, err := storage.TownCastIdentity(*path, scope, *actor); err == nil {
			fmt.Fprintf(stdout, "Identity: %s. Attracted to %s.\n", identity, attraction)
		}
		if err == nil {
			fmt.Fprintf(stdout, "%d%% chance of resting in place when both spots are available.\n", percent)
		}
		if strength, err := storage.TownStrength(*path, scope, *actor); err == nil && strength > 0 {
			fmt.Fprintf(stdout, "Strength: %d of 10.\n", strength)
		}
		if intellect, err := storage.TownIntellect(*path, scope, *actor); err == nil && intellect > 0 {
			fmt.Fprintf(stdout, "Intellect: %d of 10.\n", intellect)
		}
		if charm, err := storage.TownCharm(*path, scope, *actor); err == nil && charm > 0 {
			fmt.Fprintf(stdout, "Charm: %d of 10.\n", charm)
		}
		if coordination, err := storage.TownCoordination(*path, scope, *actor); err == nil && coordination > 0 {
			fmt.Fprintf(stdout, "Coordination: %d of 10.\n", coordination)
		}
		if perception, err := storage.TownPerception(*path, scope, *actor); err == nil && perception > 0 {
			fmt.Fprintf(stdout, "Perception: %d of 10.\n", perception)
		}
		if hands, err := storage.TownCardHands(*path, scope, *actor); err == nil && hands != "" {
			fmt.Fprintln(stdout, hands)
		}
		if fighting, master, err := storage.TownFighting(*path, scope, *actor); err == nil && fighting > 0 {
			fmt.Fprintf(stdout, "Fighting: %d of 10.\n", fighting)
			if master {
				fmt.Fprintln(stdout, "The town's martial-arts master.")
			}
		}
		if len(traits) > 0 {
			var parts []string
			for _, trait := range traits {
				parts = append(parts, fmt.Sprintf("%s %d", trait.Name, trait.Level))
			}
			fmt.Fprintf(stdout, "Personality: %s (out of 10).\n", strings.Join(parts, ", "))
		}
		if profile := storage.TownShadows(*path, scope, *actor); len(profile) > 0 {
			var parts []string
			for _, t := range profile {
				parts = append(parts, fmt.Sprintf("%s %d", t.Name, t.Level))
			}
			fmt.Fprintln(stdout, "Shadow sides:", strings.Join(parts, ", "))
		}
		if values, err := storage.TownValues(*path, scope, *actor); err == nil && len(values) > 0 {
			fmt.Fprintf(stdout, "Values: %s (from -3 to +3).\n", strings.Join(values, ", "))
		}
		if goal, err := storage.TownGoal(*path, scope, *actor); err == nil && goal != "" {
			fmt.Fprintf(stdout, "Life goal: %s.\n", goal)
		}
		if loss, err := storage.TownLossProfile(*path, scope, *actor); err == nil && loss != "" {
			fmt.Fprintln(stdout, loss)
		}
		if low, good, swing, err := storage.TownMoodPace(*path, scope, *actor); err == nil && swing > 0 {
			fmt.Fprintf(stdout, "Mood pace: low spirits fade a step every %d turns, good spirits every %d; each feeling moves the mood %d step(s).\n", low, good, swing)
		}
		if low, good, err := storage.TownMoodLines(*path, scope, *actor); err == nil && low > 0 && good > 0 {
			fmt.Fprintf(stdout, "Spirits: low from -%d, good from +%d.\n", low, good)
		}
		if pace, goal, err := storage.TownPleasure(*path, scope, *actor); err == nil && pace > 0 {
			fmt.Fprintf(stdout, "Pleasure: fades a step every %d turns; a goal brings %d step(s). Prickly people sometimes shrug off thanks.\n", pace, goal)
		}
		if ways, err := storage.TownFaceWays(*path, scope, *actor); err == nil && len(ways) > 0 {
			fmt.Fprintf(stdout, "Expression styles: %s\n", strings.Join(ways, "; "))
		}
		if way, err := storage.TownFearWay(*path, scope, *actor); err == nil && len(way) > 0 {
			fmt.Fprintf(stdout, "Fear response: %s.\n", strings.Join(way, "; "))
		}
		if way, shows, err := storage.TownGriefWay(*path, scope, *actor); err == nil && way != "" {
			show := "it shows on their face"
			if !shows {
				show = "it doesn't show on their face"
			}
			fmt.Fprintf(stdout, "Way of grieving: %s; %s.\n", way, show)
		}
		if memories, err := storage.TownMemories(*path, scope, *actor); err == nil && len(memories) > 0 {
			fmt.Fprintf(stdout, "Kept memories: %s (strength out of 10).\n", strings.Join(memories, "; "))
		}
		if kindred, atOdds, err := storage.TownKin(*path, scope, *actor); err == nil {
			if len(kindred) > 0 {
				fmt.Fprintf(stdout, "Kindred spirits: %s.\n", strings.Join(kindred, ", "))
			}
			if len(atOdds) > 0 {
				fmt.Fprintf(stdout, "At odds with: %s.\n", strings.Join(atOdds, ", "))
			}
		}
		if level, strain, err := storage.TownEmotionalStrain(*path, scope, *actor); err == nil && level > 0 {
			fmt.Fprintf(stdout, "Emotional endurance: %d of 10, with %d spent.\n", level, strain)
			if mood, err := storage.TownMood(*path, scope, *actor); err == nil {
				fmt.Fprintf(stdout, "Mood: %+d (from -3 to +3).\n", mood)
			}
		}
		writeLevels(stdout, "Affection", liking)
		writeLevels(stdout, "Trust", trust)
		return 0
	}
	entries, err := storage.TownNotebook(*path, scope, *actor)
	if *day > 0 {
		entries, err = storage.TownNotebookOnDay(*path, scope, *actor, *day)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Notebook of %s (timeline %s)\n", *actor, *timeline)
	if *day > 0 {
		fmt.Fprintf(stdout, "As it stood at the end of day %d.\n", *day)
	}
	if len(entries) == 0 {
		fmt.Fprintln(stdout, "No notebook entries.")
	}
	for _, e := range entries {
		if e.Condition != "" {
			if e.Asked {
				fmt.Fprintf(stdout, "Tick %d, event %d — you checked in on %s. Their answer was %s.\n", e.Tick, e.SourceSequence, e.Subject, e.Condition)
			} else {
				fmt.Fprintf(stdout, "Tick %d, event %d — %s checked in on you. Your answer was %s.\n", e.Tick, e.SourceSequence, e.Subject, e.Condition)
			}
			continue
		}
		if e.Action == simulation.ActionSpeak {
			fmt.Fprintf(stdout, "Tick %d, event %d — %s told you about event %d.\n", e.Tick, e.SourceSequence, e.Subject, e.Reported)
			continue
		}
		if e.Action == simulation.ActionListen {
			fmt.Fprintf(stdout, "Tick %d, event %d — heard %s.\n", e.Tick, e.SourceSequence, e.Sound.SoundPhrase())
			continue
		}
		saw := "sit down"
		if e.Action == simulation.SightHandMovement {
			where := ""
			if e.Container != "" {
				where = " near " + e.Container
			}
			fmt.Fprintf(stdout, "Tick %d, event %d — saw a hand move%s.\n", e.Tick, e.SourceSequence, where)
			continue
		}
		if e.Action == simulation.SightFall {
			fmt.Fprintf(stdout, "Tick %d, event %d — saw %s fall.\n", e.Tick, e.SourceSequence, e.Subject)
			continue
		}
		if e.Action == simulation.ActionIntroduce {
			fmt.Fprintf(stdout, "Tick %d, event %d — %s introduced themselves to you.\n", e.Tick, e.SourceSequence, e.Subject)
			continue
		}
		if e.Action != simulation.ActionRest {
			saw = string(e.Action) + " " + e.Target
		}
		if e.Action == simulation.ActionPut {
			saw += " in " + e.Container
		}
		if e.Action == simulation.ActionHide {
			saw = "hide behind " + e.Target
		}
		if e.Action == simulation.ActionHarvest {
			saw = "harvest a sprig from " + e.Target
		}
		if e.Action == simulation.ActionKnock {
			saw = "knock on " + e.Target
		}
		fmt.Fprintf(stdout, "Tick %d, event %d — saw %s %s.\n", e.Tick, e.SourceSequence, e.Subject, saw)
	}
	return 0
}

// writeLevels lists how much the inspected actor likes or trusts each other actor.
func writeLevels(w io.Writer, label string, levels map[string]int) {
	for _, other := range slices.Sorted(maps.Keys(levels)) {
		fmt.Fprintf(w, "%s for %s: %d of 10.\n", label, other, levels[other])
	}
}
