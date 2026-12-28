// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func buildingTown(t *testing.T, seed int64) (*Coordinator, *Town, Home) {
	t.Helper()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"building", 1}, Themes: []string{ThemeBuilding}}})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, seed, TownLarge, 0, -1, lists)
	b := c.town
	b.now = c.clock.Tick()
	for _, h := range b.Homes {
		if h.Door != "" && !h.Vacant && !h.livesIn(player) && b.mindsBuilding(h.Door, player) != "" {
			withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Outside} })
			if b.buildingAt(player) == h.Door {
				return c, b, h
			}
		}
	}
	t.Fatal("no home to try")
	return nil, nil, Home{}
}

// strike is one blow by the player, kept.
func strike(t *testing.T, b *Town, part string) (string, bool) {
	t.Helper()
	b.now++
	effect, no := b.planBreakPart(player, b.Entities[player], part)
	if no != nil {
		return no.message, false
	}
	e := effect.entity
	b.buildingChanged(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
	b.Entities[player] = e
	return effect.message, true
}

func TestBreakingABuilding(t *testing.T) {
	t.Parallel()
	_, b, home := buildingTown(t, 42)
	owner := b.mindsBuilding(home.Door, player)
	blows := func(part string, strength int) int {
		hits, began := 0, b.now
		defer func() { b.now = began }() // Nobody's at their best after 300 minutes of it.
		for range 300 {
			b.now++
			withTraits(b, player, func(e *SpatialEntity) { e.Strength = strength })
			effect, no := b.planBreakPart(player, b.Entities[player], part)
			if no != nil {
				t.Fatal(no)
			}
			if effect.payload.Value > 0 {
				hits++
			}
		}
		return hits
	}
	weak, strong, window, wall := blows("door", 1), blows("door", 10), blows("window", 5), blows("wall", 5)
	b.Entities["town/test-axe"] = SpatialEntity{Kind: Item, Name: "axe", Portable: true, Placement: Placement{HolderID: player}}
	axe := blows("wall", 5)
	t.Log("of 300 blows: door weak", weak, "strong", strong, "window", window, "wall", wall, "with an axe", axe)
	if weak+30 >= strong || window < 200 || wall >= strong || axe <= wall {
		t.Fatal("the numbers are the wrong way round")
	}

	// Its owner at the scene: they mind, and it's kept until it's put right.
	withTraits(b, owner, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.Trust = Placement{Cell: home.Outside}, false, nil
	})
	withTraits(b, player, func(e *SpatialEntity) { e.Strength = 10 })
	said := ""
	for i := 0; !b.partDown(home.Door, "window"); i++ {
		if said, _ = strike(t, b, "window"); i > 20 {
			t.Fatal("the window won't break")
		}
	}
	t.Log(said)
	if e := b.Entities[owner]; e.Trust[player] >= 0 || len(e.Breakages) != 1 {
		t.Fatal("nobody minded", e.Trust, e.Breakages)
	}
	if line, ok := strike(t, b, "window"); ok || !strings.Contains(line, "already") {
		t.Fatal("broke it twice", line)
	}
	if look := b.buildingLook(home.Door); !strings.Contains(look, "window's broken") {
		t.Fatal(look)
	}
	withTraits(b, owner, func(e *SpatialEntity) { e.Placement = Placement{Cell: home.Entry} })
	if !b.draughty(owner) {
		t.Fatal("no draught")
	}

	// Mending wants the glass, uses it, and puts it right with the owner.
	if _, no := b.planMendPart(player, b.Entities[player], "window"); no == nil {
		t.Fatal("mended with nothing")
	}
	b.Entities["town/test-glass"] = SpatialEntity{Kind: Item, Name: "sheet of glass", Portable: true, Placement: Placement{HolderID: player}}
	if got := b.canMendParts(player); !slices.Equal(got, []string{"window"}) {
		t.Fatal(got)
	}
	for i := 0; b.partDown(home.Door, "window"); i++ {
		b.now += 24 * 60
		effect, no := b.planMendPart(player, b.Entities[player], "window")
		if no != nil || i > 60 {
			t.Fatal(no, i)
		}
		e := effect.entity
		b.buildingChanged(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
		b.Entities[player] = e
		if b.partDown(home.Door, "window") {
			if _, no := b.planMendPart(player, b.Entities[player], "window"); no == nil {
				t.Fatal("twice in a day")
			}
		}
	}
	if !b.Entities["town/test-glass"].Gone || len(b.Entities[owner].Breakages) != 0 || b.partOf(home.Door, "window").Condition != conditionWhole {
		t.Fatal("not put right", b.Entities["town/test-glass"], b.Entities[owner].Breakages)
	}
}

// A shop with its door down is open to anybody; the yard sees to what's
// broken; and without the pack there's none of it.
func TestABrokenShopDoor(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 44) // With a builder's yard.
	var shop *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door != "" && !b.notShop(bz) && !b.openAt(bz, b.now) && !b.employedAt(bz, player) {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Fatal("nothing's shut")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: shop.Outside} })
	if _, no := b.enterBusiness(player, b.Entities[player], shop); no == nil || no.code != "locked" || !b.lockedTo(shop.Door, player) {
		t.Fatal("not locked", no)
	}
	b.keepPart(shop.Door, "door", BrokenPart{Condition: conditionBroken, By: player, Tick: b.now})
	if b.lockedTo(shop.Door, player) {
		t.Fatal("a broken door still locks")
	}
	if _, no := b.enterBusiness(player, b.Entities[player], shop); no != nil && no.code == "locked" {
		t.Fatal(no)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if again, err := RestoreTown(data, "town", c.clock); err != nil || !again.partDown(shop.Door, "door") {
		t.Fatal("the save lost it", err)
	}
	for i := range b.Businesses { // A town of its own seed may have no yard.
		if b.serviceKind(&b.Businesses[i]) == "builders-yard" {
			break
		} else if i == len(b.Businesses)-1 {
			t.Fatal("no builder's yard to send: choose another seed")
		}
	}
	b.Repair = nil
	b.postRepair(tickAt(3, openingMinute))
	if r := b.Repair; r == nil || r.Door != shop.Door || r.Part != "door" || !strings.Contains(b.repairWords("order"), "door") {
		t.Fatal("the yard hasn't heard", r)
	}
	b.Repair.Left = 1
	b.finishYardTurn(Event{ActorID: b.businessOn(b.Repair.Floor).Worker, Tick: b.now, Payload: EventPayload{Body: "fixed"}})
	if b.partDown(shop.Door, "door") {
		t.Fatal("the yard's job left it broken")
	}

	plain := townWith(t, 42, TownVillage, 0, 0, nil).town
	if _, no := plain.planBreakPart(player, plain.Entities[player], "door"); no == nil {
		t.Fatal("broke a door without the pack")
	}
}

// Whoever's window was put through keeps it in mind, and the town still saves.
func TestABrokenWindowIsKeptInASave(t *testing.T) {
	t.Parallel()
	c, b, h := buildingTown(t, 42)
	owner := b.mindsBuilding(h.Door, player)
	b.keepPart(h.Door, "window", BrokenPart{Condition: conditionBroken, By: player, Tick: b.now})
	b.keepBreakage(owner, partKey(h.Door, "window"), &Breakage{By: player, Name: "window", Cost: 1})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("it doesn't come back")
	}
}
