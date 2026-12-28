package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// The hospital and the shelter always stand; the workplace, the hall and the
// station can come down, and the town gets on without them until they're back.
func TestTownPlacesComeDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	for _, kind := range []string{"hospital", shelterKind} {
		bz := b.publicPlace(kind)
		if bz == nil {
			t.Fatal("no", kind)
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: bz.Outside} })
		door, _ := b.ruinAt(player, b.shopName(bz))
		if _, no := b.planTakeDown(player, b.Entities[player], b.shopName(bz)); door != bz.Door || no == nil {
			t.Fatal(kind, "can come down, or isn't where it is:", door, bz.Door)
		} else {
			t.Log(no.message)
		}
		if homes, shop := b.ruinPlace(bz.Door); len(homes) > 0 || shop != nil {
			t.Fatal(kind, "can come down")
		}
	}
	work, hall, station := b.workplaceEntry(), b.hall(), b.station()
	if work == nil || hall == nil || station == nil {
		t.Fatal("no workplace, hall or station")
	}
	crew := b.ruinStaff(work)
	if len(crew) == 0 {
		t.Fatal("nobody works at the workplace")
	}
	held := b.TownsfolkID(1)
	for n := 1; b.isChild(held) || b.worksShifts(held); n++ {
		held = b.TownsfolkID(n)
	}
	withTraits(b, held, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt, e.Seated = Placement{Cell: b.lockUp()}, false, 0, false
		e.HeldUntil = b.now + 600
	})
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: work.Outside} })
	if door, _ := b.ruinAt(player, ruinHouse); door == work.Door {
		t.Fatal("asked for a house, and it's the workplace")
	} else {
		t.Log("the house there:", door)
	}
	var floors []string
	for _, bz := range []*Business{work, hall, station} {
		homes, shop := b.ruinPlace(bz.Door)
		if shop != bz {
			t.Fatal(b.shopName(bz), "can't come down")
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: bz.Outside} })
		if effect, no := b.planTakeDown(player, b.Entities[player], b.shopName(bz)); no != nil || effect.payload.Target != bz.Door {
			t.Fatal(b.shopName(bz), no, effect.payload.Target, bz.Door)
		}
		if _, others := b.ruinAt(player, ""); len(others) > 0 {
			if _, no := b.planTakeDown(player, b.Entities[player], ""); no == nil {
				t.Fatal("guessed which one was meant")
			} else {
				t.Log(no.message)
			}
		}
		b.keepRuin(bz.Door, &Ruin{By: player, Need: 400, Goes: 400, Last: 3, Down: 3, Up: 1})
		b.comeDown(homes, bz, player)
		floors = append(floors, bz.FloorID)
	}
	if b.Entities[held].HeldUntil != 0 || b.Entities[held].Placement.Cell != station.Outside {
		t.Fatal("still held in a cell that's gone")
	}
	if b.workplaceOpen(b.now) || b.openAt(hall, b.now) || b.kitchenServing(tickAt(3, int64(b.number(kitchenNoon)))) {
		t.Fatal("open for business")
	}
	for _, id := range crew {
		if id != player && !b.offWork(id, 3) {
			t.Fatal(id, "is expected at work")
		}
	}
	for day := int64(1); day <= 28; day++ {
		if b.meetingDay(day) {
			t.Fatal("the council meets in the rubble")
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	helped := map[string]bool{}
	for minute := 0; minute < 2*60; minute++ {
		if result := c.Submit(player, spatialProposal(c, fmt.Sprint("down-", minute), ActionWait, ActionArgs{})); result.Status != "accepted" {
			t.Fatal(minute, result)
		}
		b := c.town
		for _, floor := range floors {
			if in := b.peopleOn(floor); len(in) > 0 {
				t.Fatal(in, "in the rubble of", b.shopName(b.businessOn(floor)), "at", b.ClockMinute(c.clock.Tick()))
			}
		}
		for id, e := range b.Entities {
			if id != player && e.BusyWith == ActionTakeDown {
				helped[id] = true
			}
		}
	}
	t.Log(len(helped), "came to help;", len(crew), "work at the workplace")
	if !slices.ContainsFunc(crew, func(id string) bool { return helped[id] }) && !b.comesToRuin(crew, 3) {
		t.Log("none of the workplace's own made up their minds to that day")
	} else if len(helped) == 0 {
		t.Fatal("nobody came, though some meant to")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
	b = c.town
	for _, floor := range floors {
		b.standAgain(b.businessOn(floor).Door)
	}
	if b.shopDown(b.hall()) || b.shopDown(b.station()) || !b.workplaceOpen(tickAt(4, 11*60)) {
		t.Fatal("not back as they were")
	}
}

// The basement goes with the house over it: whoever's staying there gets out
// and has the shelter till it's back, and the house's own people wait for it.
func TestABasementComesDownWithItsHouse(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"building", 1}, Themes: []string{ThemeBuilding}}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := fullTown(TownSetup{Difficulty: SuperHard, Content: lists}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	under := b.Home
	if under == nil || under.Kind != basementHome || under.Host == "" {
		t.Fatal("no basement", under)
	}
	host := under.Host
	house := b.homeOf(host)
	door := b.ruinDoor(house.Door)
	homes, shop := b.ruinPlace(door)
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	withTraits(b, player, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt, e.Seated = Placement{Cell: under.Entry}, false, 0, false
	})
	if !b.hosts(homes...) || b.homeRuined(player) {
		t.Fatal("whose basement is it", host)
	}
	b.keepRuin(door, &Ruin{By: b.TownsfolkID(1), Need: 12, Goes: 12, Last: 3, Down: 3})
	b.comeDown(homes, shop, b.TownsfolkID(1))
	if e := b.Entities[player]; e.Placement.Cell != under.Outside || !b.homeRuined(player) || !b.shelterGuest(player) {
		t.Fatal("still down there", e.Placement)
	}
	if _, no := b.goHome(player, b.Entities[player]); no == nil {
		t.Fatal("went home to rubble")
	} else {
		t.Log(no.message)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	for day := int64(4); b.ruined(door); day++ {
		if day > 40 {
			t.Fatal("never put back", b.Ruins)
		}
		b.now = tickAt(day, 10*60)
		b.ruinRounds(day)
		if b.homeOf(host) != house {
			t.Fatal("the family upstairs moved, and left a basement under nobody")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(day, err)
		}
	}
	if b.homeRuined(player) {
		t.Fatal("the basement isn't back")
	}
}

// comesToRuin reports whether any of these make up their mind to help that day.
func (b *Town) comesToRuin(who []string, day uint64) bool {
	return slices.ContainsFunc(who, func(id string) bool {
		e := b.Entities[id]
		return id != b.playerID() && b.check("ruin/comes/"+id, day, comesAt, modifier(e.Careful), modifier(e.Warm))
	})
}
