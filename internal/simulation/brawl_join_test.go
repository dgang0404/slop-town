// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"testing"
)

// The player asks in on the gang's ground, is let in or not by a check, is
// then one of them for good and ill, and can leave.
func TestJoiningAGang(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, foe := brawlTown(t)
	b := c.town
	var others []string
	for n := 1; n <= b.townsfolkCount() && len(others) < 3; n++ {
		if id := b.TownsfolkID(n); !b.isOfficer(id) && !b.isChild(id) && id != foe {
			others = append(others, id)
		}
	}
	var shops []*Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; !b.notShop(bz) && !b.turfIndoors(bz.FloorID) {
			shops = append(shops, bz)
		}
	}
	turf, theirs := shops[0], shops[1].FloorID
	b.Gangs = []Gang{{Turf: turf.FloorID, Members: others[:2], BloodDay: 1, Blood: map[string]int{theirs: 5}}, {Turf: theirs, Members: []string{others[2], foe}, BloodDay: 1, Blood: map[string]int{turf.FloorID: 5}}}
	one := others[0]
	args := ActionArgs{Target: one}
	moveTo(b, player, b.Entities[one].Placement)
	if !b.onTurf(b.Gangs[0], b.Entities[one].Placement.Cell) {
		if r := submit(ActionJoinGang, args); r.Status == "accepted" {
			t.Fatal("asked in away from their ground", r.Message)
		}
	}
	yes, no := 0, 0
	for range 40 { // Fresh asks: a day apart, as far as they know.
		b = c.town
		for _, id := range []string{player, one, others[1]} {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Placement, e.Asleep, e.Hurt, e.Seated = Placement{Cell: turf.Outside}, false, 0, false
			})
		}
		b.Gangs = slices.Clone(b.Gangs)
		b.Gangs[0].AskedDay = 0
		r := submit(ActionJoinGang, args)
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if c.town.gangOf(player) != 0 {
			no++
			if r := submit(ActionJoinGang, args); r.Status == "accepted" {
				t.Fatal("asked twice in a day")
			}
			continue
		}
		yes++
		b = c.town
		if err := b.validGangs(); err != nil {
			t.Fatal(err)
		}
		b.now = c.clock.Tick()
		if !b.sameGang(one, player) || b.badBlood(player, foe) == 0 {
			t.Fatal("one of them in name only")
		}
		b.now = 0
		left := slices.DeleteFunc(slices.Clone(c.town.Gangs[c.town.gangOf(player)].Members), func(m string) bool { return m == player })
		for _, m := range left {
			withTraits(c.town, m, func(e *SpatialEntity) { e.Affection, e.Trust = map[string]int{player: 8}, map[string]int{player: 4} })
		}
		defer func() { // A good bit less of the player, all of them.
			for _, m := range left {
				if e := c.town.Entities[m]; e.Affection[player] > 5 || e.Affection[player] < 3 || e.Trust[player] != 2 {
					t.Error("after leaving", m, e.Affection[player], e.Trust[player])
				}
			}
		}()
		if r := submit(ActionLeaveGang, ActionArgs{}); r.Status != "accepted" || c.town.gangOf(player) >= 0 {
			t.Fatal("couldn't leave", r.Message)
		}
	}
	t.Log("let in", yes, "turned away", no)
	if yes == 0 || no == 0 {
		t.Fatal("let in", yes, "turned away", no)
	}
	if r := submit(ActionLeaveGang, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("left nobody")
	}
}

// Townsfolk come and go over the months, by friendship, and the gangs stay
// sound; one down to a single person is over.
func TestGangsComeAndGo(t *testing.T) {
	t.Parallel()
	b := townWith(t, 2, TownLarge, 0, -1, brawlPack(t)).town
	was := map[string]bool{}
	for _, g := range b.Gangs {
		for _, id := range g.Members {
			was[id] = true
		}
	}
	for n := 1; n <= b.townsfolkCount(); n++ { // Circles of four friends, as living together makes them.
		withTraits(b, b.TownsfolkID(n), func(e *SpatialEntity) {
			fond := maps.Clone(e.Affection)
			if fond == nil {
				fond = map[string]int{}
			}
			for k := range 4 {
				if m := (n-1)/4*4 + k + 1; m != n && m <= b.townsfolkCount() {
					fond[b.TownsfolkID(m)] = 5
				}
			}
			e.Affection = fond
		})
	}
	joined, left, started := 0, 0, 0
	for day := int64(2); day < 120; day++ {
		had := len(b.Gangs)
		b.now = tickAt(day, 0)
		b.gangDay(day)
		started += max(0, len(b.Gangs)-had)
		if err := b.validGangs(); err != nil {
			t.Fatal(day, err)
		}
	}
	now := map[string]bool{}
	for _, g := range b.Gangs {
		for _, id := range g.Members {
			if now[id] = true; !was[id] {
				joined++
			}
		}
	}
	for id := range was {
		if !now[id] {
			left++
		}
	}
	t.Log("gangs", len(b.Gangs), "of", len(was), "left", left, "and joined", joined, "started", started, "in four months")
	if left == 0 {
		t.Fatal("nobody ever leaves")
	}
	if started == 0 || len(b.Gangs) == 0 {
		t.Fatal("no new gang where there was room for one")
	}
	for len(b.Gangs) > 0 {
		b.leaveGang(b.Gangs[0].Members[0])
		if err := b.validGangs(); err != nil {
			t.Fatal(err)
		}
	}
}
