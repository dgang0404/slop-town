// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// The street has trees, bushes or flowers of its own, seeded, out of
// doors, off the doorways; the map is told each one's kind, and they're
// looked at like anything else, but nobody is told of them at every step
// (owner, 22 December 2026).
func TestTheStreetHasThingsGrowingOnIt(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	var grown []string
	for id, e := range b.Entities {
		if e.Kind != Plant {
			continue
		}
		grown = append(grown, id)
		if !b.outdoors(e.Placement.Cell) || e.Portable || e.Name == "" || e.CloseDetail == "" || strings.Contains(e.Name+e.CloseDetail, "scenery") || strings.Contains(e.Name+e.CloseDetail, "{") {
			t.Errorf("%s: %+v", id, e)
		}
		if look := fixedLook(id); look != sceneryTree && look != sceneryBush && look != sceneryFlowers {
			t.Errorf("%s looks like %q", id, look)
		}
	}
	if len(grown) == 0 {
		t.Fatal("nothing grows on the street")
	}
	again := fullTownCoordinator(t, 7).town
	for _, id := range grown {
		if x, y := again.Entities[id], b.Entities[id]; x.Name != y.Name || x.CloseDetail != y.CloseDetail || x.Placement != y.Placement {
			t.Errorf("%s differs in a town from the same seed", id)
		}
	}
	player := b.playerID()
	me := b.Entities[player]
	me.Placement = b.Entities[grown[0]].Placement
	b.Entities[player] = me
	view, err := b.Observe(Scope{"town", "main"}, player)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(func() []string {
		var refs []string
		for _, target := range view.Targets {
			refs = append(refs, target.Ref)
		}
		return refs
	}(), " "), grown[0]) {
		t.Errorf("standing by the %s, it isn't among what's near", b.Entities[grown[0]].Name)
	}
	for _, line := range strings.Split(view.Text, "\n") {
		if strings.Contains(line, "  .") || strings.HasSuffix(line, " .") {
			t.Errorf("an empty line: %q", line)
		}
		for _, id := range grown {
			if name := b.Entities[id].Name; strings.Contains(line, "You see a "+name+" ") || strings.Contains(line, "You see an "+name+" ") {
				t.Errorf("told of the %s: %s", name, line)
			}
		}
	}
}

// A town's climate picks what grows there; with none chosen it's temperate.
func TestWhatGrowsFollowsTheClimate(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	hot := map[string]bool{}
	for _, w := range b.Words["{noun:scenery-tree}"] {
		if w.Tags["climate"] == climateHot {
			hot[w.Word] = true
		}
	}
	if len(hot) < 10 {
		t.Fatalf("only %d hot-climate trees", len(hot))
	}
	b.Climate = climateHot
	for n := range 20 {
		if name := b.lineAt("scenery-tree-name", "oak", nil, wordMoment{stable: true, key: fmt.Sprint(n), place: "street"}); !hot[name] {
			t.Errorf("a hot town grows %q", name)
		}
	}
	b.Climate = ""
	if name := b.lineAt("scenery-tree-name", "oak", nil, wordMoment{stable: true, key: "x", place: "street"}); hot[name] && name != "olive tree" {
		t.Errorf("a town with no climate grows %q", name)
	}
}
