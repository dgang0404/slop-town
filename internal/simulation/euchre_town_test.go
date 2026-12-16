// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func TestTownsfolkStartAndFinishEuchre(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	ids := townPlayers(b, 4)
	seatFriends(b, ids)
	for _, id := range ids {
		willingToPlay(b, id)
	}
	effect, refused := waitForGame(b, ids[0])
	if effect.kind == "" || refused != "" || effect.payload.Euchre == nil || !effect.payload.Euchre.TownGame {
		t.Fatal("no game", refused, effect.kind)
	}
	if !strings.Contains(effect.payload.Body, "sit down to euchre") {
		t.Fatal("start", effect.payload.Body)
	}
	b.installEuchre(effect.payload.Euchre, b.now)
	bodies := []string{effect.payload.Body}
	for minute := 0; minute < 80 && b.Euchre != nil; minute++ {
		b.now++
		bodies = append(bodies, stepTownGame(b, ids, b.now)...)
	}
	if b.Euchre != nil {
		t.Fatal("unfinished", b.Euchre.Phase, b.Euchre.Score)
	}
	if b.Entities[ids[0]].CardsSkill < 1 {
		t.Fatal("no practice")
	}
	text := strings.Join(bodies, "\n")
	if !strings.Contains(text, "take the hand") && !strings.Contains(text, " win,") {
		t.Fatal("no result", text)
	}
	for _, id := range ids {
		if b.Entities[id].Seated || b.Entities[id].PausedUntil != 0 {
			t.Fatal("still at the table", id)
		}
	}
}

func TestTownsfolkCanRefuseEuchre(t *testing.T) {
	t.Parallel()
	c := townOf(t, 11, TownTown, 0, nil)
	b := c.town
	ids := townPlayers(b, 4)
	seatFriends(b, ids)
	for _, id := range ids {
		willingToPlay(b, id)
	}
	withTraits(b, ids[3], func(e *SpatialEntity) {
		e.Warm = 1
		e.Outgoing = 1
		e.Irritated = 3
	})
	moveTo(b, player, Placement{Cell: CellPosition{FloorID: "away"}})
	sawNo := false
	for minute := int64(8 * 60); minute < 22*60; minute += 3 {
		b.now = tickAt(1, minute)
		if !b.euchreFree(ids[0], b.now) {
			continue
		}
		effect, refused := b.gatherEuchre(ids[0], b.now)
		if effect.kind != "" {
			continue
		}
		if strings.Contains(refused, "Not just now.") {
			sawNo = true
			break
		}
	}
	if !sawNo || b.Euchre != nil {
		t.Fatal("refusal", sawNo, b.Euchre)
	}
}

func TestPlayerWatchesWithoutAHand(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	ids := townPlayers(b, 4)
	cell := b.Entities[guest].Placement.Cell
	seatFriends(b, ids)
	for _, id := range ids {
		willingToPlay(b, id)
	}
	moveTo(b, player, Placement{Cell: cell})
	effect, _ := waitForGame(b, ids[0])
	if effect.payload.Euchre == nil {
		t.Fatal("no game")
	}
	b.installEuchre(effect.payload.Euchre, b.now)
	heard := b.euchreHeard(player, Event{Payload: effect.payload})
	if heard != effect.payload.Body || !strings.Contains(heard, "sit down") {
		t.Fatal("watcher", heard)
	}
	away := b.Entities[player].Placement
	moveTo(b, player, Placement{Cell: CellPosition{FloorID: "away"}})
	if b.euchreHeard(player, Event{Payload: effect.payload}) != "" {
		t.Fatal("heard from out of reach")
	}
	moveTo(b, player, away)
	secret := hiddenCardWords(b.Euchre, "")
	if len(secret) == 0 || !strings.Contains(b.DeveloperEuchre(), secret[0]) {
		t.Fatal("developer", b.DeveloperEuchre())
	}
	var lines []string
	for minute := 0; minute < 6 && b.Euchre != nil; minute++ {
		b.now++
		lines = append(lines, stepTownGame(b, ids, b.now)...)
		if b.Euchre == nil {
			break
		}
		for _, word := range hiddenCardWords(b.Euchre, "") {
			if strings.Contains(strings.Join(lines, "\n"), word) || strings.Contains(heard, word) {
				t.Fatal("a hand showed", word)
			}
		}
	}
	for _, word := range secret {
		if strings.Contains(heard, word) || strings.Contains(strings.Join(lines, "\n"), word) {
			t.Fatal("a hand showed", word)
		}
	}
	r := c.Submit(player, spatialProposal(c, "watch", ActionWait, ActionArgs{}))
	b = c.town
	if r.Status != "accepted" {
		t.Fatal(r.Status, r.Message)
	}
	if b.Euchre != nil {
		for _, word := range hiddenCardWords(b.Euchre, player) {
			if strings.Contains(r.Message, word) {
				t.Fatal("the wait showed a hand", word, r.Message)
			}
		}
	}
}

