// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The people on the map carry numbers, nearest first, and the observation
// names each one as the player sees them (map_tags.go).
func TestMapTags(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	upAndAbout(t, b)
	moveTo(b, player, tableSide(t, b)) // Where people sit in sight.
	view, err := b.Observe(c.scope, player)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.People) == 0 {
		t.Fatal("nobody tagged:\n" + view.Grid)
	}
	at := b.Entities[player].Placement.Cell
	last, lastTag := -1, ""
	for _, p := range view.People {
		if !strings.Contains(view.Grid, p.Tag) {
			t.Fatal("tag", p.Tag, "not on the map:\n"+view.Grid)
		}
		cell := b.Entities[p.Ref].Placement.Cell
		d := max(abs(cell.X-at.X), abs(cell.Y-at.Y))
		if p.Tag != lastTag && d < last {
			t.Fatal("not nearest first:", view.People)
		}
		last, lastTag = d, p.Tag
		if p.Name != b.Entities[p.Ref].Name {
			t.Fatal("named", p.Name)
		}
	}
	t.Log(view.People)
}
