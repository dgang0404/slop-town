// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// besideAlone puts two people beside each other on the street, with nobody near.
func besideAlone(t *testing.T, c *Coordinator, a, z string) {
	t.Helper()
	b := c.town
	at := b.Entities[b.homeOf(a).Door].Placement.Cell
	if h := b.homeOf(a); h != nil {
		at = h.Outside
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id != a && id != z && e.Placement.Cell.FloorID == at.FloorID {
			withTraits(b, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.homeOf(id).Entry} })
		}
	}
	for _, id := range []string{a, z} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement = Placement{Cell: at}
			e.HeldUntil, e.Asleep, e.WakeAt = 0, false, 0
		})
	}
	b.now = 5 * 60 // Broad daylight.
}

// Every town has its purposes, fairly drawn; every story turns up; a village
// or a town has one, and a city more.
func TestEveryTownHasAPurpose(t *testing.T) {
	t.Parallel()
	stories := map[string]int{}
	for seed := range int64(80) {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		if len(b.Purposes) != b.purposeCount() || len(b.Purposes) == 0 {
			t.Fatal(seed, len(b.Purposes), b.purposeCount())
		}
		for _, p := range b.Purposes {
			stories[p.Story]++
			if b.Entities[p.Trace].CloseDetail == "" || strings.Contains(b.Entities[p.Trace].CloseDetail, "{") {
				t.Fatal(seed, "the trace", b.Entities[p.Trace].CloseDetail)
			}
		}
		if err := b.Validate(); err != nil || !restores(t, b, c) {
			t.Fatal(seed, err)
		}
	}
	if len(stories) != len(purposeStories) {
		t.Fatal("some stories never turn up", stories)
	}
	city := townWith(t, 1, TownCity, 0, -1, nil).town
	if len(city.Purposes) < 2 {
		t.Fatal("a city has", len(city.Purposes), "of", city.townsfolkCount())
	}
	murder := mysteryTown(t, 1).town
	if len(murder.Purposes) != murder.purposeCount() {
		t.Fatal("with the murder", len(murder.Purposes), murder.purposeCount())
	}
}

// Somebody of no standing finds it out by asking and looking: nobody tells a
// stranger, a person who has come to trust them does, and the keeper then owns up.
func TestAStrangerCanFindTheSecret(t *testing.T) {
	t.Parallel()
	told := map[string]bool{}
	for seed := range int64(80) {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		p := b.Purposes[0]
		if told[p.Story] {
			continue
		}
		told[p.Story] = true
		n := 0
		ask := func(id, want string) string {
			t.Helper()
			n++
			besideAlone(t, c, player, id)
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("ask-", n), ActionSpeak, ActionArgs{Target: id, Speech: OldDaysLine}))
			if r.Status != "accepted" {
				t.Fatal(seed, p.Story, r)
			}
			if b = c.town; want != "" && !b.Purposes[0].knows(player, want) {
				t.Fatal(seed, p.Story, want, r.Message)
			}
			return r.Message
		}
		for _, id := range []string{p.Witness, p.Other, p.Keeper} {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Affection = map[string]int{player: 1}
				e.AffectionFade = map[string]int{player: b.affectionStep()}
			})
		}
		ask(p.Witness, "")
		if len(b.Purposes[0].Known[player]) != 0 {
			t.Fatal(seed, "told to a stranger")
		}
		for range trustedLevel {
			b.trustMore(p.Witness, player)
		}
		words := ask(p.Witness, partWitness)
		if strings.Contains(words, "{") || !strings.Contains(words, b.Entities[p.Other].Name) && !strings.Contains(words, b.Entities[p.Keeper].Name) && (p.Missing == "" || !strings.Contains(words, p.Missing)) {
			t.Fatal(seed, words)
		}
		besideAlone(t, c, player, p.Keeper)
		door := b.Entities[p.Trace].Placement.Cell
		withTraits(b, player, func(e *SpatialEntity) { e.Placement.Cell = door })
		if r := c.Submit(player, spatialProposal(c, "look", ActionExamine, ActionArgs{Target: p.Trace})); r.Status != "accepted" || !c.town.Purposes[0].knows(player, partTrace) {
			t.Fatal(seed, "the trace", r)
		}
		b = c.town
		if !b.Purposes[0].knowsWhole(player) {
			t.Fatal(seed, "two parts weren't enough")
		}
		ask(p.Keeper, "")
		if b.Purposes[0].Pressed != player {
			t.Fatal(seed, "the keeper wasn't asked")
		}
		if p.Kind == purposeDecision {
			continue // It's settled on its own day (TestABigDecision).
		}
		besideAlone(t, c, p.Keeper, p.Other)
		for day := int64(1); b.Purposes[0].Ended == "" && day < 60; day++ {
			b.now = day*minutesPerDay + 300
			if effect, ok := b.purposeTalk(p.Keeper, p.Other); ok {
				b.notePurpose(Event{Kind: effect.kind, ActorID: p.Keeper, Tick: b.now, Payload: effect.payload})
				t.Log(effect.message)
			}
		}
		if how := b.Purposes[0].Ended; how != endedOwned && how != endedForgiven {
			t.Fatal(seed, "never owned up")
		}
	}
	if len(told) != len(purposeStories) {
		t.Fatal("not every story was tried", told)
	}
}

