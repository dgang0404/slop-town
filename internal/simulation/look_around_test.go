// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Searching a room may turn up smaller details across it, by perception,
// never for certain, and keeps what it finds.
func TestSearchingARoomFindsSmallerDetails(t *testing.T) {
	t.Parallel()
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

}

// Out of doors a search can turn up a bug or a wild animal, and looking for the one
// thing finds more of it than a search does (owner, 28 December 2026).
func TestSearchingOutdoorsTurnsUpAnything(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	moveTo(b, player, Placement{Cell: b.Home.Outside})
	start := b.Entities[player]
	count := func(action ActionKind) map[string]int {
		found := map[string]int{}
		for tick := range int64(1200) {
			b.now = 9*60 + tick
			b.Entities[player] = start
			view, err := b.Observe(c.scope, player)
			if err != nil {
				t.Fatal(err)
			}
			effect, failure := b.planSpatial(view, Proposal{Scope: c.scope, Action: action})
			if failure != nil {
				t.Fatal(action, failure)
			}
			switch {
			case effect.kind == "bugs_looked" && effect.payload.Body != "":
				found["bug"]++
			case effect.kind == "wildlife_seen":
				found["animal"]++
			}
			if action == ActionSearch && (effect.kind == "bugs_looked" && effect.payload.Body == "" || !strings.HasPrefix(effect.message, "You take a good look around.")) {
				t.Fatal(effect.kind, effect.message)
			}
		}
		return found
	}
	search, bugs, animals := count(ActionSearch), count(ActionBugs), count(ActionWildlife)
	t.Log("search", search, "bugs", bugs, "wildlife", animals)
	if search["bug"] == 0 || search["animal"] == 0 || bugs["bug"] < 2*search["bug"] || animals["animal"] <= search["animal"] {
		t.Fatal("search", search, "bugs", bugs, "wildlife", animals)
	}
}
