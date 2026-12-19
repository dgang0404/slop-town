// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Weights come from nature and values: company for the outgoing, time alone
// for introverts, family only for those with family, work only with a job.
func TestNeedWeights(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		withTraits(b, id, func(e *SpatialEntity) { e.Goal = "" }) // Goals lean on needs too (goals.go).
		e, w := b.Entities[id], b.needWeights(id)
		switch {
		case e.Outgoing >= outgoingLevel && (w[needCompany] != 10 || w[needSolitude] != 0):
			t.Fatal(id, "outgoing", w)
		case e.Outgoing <= introvertedLevel && (w[needCompany] != 1 || w[needSolitude] != 10):
			t.Fatal(id, "introvert", w)
		case (w[needFamily] > 0) != b.hasFamily(id):
			t.Fatal(id, "family", w)
		case (w[needWork] > 0) != (b.workplaceOf(id) != nil || b.isStaffMember(id) || b.handOf(id) != nil || e.Contract != nil): // The workplace's staff work too (staff.go).
			t.Fatal(id, "work", w)
		}
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = ""; e.Outgoing = middleOutgoing })
	if w := b.needWeights(player); w[needFamily] != 0 || (w[needWork] > 0) != (b.PlayerJob != "") || w[needCompany] != 5 {
		t.Fatal("the player's needs", w)
	}
}

// What someone's doing meets their needs: time alone at home, fresh air on
// the street, company beside someone from outside the family.
func TestMeetingNeeds(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	someone := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); len(b.homeOf(id).household()) == 1 {
			someone = id
			break
		}
	}
	if someone == "" {
		t.Fatal("nobody lives alone")
	}
	moveTo(b, someone, Placement{Cell: b.homeOf(someone).Entry})
	met := b.needsMet(someone, b.occupants())
	if !strings.Contains(fmt.Sprint(met), needSolitude) || strings.Contains(fmt.Sprint(met), needAir) {
		t.Fatal("alone at home:", met)
	}
	moveTo(b, someone, Placement{Cell: b.streetEnd()})
	moveTo(b, player, Placement{Cell: b.streetEnd()})
	met = b.needsMet(someone, b.occupants())
	if !strings.Contains(fmt.Sprint(met), needAir) || !strings.Contains(fmt.Sprint(met), needCompany) || strings.Contains(fmt.Sprint(met), needSolitude) {
		t.Fatal("on the street beside the player:", met)
	}
	b.advanceNeeds(600)
	if b.Entities[someone].Met[needAir] != 600 || b.Entities[someone].Met[needCompany] != 600 {
		t.Fatal("not recorded", b.Entities[someone].Met)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}

// Focus follows how well needs are met; a strong need unmet for a day lowers
// mood in the evening; the player feels a strong need after eight hours.
func TestFocusMoodAndFeeling(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	now := int64(3 * minutesPerDay)
	all := map[string]int64{}
	for _, need := range needOrder {
		all[need] = now - 60
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Met = all })
	if b.focus(player, now) != 1 {
		t.Fatal("all met, not focused")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Met = nil })
	if b.focus(player, now) != -1 {
		t.Fatal("nothing met for days, not distracted")
	}

	moveTo(b, player, Placement{Cell: b.homeOf(player).Entry})
	withTraits(b, player, func(e *SpatialEntity) { e.Met, e.Mood, e.MoodFade = map[string]int64{needCompany: 600}, 0, 0 })
	after := 600 + int64(needLowAfter.most)
	evening := after + (needCheck-b.ClockMinute(after)+minutesPerDay)%minutesPerDay
	if b.ClockMinute(evening) != needCheck {
		t.Fatal("the test's evening is off", b.ClockMinute(evening))
	}
	b.advanceNeeds(evening)
	p := b.Entities[player]
	if p.Mood != -1 || p.NeedFelt != WantCompany {
		t.Fatal("a day without company didn't tell", p.Mood, p.NeedFelt)
	}
	view, err := b.Observe(c.scope, player)
	if err != nil || !strings.Contains(view.Text, "You'd like some company.") {
		t.Fatal("the player didn't notice", view.Text, err)
	}
}

// Townsfolk choose their outing by need: someone short of company goes to the
// workplace; an introvert who's had their fill of the workplace but no fresh air walks.
func TestChoosingTheDay(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	tick := int64(2*60 + 60) // 10:00 on day one: the workplace is open.
	var outgoing, introvert string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		switch o := b.Entities[id].Outgoing; {
		case o >= outgoingLevel && outgoing == "" && b.workplaceOf(id) == nil && !b.grieving(id) && b.Entities[id].Partner == "":
			outgoing = id
		case o <= introvertedLevel && introvert == "" && b.workplaceOf(id) == nil && b.Entities[id].Partner == "":
			introvert = id
		}
	}
	if outgoing == "" || introvert == "" {
		t.Fatal("this check needs an outgoing person and an introvert")
	}
	withTraits(b, outgoing, func(e *SpatialEntity) {
		e.Met = map[string]int64{needSolitude: tick, needFamily: tick, needAir: tick, needEasy: tick}
	})
	if got := b.chooseOuting(outgoing, tick); got != b.InteriorID && got != outingTable && b.businessOn(got) == nil {
		t.Fatal("someone outgoing chose", got)
	}
	withTraits(b, introvert, func(e *SpatialEntity) {
		e.Met = map[string]int64{needCompany: tick, needSolitude: tick, needFamily: tick, needEasy: tick}
	})
	if got := b.chooseOuting(introvert, tick); got != outingWalk {
		t.Fatal("an introvert short only of fresh air chose", got)
	}
}

// Broken needs are rejected.
func TestBrokenNeedsAreRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*SpatialEntity){
		"unknown need":     func(e *SpatialEntity) { e.Met = map[string]int64{"cake": 5} },
		"unknown feeling":  func(e *SpatialEntity) { e.NeedFelt = "want_cake" },
		"outing, no day":   func(e *SpatialEntity) { e.Outing = outingWalk },
		"negative meeting": func(e *SpatialEntity) { e.Met = map[string]int64{needAir: -1} },
	} {
		b := townWith(t, 1, TownTown, 0, -1, nil).town
		withTraits(b, b.TownsfolkID(1), breakIt)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
