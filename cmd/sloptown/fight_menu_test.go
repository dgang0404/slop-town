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
