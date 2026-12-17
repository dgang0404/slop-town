// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const visitor = "town/visitor"

// deathPack is a pack that switches on the death theme and nothing else.
func deathPack() Pack { return Pack{Ref: PackRef{"mystery", 1}, Themes: []string{ThemeDeath}} }

// deadVisitorTown is a crate town made with the death theme, with a dead
// visitor lying on a free floor cell beside the player.
func deadVisitorTown(t *testing.T) *Coordinator {
	t.Helper()
	c := fullCrateTown(t, 5)
	b := c.town
	lists, err := ComposeContent([]Pack{deathPack()})
	if err != nil {
		t.Fatal(err)
	}
	lists.Businesses = b.businessList() // The town's own places, as a pack made with the town keeps them (street_business.go).
	b.Content = lists
	at := b.Entities["town/player"].Placement.Cell
	for _, step := range []CellPosition{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		cell := at
		cell.X, cell.Y = at.X+step.X, at.Y+step.Y
		free := b.isFloorCell(cell)
		for _, e := range b.Entities {
			if e.Placement.HolderID == "" && e.Placement.Cell == cell {
				free = false
			}
		}
		if free {
			b.Entities[visitor] = SpatialEntity{Name: "visitor", Kind: Actor, Dead: true, Placement: Placement{Cell: cell}, LowAt: 2, GoodAt: 2} // Spirit lines, as everyone in a full town has.
			break
		}
	}
	if _, ok := b.Entities[visitor]; !ok {
		t.Fatal("no free cell beside the player")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

// Only a town made with a pack that switches on the death theme can have a
// dead character, and for now only someone who doesn't live in town.
func TestDeathIsModOnly(t *testing.T) {
	t.Parallel()
	c := deadVisitorTown(t)
	if !restores(t, c.town, c) {
		t.Fatal("a town with a dead visitor doesn't restore")
	}
	for name, breakIt := range map[string]func(*Town){
		"base town":     func(b *Town) { b.Content = nil },
		"no theme":      func(b *Town) { b.Content.Themes = nil },
		"dead resident": func(b *Town) { withTraits(b, "town/guest", func(e *SpatialEntity) { e.Dead = true }) },
		"dead player":   func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Dead = true }) },
		"dead spoon": func(b *Town) {
			id := b.startingUtensilID()
			if _, ok := b.Entities[id]; !ok {
				id = url.PathEscape(b.WorldID) + "/spoon"
			}
			withTraits(b, id, func(e *SpatialEntity) { e.Dead = true })
		},
		"dead, seated":  func(b *Town) { withTraits(b, visitor, func(e *SpatialEntity) { e.Seated = true }) },
		"unknown theme": func(b *Town) { b.Content.Themes = []string{"death", "dragons"} },
		"theme twice":   func(b *Town) { b.Content.Themes = []string{"death", "death"} },
	} {
		b := deadVisitorTown(t).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	// Themes from several packs are joined, once each.
	second := deathPack()
	second.Ref.ID = "second"
	if lists, err := ComposeContent([]Pack{deathPack(), second}); err != nil || !slices.Equal(lists.Themes, []string{ThemeDeath}) {
		t.Fatal(lists, err)
	}
	if _, err := ComposeContent([]Pack{{Ref: PackRef{"odd", 1}, Themes: []string{"dragons"}}}); err == nil {
		t.Fatal("an unknown theme was accepted")
	}
	if lists, err := ComposeContent(nil); err != nil || lists.Themes != nil {
		t.Fatal("the base game has a theme", lists, err)
	}
}

// The dead are seen lying still and found not breathing; they don't act,
// perceive or remember, and can't be talked to or handed anything.
func TestTheDeadLieStill(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := deadVisitorTown(t)
	b := c.town
	if r := take(c, "town/workplace-1/tool", "spoon"); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "look", ActionExamine, ActionArgs{Target: visitor})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You find the visitor lying still") || !strings.Contains(r.Message, "They aren't breathing.") {
		t.Fatal(r)
	}
	scene, err := (State{Clock: c.clock, Town: c.town}).Scene(c.scope, player)
	if err != nil || !strings.Contains(scene.Text, "You see the visitor lying still") || scene.Details[visitor].Expression != "" {
		t.Fatal(scene.Text, err)
	}
	if choices, err := b.DialogueChoices(c.scope, player, visitor); err != nil || len(choices) != 0 {
		t.Fatal("the dead can be talked to", choices, err)
	}
	if r := c.Submit(player, spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: visitor})); r.Code != "target_unavailable" {
		t.Fatal("introduced to the dead", r)
	}
	if r := c.Submit(player, spatialProposal(c, "gift", ActionGive, ActionArgs{Target: "town/workplace-1/tool", Container: visitor})); r.Message != "You need someone within reach to give it to." {
		t.Fatal("handed something to the dead", r)
	}
	if r := c.Submit(visitor, spatialProposal(c, "rise", ActionWait, ActionArgs{})); r.Status != "rejected" || r.Code != "actor_unavailable" {
		t.Fatal("the dead acted", r)
	}
	// A dropped spoon clatters right beside them, and they hear nothing.
	if r := c.Submit(player, spatialProposal(c, "drop", ActionDrop, ActionArgs{Target: "town/workplace-1/tool"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for i := range 30 {
		c.Submit(player, spatialProposal(c, "wait-"+string(rune('a'+i)), ActionWait, ActionArgs{}))
	}
	if len(c.town.Notebooks[visitor]) != 0 {
		t.Fatal("the dead remembered", c.town.Notebooks[visitor])
	}
	for _, e := range c.History() {
		if e.ActorID == visitor {
			t.Fatal("the dead have an event", e)
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// In a town made with the death theme, a townsperson can die, and the town
// carries on without them: nobody acts for them, the shop they worked in
// stays shut, a request they had out is dropped, and everyone else goes
// about their day.
func TestTheTownCarriesOn(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{deathPack()})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 42, TownTown, 0, -1, lists)
	b := c.town
	bz := &b.Businesses[0]
	dead := bz.Worker
	withTraits(b, dead, func(e *SpatialEntity) { e.Dead = true })
	b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: dead, Want: "mint-sprig", Day: 1})
	b.ErrandsDay = 0
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	others := 0
	for minute := range 11 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		now := c.town
		if now.openAt(&now.Businesses[0], c.clock.Tick()) {
			t.Fatal("a dead worker's shop opened at minute", minute)
		}
		for n := 1; n <= now.townsfolkCount(); n++ {
			if id := now.TownsfolkID(n); now.Entities[id].Placement.Cell.FloorID == bz.FloorID {
				t.Fatal(id, "got into a shut shop")
			}
		}
	}
	for _, e := range c.History() {
		if e.ActorID == dead && e.Engine != "town" {
			t.Fatal("the dead acted:", e.Kind)
		}
		if b.isTownsfolk(e.ActorID) && e.Kind == "actor_went_out" {
			others++
		}
	}
	b = c.town
	if others == 0 {
		t.Fatal("nobody else went out")
	}
	for _, q := range b.Quests {
		if q.ID == "errand-1-1" && !q.Dropped {
			t.Fatal("a dead person's request wasn't dropped")
		}
	}
	census := b.Census()
	for _, r := range census {
		if r.ID == dead && !r.Dead {
			t.Fatal("the census doesn't say they died")
		}
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
	}
	// Without the theme, the same death is rejected.
	plain := townWith(t, 42, TownTown, 0, -1, nil).town
	withTraits(plain, dead, func(e *SpatialEntity) { e.Dead = true })
	if plain.Validate() == nil {
		t.Fatal("a death in a town without the theme was accepted")
	}
}
