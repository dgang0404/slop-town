// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// With the brawler's pack, a fight's commands are there to type, each with
// its note, and the fight reads on either side of the blow.
func TestABrawlFromTheTerminal(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	save := filepath.Join(t.TempDir(), "brawl.sqlite")
	out := playSave(t, save, "yes\ngo out\nwait 240\ngo into the general store\nattack Bettina\nactions all\ndefend\nheavy attack Bettina\n",
		"-seed", "42", "-town", "village", "-difficulty", "medium", "-mod", "../../adult/brawler")
	for _, want := range []string{"18 or over", " of 20.", "heavy attack Bettina Cohen // harder to land", "defend // guard yourself"} {
		if !strings.Contains(out, want) {
			t.Fatalf("no %q in %s", want, out[max(0, len(out)-6000):])
		}
	}
	if strings.Contains(out, "don’t understand") {
		t.Fatal(out[max(0, len(out)-6000):])
	}
}

// With the magical mod as well, every magic command is understood, and says
// what it did or why not.
func TestAMagicBrawlFromTheTerminal(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	save := filepath.Join(t.TempDir(), "magic.sqlite")
	out := playSave(t, save, "yes\ngo out\nswitch to water\npower\nwait 3\nswitch gas\nwait 3\nfly\nland\nwait 3\nswitch to electric\nwait 6\nteleport to the street phone\ndefend\ncast fire at the street phone\n",
		"-seed", "42", "-town", "village", "-difficulty", "medium", "-mod", "../../adult/brawler", "-mod", "../../content/magic")
	for _, want := range []string{"You’re water. Health 10 of 10. Water, shield", "has no power to use", "hang in the air", "your heels find the ground", "standing somewhere else", "Nobody’s at you", "Cast at a person"} {
		if !strings.Contains(out, want) {
			t.Fatalf("no %q in %s", want, out[max(0, len(out)-6000):])
		}
	}
	if strings.Contains(out, "don’t understand") {
		t.Fatal(out[max(0, len(out)-6000):])
	}
}

func TestFightChoicesKeepBystandersOut(t *testing.T) {
	var scene simulation.Scene
	scene.ObserverID = "me"
	scene.Targets = []simulation.ObservedTarget{{Ref: "a", Name: "Ana"}, {Ref: "b", Name: "Bea"}}
	town := &simulation.Town{Fights: []simulation.Fight{{Attacker: "me", Victim: "a"}}}
	options := []simulation.ActionOption{
		{Action: simulation.ActionAttack, Args: simulation.ActionArgs{Target: "Bea"}},
		{Action: simulation.ActionShout}, {Action: simulation.ActionGoOut},
		{Action: simulation.ActionAttack, Args: simulation.ActionArgs{Target: "Ana"}},
	}
	menu := fightMenu(scene, town, options)
	if len(menu) != 3 || menu[0].value != "attack Ana" || menu[1].value != "shout for help" || menu[2].value != "go out" {
		t.Fatal(menu)
	}
	town.Fights = nil
	if len(fightMenu(scene, town, options)) != 0 {
		t.Fatal("fight with nobody")
	}
}

func TestBrawlerBeforeTrouble(t *testing.T) {
	var scene simulation.Scene
	scene.ObserverID = "me"
	scene.Targets = []simulation.ObservedTarget{{Ref: "r", Name: "River"}}
	town := &simulation.Town{Content: &simulation.TownContent{Themes: []string{simulation.ThemeBrawl, simulation.ThemeMagic}}, Entities: map[string]simulation.SpatialEntity{"me": {Fighter: &simulation.Fighter{Health: 10, Kind: "fire"}}}}
	options := []simulation.ActionOption{
		{Action: simulation.ActionPower},
		{Action: simulation.ActionSwitch, Args: simulation.ActionArgs{Body: "gas"}},
		{Action: simulation.ActionAttack, Args: simulation.ActionArgs{Target: "River"}},
		{Action: simulation.ActionCast, Args: simulation.ActionArgs{Target: "River"}},
	}
	m := combatMenu(scene, town, options)
	powers := magicMenu(scene, town, options)
	if len(powers.items) != 2 || powers.items[0].value != "power" || !powers.items[1].items[0].stay {
		t.Fatal(powers)
	}
	if len(m.items) != 1 || len(m.items[0].items) != 2 {
		t.Fatal(m)
	}
	for _, c := range m.items[0].items {
		if c.sure == "" || c.items[0].value != menuBack || !strings.Contains(c.sure+c.items[1].label, "reputation") {
			t.Fatal(c)
		}
	}
}

func TestCombatWithoutPacks(t *testing.T) {
	var scene simulation.Scene
	scene.ObserverID = "me"
	scene.Targets = []simulation.ObservedTarget{{Ref: "r", Name: "River"}}
	town := &simulation.Town{Entities: map[string]simulation.SpatialEntity{"me": {}}}
	if m := combatMenu(scene, town, nil); len(m.items) != 0 {
		t.Fatal("combat without a target", m)
	}
	options := []simulation.ActionOption{{Action: simulation.ActionAttack, Args: simulation.ActionArgs{Target: "River"}}}
	m := combatMenu(scene, town, options)
	if !strings.HasPrefix(m.label, "Combat…") || len(m.items) != 1 || len(m.items[0].items) != 1 || m.items[0].items[0].sure == "" {
		t.Fatal("ordinary attack needs a confirmation", m)
	}
}

func TestCombatSportFromHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	out := playSave(t, filepath.Join(t.TempDir(), "sports.sqlite"), "yes\ncombat sport 5\n1\nleave\nlook\n",
		"-seed", "17", "-town", "village", "-difficulty", "hard", "-mod", "../../adult/brawler", "-mod", "../../content/magic")
	for _, want := range []string{"Round 1.", "Cast at ", "Round 2.", "You leave the practice match."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %s", want, out[max(0, len(out)-2000):])
		}
	}
}