// Townsfolk tell each other too, only where there is trust, and the talk of
// the town brings a secret out.
func TestTownsfolkFindASecretOut(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	for seed := int64(3); c == nil || c.town.Purposes[0].Kind != purposeSecret; seed++ {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
	}
	b := c.town
	p := b.Purposes[0]
	var friend string
	for _, id := range b.grownTownsfolk() {
		if !p.about(id) && id != p.Witness {
			friend = id
			break
		}
	}
	tell := func() bool {
		besideAlone(t, c, p.Witness, friend)
		for day := int64(1); day < 200; day++ {
			b.now = day*minutesPerDay + 300
			if effect, ok := b.purposeTalk(p.Witness, friend); ok {
				b.notePurpose(Event{Kind: effect.kind, ActorID: p.Witness, Tick: b.now, Payload: effect.payload})
				return true
			}
		}
		return false
	}
	withTraits(b, p.Witness, func(e *SpatialEntity) { e.Trust = nil; e.TrustFade = nil })
	if tell() {
		t.Fatal("told without trust")
	}
	for range trustedLevel {
		b.trustMore(p.Witness, friend)
	}
	if !tell() || !b.Purposes[0].knows(friend, partWitness) {
		t.Fatal("never told a friend")
	}
	before := b.Purposes[0]
	for _, id := range b.grownTownsfolk() {
		if !p.about(id) {
			b.learnPart(0, id, partTruth, 10)
		}
	}
	if b.Purposes[0].Ended != endedOut || before.Ended != "" || before.knows(friend, partTruth) {
		t.Fatal("it didn't come out, or an earlier town changed", b.Purposes[0].Ended)
	}
}

