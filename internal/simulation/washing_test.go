// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// atHomeAwake puts the player by their own front door, up and free.
func atHomeAwake(t *testing.T, c *Coordinator) CellPosition {
	t.Helper()
	withTraits(c.town, player, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt = Placement{Cell: c.town.homeOf(player).Entry}, false, 0
		e.ToiletBy, e.ToiletWorse = 0, 0
	})
	cell, ok := c.town.washstandFor(player)
	if !ok {
		t.Fatal("nowhere to wash at home")
	}
	return cell
}

// untilDone submits an action again and again, as the terminal does, until it
// isn't a walk any more.
func untilDone(t *testing.T, c *Coordinator, action ActionKind, args ActionArgs) (Result, int) {
	t.Helper()
	for n := range 60 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint(action, args.Body, c.clock.Tick(), n), action, args))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if !r.ContinueWalk {
			return r, n + 1
		}
	}
	t.Fatal("never done")
	return Result{}, 0
}

// There's a washstand wherever there's a toilet with room by it, and every
// home and workplace can still be walked round.
func TestWashstandsStandByTheToilet(t *testing.T) {
	t.Parallel()
	b := townWith(t, 3, TownTown, 0, -1, nil).town
	homes, stands := 0, 0
	for i := range b.Homes {
		homes++
		if e, ok := b.Entities[washstandID(b.Homes[i].FloorID)]; ok {
			stands++
			if e.CloseDetail == "" || strings.ContainsAny(e.Name+e.CloseDetail, "{}") {
				t.Fatal(e.Name, e.CloseDetail)
			}
		}
		if word := b.bathWord(&b.Homes[i]); word == "" || strings.ContainsAny(word, "{}") {
			t.Fatal(word)
		}
	}
	if stands != homes {
		t.Error("homes with nowhere to wash:", homes-stands)
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if _, ok := b.Entities[washstandID(bz.FloorID)]; !ok && !b.isGraveyard(bz) {
			t.Error("nowhere to wash in", bz.FloorID)
		}
	}
	trades, err := lexicon.StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range messyKinds {
		if !slices.ContainsFunc(trades, func(k catalog.StreetBusiness) bool { return k.ID == kind }) {
			t.Error("no such trade:", kind)
		}
	}
}

// A game from when there were toilets and no washstands gets them.
func TestAnOldGameGetsItsWashstands(t *testing.T) {
	t.Parallel()
	c := townWith(t, 3, TownVillage, 0, -1, nil)
	had := map[string]SpatialEntity{}
	for id, e := range c.town.Entities {
		if strings.HasSuffix(id, "/washstand") {
			had[id] = e
			delete(c.town.Entities, id)
		}
	}
	for _, id := range washingPhraseIDs {
		delete(c.town.Phrases, id)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	back, err := RestoreTown(data, c.town.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range had {
		if got := back.Entities[id]; got.Placement != e.Placement || got.Name == "" {
			t.Errorf("%s: %+v, not %+v", id, got, e)
		}
	}
}

func TestWashingHandsAndTheOffer(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	at := atHomeAwake(t, c)
	withTraits(c.town, player, func(e *SpatialEntity) { e.HandsDirty = 1 })
	var food string
	for _, id := range slices.Sorted(maps.Keys(c.town.Entities)) {
		if e := c.town.Entities[id]; e.Food && !e.Gone {
			food = id
			break
		}
	}
	withTraits(c.town, food, func(e *SpatialEntity) { e.Placement, e.ForSale = Placement{HolderID: player}, "" })
	offer := c.town.phrase("wash-offer", "")
	if said := c.town.washOffer(player, c.town.Entities[player]); !strings.Contains(said, offer) {
		t.Fatal("no offer before a meal", said)
	}
	r, steps := untilDone(t, c, ActionWash, ActionArgs{})
	e := c.town.Entities[player]
	if steps < 2 || e.handsWantWashing() || e.HandsWashed == 0 || !inReach(e.Placement.Cell, at) || !strings.Contains(r.Message, "You wash your hands.") {
		t.Fatal(steps, r.Message, e.Placement)
	}
	b := *c.town
	b.now = c.clock.Tick()
	if said := b.washOffer(player, e); said != "" {
		t.Fatal("offered again:", said)
	}
	// Out in the street there's nowhere to.
	withTraits(c.town, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: c.town.homeOf(player).Outside} })
	for _, action := range []ActionKind{ActionWash, ActionBathe, ActionMirror} {
		if r := c.Submit(player, spatialProposal(c, "out-"+string(action), action, ActionArgs{})); r.Status == "accepted" {
			t.Error(action, r.Message)
		}
	}
}

