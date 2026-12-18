// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func likeALot(b *Town, id, other string) {
	e := b.Entities[id]
	e.Affection = setLevel(e.Affection, other, likedLevel)
	e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, other, b.affectionStep())
	b.Entities[id] = e
}

func firstUnattached(b *Town) string {
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.courtshipFree(id) {
			return id
		}
	}
	return ""
}

func TestCourtshipGrowsOneWay(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	a := firstUnattached(b)
	other := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != a && b.courtshipFree(id) && !b.isFamily(a, id) {
			other = id
			break
		}
	}
	if a == "" || other == "" {
		t.Fatal("need two unattached grown-ups")
	}
	likeALot(b, other, a)
	withTraits(b, a, func(e *SpatialEntity) { e.Attraction = "any"; e.Careful, e.Goal, e.GoalMet = 9, "", 0 })
	careful := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		careful += b.Entities[a].DrawnTo[other]
	}
	e := b.Entities[a]
	e.DrawnTo, e.DrawnDay, e.DrawnMet, e.DrawnFade = nil, nil, nil, nil
	b.Entities[a] = e
	withTraits(b, a, func(e *SpatialEntity) { e.Careful = 2 })
	easy := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		easy += b.Entities[a].DrawnTo[other]
	}
	if careful == 0 || easy == 0 || careful >= easy {
		t.Fatal("careful should grow slower", careful, easy)
	}
	if b.Entities[other].DrawnTo[a] != 0 {
		t.Fatal("the feeling is one-way")
	}
	likeALot(b, a, other)
	withTraits(b, a, func(e *SpatialEntity) { e.Careful, e.Goal = 5, goalLove })
	e = b.Entities[a]
	e.DrawnTo, e.DrawnDay, e.DrawnMet, e.DrawnFade, e.GoalMet = nil, nil, nil, nil, 0
	b.Entities[a] = e
	hopeful := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		hopeful += b.Entities[a].DrawnTo[other]
	}
	if hopeful <= careful {
		t.Fatal("hoping to find love should grow more readily", hopeful, careful)
	}
}

func TestNewCouplesCanDrift(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	a, other := firstUnattached(b), ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != a && b.courtshipFree(id) && !b.isFamily(a, id) {
			other = id
			break
		}
	}
	b.beginWalkingOut(a, other, 2)
	ea, eo := b.Entities[a], b.Entities[other]
	ea.DrawnTo, eo.DrawnTo = nil, nil
	ea.DrawnMet = map[string]int64{other: 2}
	eo.DrawnMet = map[string]int64{a: 2}
	b.Entities[a], b.Entities[other] = ea, eo
	b.now = tickAt(20, 8*60)
	b.fadeDrawn(b.now)
	if b.Entities[a].Partner != "" || b.Entities[other].Partner != "" {
		t.Fatal("they should have drifted", b.Entities[a].Partner)
	}
	// A couple the seed made does not drift.
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if e.Partner != "" && e.WalkedDay == 0 {
			b.fadeDrawn(tickAt(40, 8*60))
			if b.Entities[id].Partner != e.Partner {
				t.Fatal("a seeded couple drifted")
			}
			return
		}
	}
}
