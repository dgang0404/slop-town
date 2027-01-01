// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A situation is one sort of fight for the report.
type situation struct {
	name  string
	magic bool
	apart int // Squares.
	sides [2][]simulation.TrialFighter
}

// middling is an ordinary fighter, with whatever's changed about them.
func middling(change func(*simulation.TrialFighter)) simulation.TrialFighter {
	f := simulation.TrialFighter{Strength: 5, Coordination: 5, Perception: 5, Intellect: 5, Fighting: 4, Magic: 4, Warm: 5}
	if change != nil {
		change(&f)
	}
	return f
}

func situations() []situation {
	type side = []simulation.TrialFighter
	mid := middling(nil)
	kind := func(k string) simulation.TrialFighter {
		return middling(func(f *simulation.TrialFighter) { f.Kind = k })
	}
	strong := middling(func(f *simulation.TrialFighter) { f.Strength, f.Coordination, f.Fighting = 8, 3, 5 })
	quick := middling(func(f *simulation.TrialFighter) { f.Strength, f.Coordination, f.Perception = 3, 8, 7 })
	clever := middling(func(f *simulation.TrialFighter) { f.Intellect, f.Magic, f.Fighting, f.Strength = 8, 7, 1, 3 })
	fists := middling(func(f *simulation.TrialFighter) { f.Intellect, f.Magic, f.Fighting, f.Strength = 3, 1, 7, 8 })
	practised := middling(func(f *simulation.TrialFighter) { f.Fighting, f.Magic = 8, 8 })
	two := [2]side{{mid}, {mid}}
	return []situation{
		{"Even, face to face", false, 1, two},
		{"Strong against quick", false, 1, [2]side{{strong}, {quick}}},
		{"Practised against ordinary", false, 1, [2]side{{practised}, {mid}}},
		{"One against two", false, 1, [2]side{{mid}, {mid, mid}}},
		{"Practised against two ordinary", false, 1, [2]side{{practised}, {mid, mid}}},
		{"Three a side", false, 3, [2]side{{mid, mid, mid}, {mid, mid, mid}}},
		{"Even, across the street, whatever magic they have", true, 6, two},
		{"Same magic", true, 6, [2]side{{kind("fire")}, {kind("fire")}}},
		{"Water against fire (it beats it)", true, 6, [2]side{{kind("water")}, {kind("fire")}}},
		{"Fire against gas (it beats it)", true, 6, [2]side{{kind("fire")}, {kind("gas")}}},
		{"Gas against electric (it beats it)", true, 6, [2]side{{kind("gas")}, {kind("electric")}}},
		{"Electric against ice (it beats it)", true, 6, [2]side{{kind("electric")}, {kind("ice")}}},
		{"Ice against water (it beats it)", true, 6, [2]side{{kind("ice")}, {kind("water")}}},
		{"Slop against fire", true, 6, [2]side{{kind("slop")}, {kind("fire")}}},
		{"Clever caster against fists, far off", true, 8, [2]side{{clever}, {fists}}},
		{"Clever caster against fists, up close", true, 1, [2]side{{clever}, {fists}}},
		{"One against two, with magic", true, 4, [2]side{{mid}, {mid, mid}}},
		{"Three a side, with magic", true, 5, [2]side{{mid, mid, mid}, {mid, mid, mid}}},
	}
}

// runFights stages each sort of fight many times over and says what everybody did
// in them (owner, 28 December 2026): how long they go on, how close they are, and
// how much is used of what there is to do.
func runFights(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown fights", flag.ContinueOnError)
	flags.SetOutput(stderr)
	times := flags.Int("n", 200, "how many times to stage each fight")
	seed := flags.Int64("seed", 42, "town seed")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *times < 2 {
		flags.Usage()
		return 2
	}
	towns := map[bool]*simulation.Town{}
	for _, magic := range []bool{false, true} {
		setup := measureSetup(30)
		themes := []string{simulation.ThemeBrawl}
		if magic {
			themes = append(themes, simulation.ThemeMagic)
		}
		content, err := simulation.ComposeContent([]simulation.Pack{{Ref: simulation.PackRef{ID: "fights", Version: 1}, Themes: themes}})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		setup.Content = content
		c, err := setup.NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, *seed)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		towns[magic] = c.Town()
	}
	fmt.Fprintf(stdout, "Each fight staged %d times by the game's own rules, seed %d. Everyone moves as a townsperson would.\nRounds are the middle fight's, with the shortest and longest tenth. “Won” is the first side named.\nThe rest are for one fight, on average.\n", *times, *seed)
	for _, s := range situations() {
		if err := reportFight(stdout, towns[s.magic], s, *times); err != nil {
			fmt.Fprintln(stderr, s.name+":", err)
			return 1
		}
	}
	return 0
}

