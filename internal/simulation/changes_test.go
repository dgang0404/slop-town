// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// changingTown is a sized town with the player beside the open crate, inside
// the workplace, where the baker works.
func changingTown(t *testing.T) *Coordinator {
	t.Helper()
	c := townWith(t, stockedSeed(t), TownVillage, 0, 0, nil)
	b := c.town
	crate := b.Entities[b.supplyHolderID()]
	crate.Open = true
	b.Entities[b.supplyHolderID()] = crate
	moveTo(b, "town/player", crate.Placement)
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
	strong := c.town.Entities[workerID(t, c.town, 1)].Strength >= c.town.stockWeight()
	waitMinutes(t, c, 3*minutesPerDay+12*60, "days")
	b := c.town
	if !b.Entities["town/stock"].Gone || b.Entities[b.firstMaker()].BakedDay != 4 {
		t.Fatal("the first sack wasn't used up", b.Entities["town/stock"], b.Entities[b.firstMaker()].BakedDay)
	}
	if strong != b.hasStoredStock() {
		t.Fatal("a strong porter didn't restock, or a weak one did", strong)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
	}
	// In today's workplace, without a town, flour lasts for ever.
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
	waitMinutes(t, c, b.numberOf("town/mint/sprig-1", wiltMinutes)-2, "fresh")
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

func TestKnockedDownErrandGiver(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, brawlPack(t))
	b := c.town
	giver := b.TownsfolkID(1)
	q := Quest{ID: "errand-2-1", Giver: giver, Day: 2, Want: "street-food", Reason: reasonWork, Dropped: true}
	b.Quests = append(b.Quests, q)
	withTraits(b, giver, func(e *SpatialEntity) { e.Hurt = downAt })
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("save lost an old errand")
	}
	q.Giver = "absent"
	if b.validErrand(q) == nil {
		t.Fatal("accepted a missing giver")
	}
}
