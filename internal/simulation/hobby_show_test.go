// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func specialist(b *Town, id, kind string, skill int) {
	e := b.Entities[id]
	e.Hobbies = []Hobby{{Kind: kind, Skill: skill}}
	b.Entities[id] = e
}

func TestShowLeansFollowNature(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownVillage, 0, nil)
	b := c.town
	id := freeTownsperson(b)
	mean := func(set func(*SpatialEntity)) (prep, size, stay int) {
		withTraits(b, id, set)
		for tick := int64(1); tick <= 80; tick++ {
			prep += b.showPrep(id, tick)
			size += b.showSize(id, tick)
			if b.staysForShow(id, tick) {
				stay++
			}
		}
		return prep, size, stay
	}
	carefulPrep, _, carefulStay := mean(func(e *SpatialEntity) { e.Careful = 9 })
	easyPrep, _, easyStay := mean(func(e *SpatialEntity) { e.Careful = 2 })
	if carefulPrep <= easyPrep || carefulStay <= easyStay || carefulStay == 80 || easyStay == 0 {
		t.Fatal("careful and easygoing", carefulPrep, easyPrep, carefulStay, easyStay)
	}
	_, shy, _ := mean(func(e *SpatialEntity) { e.Outgoing = introvertedLevel })
	_, bold, _ := mean(func(e *SpatialEntity) { e.Outgoing = outgoingLevel })
	if bold <= shy {
		t.Fatal("size", shy, bold)
	}
	small, wide := false, false
	withTraits(b, id, func(e *SpatialEntity) { e.Outgoing = introvertedLevel })
	for tick := int64(1); tick <= 80; tick++ {
		switch b.showSize(id, tick) {
		case 1:
			small = true
		case 3:
			wide = true
		}
	}
	if !small || !wide {
		t.Fatal("an introvert still draws both ends", small, wide)
	}
	takes := func(curious int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Curious = curious })
		n := 0
		for day := int64(1); day <= 200; day++ {
			if b.showChance(id, day) {
				n++
			}
		}
		return n
	}
	low, high := takes(2), takes(9)
	if low == 0 || high == 200 || high <= low {
		t.Fatal("curiosity", low, high)
	}
}

func TestAShowIsSeenByDistanceAndHearing(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	b.now = tickAt(1, 16*60)
	lead := freeTownsperson(b)
	near := freeTownspeople(b)[1]
	specialist(b, lead, "dancing", showSkill)
	cell := b.Entities[player].Placement.Cell
	moveTo(b, lead, Placement{Cell: cell})
	moveTo(b, near, Placement{Cell: cell})
	far := cell
	far.X += 3
	moveTo(b, player, Placement{Cell: far})
	b.Occasion = &HobbyOccasion{Kind: "dancing", Lead: lead, Place: b.hobbyPlace(lead), Size: 1, Begin: b.now, Until: b.now + 10}
	effect := b.resolveShow(b.now)
	if effect.kind != "hobby_shown" {
		t.Fatal(effect.kind)
	}
	event := Event{Scope: c.scope, Sequence: 9, Tick: b.now, ActorID: lead, Kind: effect.kind, Payload: effect.payload}
	b.noteShowWitnesses(event)
	if !seenShow(b, near, lead) || seenShow(b, player, lead) {
		t.Fatal("distance", b.Notebooks[near], b.Notebooks[player])
	}
	line := b.journalWitnessLine(b.witnessedAction(firstShow(b, near)))
	if !strings.Contains(line, "dancing") || strings.Contains(line, "practising") {
		t.Fatal(line)
	}
	b.Notebooks = nil
	far.X += 9
	moveTo(b, player, Placement{Cell: far})
	b.Occasion = &HobbyOccasion{Kind: "music", Lead: lead, Place: b.hobbyPlace(lead), Size: 1, Begin: b.now, Until: b.now + 10}
	music := b.resolveShow(b.now)
	heard := b.soundsDuringAction(nil, Event{}, Event{Kind: music.kind, ActorID: lead, Payload: music.payload})
	nearHeard, farHeard := false, false
	for _, h := range heard {
		if h.listener == near && h.kind == Music {
			nearHeard = true
		}
		if h.listener == player && h.kind == Music {
			farHeard = true
		}
	}
	if !nearHeard || farHeard {
		t.Fatal("earshot", nearHeard, farHeard, heard)
	}
}

func TestPerformSavesAndARivalCanMiss(t *testing.T) {
	t.Parallel()
	c := townOf(t, 9, TownVillage, 0, nil)
	b := c.town
	specialist(b, player, "music", showSkill-1)
	b.ShowOffer = "music"
	if b.performOffered(player) {
		t.Fatal("skill 6 is not a specialist")
	}
	specialist(b, player, "music", showSkill)
	if !b.performOffered(player) {
		t.Fatal("offer")
	}
	r := c.Submit(player, spatialProposal(c, "perform", ActionPerform, ActionArgs{}))
	b = c.town
	if r.Status != "accepted" || b.Occasion == nil || strings.Contains(r.Message, "skill") || !strings.Contains(r.Message, "playing music") {
		t.Fatal(r.Status, r.Message, b.Occasion)
	}
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	bad := *b.Occasion
	bad.Kind = "chess"
	b.Occasion = &bad
	if saved, err = b.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("bad kind loaded")
	}
	b.Occasion = &HobbyOccasion{Kind: "music", Lead: freeTownsperson(b), Rival: player, Place: b.hobbyPlace(player), Size: 1, Begin: c.clock.Tick(), Until: c.clock.Tick() + 5, Coming: true}
	moveTo(b, freeTownsperson(b), Placement{Cell: CellPosition{FloorID: "away"}})
	missed := b.resolveShow(c.clock.Tick())
	if missed.kind != "hobby_missed" || !strings.Contains(missed.message, "didn't come") {
		t.Fatal(missed.kind, missed.message)
	}
}

func TestARivalCanRefuseTheContest(t *testing.T) {
	t.Parallel()
	c := townOf(t, 3, TownVillage, 0, nil)
	b := c.town
	lead, rival := player, freeTownsperson(b)
	specialist(b, lead, "painting", 8)
	specialist(b, rival, "painting", 4)
	moveTo(b, rival, Placement{Cell: b.Entities[lead].Placement.Cell})
	count := func(warm, outgoing int) (yes, no int) {
		withTraits(b, rival, func(e *SpatialEntity) { e.Warm, e.Outgoing = warm, outgoing })
		for day := int64(1); day <= 60; day++ {
			if b.acceptsShow(rival, "painting", tickAt(day, 21*60)) {
				yes++
			} else {
				no++
			}
		}
		return yes, no
	}
	coldYes, coldNo := count(1, 1)
	warmYes, warmNo := count(10, 10)
	if coldYes == 0 || coldNo == 0 || warmYes == 0 || warmNo == 0 || warmYes <= coldYes {
		t.Fatal("refuse", coldYes, coldNo, warmYes, warmNo)
	}
}

func seenShow(b *Town, viewer, subject string) bool {
	for _, n := range b.Notebooks[viewer] {
		if n.Subject == subject && performKind(n.Action) != "" {
			return true
		}
	}
	return false
}

func firstShow(b *Town, viewer string) NotebookEntry {
	for _, n := range b.Notebooks[viewer] {
		if performKind(n.Action) != "" {
			return n
		}
	}
	return NotebookEntry{}
}
