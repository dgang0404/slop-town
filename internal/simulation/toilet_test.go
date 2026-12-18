// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// The player needs to go, feels it, is a little weaker and less charming for
// putting it off, and goes where there is one to use.
func TestThePlayerNeedsTheToilet(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownLarge, 0, -1, nil)
	b := c.town
	need := func(by, worse int64) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.ToiletBy, e.ToiletWorse, e.Asleep, e.Strength, e.Charm, e.Hungry = by, worse, false, 5, 5, false
		})
	}
	if by := b.Entities[player].ToiletBy; by < 1 || by > 30 {
		t.Fatal("the first morning doesn't bring it on:", by)
	}
	b.now = 10
	word := b.toiletWord()
	if word == "" || word != b.toiletWord() {
		t.Fatal("the town has no one word for it")
	}
	need(20, 60)
	if _, failure := b.goToToilet(player, b.Entities[player]); failure == nil {
		t.Fatal("they went without needing to")
	}
	need(5, 60)
	if b.charmNow(b.Entities[player]) != 5 || b.strengthNow(b.Entities[player]) != 5 || b.toiletNeedLine(b.Entities[player], 10) != "You need the "+word+"." {
		t.Fatal("needing to go already tells, or isn't felt:", b.toiletNeedLine(b.Entities[player], 10))
	}
	need(5, 8)
	if b.charmNow(b.Entities[player]) != 4 || b.strengthNow(b.Entities[player]) != 4 {
		t.Fatal("putting it off doesn't tell")
	}
	if b.homeAt(b.Entities[player].Placement.Cell) == nil || !b.toiletHere(player) {
		t.Fatal("there's none at home")
	}
	effect, failure := b.goToToilet(player, b.Entities[player])
	if failure != nil || !strings.Contains(effect.message, word) {
		t.Fatal(effect.message, failure)
	}
	if e := effect.entity; e.needsToilet(10) || b.charmNow(e) != 5 || b.strengthNow(e) != 5 {
		t.Fatal("going didn't put it right")
	}

	// Out on the street there's none, until they reach the public conveniences.
	public, ok := b.Entities[b.conveniencesID()]
	if !ok {
		t.Fatal("a big town has no public conveniences")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.freeStreetSquares()[0]} })
	if inReach(b.Entities[player].Placement.Cell, public.Placement.Cell) {
		withTraits(b, player, func(e *SpatialEntity) {
			free := b.freeStreetSquares()
			e.Placement = Placement{Cell: free[len(free)-1]}
		})
	}
	if _, failure := b.goToToilet(player, b.Entities[player]); failure == nil || !strings.Contains(failure.message, word) {
		t.Fatal("they went in the street", failure)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = public.Placement })
	if _, failure := b.goToToilet(player, b.Entities[player]); failure != nil {
		t.Fatal(failure)
	}

	// Someone else is in there: the player waits a minute.
	other := b.TownsfolkID(1)
	withTraits(b, other, func(e *SpatialEntity) { e.Placement, e.ToiletWent = public.Placement, 11 })
	if _, failure := b.goToToilet(player, b.Entities[player]); failure == nil {
		t.Fatal("they went in together")
	}
	b.now = 12
	if _, failure := b.goToToilet(player, b.Entities[player]); failure != nil {
		t.Fatal("still waiting:", failure)
	}
}

// A drink brings it on sooner than a meal, and the need already there stands.
func TestWhatBringsItOn(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for n := 1; n <= 10; n++ {
		id := b.TownsfolkID(n)
		meal, drink := SpatialEntity{Kind: Actor}, SpatialEntity{Kind: Actor}
		b.toiletAfterMeal(id, &meal, false, 100)
		b.toiletAfterMeal(id, &drink, true, 100)
		if drink.ToiletBy >= meal.ToiletBy || drink.ToiletBy <= 100 || meal.ToiletWorse <= meal.ToiletBy {
			t.Fatal("meal", meal.ToiletBy, meal.ToiletWorse, "drink", drink.ToiletBy)
		}
		sooner := drink.ToiletBy
		b.toiletAfterMeal(id, &drink, false, 101)
		if drink.ToiletBy != sooner {
			t.Fatal("a meal put it off")
		}
	}
}

// Only a friend looking closely notices someone fidgeting.
func TestAFriendNoticesFidgeting(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, z := unrelated(t, b)
	b.now = 10
	withTraits(b, z, func(e *SpatialEntity) { e.ToiletBy, e.ToiletWorse, e.Asleep = 1, 2, false })
	withTraits(b, a, func(e *SpatialEntity) { e.Affection, e.AffectionFade = nil, nil })
	if line := b.fidgetLine(a, z); line != "" {
		t.Fatal("a stranger noticed:", line)
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Affection = map[string]int{z: likedLevel} })
	if b.fidgetLine(a, z) == "" {
		t.Fatal("a friend didn't notice")
	}
}

// Over a day the townsfolk go as their day allows, so few are ever putting
// it off, and the town stays valid and can be saved.
func TestTownsfolkGo(t *testing.T) {
	t.Parallel()
	c := townWith(t, 3, TownVillage, 0, -1, nil)
	went, holding, minutes := map[string]bool{}, 0, 0
	for minute := range minutesPerDay {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("t-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b, now := c.town, c.clock.Tick()
		for n := 1; n <= b.townsfolkCount(); n++ {
			e := b.Entities[b.TownsfolkID(n)]
			if e.ToiletWent > 0 {
				went[b.TownsfolkID(n)] = true
			}
			if e.holdingOn(now) {
				holding++
			}
			minutes++
		}
	}
	b := c.town
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(went) < b.townsfolkCount()*3/4 || holding > minutes/10 {
		t.Fatal(len(went), "of", b.townsfolkCount(), "went;", holding, "of", minutes, "minutes were spent putting it off")
	}
	t.Log(len(went), "of", b.townsfolkCount(), "went;", holding, "of", minutes, "minutes putting it off")
}