// Left alone, the secret stays buried or not, and the town goes on.
func TestASecretCanBeMissed(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := townWith(t, 5, TownVillage, 0, -1, nil)
	for day := range 5 {
		for c.clock.Tick() < int64(day+1)*minutesPerDay {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
	}
	if len(c.town.Purposes[0].Known[player]) != 0 || !restores(t, c.town, c) {
		t.Fatal("the player knows something they never found out")
	}
}

// The player can tell the person left behind what they've put together; a
// letter goes, and an answer comes days later.
func TestTellingThemWhereTheirCousinWent(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	for seed := int64(0); ; seed++ {
		if c = townWith(t, seed, TownVillage, 0, -1, nil); c.town.Purposes[0].Kind == purposeMissing {
			break
		}
	}
	b := c.town
	p := b.Purposes[0]
	for _, e := range b.Entities {
		if e.Name == p.Missing {
			t.Fatal("the missing person is in town")
		}
	}
	withTraits(b, p.Other, func(e *SpatialEntity) {
		e.Affection = map[string]int{player: 1}
		e.AffectionFade = map[string]int{player: b.affectionStep()}
	})
	besideAlone(t, c, player, p.Other)
	tell := SpeechLine{Topic: purposeTopic(0, partTruth), Intent: tellPartIntent, Tone: "low"}
	if r := c.Submit(player, spatialProposal(c, "guess", ActionSpeak, ActionArgs{Target: p.Other, Speech: tell})); r.Status == "accepted" {
		t.Fatal("told something the player doesn't know", r)
	}
	b = c.town
	b.learnPart(0, player, partWitness, 1)
	b.learnPart(0, player, partTrace, 1)
	besideAlone(t, c, player, p.Other)
	r := c.Submit(player, spatialProposal(c, "tell", ActionSpeak, ActionArgs{Target: p.Other, Speech: tell}))
	b = c.town
	if r.Status != "accepted" || b.Purposes[0].Ended != endedTold || b.Purposes[0].Answer == 0 || !restores(t, b, c) {
		t.Fatal(r, b.Purposes[0])
	}
	b.purposeRounds(b.Purposes[0].Answer - 1)
	if b.Purposes[0].Came {
		t.Fatal("the answer came early")
	}
	b.purposeRounds(b.Purposes[0].Answer)
	x := Exchange{}
	b.answerOldDays(&x, player, p.Other)
	if first, _, _ := strings.Cut(p.Missing, " "); !b.Purposes[0].Came || !strings.HasPrefix(x.Reply, first+" wrote back.") {
		t.Fatal(x.Reply)
	}
}

// aDebt is a village whose purpose is a debt, with the two it's about.
func aDebt(t *testing.T, from int64) (*Town, Purpose) {
	t.Helper()
	for seed := from; ; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		if p := b.Purposes[0]; p.Kind == purposeDebt {
			return b, p
		}
	}
}

