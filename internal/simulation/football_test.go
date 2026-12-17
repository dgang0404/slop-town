// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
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
