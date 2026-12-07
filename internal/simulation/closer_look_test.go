// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Looking closer may find a smaller detail, by perception, never for certain.
func TestLookingCloserFindsSmallerDetails(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	seat := b.Home.FloorID + "/seat"
	if b.ContentVersion < closerLookVersion || b.Entities[seat].SubtleDetail == "" {
		t.Fatal("no smaller detail", b.ContentVersion)
	}
	moveTo(b, player, Placement{Cell: b.Entities[seat].Placement.Cell})
	finds := func(perception int) int {
		withTraits(b, player, func(e *SpatialEntity) { e.Perception, e.Noticed = perception, nil })
		found := 0
		for tick := range int64(400) {
			b.now = tick
			if line, ok := b.closerLook(player, b.Entities[player], seat); ok {
				if !strings.Contains(line, b.Entities[seat].SubtleDetail) {
					t.Fatal(line)
				}
				found++
			}
		}
		return found
	}
	dull, sharp := finds(2), finds(10)
	if dull == 0 || sharp == 400 || dull >= sharp {
		t.Fatal("finding doesn't follow perception, or is certain", dull, sharp)
	}
	// Once found it is kept, shown every time, and saved.
	withTraits(b, player, func(e *SpatialEntity) { e.Perception, e.Noticed = 5, []string{seat} })
	if line, found := b.closerLook(player, b.Entities[player], seat); line == "" || found {
		t.Fatal("a found detail wasn't shown again", line, found)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("noticed details don't restore: ", err)
	}
	// Out of reach, nothing smaller shows.
	moveTo(b, player, Placement{Cell: b.Home.Entry})
	if line, _ := b.closerLook(player, b.Entities[player], seat); line != "" {
		t.Fatal("seen from across the room", line)
	}
	// Noticing what has no smaller detail is invalid, and so is a detail in an older town.
	withTraits(b, player, func(e *SpatialEntity) { e.Noticed = []string{b.Home.FloorID + "/wardrobe"} })
	if b.validNoticed(player, b.Entities[player]) == nil {
		t.Fatal("noticed nothing at all")
	}
	b.ContentVersion = homeFurnishingVersion
	if line, _ := b.closerLook(player, b.Entities[player], seat); line != "" {
		t.Fatal("older town looked closer")
	}
}
