// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestFootballLeansFollowNature(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownVillage, 0, nil)
	b := c.town
	id := b.TownsfolkID(1)
	shoots := func(careful int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = careful })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.footballShoots(id, salt) {
				n++
			}
		}
		return n
	}
	careful, easy := shoots(9), shoots(2)
	if careful >= easy || careful == 0 || easy == 40 {
		t.Fatal("pass and shot", careful, easy)
	}
	works := func(coord int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Coordination, e.FootballSkill = coord, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.footballPassWorks(id, salt) {
				n++
			}
		}
		return n
	}
	low, high := works(1), works(10)
	if low >= high || low == 0 || high == 40 {
		t.Fatal("pass", low, high)
	}
	shots := func(strength int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Strength, e.FootballSkill = strength, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.footballShotWorks(id, salt) {
				n++
			}
		}
		return n
	}
	weak, strong := shots(1), shots(10)
	if weak >= strong || weak == 0 || strong == 40 {
		t.Fatal("shot", weak, strong)
	}
	withTraits(b, id, func(e *SpatialEntity) { e.Curious = 9 })
	bold := b.footballGatherChance(id)
	withTraits(b, id, func(e *SpatialEntity) { e.Curious = 2 })
	quiet := b.footballGatherChance(id)
	if bold <= quiet || quiet < 1 {
		t.Fatal("gather", bold, quiet)
	}
	var workMorning, offMorning int64
	for day := int64(1); day <= 14 && (workMorning == 0 || offMorning == 0); day++ {
		if b.dayOff(id, day) && offMorning == 0 {
			offMorning = tickAt(day, 10*60)
		}
		if !b.dayOff(id, day) && workMorning == 0 {
			workMorning = tickAt(day, 10*60)
		}
	}
	if workMorning == 0 || offMorning == 0 || b.footballTime(id, workMorning) || !b.footballTime(id, offMorning) || !b.footballTime(id, tickAt(1, 18*60)) {
		t.Fatal("when", workMorning, offMorning, b.footballTime(id, tickAt(1, 18*60)))
	}
	answers := func(warm, outgoing, careful int) (yes, no int) {
		withTraits(b, id, func(e *SpatialEntity) { e.Warm, e.Outgoing, e.Careful = warm, outgoing, careful })
		for day := int64(1); day <= 80; day++ {
			if b.acceptsFootball(id, tickAt(day, 18*60)) {
				yes++
			} else {
				no++
			}
		}
		return yes, no
	}
	coldYes, coldNo := answers(1, 1, 9)
	warmYes, warmNo := answers(10, 10, 2)
	if coldYes == 0 || coldNo == 0 || warmYes == 0 || warmNo == 0 || warmYes <= coldYes {
		t.Fatal("join", coldYes, coldNo, warmYes, warmNo)
	}
	short, long := 99, 0
	few, many := 99, 0
	for tick := int64(1); tick <= 80; tick++ {
		minutes, n := b.footballLength(id, tick)
		if minutes < footballMinutesMin || minutes > footballMinutesMax || n < footballExchangesMin || n > footballExchangesMax {
			t.Fatal("length", minutes, n)
		}
		if minutes < short {
			short = minutes
		}
		if minutes > long {
			long = minutes
		}
		if n < few {
			few = n
		}
		if n > many {
			many = n
		}
	}
	if short >= long || few >= many {
		t.Fatal("range", short, long, few, many)
	}
}

