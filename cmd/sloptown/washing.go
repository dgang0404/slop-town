// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// washCommand reads the ways to ask for a wash, a bath and the mirror.
func washCommand(words []string) (simulation.ActionKind, string, bool) {
	switch strings.NewReplacer(" the ", " ", " my ", " ", " your ", " ", " a ", " ").Replace(strings.Join(words, " ")) {
	case "wash", "wash up", "wash hands", "use washstand", "use basin", "use sink":
		return simulation.ActionWash, "", true
	case "bath", "bathe", "shower", "have bath", "take bath", "have shower", "take shower", "wash all over":
		return simulation.ActionBathe, "", true
	case "mirror", "look at myself", "look at yourself", "look at me":
		return simulation.ActionMirror, "", true
	case "tidy hair", "comb hair", "brush hair", "tidy up hair":
		return simulation.ActionMirror, "tidy", true
	}
	return "", "", false
}

// washMenu is washing and the mirror, under “Look after yourself”. Like the
// toilet, they're always listed, and say where there's somewhere to do them.
func washMenu(scene simulation.Scene, town *simulation.Town) []menuChoice {
	if town == nil {
		return nil
	}
	stand, bath, hands := town.WashingNow(scene)
	washing, label, bathing, mirror := "at home, at work, or where you can sit down to eat or drink", "Have a bath", "at home", "there's one over the washstand, at home and at work"
	if stand != "" {
		washing, mirror = "before a meal, or after messy work", "there's one here, over the "+stand
		if hands {
			washing = "they could do with it"
		}
	}
	if bath != "" {
		bathing = "takes a while, and does you good"
		if strings.Contains(bath, "shower") {
			label = "Take a shower"
		}
	}
	items := []menuChoice{explained("Wash your hands", "wash", washing), explained(label, "have a bath", bathing), explained("Look in the mirror", "look at myself", mirror)}
	if stand != "" {
		items = append(items, explained("Tidy your hair", "tidy my hair", "at the mirror"))
		for i := range items {
			items[i].of = stand // Clicked on the map, it opens these.
		}
	}
	return items
}
