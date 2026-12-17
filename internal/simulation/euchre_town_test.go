// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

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