func TestPlayerCanBeAFourth(t *testing.T) {
	t.Parallel()
	c := townOf(t, 15, TownVillage, 0, nil)
	b := c.town
	ids := townPlayers(b, 3)
	cell := b.Entities[guest].Placement.Cell
	seatFriends(b, append(append([]string{}, ids...), player))
	for _, id := range ids {
		willingToPlay(b, id)
	}
	moveTo(b, player, Placement{Cell: cell})
	var asked spatialEffect
	for minute := 0; minute < 50; minute++ {
		b.now = tickAt(1, 20*60) + int64(minute)
		effect, _ := b.gatherEuchre(ids[0], b.now)
		if effect.payload.Euchre != nil && effect.payload.Euchre.Phase == "ask" && effect.payload.Euchre.Asked == player {
			asked = effect
			break
		}
	}
	if asked.kind == "" || !strings.Contains(asked.payload.Body, "fourth") {
		t.Fatal("not asked", asked.payload.Body)
	}
	b.installEuchre(asked.payload.Euchre, b.now)
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.Euchre == nil || restored.Euchre.Phase != "ask" || restored.Euchre.Asked != player {
		t.Fatal("ask did not keep", err)
	}
	no := c.Submit(player, spatialProposal(c, "decline", ActionCards, ActionArgs{Body: "no"}))
	if no.Status != "accepted" || c.town.Euchre != nil {
		t.Fatal("decline", no.Status, no.Message, c.town.Euchre != nil)
	}

	c = townOf(t, 16, TownVillage, 0, nil)
	b = c.town
	ids = townPlayers(b, 3)
	cell = b.Entities[guest].Placement.Cell
	seatFriends(b, append(append([]string{}, ids...), player))
	for _, id := range ids {
		willingToPlay(b, id)
	}
	moveTo(b, player, Placement{Cell: cell})
	asked = spatialEffect{}
	for minute := 0; minute < 50; minute++ {
		b.now = tickAt(1, 20*60) + int64(minute)
		effect, _ := b.gatherEuchre(ids[0], b.now)
		if effect.payload.Euchre != nil && effect.payload.Euchre.Phase == "ask" {
			asked = effect
			break
		}
	}
	if asked.kind == "" {
		t.Fatal("not asked again")
	}
	b.installEuchre(asked.payload.Euchre, b.now)
	yes := c.Submit(player, spatialProposal(c, "join", ActionCards, ActionArgs{Body: "yes"}))
	b = c.town
	if yes.Status != "accepted" || b.Euchre == nil || b.Euchre.seatOf(player) < 0 {
		t.Fatal("join", yes.Status, yes.Message)
	}
	seat := b.Euchre.seatOf(player)
	if len(b.Euchre.Hands[seat]) == 0 || !strings.Contains(yes.Message, cardWord(b.Euchre.Hands[seat][0])) {
		t.Fatal("own hand missing", yes.Message)
	}
	for _, word := range hiddenCardWords(b.Euchre, player) {
		if strings.Contains(yes.Message, word) {
			t.Fatal("someone else's card", word)
		}
	}
}

func TestEuchreWarmsTheTable(t *testing.T) {
	t.Parallel()
	c := townOf(t, 21, TownVillage, 0, nil)
	b := c.town
	ids := townPlayers(b, 4)
	seatFriends(b, ids)
	for _, id := range ids {
		willingToPlay(b, id)
	}
	effect, _ := waitForGame(b, ids[0])
	if effect.payload.Euchre == nil {
		t.Fatal("no game")
	}
	effect.payload.Euchre.OneHand = false
	before := tableLiking(b, ids)
	noteTalk(b, effect, b.now)
	b.installEuchre(effect.payload.Euchre, b.now)
	for i := 0; i < 40 && c.town.Euchre != nil; i++ {
		r := c.Submit(player, spatialProposal(c, fmt.Sprintf("warm-%d", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r.Status, r.Message)
		}
	}
	after := tableLiking(c.town, ids)
	if after <= before {
		t.Fatal("nobody warmed", before, after)
	}
}

func TestTownEuchreRestoresMidGame(t *testing.T) {
	t.Parallel()
	c := townOf(t, 23, TownVillage, 0, nil)
	b := c.town
	ids := townPlayers(b, 4)
	seatFriends(b, ids)
	for _, id := range ids {
		willingToPlay(b, id)
	}
	effect, _ := waitForGame(b, ids[0])
	if effect.payload.Euchre == nil {
		t.Fatal("no game")
	}
	b.installEuchre(effect.payload.Euchre, b.now)
	if b.Euchre == nil || len(b.Euchre.Hands[0]) == 0 {
		t.Fatal("not in a hand", b.Euchre)
	}
	b.Euchre.OneHand = true
	b.Euchre.Noted = true
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.Euchre == nil {
		t.Fatal(err)
	}
	if !restored.Euchre.TownGame || !restored.Euchre.OneHand || !restored.Euchre.Noted {
		t.Fatal("flags", restored.Euchre.TownGame, restored.Euchre.OneHand, restored.Euchre.Noted)
	}
	if strings.Join(restored.Euchre.Hands[0], "") != strings.Join(b.Euchre.Hands[0], "") || restored.Euchre.Phase != b.Euchre.Phase {
		t.Fatal("hand changed")
	}
}

func TestEuchreGatherFollowsNature(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownVillage, 0, nil)
	b := c.town
	id := b.TownsfolkID(1)
	withTraits(b, id, func(e *SpatialEntity) { e.Outgoing, e.Curious = 9, 9 })
	high := b.euchreGatherChance(id)
	withTraits(b, id, func(e *SpatialEntity) { e.Outgoing, e.Curious = 2, 2 })
	low := b.euchreGatherChance(id)
	if low < 1 || high <= low {
		t.Fatal("chance", low, high)
	}
	one := 0
	withTraits(b, id, func(e *SpatialEntity) { e.Careful = 9 })
	for tick := int64(1); tick <= 40; tick++ {
		if b.euchreOneHand(id, tick) {
			one++
		}
	}
	easy := 0
	withTraits(b, id, func(e *SpatialEntity) { e.Careful = 2 })
	for tick := int64(1); tick <= 40; tick++ {
		if b.euchreOneHand(id, tick) {
			easy++
		}
	}
	if one == 0 || one == 40 || easy == 0 || easy == 40 || one <= easy {
		t.Fatal("length", one, easy)
	}
}