// A bath takes its minutes, does someone good once a day, and survives a save.
func TestABath(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	atHomeAwake(t, c)
	from := c.clock.Tick()
	r, _ := untilDone(t, c, ActionBathe, ActionArgs{})
	e := c.town.Entities[player]
	if took := c.clock.Tick() - from; took < 9 || e.BathedDay == 0 || e.Pleased == 0 || !strings.Contains(r.Message, "You dry off") {
		t.Fatal(took, e.BathedDay, e.Pleased, r.Message)
	}
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if back, err := RestoreTown(data, "town", c.clock); err != nil || back.Entities[player].BathedDay != e.BathedDay {
		t.Fatal(err)
	}
	pleased := e.Pleased
	untilDone(t, c, ActionBathe, ActionArgs{})
	if c.town.Entities[player].Pleased > pleased {
		t.Fatal("a second bath lifted them again")
	}
}

// The mirror tells someone their own look and no number, and what they feel
// about it comes once a day.
func TestTheMirror(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	atHomeAwake(t, c)
	r, _ := untilDone(t, c, ActionMirror, ActionArgs{})
	// One part of the look, not the whole of it (owner, 22 December 2026).
	shown := 0
	for _, line := range c.town.looks(player) {
		if strings.Contains(r.Message, line) {
			shown++
		}
	}
	if shown != 1 || strings.ContainsAny(r.Message, "0123456789{}") || c.town.Entities[player].MirrorDay == 0 {
		t.Fatal(shown, r.Message)
	}
	was := c.town.Entities[player]
	r, _ = untilDone(t, c, ActionMirror, ActionArgs{Body: "tidy"})
	if e := c.town.Entities[player]; e.Pleased > was.Pleased || e.Embarrassed > was.Embarrassed {
		t.Fatal("felt it twice in a day")
	}
	p := spatialProposal(c, "by-name", ActionUse, ActionArgs{Target: "mirror"})
	p.ByName = true
	r = c.Submit(player, p)
	shown = 0
	for _, line := range c.town.looks(player) {
		if strings.Contains(r.Message, line) {
			shown++
		}
	}
	if r.Status != "accepted" || shown != 1 {
		t.Fatal("look in the mirror:", r.Status, shown, r.Message)
	}
	// Over many people and days, most think little of it, and some do.
	b, felt := c.town, map[int]int{}
	for _, id := range b.Residents() {
		for day := range int64(30) {
			e := b.Entities[id]
			e.MirrorDay = 0
			felt[b.sawSelf(id, &e, day*24*60+600, false)]++
		}
	}
	if felt[1] == 0 || felt[-1] == 0 || felt[0] < felt[1] || felt[1] < felt[-1] {
		t.Fatal(felt)
	}
}

// Townsfolk wash by the same rules, the careful more than the easygoing, and
// nobody misses breakfast or work over it.
func TestTownsfolkWash(t *testing.T) {
	t.Parallel()
	c := townWith(t, 5, TownVillage, 0, -1, nil)
	washed, bathed, looked := map[string]bool{}, map[string]bool{}, map[string]bool{}
	washDays, lookDays := map[string]bool{}, map[string]bool{}
	for range 2 * 24 * 60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		for _, id := range c.town.Residents() {
			e := c.town.Entities[id]
			if id == player {
				continue
			}
			washed[id] = washed[id] || e.HandsWashed > 0
			bathed[id] = bathed[id] || e.BathedDay > 0
			looked[id] = looked[id] || e.MirrorDay > 0
			if e.HandsWashed > 0 {
				washDays[fmt.Sprint(id, townDay(e.HandsWashed-1))] = true
			}
			if e.MirrorDay > 0 {
				lookDays[fmt.Sprint(id, e.MirrorDay)] = true
			}
		}
	}
	count := func(m map[string]bool) (n int) {
		for _, yes := range m {
			if yes {
				n++
			}
		}
		return n
	}
	all := len(washed)
	t.Log("of", all, "washed", count(washed), "bathed", count(bathed), "looked in the mirror", count(looked))
	if count(washed) < all/2 || count(bathed) < all/4 || count(looked) == 0 || len(lookDays) >= len(washDays) {
		t.Fatal("of", all, "washed", count(washed), "bathed", count(bathed), "looked", count(looked), "days", len(washDays), len(lookDays))
	}
	minds := map[bool]int{}
	id := c.town.Residents()[1]
	for _, careful := range []bool{true, false} {
		withTraits(c.town, id, func(e *SpatialEntity) {
			e.Parents, e.Careful = nil, 1
			if careful {
				e.Careful = 10
			}
		})
		for n := range int64(400) {
			if c.town.mindsWashing(id, "hands", n) {
				minds[careful]++
			}
		}
	}
	if minds[true] < 350 || minds[false] < 100 || minds[false] > 300 {
		t.Fatal(minds)
	}
}
