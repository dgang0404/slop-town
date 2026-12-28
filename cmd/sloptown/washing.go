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
	case "wash clothes", "do washing", "do laundry", "put washing on", "wash clothes yourself", "wash clothes myself": // laundry.go
		return simulation.ActionLaunder, "", true
	case "leave clothes", "leave washing", "leave laundry", "drop off clothes", "drop off washing", "drop off laundry":
		return simulation.ActionLaunder, "leave", true
	case "collect clothes", "collect washing", "collect laundry", "pick up clothes", "pick up washing", "pick up laundry", "get clothes", "get washing":
		return simulation.ActionCollect, "", true
	case "bath", "bathe", "shower", "have bath", "take bath", "have shower", "take shower", "wash all over":
		return simulation.ActionBathe, "", true
	case "mirror", "look at myself", "look at yourself", "look at me":
		return simulation.ActionMirror, "", true
	case "tidy hair", "comb hair", "brush hair", "tidy up hair":
		return simulation.ActionMirror, "tidy", true
	}
	return "", "", false
}

// washMenu is washing and the mirror, under “Look after yourself”, where
// there's somewhere to do them.
func washMenu(scene simulation.Scene, town *simulation.Town) []menuChoice {
	if town == nil {
		return nil
	}
	stand, bath, hands := town.WashingNow(scene)
	var items []menuChoice
	if stand != "" {
		washing := "before a meal, or after messy work"
		if hands {
			washing = "they could do with it"
		}
		items = append(items, explained("Wash your hands", "wash", washing))
	}
	if bath != "" {
		label := "Have a bath"
		if strings.Contains(bath, "shower") {
			label = "Take a shower"
		}
		items = append(items, explained(label, "have a bath", "takes a while, and does you good"))
	}
	if stand != "" {
		items = append(items, explained("Look in the mirror", "look at myself", "there's one here, over the "+stand),
			explained("Tidy your hair", "tidy my hair", "at the mirror"))
		for i := range items {
			items[i].of = stand // Clicked on the map, it opens these.
		}
	}
	return items
}
