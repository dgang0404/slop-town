// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Searching a room may turn up smaller details across it, by perception,
// never for certain, and keeps what it finds.
func TestSearchingARoomFindsSmallerDetails(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	seat, picture := b.Home.FloorID+"/seat", b.Home.FloorID+"/living-wall"
	if b.Entities[picture].SubtleDetail == "" {
		for id, e := range b.Entities {
			if id != seat && e.SubtleDetail != "" && e.Placement.Cell.FloorID == b.Home.FloorID {
				picture = id
			}
		}
	}
	moveTo(b, player, Placement{Cell: b.Entities[seat].Placement.Cell})
	finds := func(perception int) (found int) {
		for tick := range int64(300) {
			withTraits(b, player, func(e *SpatialEntity) { e.Perception, e.Noticed = perception, nil })
			b.now = tick
			view, err := b.Observe(c.scope, player)
			if err != nil {
				t.Fatal(err)
			}
			effect, fail := b.search(view, b.Entities[player])
			if fail != nil {
				t.Fatal(fail)
			}
			found += len(effect.entity.Noticed)
			for _, ref := range effect.entity.Noticed {
				if !strings.Contains(effect.message, b.Entities[ref].SubtleDetail) {
					t.Fatal("found but not said", effect.message)
				}
			}
		}
		return found
	}
	dull, sharp := finds(2), finds(10)
	if dull == 0 || dull >= sharp || sharp >= 600 {
		t.Fatal("searching doesn't follow perception, or is certain", dull, sharp)
	}
	// What's been found isn't found again.
	withTraits(b, player, func(e *SpatialEntity) { e.Perception, e.Noticed = 10, []string{seat, picture} })
	view, _ := b.Observe(c.scope, player)
	for tick := range int64(50) {
		b.now = tick
		effect, _ := b.search(view, b.Entities[player])
		for _, ref := range effect.entity.Noticed[2:] {
			if ref == seat || ref == picture {
				t.Fatal("found twice", ref)
			}
		}
	}
	// Through the coordinator: offered, accepted and saved.
	withTraits(b, player, func(e *SpatialEntity) { e.Noticed = nil })
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	offered := false
	for _, o := range options {
		offered = offered || o.Action == ActionSearch
	}
	if !offered {
		t.Fatal("search isn't offered")
	}
	if r := c.Submit(player, spatialProposal(c, "search", ActionSearch, ActionArgs{})); r.Status != "accepted" || !strings.Contains(r.Message, "look around") {
		t.Fatal(r)
	}
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore", err)
	}
	b = c.town
	b.ContentVersion = reputationVersion
	if _, fail := b.search(view, b.Entities[player]); fail == nil {
		t.Fatal("older town searched")
	}
}
