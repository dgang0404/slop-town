// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// From the owner's first playthrough (19 December 2026): the way home could
// not be told from the neighbours' doors, and a look at the picture said only
// “You find the picture.”
func TestYourOwnFrontDoorIsYours(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge, Difficulty: Easy}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	home := b.homeOf(player)
	if home == nil || home.Door == "" {
		t.Fatal("a house has no front door")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: home.Outside} })
	view, err := b.Observe(Scope{"town", "main"}, player)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.MatchingTargets("door of your home"); len(got) != 1 || got[0].Ref != home.Door {
		t.Fatal("their own door isn't told from the others:", view.Targets)
	}
	offered := false
	options, err := b.AvailableActions(Scope{"town", "main"}, player)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range options {
		offered = offered || o.Action == ActionOpen && strings.Contains(o.Args.Target, "your home")
	}
	if !offered {
		t.Fatal("the menu doesn't offer to open their own door by that name")
	}
	if finding, _ := b.examination(view, home.Door); !strings.Contains(finding, "your home") {
		t.Fatal(finding)
	}
	for _, other := range b.Homes {
		if other.Door != "" && other.Door != home.Door && b.nameSeenBy(player, other.Door) != b.Entities[other.Door].Name {
			t.Fatal("a neighbour's door is called the player's own")
		}
	}
	if b.firstSight(player, b.conveniencesID()) {
		t.Fatal("“a public conveniences”")
	}
}

func TestExamineNeverSaysNothing(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownLarge, 0, -1, nil).town
	view, err := b.Observe(Scope{"town", "main"}, player)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range view.Targets {
		e := b.Entities[target.Ref]
		if e.Kind == Actor {
			continue
		}
		if finding, _ := b.examination(view, target.Ref); finding == "You find the "+target.Name+"." {
			t.Error(finding)
		}
	}
}
