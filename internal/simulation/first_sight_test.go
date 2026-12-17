// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The opening look says “a” for what's new and “the” for what has a name;
// after a turn, what was seen is “the”, and only what comes newly into view
// is “a”.
func TestAThingFirstSeen(t *testing.T) {
	t.Parallel()
	c := townWith(t, 11, TownVillage, 0, -1, nil)
	player := c.town.playerID()
	moveTo(c.town, player, tableSide(t, c.town)) // By the table, from the workplace's doorstep, before anything is seen.
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(scene.Text, "You see a ") || !strings.Contains(scene.Text, "You see an ") {
		t.Fatal("no first sights in the opening look", scene.Text)
	}
	// New in town on hard, the player doesn't know the clerk yet, but sees
	// them as they see any townsperson, by the name they go by; a named door
	// is always “the”.
	if !strings.Contains(scene.Text, "You see the "+c.town.Entities["town/clerk"].Name+" ") || strings.Contains(scene.Text, "You see a Lindqvist") {
		t.Fatal("a stranger or a named thing told wrongly", scene.Text)
	}
	waitMinutes(t, c, 1, "first-sight")
	again, _ := c.Scene(player)
	for ref, d := range again.Details {
		if d.First && scene.hasTarget(ref) {
			t.Fatal("seen at the start, still first", ref)
		}
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("first sightings don't restore")
	}
}
