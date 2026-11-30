// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func goHome(t *testing.T, c *Coordinator, action ActionKind) Result {
	t.Helper()
	homeRequests++
	return c.Submit("bakery/player", spatialProposal(c, fmt.Sprint(action, homeRequests), action, ActionArgs{}))
}

var homeRequests int

// On medium the player has an apartment of their own. They go home from the
// street and out again. Inside, they see their own room and nothing outside,
// and nobody outside sees them.
func TestThePlayerGoesHomeToTheirApartment(t *testing.T) {
	const player, porter = "bakery/player", "bakery/porter"
	c := townOn(t, Medium, true)
	b := c.bakery
	if b.Home == nil || b.Home.Kind != apartmentHome || b.Home.Owner != player {
		t.Fatal(b.Home)
	}
	start := b.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != goHomeMessage {
		t.Fatal(r)
	}
	b = c.bakery
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InApartment || !strings.HasPrefix(scene.Text, "You are in your apartment.\nYou see the bed to the east.\nYou see the closed cupboard") ||
		strings.Contains(scene.Text, "porter") || strings.Contains(scene.Text, "baker") {
		t.Fatal(scene.Text, err)
	}
	outside, _ := b.Observe(Scope{"bakery", "main"}, porter)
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
	if err := c.bakery.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != goOutMessage {
		t.Fatal(r)
	}
	if at := c.bakery.Entities[player].Placement.Cell; at != start {
		t.Fatal("came out somewhere else", at, start)
	}
	if r := goHome(t, c, ActionGoOut); r.Status == "accepted" {
		t.Fatal("went out from the street", r)
	}
}

// Home is reached from the street, and only its owner can go there.
func TestOnlyTheOwnerGoesHomeFromTheStreet(t *testing.T) {
	c := townOn(t, Medium, false)
	b := c.bakery
	view, _ := b.Observe(Scope{"bakery", "main"}, "bakery/porter")
	if _, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure == nil || failure.message != "You have no home to go to here." {
		t.Fatal("the porter went to the player's home", failure)
	}
	p := b.Entities["bakery/player"]
	p.Placement.Cell = b.Entities["bakery/baker"].Placement.Cell
	b.Entities["bakery/player"] = p
	view, _ = b.Observe(Scope{"bakery", "main"}, "bakery/player")
	if _, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure == nil || failure.message != "Go out to the street first." {
		t.Fatal("went home from inside the bakery", failure)
	}
}

// Easy has the house, medium the apartment, hard the van, and super hard and
// the levels above it the basement. A home on the wrong level or in the wrong
// place is rejected.
func TestEachLevelHasItsOwnHome(t *testing.T) {
	for level, kind := range map[string]string{Easy: houseHome, Medium: apartmentHome, Hard: vanHome, SuperHard: basementHome, SuperDuperDuperDuperHard: basementHome} {
		b := townOn(t, level, true).bakery
		if b.Home == nil || b.Home.Kind != kind || b.Home.FloorID != "bakery/"+kind {
			t.Fatal(level, b.Home)
		}
	}
	b := townOn(t, Medium, true).bakery
	b.Difficulty = Hard
	if b.Validate() == nil {
		t.Fatal("accepted an apartment on hard")
	}
	b = townOn(t, Hard, true).bakery
	b.Difficulty = ""
	if b.Validate() == nil {
		t.Fatal("accepted a van on medium")
	}
	b = townOn(t, Medium, true).bakery
	b.Home.Entry.X = 0
	if b.Validate() == nil {
		t.Fatal("accepted an entry in the wall")
	}
}

