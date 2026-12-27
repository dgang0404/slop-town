// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The class has an evening of its own and another hobby each week. It starts
// a beginner off, brings on those who have the hobby up to a point, takes
// everyone till it ends, once a week, and warms the pairs.
func TestTheEveningClass(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	if day := b.classWeekday(); day == b.bingoWeekday() || day == b.danceWeekday() {
		t.Fatal("the class is on another night's evening")
	}
	taught := map[string]bool{}
	for week := range int64(len(hobbyKinds)) {
		taught[b.classSubject(1+7*week)] = true
		if b.classSubject(1+7*week) != b.classSubject(7+7*week) {
			t.Error("the subject changed in the middle of a week")
		}
	}
	if len(taught) != len(hobbyKinds) {
		t.Error("taught in turn:", taught)
	}
	var hall *Business
	day := int64(2)
	for ; day < 16 && hall == nil; day++ {
		hall = b.classHall(tickAt(day, classFrom))
	}
	if day--; hall == nil {
		t.Fatal("no class in a fortnight")
	}
	if b.classHall(tickAt(day, classFrom-1)) != nil || b.classHall(tickAt(day, classTill)) != nil {
		t.Error("a class before it starts, or after it's done")
	}
	b.now = tickAt(day, classFrom+5)
	subject, goers := b.classSubject(day), 0
	var there []string
	for _, id := range b.sortedActors() {
		if b.classGoer(id) {
			goers++
		}
		if len(there) == 30 || b.isChild(id) || worksAt(hall, id) || !b.isTownsfolk(id) {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil = false, 0, 0, "", 0
		})
		moveTo(b, id, Placement{Cell: hall.Entry})
		if b.canTakeClass(id) {
			there = append(there, id)
		}
	}
	if goers == 0 || len(there) < 10 {
		t.Fatal("goers", goers, "there", len(there))
	}
	came, paired := map[string]int{}, 0
	for _, id := range there {
		before, had := b.skillOf(id, subject), b.hasHobby(id, subject)
		effect, no := b.planClass(id, b.Entities[id])
		if no != nil || strings.ContainsAny(effect.message, "{}|") || !strings.Contains(effect.message, subject) {
			t.Fatal(no, effect.message)
		}
		b.Entities[id] = effect.entity
		b.classTaken(Event{Kind: classKind, ActorID: id, Tick: b.now, Payload: effect.payload})
		verdict, after := effect.payload.Verdict, b.skillOf(id, subject)
		came[verdict]++
		if effect.payload.Target != "" {
			paired++
		}
		switch {
		case verdict == "class_start" && (had || after != 1), verdict == "class_on" && after != before+1, verdict == "class_full" && after != before, after > max(before, showSkill):
			t.Error(verdict, "had it", had, "from", before, "to", after)
		}
		if b.Entities[id].BusyUntil != tickAt(day, classTill)-1 || b.canTakeClass(id) {
			t.Error("they could leave early, or come twice", b.Entities[id].BusyUntil)
		}
	}
	t.Log(subject, "goers", goers, "came", came, "paired", paired)
	if came["class_start"] == 0 || paired != len(there)-1 {
		t.Error("nobody started, or somebody had no partner")
	}
	b.now = tickAt(day, classJoinTill)
	if _, no := b.planClass(b.playerID(), b.Entities[b.playerID()]); no == nil {
		t.Error("the player joined from somewhere else")
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}

// Townsfolk who mean to come walk there by themselves and sit down to it.
func TestTownsfolkComeToTheClass(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	day := int64(2)
	for ; day < 9 && b.classHall(tickAt(day, classFrom)) == nil; day++ {
	}
	b.now = tickAt(day, classFrom-5)
	c.clock.tick = b.now
	goers := map[string]bool{}
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.classGoer(id) && !b.isOfficer(id) && b.workplaceOf(id) == nil {
			goers[id] = true
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt = false, 0
				e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
			})
		}
	}
	for n := range 45 {
		if r := c.Submit(player, spatialProposal(c, "wait-"+string(rune('0'+n)), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(n, r)
		}
	}
	sat := 0
	for id := range goers {
		if e := c.town.Entities[id]; e.ClassDay == day && e.BusyWith == ActionClass {
			sat++
		}
	}
	t.Log("meant to come", len(goers), "came", sat)
	if len(goers) == 0 || sat == 0 {
		t.Error("nobody came")
	}
	if err := c.town.Validate(); err != nil {
		t.Error(err)
	}
}