func townPlayers(b *Town, n int) []string {
	if b.townsfolkCount() < n {
		panic("short town")
	}
	var ids []string
	for i := 1; i <= b.townsfolkCount() && len(ids) < n; i++ {
		if id := b.TownsfolkID(i); !b.isStaffMember(id) { // The staff may be at work (staff.go).
			ids = append(ids, id)
		}
	}
	if len(ids) < n {
		panic("short town")
	}
	return ids
}

func seatFriends(b *Town, ids []string) {
	cell := b.Entities[guest].Placement.Cell
	for _, id := range ids {
		moveTo(b, id, Placement{Cell: cell})
	}
	b.now = tickAt(1, 20*60)
	for _, id := range ids {
		for _, other := range ids {
			if id == other {
				continue
			}
			e := b.Entities[id]
			if e.Affection == nil {
				e.Affection = map[string]int{}
			}
			if e.Affection[other] == 0 {
				e.Affection[other] = 1
				if e.AffectionFade == nil {
					e.AffectionFade = map[string]int{}
				}
				e.AffectionFade[other] = b.affectionStepOf(id)
			}
			b.Entities[id] = e
		}
	}
}

func waitForGame(b *Town, id string) (spatialEffect, string) {
	var last spatialEffect
	var refused string
	for minute := int64(8 * 60); minute < 22*60; minute += 5 {
		b.now = tickAt(1, minute)
		if !b.euchreFree(id, b.now) {
			continue
		}
		last, refused = b.gatherEuchre(id, b.now)
		if last.payload.Euchre != nil && last.payload.Euchre.Phase != "ask" {
			return last, ""
		}
	}
	return last, refused
}

func stepTownGame(b *Town, ids []string, tick int64) []string {
	var lines []string
	for _, id := range ids {
		effect := b.euchreTurn(id, tick, spatialEffect{})
		if effect.kind == "" {
			continue
		}
		if effect.payload.Body != "" {
			lines = append(lines, effect.payload.Body)
		}
		noteTalk(b, effect, tick)
		if effect.payload.Euchre != nil {
			b.installEuchre(effect.payload.Euchre, tick)
		}
	}
	return lines
}

func noteTalk(b *Town, effect spatialEffect, tick int64) {
	if effect.kind != "actors_conversed" || effect.payload.Euchre == nil {
		return
	}
	ev := Event{Kind: effect.kind, Tick: tick, ActorID: effect.payload.Euchre.Speaker, Payload: effect.payload}
	ev.Payload.Target = effect.payload.Euchre.SpokenTo
	b.advanceAffection([]Event{ev})
}

func tableLiking(b *Town, ids []string) int {
	n := 0
	for _, id := range ids {
		for _, other := range ids {
			n += b.Entities[id].Affection[other]
		}
	}
	return n
}

func hiddenCardWords(g *EuchreTable, viewer string) []string {
	seat := -1
	if viewer != "" {
		seat = g.seatOf(viewer)
	}
	shown := map[string]bool{}
	for _, card := range g.Shown {
		shown[cardWord(card)] = true
	}
	for _, play := range g.Trick {
		shown[cardWord(play.Card)] = true
	}
	var words []string
	for i, hand := range g.Hands {
		if i == seat {
			continue
		}
		for _, card := range hand {
			word := cardWord(card)
			if word != "" && !shown[word] {
				words = append(words, word)
			}
		}
	}
	return words
}
