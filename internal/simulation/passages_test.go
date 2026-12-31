// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestReadersKeepTheirPlace(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	a, c := b.Entities[b.playerID()], b.Entities[b.TownsfolkID(1)]
	first := b.nextPassage(&a, "volume")
	before := a
	b.now += minutesPerDay
	second := b.nextPassage(&a, "volume")
	if first == "" || second == "" || first == second || strings.Contains(first+second, "{") || b.nextPassage(&c, "volume") != first || b.nextPassage(&before, "volume") != second {
		t.Fatal(first, second)
	}
	if line := b.doorText(b.workplaceDoorID()); line == "" || strings.Contains(line, "{") {
		t.Fatal(line)
	}
	if !validLetterBody(b.replyNote(b.TownsfolkID(1), b.playerID())) {
		t.Fatal("bad letter")
	}
}

func TestHomePoems(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id := b.TownsfolkID(1)
	moveTo(b, id, Placement{Cell: b.homeOf(id).Entry})
	reader := b.Entities[id]
	volume := "shelf/" + reader.Placement.Cell.FloorID
	seen := map[string]bool{}
	for range shelfPoems {
		line := b.nextPassage(&reader, volume)
		if seen[line] || !strings.Contains(line, "” — ") {
			t.Fatal(line)
		}
		seen[line] = true
	}
	for _, id := range shelfPoems {
		delete(b.Phrases, id)
	}
	if line := b.nextPassage(&reader, volume); !strings.HasPrefix(line, " “") {
		t.Fatal("missing passage in an older town")
	}
	for _, id := range poems {
		delete(b.Phrases, id)
	}
	if line := b.nextPassage(&reader, volume); line != "" {
		t.Fatal("a shelf with no poems fell back to prose", line)
	}
}