// A debt is a real one the keeper can't pay, who keeps out of the lender's
// way. Paid off, it's over; told why, the lender forgives it or doesn't.
func TestADebtCanBePaidOrForgiven(t *testing.T) {
	t.Parallel()
	b, p := aDebt(t, 0)
	d := b.Debts[b.owed(p.Other, p.Keeper)]
	if b.Entities[p.Keeper].Money >= d.Amount {
		t.Fatal("they could pay it", d)
	}
	days := 0
	for day := range int64(60) {
		b.now = day*minutesPerDay + 300
		if b.avoids(p.Keeper, p.Other) {
			days++
		}
		if b.avoids(p.Other, p.Keeper) {
			t.Fatal("the lender hides too")
		}
	}
	if days < 20 || days == 60 {
		t.Fatal("kept away on", days, "days of 60")
	}
	withTraits(b, p.Keeper, func(e *SpatialEntity) { e.Money = d.Amount })
	b.paidBack(p.Keeper, p.Other, d.Amount, 10)
	b.purposeRounds(11)
	if b.Purposes[0].Ended != endedPaid || b.avoids(p.Keeper, p.Other) {
		t.Fatal("paid, and not over", b.Purposes[0])
	}
	ends := map[string]bool{}
	for seed := int64(0); len(ends) < 2; seed += 1 {
		if seed == 400 {
			t.Fatal("always the same", ends)
		}
		b, p := aDebt(t, seed)
		b.endPurpose(0, endedTold, 10)
		how := b.Purposes[0].Ended
		ends[how] = true
		if (how == endedForgiven) != (b.owed(p.Other, p.Keeper) < 0) {
			t.Fatal(how, b.Debts)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

// A big decision is made on its day, after hours, whether or not anyone
// knew. What people say sways it, and the shop closes, changes hands or stays.
func TestABigDecision(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(0); len(seen) < 2*3; seed++ {
		if seed == 300 {
			t.Fatal("not every ending", seen)
		}
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		p := c.town.Purposes[0]
		if p.Kind != purposeDecision || seen[p.Story+endedKept] {
			continue
		}
		for _, side := range []string{swayKeep, swayChange} {
			c := townWith(t, seed, TownVillage, 0, -1, nil)
			b := c.town
			before := b.leaning(0)
			b.noteSway(0, player, side)
			if b.leaning(0) == before || len(p.Sway) != 0 {
				t.Fatal(seed, "the player's word counted for nothing")
			}
			for _, id := range b.grownTownsfolk() {
				if id != p.Keeper {
					b.noteSway(0, id, side)
				}
			}
			shop := b.workplaceOf(p.Keeper).FloorID
			b.purposeRounds(p.Decides - 1)
			if b.Purposes[0].Ended != "" {
				t.Fatal("decided early")
			}
			b.purposeRounds(p.Decides)
			how := b.Purposes[0].Ended
			bz := b.businessOn(shop)
			changed := bz.Shut || bz.Worker != p.Keeper
			if (how == endedChanged) != changed || (side == swayChange) != changed || bz.Shut && b.handsOn(p) {
				t.Fatal(seed, p.Story, side, how, bz.Shut, bz.Worker)
			}
			noon := tickAt(townDay(p.Decides)+1, 12*60)
			if b.openAt(bz, noon) == bz.Shut || bz.Shut && b.workplaceOf(p.Keeper) != nil || strings.Contains(b.Entities[p.Trace].CloseDetail, "{") {
				t.Fatal(seed, p.Story, how, "the shop the next day")
			}
			x := Exchange{}
			b.answerOldDays(&x, player, p.Keeper)
			if x.Reply != b.purposeWords(p, "after-"+how, p.Keeper) {
				t.Fatal(x.Reply)
			}
			if err := b.Validate(); err != nil {
				t.Fatal(seed, p.Story, how, err)
			}
			seen[p.Story+how] = true
		}
	}
}

// The player has their say in talk, once they know something, and the town
// carries on with a shop shut for good.
func TestHavingYourSay(t *testing.T) {
	t.Parallel()
	scenario(t)
	for seed := int64(0); ; seed++ {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		p := b.Purposes[0]
		if p.Kind != purposeDecision || b.handsOn(p) {
			continue
		}
		withTraits(b, p.Keeper, func(e *SpatialEntity) {
			e.Affection = map[string]int{player: 1}
			e.AffectionFade = map[string]int{player: b.affectionStep()}
		})
		besideAlone(t, c, player, p.Keeper)
		say := SpeechLine{Topic: purposeTopic(0, swayChange), Intent: swayIntent, Tone: "plain"}
		if r := c.Submit(player, spatialProposal(c, "early", ActionSpeak, ActionArgs{Target: p.Keeper, Speech: say})); r.Status == "accepted" {
			t.Fatal("they know nothing about it")
		}
		b = c.town
		b.learnPart(0, player, partTrace, 1)
		besideAlone(t, c, player, p.Keeper)
		if r := c.Submit(player, spatialProposal(c, "say", ActionSpeak, ActionArgs{Target: p.Keeper, Speech: say})); r.Status != "accepted" || c.town.Purposes[0].Sway[player] != 1 {
			t.Fatal(r)
		}
		b = c.town
		for _, id := range b.grownTownsfolk() {
			if id != p.Keeper {
				b.noteSway(0, id, swayChange)
			}
		}
		b.changePurpose(0, func(p *Purpose) { p.Decides = minutesPerDay })
		for c.clock.Tick() < 4*minutesPerDay {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		if c.town.Purposes[0].Ended != endedChanged || !restores(t, c.town, c) {
			t.Fatal(c.town.Purposes[0].Ended)
		}
		return
	}
}
