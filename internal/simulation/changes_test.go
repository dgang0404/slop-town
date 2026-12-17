// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// changingTown is a sized town with the player beside the open crate, inside
// the bakery, where the baker works.
func changingTown(t *testing.T) *Coordinator {
	t.Helper()
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	b := c.town
	crate := b.Entities[b.supplyHolderID()]
	crate.Open = true
	b.Entities[b.supplyHolderID()] = crate
	beside := crate.Placement.Cell
	beside.Y++
	moveTo(b, "town/player", Placement{Cell: beside})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

func waitMinutes(t *testing.T, c *Coordinator, minutes int, label string) {
	t.Helper()
	for i := range minutes {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint(label, "-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r)
		}
	}
}

// Each day's baking uses a measure of flour; three days empty a sack, and it
// is gone. A strong porter then brings another.
func TestFlourIsUsedUp(t *testing.T) {
	t.Parallel()
	c := changingTown(t)
	strong := c.town.Entities[c.town.firstWorker("porter")].Strength >= c.town.stockWeight()
	waitMinutes(t, c, 3*minutesPerDay+12*60, "days")
	b := c.town
	if !b.Entities["town/stock"].Gone || b.Entities[b.firstWorker("baker")].BakedDay != 4 {
		t.Fatal("the first sack wasn't used up", b.Entities["town/stock"], b.Entities[b.firstWorker("baker")].BakedDay)
	}
	if strong != b.hasStoredStock() {
		t.Fatal("a strong porter didn't restock, or a weak one did", strong)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
	}
	// In today's bakery, without a town, flour lasts for ever.
	plain := fullCrateTown(t, 5)
	waitMinutes(t, plain, 2*minutesPerDay, "plain")
	if plain.town.Entities["town/stock"].Gone {
		t.Fatal("flour was used up in a town made before changes")
	}
}

// A picked sprig wilts a day later, in whoever's hands, and is gone.
func TestASprigWilts(t *testing.T) {
	t.Parallel()
	c := changingTown(t)
	waitMinutes(t, c, 1, "start") // A sprig is picked on some minute of play, never before it.
	b := c.town
	b.Entities["town/mint/sprig-1"] = SpatialEntity{Kind: Item, Name: "mint sprig", Portable: true, PickedTick: c.clock.Tick(),
		Placement: Placement{HolderID: "town/player"}}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	waitMinutes(t, c, wiltMinutes-2, "fresh")
	if c.town.Entities["town/mint/sprig-1"].Gone {
		t.Fatal("wilted early")
	}
	waitMinutes(t, c, 2, "wilt")
	sprig := c.town.Entities["town/mint/sprig-1"]
	if !sprig.Gone || sprig.Placement != (Placement{}) || sprig.Name != "mint sprig" {
		t.Fatal(sprig)
	}
	scene, _ := (State{Clock: c.clock, Town: c.town}).Scene(c.scope, "town/player")
	if strings.Contains(scene.Text, "sprig") {
		t.Fatal("a wilted sprig is still seen", scene.Text)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// Each morning a few people may want something; asking hears it, bringing it
// pleases them, and a request nobody brings is dropped after three days.
func TestRequestsComeAndGo(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := changingTown(t)
	b := c.town
	baker := b.firstWorker("baker")
	// Over a few mornings, requests appear from the seed.
	made := 0
	for day := int64(1); day <= 6; day++ {
		b.morningErrands(day)
	}
	for _, q := range b.Quests {
		if q.isErrand() {
			made++
		}
	}
	if made == 0 {
		t.Fatal("no requests in six mornings")
	}
	// Six mornings on, the early ones nobody brought are dropped.
	for _, q := range b.Quests {
		if q.isErrand() && q.Day <= 3 && !q.Dropped {
			t.Fatal("an old request wasn't dropped", q)
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// The baker wants the workplace's tool: asking hears it, and bringing it pleases them.
	c = changingTown(t)
	b = c.town
	tool := b.Entities[b.startingUtensilID()].Name // A rolling pin at a bakery (furnishings.sql).
	b.ErrandsDay = 1
	b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: baker, Want: "starting-utensil", Day: 1})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	moveTo(b, player, b.Entities[baker].Placement) // Beside them at work (workplace_floor.go).
	if reply := askForHelp(t, c, player, baker, "ask"); !strings.Contains(reply, "If you could bring me a "+tool+", I'd be ever so grateful.") {
		t.Fatal(reply)
	}
	if tasks := c.town.OpenTasks(player); len(tasks) != 1 || tasks[0] != named(b, "Bring the baker a "+tool+".") {
		t.Fatal(tasks)
	}
	moveTo(c.town, player, Placement{Cell: c.town.dutySpot("supplies")}) // Beside the crate.
	if r := take(c, b.startingUtensilID(), "take"); r.Status != "accepted" {
		t.Fatal(r)
	}
	moveTo(c.town, baker, c.town.Entities[player].Placement)
	liked := c.town.Entities[baker].Affection[player]
	r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: b.startingUtensilID(), Container: baker}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "smiles. “Thank you, that's just what I needed.”") {
		t.Fatal(r)
	}
	b = c.town
	if q := b.Quests[len(b.Quests)-1]; q.DoneBy != player || b.Entities[baker].Affection[player] <= liked || len(b.OpenTasks(player)) != 0 {
		t.Fatal(q, b.Entities[baker].Affection)
	}
	moveTo(c.town, player, c.town.Entities[baker].Placement) // The baker gets on with their work.
	if reply := askForHelp(t, c, player, baker, "again"); !strings.Contains(reply, "Thank you again for the "+tool+".") {
		t.Fatal(reply)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// A tampered change is rejected.
func TestBrokenChangeIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"gone but here":  func(b *Town) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.Gone = true }) },
		"measured spoon": func(b *Town) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.Measures = 2 }) },
		"too much stock": func(b *Town) {
			withTraits(b, "town/stock", func(e *SpatialEntity) { e.Measures = b.Stock.DaysMost + 1 })
		},
		"picked spoon": func(b *Town) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.PickedTick = 3 }) },
		"gone baker": func(b *Town) {
			withTraits(b, b.firstWorker("baker"), func(e *SpatialEntity) { e.Gone, e.Placement = true, Placement{} })
		},
		"request with gift": func(b *Town) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1, Reward: b.startingUtensilID()})
		},
		"two requests out": func(b *Town) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1},
				Quest{ID: "errand-1-2", Giver: b.firstWorker("baker"), Want: "mint-sprig", Day: 1})
		},
		"done and dropped": func(b *Town) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1, Dropped: true, DoneBy: "town/player", Told: []string{"town/player"}})
		},
	} {
		b := changingTown(t).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
