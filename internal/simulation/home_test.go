// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
)

func goHome(t *testing.T, c *Coordinator, action ActionKind) Result {
	t.Helper()
	return c.Submit("town/player", spatialProposal(c, fmt.Sprint(action, homeRequests.Add(1)), action, ActionArgs{}))
}

var homeRequests atomic.Int64 // Tests run side by side (docs/plans/test-speed.md).

// Easy has the house, medium the apartment, hard the van, and super hard and
// the levels above it the basement. A home on the wrong level or in the wrong
// place is rejected.
func TestEachLevelHasItsOwnHome(t *testing.T) {
	t.Parallel()
	for level, kind := range map[string]string{Easy: houseHome, Medium: apartmentHome, Hard: vanHome, SuperHard: basementHome, SuperDuperDuperDuperHard: basementHome} {
		b := fullTownOn(t, level, true).town
		if b.Home == nil || b.Home.Kind != kind || b.Home.FloorID != "town/"+kind {
			t.Fatal(level, b.Home)
		}
	}
	b := fullTownOn(t, Medium, true).town
	b.Difficulty = Hard
	if b.Validate() == nil {
		t.Fatal("accepted an apartment on hard")
	}
	b = fullTownOn(t, Hard, true).town
	b.Difficulty = ""
	if b.Validate() == nil {
		t.Fatal("accepted a van on medium")
	}
	b = fullTownOn(t, Medium, true).town
	b.Home.Entry.X = 0
	if b.Validate() == nil {
		t.Fatal("accepted an entry in the wall")
	}
}

// From super hard up the player stays in a host's basement. It is dim, the
// host can't see into it from upstairs, and it must have a host.
func TestThePlayerStaysInAHostsBasement(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullTownOn(t, SuperHard, true)
	host := c.town.Home.Host
	if c.town.Home.Kind != basementHome || host == "" || c.town.Entities[host].Kind != Actor {
		t.Fatal(c.town.Home)
	}
	walkHome(t, c)
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InHostedBasement || scene.Self.Light != DimLight ||
		!strings.HasPrefix(scene.Text, "You are in the basement.\n") || !c.town.saidAs("scene-dim-light", strings.Split(scene.Text, "\n")[1]) || !strings.Contains(scene.Text, "You see the cot") {
		t.Fatal(scene.Text, err)
	}
	if view, _ := c.town.Observe(Scope{"town", "main"}, host); view.hasTarget(player) {
		t.Fatal("the host can see into the basement")
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	// A basement with no host is rejected.
	b := c.town
	b.Home.Host = ""
	if b.Validate() == nil {
		t.Fatal("accepted a basement with no host")
	}
}

// On super hard the seed chooses whose basement the player stays in and why.
// The host knows the player, and the player knows them. The baker's basement
// is under the workplace; the porter's is reached from the street.
func TestTheBasementHasAHostAndAReason(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	hosts := map[string]int64{}
	for seed := int64(1); seed <= 12 && len(hosts) < 2; seed++ {
		c, err := fullTown(TownSetup{Difficulty: SuperHard}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		h := b.Home
		story := b.HomeStory(player)
		if story == "" || !strings.Contains(story, b.Entities[h.Host].Name) || strings.Contains(story, "the "+b.Entities[h.Host].Name) || !b.recognizes(h.Host, player) || !b.recognizes(player, h.Host) {
			t.Fatal(seed, h, story)
		}
		if _, seen := hosts[h.Host]; !seen {
			hosts[h.Host] = seed
		}
		if scene, _ := c.Scene(player); scene.HomeStory != story || scene.HomeHost != h.Host {
			t.Fatal(scene.HomeStory, scene.HomeHost)
		}
	}
	if len(hosts) != 2 {
		t.Fatal("only one host in twelve seeds", hosts)
	}
	// The basement is under the host's own house: the player walks there,
	// and climbs up to the street in front of it.
	c, _ := fullTown(TownSetup{Difficulty: SuperHard}).NewCoordinator(Scope{"town", "main"}, 1)
	walkHome(t, c)
	if scene, _ := c.Scene(player); scene.Self.Place != InHostedBasement || scene.Self.Light != DimLight {
		t.Fatal(scene.Text)
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || !c.town.saidAs("spatial-home-exit-up-street", r.Message) || c.town.Entities[player].Placement.Cell != c.town.Home.Outside {
		t.Fatal(r)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	// A reason the game doesn't know, or a host who isn't one, is rejected.
	b := c.town
	b.Home.Reason = "lottery"
	if b.Validate() == nil {
		t.Fatal("accepted an unknown reason")
	}
	b.Home.Reason = basementReasons[0].ID
	b.Home.Host = "town/guest"
	if b.Validate() == nil {
		t.Fatal(named(c.town, "accepted the guest as a host"))
	}
}
