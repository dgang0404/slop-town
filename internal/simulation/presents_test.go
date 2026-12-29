// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A present pleases once a day. On a birthday it pleases more and lifts the
// giver's charm for a week, and no longer. With nothing, or too much to
// choose from, or for a stranger, nothing's given.
func TestPresents(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	var folk []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !b.knowsForTalk(me, id) && len(folk) < 2 {
			folk = append(folk, id)
		}
	}
	them, stranger := folk[0], folk[1]
	day := b.birthdayOn(them) + 1 + b.daysPerYear()
	birthday := tickAt(day, 13*60)
	if !b.birthdayToday(them, birthday) || b.birthdayToday(them, birthday+minutesPerDay) {
		t.Fatal("not their birthday")
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Charm = 5 })
	charm := func() int { // With no other need in the way.
		e := b.Entities[me]
		e.ToiletBy, e.ToiletWorse = 0, 0
		return b.charmNow(e)
	}
	b.changeBond(me, them, func(r *Bond) { r.KnowsBirthday = true })
	introduce(b, me, them)
	put := func(name string) string {
		id := "town/present-" + name
		b.Entities[id] = SpatialEntity{Name: name, Kind: Item, Portable: true, Placement: Placement{HolderID: me}}
		return id
	}
	ready := func(tick int64) {
		b.now = tick
		for _, id := range folk {
			withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.HeldUntil, e.Irritated = false, 0, 0, 0 })
			moveTo(b, id, b.Entities[me].Placement)
		}
	}
	give := func(item, to string) (string, *actionFailure) {
		effect, no := b.planGift(me, b.Entities[me], item, to)
		if no != nil {
			return "", no
		}
		if effect.payload.Body != "gift" || strings.ContainsAny(effect.message, "{}|") {
			t.Error(effect.payload.Body, effect.message)
		}
		t.Log(effect.message)
		b.Entities[effect.entityID] = effect.entity
		b.receivedGift(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload})
		return effect.message, nil
	}
	ordinary := tickAt(day-2, 13*60)
	ready(ordinary)
	if _, no := give("", them); no == nil {
		t.Error("gave nothing")
	}
	jug := put("jug")
	if _, no := give(jug, stranger); no == nil {
		t.Error("a present for a stranger")
	}
	liked := b.Entities[them].Affection[me]
	if message, no := give("", them); no != nil || b.Entities[jug].Placement.HolderID != them || strings.Contains(message, "irthday") {
		t.Fatal(message, no)
	}
	usual := b.Entities[them].Affection[me] - liked
	if usual < 1 || charm() != 5 {
		t.Error("warmed", usual, "charm", charm())
	}
	hat, cup := put("hat"), put("cup")
	if _, no := give(hat, them); no == nil {
		t.Error("twice in a day")
	}

	ready(birthday)
	if _, no := give("", them); no == nil || !strings.Contains(no.message, "hat") || !strings.Contains(no.message, "cup") {
		t.Error("didn't ask which:", no)
	}
	withTraits(b, them, func(e *SpatialEntity) { e.Affection = nil })
	if message, no := give(cup, them); no != nil || !strings.Contains(message, "all week") {
		t.Fatal(message, no)
	}
	if got := b.Entities[them].Affection[me]; got <= usual {
		t.Error("a birthday's no more than any day:", got, usual)
	}
	lifted := charm()
	if lifted <= 5 || b.Entities[me].Charm != 5 || b.validGlow(me, b.Entities[me]) != nil {
		t.Error("charm", lifted)
	}
	b.now = birthday + weekLength*minutesPerDay - 1
	if charm() != lifted {
		t.Error("gone before the week was out")
	}
	if b.now++; charm() != 5 {
		t.Error("still there after a week")
	}
}

// Townsfolk remember the birthdays of people they like, some of them, if
// they've been told.
func TestTownsfolkRememberBirthdays(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	tick := tickAt(b.birthdayOn(me)+1+b.daysPerYear(), 12*60)
	asked, remembered := 0, 0
	for _, id := range b.sortedActors() {
		if !b.isTownsfolk(id) || b.isChild(id) || b.isFamily(id, me) {
			continue
		}
		introduce(b, id, me)
		withTraits(b, id, func(e *SpatialEntity) { e.Affection = map[string]int{me: likedLevel} })
		if b.birthdayToMind(id, tick) == me {
			t.Fatal("knew it without being told")
		}
		b.changeBond(id, me, func(r *Bond) { r.KnowsBirthday = true })
		asked++
		if b.birthdayToMind(id, tick) == me {
			remembered++
		}
		if b.birthdayToMind(id, tick+minutesPerDay) == me {
			t.Error("a day late")
		}
	}
	t.Log(remembered, "of", asked, "remembered")
	if remembered == 0 || remembered == asked {
		t.Error("all the same:", remembered, "of", asked)
	}
}

// introduce lets one person have met another.
func introduce(b *Town, id, other string) {
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[id] = append(slices.Clone(b.Notebooks[id]), NotebookEntry{Action: ActionIntroduce, Subject: other})
}
