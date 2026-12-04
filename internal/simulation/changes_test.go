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
	b := c.bakery
	crate := b.Entities[b.supplyHolderID()]
	crate.Open = true
	b.Entities[b.supplyHolderID()] = crate
	beside := crate.Placement.Cell
	beside.Y++
	moveTo(b, "bakery/player", Placement{Cell: beside})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

func waitMinutes(t *testing.T, c *Coordinator, minutes int, label string) {
	t.Helper()
	for i := range minutes {
		if r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint(label, "-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r)
		}
	}
}

// Each day's baking uses a measure of flour; three days empty a sack, and it
// is gone. A strong porter then brings another.
func TestFlourIsUsedUp(t *testing.T) {
	c := changingTown(t)
	strong := c.bakery.Entities[c.bakery.firstWorker("porter")].Strength >= flourSackWeight
	waitMinutes(t, c, 3*minutesPerDay+12*60, "days")
	b := c.bakery
	if !b.Entities["bakery/flour"].Gone || b.Entities[b.firstWorker("baker")].BakedDay != 4 {
		t.Fatal("the first sack wasn't used up", b.Entities["bakery/flour"], b.Entities[b.firstWorker("baker")].BakedDay)
	}
	if strong != b.hasStoredFlour() {
		t.Fatal("a strong porter didn't restock, or a weak one did", strong)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
	}
	// In today's bakery, without a town, flour lasts for ever.
	plain := crateTown(t, 5)
	waitMinutes(t, plain, 2*minutesPerDay, "plain")
	if plain.bakery.Entities["bakery/flour"].Gone {
		t.Fatal("flour was used up in a town made before changes")
	}
}

// A picked sprig wilts a day later, in whoever's hands, and is gone.
func TestASprigWilts(t *testing.T) {
	c := changingTown(t)
	waitMinutes(t, c, 1, "start") // A sprig is picked on some minute of play, never before it.
	b := c.bakery
	b.Entities["bakery/mint/sprig-1"] = SpatialEntity{Kind: Item, Name: "mint sprig", Portable: true, PickedTick: c.clock.Tick(),
		Placement: Placement{HolderID: "bakery/player"}}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	waitMinutes(t, c, wiltMinutes-2, "fresh")
	if c.bakery.Entities["bakery/mint/sprig-1"].Gone {
		t.Fatal("wilted early")
	}
	waitMinutes(t, c, 2, "wilt")
	sprig := c.bakery.Entities["bakery/mint/sprig-1"]
	if !sprig.Gone || sprig.Placement != (Placement{}) || sprig.Name != "mint sprig" {
		t.Fatal(sprig)
	}
	scene, _ := (State{Clock: c.clock, Bakery: c.bakery}).Scene(c.scope, "bakery/player")
	if strings.Contains(scene.Text, "sprig") {
		t.Fatal("a wilted sprig is still seen", scene.Text)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("doesn't restore")
	}
}

// Each morning a few people may want something; asking hears it, bringing it
// pleases them, and a request nobody brings is dropped after three days.
func TestRequestsComeAndGo(t *testing.T) {
	const player = "bakery/player"
	c := changingTown(t)
	b := c.bakery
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
	// The baker wants the spoon: asking hears it, and bringing it pleases them.
	c = changingTown(t)
	b = c.bakery
	b.ErrandsDay = 1
	b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: baker, Want: "starting-utensil", Day: 1})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if reply := askForHelp(t, c, player, baker, "ask"); !strings.Contains(reply, "If you could bring me a spatula, I'd be ever so grateful.") {
		t.Fatal(reply)
	}
	if tasks := c.bakery.OpenTasks(player); len(tasks) != 1 || tasks[0] != "Bring the baker a spatula." {
		t.Fatal(tasks)
	}
	if r := take(c, b.startingUtensilID(), "take"); r.Status != "accepted" {
		t.Fatal(r)
	}
	liked := c.bakery.Entities[baker].Affection[player]
	r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: b.startingUtensilID(), Container: baker}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "smiles. “Thank you, that's just what I needed.”") {
		t.Fatal(r)
	}
	b = c.bakery
	if q := b.Quests[len(b.Quests)-1]; q.DoneBy != player || b.Entities[baker].Affection[player] <= liked || len(b.OpenTasks(player)) != 0 {
		t.Fatal(q, b.Entities[baker].Affection)
	}
	moveTo(c.bakery, player, c.bakery.Entities[baker].Placement) // The baker gets on with their work.
	if reply := askForHelp(t, c, player, baker, "again"); !strings.Contains(reply, "Thank you again for the spatula.") {
		t.Fatal(reply)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("doesn't restore")
	}
}

// A tampered change is rejected.
func TestBrokenChangeIsRejected(t *testing.T) {
	for name, breakIt := range map[string]func(*Bakery){
		"gone but here":  func(b *Bakery) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.Gone = true }) },
		"measured spoon": func(b *Bakery) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.Measures = 2 }) },
		"too much flour": func(b *Bakery) { withTraits(b, "bakery/flour", func(e *SpatialEntity) { e.Measures = 4 }) },
		"picked spoon":   func(b *Bakery) { withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.PickedTick = 3 }) },
		"gone baker": func(b *Bakery) {
			withTraits(b, b.firstWorker("baker"), func(e *SpatialEntity) { e.Gone, e.Placement = true, Placement{} })
		},
		"request with gift": func(b *Bakery) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1, Reward: b.startingUtensilID()})
		},
		"two requests out": func(b *Bakery) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1},
				Quest{ID: "errand-1-2", Giver: b.firstWorker("baker"), Want: "mint-sprig", Day: 1})
		},
		"done and dropped": func(b *Bakery) {
			b.Quests = append(b.Quests, Quest{ID: "errand-1-1", Giver: b.firstWorker("baker"), Want: "starting-utensil", Day: 1, Dropped: true, DoneBy: "bakery/player", Told: []string{"bakery/player"}})
		},
		"older town": func(b *Bakery) {
			b.ContentVersion = familyVersion
			withTraits(b, "bakery/flour", func(e *SpatialEntity) { e.Measures = 2 })
		},
	} {
		b := changingTown(t).bakery
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
