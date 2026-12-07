// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
	"testing"
)

// A careful listener may catch a quiet sound close by, by perception, never for certain.
func TestListeningCatchesQuietSounds(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	seat := b.Home.FloorID + "/seat"
	if b.ContentVersion < quietSoundVersion || b.Entities[seat].QuietSound == "" {
		t.Fatal("no quiet sound", b.ContentVersion)
	}
	if bench := b.Entities[url.PathEscape(b.WorldID)+"/prep-bench"]; bench.QuietSound == "" {
		t.Fatal("the workplace bench is silent")
	}
	moveTo(b, player, Placement{Cell: b.Entities[seat].Placement.Cell})
	catches := func(perception int) int {
		withTraits(b, player, func(e *SpatialEntity) { e.Perception = perception })
		caught := 0
		for tick := range int64(400) {
			for _, line := range b.quietSounds(player, tick) {
				if strings.Contains(line, b.Entities[seat].QuietSound) {
					caught++
				}
			}
		}
		return caught
	}
	dull, sharp := catches(2), catches(10)
	if dull == 0 || sharp == 400 || dull >= sharp {
		t.Fatal("hearing doesn't follow perception, or is certain", dull, sharp)
	}
	// Too far away, nothing is caught.
	far := b.Entities[seat].Placement.Cell
	far.X, far.Y = 4, 0
	moveTo(b, player, Placement{Cell: far})
	withTraits(b, player, func(e *SpatialEntity) { e.Perception = 10 })
	for tick := range int64(100) {
		for _, line := range b.quietSounds(player, tick) {
			if strings.Contains(line, b.Entities[seat].QuietSound) {
				t.Fatal("heard from across the house", line)
			}
		}
	}
	if !restores(t, b, c) {
		t.Fatal("quiet sounds don't restore")
	}
	b.ContentVersion = closerLookVersion
	if len(b.quietSounds(player, 0)) != 0 {
		t.Fatal("older town listened closely")
	}
}