// On hard the player lives in a van: two squares with a storage box at the
// back, as private as the apartment.
func TestThePlayerLivesInAVanOnHard(t *testing.T) {
	const player, porter = "bakery/player", "bakery/porter"
	c := townOn(t, Hard, true)
	start := c.bakery.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != "You climb into your van." {
		t.Fatal(r)
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InVan || !strings.HasPrefix(scene.Text, "You are in your van.\nYou see the mattress here.\nYou see the closed storage box to the east.") {
		t.Fatal(scene.Text, err)
	}
	if view, _ := c.bakery.Observe(Scope{"bakery", "main"}, porter); view.hasTarget(player) {
		t.Fatal("the porter can see into the van")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb out onto the street." || c.bakery.Entities[player].Placement.Cell != start {
		t.Fatal(r)
	}
}

// From super hard up the player stays in the baker's basement. It is reached
// from inside the bakery, so the door has to be open first, and it is dim.
// Going out comes up the stairs just inside the door.
func TestThePlayerStaysInTheBakersBasement(t *testing.T) {
	const player, baker = "bakery/player", "bakery/baker"
	c := townOn(t, SuperHard, true)
	if h := c.bakery.Home; h.Host != baker {
		t.Fatal(h)
	}
	if r := goHome(t, c, ActionGoHome); r.Status == "accepted" || !strings.Contains(r.Message, "The basement is under the bakery. Go inside first.") {
		t.Fatal("went to the basement from the street", r)
	}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: "bakery/door"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for i := range 2 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("enter", i), ActionEnter, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != "You go down to the basement." {
		t.Fatal(r)
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InBasement || scene.Self.Light != DimLight ||
		scene.Text != "You are in the basement under the bakery.\nThe light is dim here.\nYou see the cot to the east.\nYou see the closed old trunk to the southeast." {
		t.Fatal(scene.Text, err)
	}
	if view, _ := c.bakery.Observe(Scope{"bakery", "main"}, baker); view.hasTarget(player) {
		t.Fatal("the baker can see into the basement")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb the stairs into the bakery." {
		t.Fatal(r)
	}
	if scene, _ := c.Scene(player); scene.Self.Place != InBakery {
		t.Fatal(scene.Text)
	}
	// A basement with no host, or opening onto the street, is rejected.
	b := c.bakery
	b.Home.Host = ""
	if b.Validate() == nil {
		t.Fatal("accepted a basement with no host")
	}
	b.Home.Host = baker
	b.Home.Outside = b.Entities[player].Placement.Cell
	b.Home.Outside.X = 0
	if b.Validate() == nil {
		t.Fatal("accepted a basement opening onto the street")
	}
}

// On easy the player has a house: a living room and a bedroom with a gap in
// the wall between them, a pantry and a wardrobe. Each room says which it is,
// things seen through the gap are named by their room, and the wall hides one
// room from the other.
func TestThePlayerHasAHouseOnEasy(t *testing.T) {
	const player = "bakery/player"
	c := townOn(t, Easy, true)
	start := c.bakery.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != "You head home to your house." {
		t.Fatal(r)
	}
	scene, _ := c.Scene(player)
	if scene.Self.Place != InLivingRoom || !strings.HasPrefix(scene.Text, "You are in your living room.\nYou see the closed pantry to the south.\nYou see the closed wardrobe in your bedroom.") {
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
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != goOutMessage || c.bakery.Entities[player].Placement.Cell != start {
		t.Fatal(r)
	}
}

// Each home has a bed. Its owner sleeps beside it for eight hours as one long
// action, recovering as from a rest, and wakes when the time is up.
func TestSleepingInYourOwnBed(t *testing.T) {
	const player = "bakery/player"
	for level, name := range map[string]string{Easy: "bed", Medium: "bed", Hard: "mattress", SuperHard: "cot"} {
		b := townOn(t, level, true).bakery
		if bed := b.Entities["bakery/bed"]; bed.Kind != Bed || bed.Name != name || !b.atHome(bed.Placement.Cell) {
			t.Fatal(level, bed)
		}
	}
	c := townOn(t, Medium, true)
	sleep := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionSleep, ActionArgs{}))
	}
	if r := sleep("street"); r.Status == "accepted" || !strings.Contains(r.Message, "You can only sleep in your own bed, at home.") {
		t.Fatal("slept on the street", r)
	}
	goHome(t, c, ActionGoHome)
	if r := sleep("far"); r.Status == "accepted" || !strings.Contains(r.Message, "Walk to the bed first.") {
		t.Fatal("slept away from the bed", r)
	}
	if r := c.Submit(player, spatialProposal(c, "east", ActionMove, ActionArgs{Direction: East})); r.Status != "accepted" {
		t.Fatal(r)
	}
	p := c.bakery.Entities[player]
	p.Fatigue = fatigueLimit
	c.bakery.Entities[player] = p
	start := c.clock.Tick()
	r := sleep("sleep0")
	if r.Status != "accepted" || r.Message != sleepMessage || !r.ContinueWalk || c.bakery.Entities[player].Fatigue != 0 {
		t.Fatal(r)
	}
	for i := 1; r.ContinueWalk; i++ {
		r = sleep(fmt.Sprint("sleep", i))
	}
	if r.Message != wakeMessage || c.clock.Tick()-start != 8*60 {
		t.Fatal(r.Message, c.clock.Tick()-start)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	// The porter has no bed and no home.
	view, _ := c.bakery.Observe(Scope{"bakery", "main"}, "bakery/porter")
	if _, failure := c.bakery.planSpatial(view, Proposal{Action: ActionSleep}); failure == nil {
		t.Fatal("the porter slept")
	}
}

// On super hard the seed chooses whose basement the player stays in and why.
// The host knows the player, and the player knows them. The baker's basement
// is under the bakery; the porter's is reached from the street.
func TestTheBasementHasAHostAndAReason(t *testing.T) {
	const player = "bakery/player"
	hosts := map[string]int64{}
	for seed := int64(1); seed <= 12 && len(hosts) < 2; seed++ {
		c, err := (BakerySetup{Practice: true, SecondTable: true, MinuteClock: true, Difficulty: SuperHard}).NewCoordinator(Scope{"bakery", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.bakery
		h := b.Home
		story := b.HomeStory(player)
		if story == "" || !strings.Contains(story, "the "+b.Entities[h.Host].Name) || !b.recognizes(h.Host, player) || !b.recognizes(player, h.Host) {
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
	// The porter's basement is reached from the street.
	c, _ := (BakerySetup{Practice: true, SecondTable: true, MinuteClock: true, Difficulty: SuperHard}).NewCoordinator(Scope{"bakery", "main"}, hosts["bakery/porter"])
	start := c.bakery.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != "You go down to the porter's basement." {
		t.Fatal(r)
	}
	if scene, _ := c.Scene(player); scene.Self.Place != InPortersBasement || scene.Self.Light != DimLight {
		t.Fatal(scene.Text)
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb up to the street." || c.bakery.Entities[player].Placement.Cell != start {
		t.Fatal(r)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	// A reason the game doesn't know, or a host who isn't one, is rejected.
	b := c.bakery
	b.Home.Reason = "lottery"
	if b.Validate() == nil {
		t.Fatal("accepted an unknown reason")
	}
	b.Home.Reason = basementReasons[0].id
	b.Home.Host = "bakery/guest"
	if b.Validate() == nil {
		t.Fatal("accepted the guest as a host")
	}
}

