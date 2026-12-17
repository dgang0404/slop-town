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

// On medium the player has an apartment of their own. They go home from the
// street and out again. Inside, they see their own room and nothing outside,
// and nobody outside sees them.
func TestThePlayerGoesHomeToTheirApartment(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullTownOn(t, Medium, true)
	b := c.town
	porter := workerID(t, b, 1)
	if b.Home == nil || b.Home.Kind != apartmentHome || b.Home.Owner != player {
		t.Fatal(b.Home)
	}
	start := b.Home.Outside // Where the home opens onto the street, a walk from the workplace's doorstep.
	if r := walkHome(t, c); r.Status != "accepted" || r.Message != goHomeMessage {
		t.Fatal(r)
	}
	walkHome(t, c) // In a full town the apartment may be a walk away.
	b = c.town
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InApartment || !strings.HasPrefix(scene.Text, "You are in your apartment.\n") ||
		!strings.Contains(scene.Text, "You see the bed") || !strings.Contains(scene.Text, "You see the closed cupboard") ||
		strings.Contains(scene.Text, "porter") || strings.Contains(scene.Text, "baker") {
		t.Fatal(scene.Text, err)
	}
	outside, _ := b.Observe(Scope{"town", "main"}, porter)
	if outside.hasTarget(player) {
		t.Fatal("the porter can see into the apartment")
	}
	// Nothing said on the street carries indoors.
	if b.soundReaches(start, b.Home.Entry, 99) {
		t.Fatal("sound reached the apartment")
	}
	if r := goHome(t, c, ActionGoHome); r.Status == "accepted" {
		t.Fatal("went home twice", r)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != goOutMessage {
		t.Fatal(r)
	}
	if at := c.town.Entities[player].Placement.Cell; at != b.Home.Outside {
		t.Fatal("came out somewhere else", at, b.Home.Outside, start)
	}
	if r := goHome(t, c, ActionGoOut); r.Status == "accepted" {
		t.Fatal("went out from the street", r)
	}
}

// Only a home's owner can go there. From inside the bakery the owner walks
// home through the door.
func TestOnlyTheOwnerGoesHomeFromTheStreet(t *testing.T) {
	t.Parallel()
	c := fullTownOn(t, Medium, false)
	b := c.town
	// The porter has a home of their own; going home takes them there, never
	// to the player's.
	porter := workerID(t, b, 1)
	view, _ := b.Observe(Scope{"town", "main"}, porter)
	if effect, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure == nil && effect.entity.Placement.Cell.FloorID == b.Home.Entry.FloorID {
		t.Fatal("the porter went to the player's home", effect.entity.Placement)
	}
	// From inside the bakery, going home starts toward the street: a step,
	// or going out of its door as from a shop (workplace_floor.go).
	p := b.Entities["town/player"]
	p.Placement.Cell = b.Entities[workerID(t, b, 0)].Placement.Cell
	b.Entities["town/player"] = p
	view, _ = b.Observe(Scope{"town", "main"}, "town/player")
	if effect, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure != nil || (effect.message != "You head home." && effect.message != "You go out onto the street.") || effect.kind == "actor_went_home" {
		t.Fatal("didn't walk home from inside the bakery", failure)
	}
}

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

// On hard the player lives in a van: two squares with a storage box at the
// back, as private as the apartment.
func TestThePlayerLivesInAVanOnHard(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullTownOn(t, Hard, true)
	porter := workerID(t, c.town, 1)
	start := c.town.Home.Outside // Where the van is parked, a walk from the workplace's doorstep.
	if r := walkHome(t, c); r.Status != "accepted" || r.Message != "You climb into your van." {
		t.Fatal(r)
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InVan || !strings.HasPrefix(scene.Text, "You are in your van.\nYou see the mattress here.\nYou see the closed storage box to the east.") {
		t.Fatal(scene.Text, err)
	}
	if view, _ := c.town.Observe(Scope{"town", "main"}, porter); view.hasTarget(player) {
		t.Fatal("the porter can see into the van")
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb out onto the street." || c.town.Entities[player].Placement.Cell != start {
		t.Fatal(r)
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
		!strings.HasPrefix(scene.Text, "You are in the basement.\nThe light is dim here.\n") || !strings.Contains(scene.Text, "You see the cot") {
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

// On easy the player has a house: a living room and a bedroom with a gap in
// the wall between them, a pantry and a wardrobe. Each room says which it is,
// things seen through the gap are named by their room, and the wall hides one
// room from the other.
func TestThePlayerHasAHouseOnEasy(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullTownOn(t, Easy, true)
	start := c.town.Home.Outside // Where the house opens onto the street, a walk from the workplace's doorstep.
	if r := walkHome(t, c); r.Status != "accepted" || r.Message != "You head home to your house." {
		t.Fatal(r)
	}
	walkHome(t, c)
	scene, _ := c.Scene(player)
	if scene.Self.Place != InLivingRoom || !strings.HasPrefix(scene.Text, "You are in your living room.\n") ||
		!strings.Contains(scene.Text, "You see the closed pantry to the south.") || !strings.Contains(scene.Text, "You see the closed wardrobe in your bedroom.") {
		t.Fatal(scene.Text)
	}
	// Through the gap into the bedroom, where the wall hides the pantry.
	for i, d := range []Direction{East, East, East, South} {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(d, r)
		}
	}
	scene, _ = c.Scene(player)
	if scene.Self.Place != InBedroom || !strings.HasPrefix(scene.Text, "You are in your bedroom.") ||
		strings.Contains(scene.Text, "pantry") || !strings.Contains(scene.Text, "You see the closed wardrobe to the northeast.") {
		t.Fatal(scene.Text)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != goOutMessage || c.town.Entities[player].Placement.Cell != c.town.Home.Outside {
		t.Fatal(r, start)
	}
}

// Each home has a bed. Its owner sleeps beside it for eight hours as one long
// action, recovering as from a rest, and wakes when the time is up.
func TestSleepingInYourOwnBed(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for level, name := range map[string]string{Easy: "bed", Medium: "bed", Hard: "mattress", SuperHard: "cot"} {
		b := fullTownOn(t, level, true).town
		if bed := b.Entities["town/bed"]; bed.Kind != Bed || bed.Name != name || !b.atHome(bed.Placement.Cell) {
			t.Fatal(level, bed)
		}
	}
	c := fullTownOn(t, Medium, true)
	sleep := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionSleep, ActionArgs{}))
	}
	if r := sleep("street"); r.Status == "accepted" || !strings.Contains(r.Message, "You can only sleep in your own bed, at home.") {
		t.Fatal("slept on the street", r)
	}
	walkHome(t, c)
	p := c.town.Entities[player]
	p.Fatigue, p.Strides = fatigueLimit, 0
	c.town.Entities[player] = p
	// From anywhere at home, sleeping walks to the bed first.
	r := sleep("sleep0")
	for i := 1; r.Status == "accepted" && r.Message != sleepMessage && r.ContinueWalk; i++ {
		r = sleep(fmt.Sprint("walk", i))
	}
	start := c.clock.Tick()
	if r.Status != "accepted" || r.Message != sleepMessage || !r.ContinueWalk || c.town.Entities[player].Fatigue != 0 {
		t.Fatal(r)
	}
	for i := 1; r.ContinueWalk; i++ {
		r = sleep(fmt.Sprint("sleep", i))
	}
	// Eight hours from lying down, then how well they slept.
	if !strings.HasPrefix(r.Message, wakeMessage) || c.clock.Tick()-start != 8*60-1 {
		t.Fatal(r.Message, c.clock.Tick()-start)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	// Away from home there's no bed to sleep in: the porter, at work, can't.
	porter := workerID(t, c.town, 1)
	if c.town.atHome(c.town.Entities[porter].Placement.Cell) {
		t.Fatal("the porter is at home; this check needs them out")
	}
	view, _ := c.town.Observe(Scope{"town", "main"}, porter)
	if _, failure := c.town.planSpatial(view, Proposal{Action: ActionSleep}); failure == nil {
		t.Fatal("the porter slept away from home")
	}
}

// On super hard the seed chooses whose basement the player stays in and why.
// The host knows the player, and the player knows them. The baker's basement
// is under the bakery; the porter's is reached from the street.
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
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb up to the street." || c.town.Entities[player].Placement.Cell != c.town.Home.Outside {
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
