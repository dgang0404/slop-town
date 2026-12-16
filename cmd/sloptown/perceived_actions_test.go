// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
)

func TestShopHintsFollowThePlayersView(t *testing.T) {
	out := playSave(t, t.TempDir()+"/shops.sqlite", "what can I do here?\ngo home\nwhat can I do here?\n", "-town", "village", "-difficulty", "easy", "-seed", "42")
	menus := strings.Split(out, "Available actions")
	if len(menus) != 3 {
		t.Fatal(out)
	}
	// The street menu offers a shop only when its door is in view (and it's open).
	for _, shop := range []string{"greengrocer's", "bookshop", "police station"} {
		if strings.Contains(menus[1], "go into the "+shop) && !strings.Contains(menus[0], "door of the "+shop) {
			t.Fatal("street menu should offer only the shops whose doors are visible:", shop, menus[0], menus[1])
		}
	}
	if strings.Contains(menus[2], "greengrocer") || strings.Contains(menus[2], "bookshop") || !strings.Contains(menus[2], "wait") {
		t.Fatal("home menu revealed an unseen shop or omitted waiting", menus[2])
	}
}