func reportFight(out io.Writer, town *simulation.Town, s situation, times int) error {
	var rounds []int
	powers := map[string]int{}
	moves, blows, harm := map[string]int{}, map[string]int{}, map[string]int{}
	won, draws, first, left, leads, turns, different, shielded, refused := 0, 0, 0, 0, 0, 0, 0, 0, 0
	for n := range times {
		f, err := town.TryFight(n, s.sides, s.apart)
		if err != nil {
			return err
		}
		rounds = append(rounds, f.Rounds)
		switch f.Winner {
		case 0:
			won++
		case -1:
			draws++
		}
		if f.Winner == f.First {
			first++
		}
		left, leads, turns, different, shielded, refused = left+f.Left, leads+f.Leads, turns+f.Turns(), different+f.Different(), shielded+f.Shielded, refused+f.Refused
		for _, of := range []struct{ to, from map[string]int }{{powers, f.Powers}, {moves, f.Moves}, {blows, f.Blows}, {harm, f.Harm}} {
			for k, v := range of.from {
				of.to[k] += v
			}
		}
	}
	slices.Sort(rounds)
	each := func(n int) string { return fmt.Sprintf("%.1f", float64(n)/float64(times)) }
	share := func(n, of int) int { return n * 100 / max(1, of) }
	fmt.Fprintf(out, "\n%s\n", s.name)
	fmt.Fprintf(out, "  Won %d in 100, drawn %d. Whoever went first won %d in 100.\n", share(won, times), share(draws, times), share(first, times))
	fmt.Fprintf(out, "  %d rounds (%d to %d). The lead changed %s times. The winner had %d in 100 of their health left.\n", rounds[times/2], rounds[times/10], rounds[times*9/10], each(leads), left/max(1, times-draws))
	var did, never []string
	for _, m := range simulation.TrialMoves {
		if moves[m] > 0 {
			did = append(did, m+" "+each(moves[m]))
		} else if m != simulation.TrialNothing && m != simulation.TrialWalked && (s.magic || m != simulation.TrialSpell && m != simulation.TrialChange && m != simulation.TrialPower) {
			never = append(never, m)
		}
	}
	fmt.Fprintf(out, "  Turns %s: %s.\n", each(turns), strings.Join(did, ", "))
	if s.magic {
		fmt.Fprintf(out, "  Across %d fights: teleports %d, flights %d, bursts of speed %d.\n", times, powers["electric"], powers["gas"], powers["fire"])
	}
	landed := blows["miss"] + blows["glance"] + blows["clean"] + blows["double"]
	fmt.Fprintf(out, "  Of 100 blows and spells: %d missed, %d glanced, %d landed, %d did double.\n", share(blows["miss"], landed), share(blows["glance"], landed), share(blows["clean"], landed), share(blows["double"], landed))
	line := "  Harm: " + each(harm[simulation.TrialBlow]) + " by blows"
	if s.magic {
		line += ", " + each(harm[simulation.TrialSpell]) + " by spells, " + each(shielded) + " kept off by shields"
	}
	fmt.Fprintf(out, "%s. Different things done in a fight: %s.\n", line, each(different))
	if len(never) > 0 {
		fmt.Fprintf(out, "  Never: %s.\n", strings.Join(never, ", "))
	}
	if refused > 0 {
		fmt.Fprintf(out, "  Turns wasted on something the rules turned down: %s.\n", each(refused))
	}
	return nil
}