func TestFootballIsSeenHeardSavedAndPractised(t *testing.T) {
	t.Parallel()
	c := townOf(t, 6, TownVillage, 0, nil)
	b := c.town
	other := b.TownsfolkID(1)
	spot := b.streetEnd()
	tick := tickAt(1, 21*60)
	b.now = tick
	moveTo(b, player, Placement{Cell: spot})
	moveTo(b, other, Placement{Cell: spot})
	know := func(a, c string) {
		e := b.Entities[a]
		if e.Affection == nil {
			e.Affection = map[string]int{}
		}
		if e.AffectionFade == nil {
			e.AffectionFade = map[string]int{}
		}
		e.Affection[c] = 1
		e.AffectionFade[c] = b.affectionStepOf(a)
		b.Entities[a] = e
	}
	know(player, other)
	know(other, player)
	if !b.footballFree(other, tick) {
		t.Fatal("not free")
	}
	var stranger string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != other && !b.knowsForTalk(player, id) {
			stranger = id
			break
		}
	}
	if stranger != "" {
		moveTo(b, stranger, Placement{Cell: spot})
		for _, id := range b.footballCompany(player, tick) {
			if id == stranger {
				t.Fatal("a stranger was asked")
			}
		}
		moveTo(b, stranger, Placement{Cell: CellPosition{FloorID: "away"}})
	}
	moveTo(b, other, Placement{Cell: CellPosition{FloorID: "away"}})
	if len(b.footballCompany(player, tick)) != 0 {
		t.Fatal("someone far away was asked")
	}
	moveTo(b, other, Placement{Cell: spot})
	g := &Kickabout{Place: "street", Cell: spot}
	g.Sides[0] = []string{player}
	g.Sides[1] = []string{other}
	b.beginFootball(g, tick)
	b.Football = g
	effect := b.dueFootball(g.Next)
	if effect.kind != "football_played" || strings.Contains(effect.message, "skill") || effect.payload.Football == nil {
		t.Fatal(effect.kind, effect.message)
	}
	if !strings.Contains(effect.message, "passes") && !strings.Contains(effect.message, "keeps") && !strings.Contains(effect.message, "tackles") && !strings.Contains(effect.message, "shoots") {
		t.Fatal(effect.message)
	}
	ev := Event{Scope: c.scope, Kind: "football_played", ActorID: effect.entityID, Payload: effect.payload}
	watcher := b.TownsfolkID(2)
	moveTo(b, watcher, Placement{Cell: spot})
	seen := b.footballHeard(watcher, ev)
	if seen != effect.payload.Body || !strings.Contains(seen, b.theName(player)) && !strings.Contains(seen, b.theName(other)) {
		t.Fatal("seen", seen)
	}
	var heardAt CellPosition
	found := false
	for y := range b.Cells {
		for x := range b.Cells[y] {
			cell := CellPosition{FloorID: spot.FloorID, X: x, Y: y}
			d := manhattanDistance(spot, cell)
			if d < footballSeeReach+1 || d > footballHearReach || !b.isFloorCell(cell) {
				continue
			}
			moveTo(b, watcher, Placement{Cell: cell})
			if b.withinEarshot(watcher, spot, footballHearReach) && !b.footballSees(c.scope, watcher, g) {
				heardAt, found = cell, true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatal("no spot in earshot")
	}
	moveTo(b, watcher, Placement{Cell: heardAt})
	heard := b.footballHeard(watcher, ev)
	if heard != b.phrase("football-hear", "You hear shouts and a ball.") || strings.Contains(heard, b.theName(player)) || strings.Contains(heard, b.theName(other)) {
		t.Fatal("heard", heard)
	}
	moveTo(b, watcher, Placement{Cell: CellPosition{FloorID: "away"}})
	if b.footballHeard(watcher, ev) != "" {
		t.Fatal("far", b.footballHeard(watcher, ev))
	}
	var last string
	for i := 0; i < 8 && b.Football != nil; i++ {
		when := b.Football.Next
		step := b.dueFootball(when)
		if step.kind == "" {
			when = b.Football.Until
			step = b.dueFootball(when)
		}
		if step.payload.Football == nil || strings.Contains(step.message, "skill") {
			t.Fatal("step", step.kind, step.message)
		}
		last = step.message
		b.installFootball(step.payload.Football, when)
	}
	if b.Football != nil || !strings.Contains(last, "The game ends") {
		t.Fatal("end", b.Football, last)
	}
	if b.Entities[player].FootballSkill < 1 || b.Entities[other].FootballSkill < 1 {
		t.Fatal("skill", b.Entities[player].FootballSkill, b.Entities[other].FootballSkill)
	}
	if b.Entities[player].ChatWarmed[other] == 0 || b.Entities[other].ChatWarmed[player] == 0 {
		t.Fatal("warmth", b.Entities[player].ChatWarmed, b.Entities[other].ChatWarmed)
	}
	moveTo(b, watcher, Placement{Cell: spot})
	b.Football = g.clone()
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	bad := g.clone()
	bad.Phase = "league"
	b.Football = bad
	if saved, err = b.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("bad phase loaded")
	}
	bad = g.clone()
	bad.Phase = "play"
	bad.Sides[1] = append([]string(nil), bad.Sides[0]...)
	b.Football = bad
	if saved, err = b.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("duplicate player loaded")
	}
}
