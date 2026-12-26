// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// TestLookingForBugs (bug collecting, step 1): a large town has its own
// seeded share of creatures; on a dry summer afternoon looking on the field
// finds some, rare ones less often, each first find said once; skill grows
// with looking; in the rain only those that don't mind the wet are about;
// nothing indoors; those who love bugs look on the field, the creeped-out never; and the
// save restores (bugs.go).
func TestLookingForBugs(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	wild := 0
	for _, bug := range b.Bugs {
		if bug.Place == bugsWild {
			wild++
		}
	}
	if n := len(b.Bugs) - wild; n < bugsLeast || n > bugsMost || wild < wildBugs.least || wild > wildBugs.most {
		t.Fatalf("%d bugs in town, %d beside the trail", n, wild)
	}
	again := townWith(t, 42, TownLarge, 0, -1, nil).town
	for i := range b.Bugs {
		if b.Bugs[i] != again.Bugs[i] {
			t.Fatal("the same seed gave different bugs")
		}
	}
	player := b.playerID()
	moveTo(b, player, Placement{Cell: b.Businesses[0].Entry})
	if _, failure := b.lookForBugs(Observation{ObserverID: player}, b.Entities[player]); failure == nil {
		t.Fatal("looked for bugs indoors")
	}
	field, _ := b.sportsField()
	moveTo(b, player, Placement{Cell: field})
	// Each place in turn, over the summer's dry daytimes.
	finds, firsts, rare := map[string]int{}, 0, 0
	for day := int64(1); day < 400; day++ {
		if calendarDay(day).Season != "summer" {
			continue
		}
		for minute := int64(10 * 60); minute < 16*60; minute += 7 {
			tick := tickOf(day, minute)
			if w := b.weatherAt(tick); w == "rain" || w == "snow" {
				for _, bug := range b.bugsAbout("field", tick) {
					if !bug.Wet {
						t.Fatalf("a %s about in the %s", bug.Name, w)
					}
				}
				continue
			}
			b.now = tick
			effect, failure := b.lookForBugs(Observation{ObserverID: player}, b.Entities[player])
			if failure != nil {
				t.Fatal(failure.message)
			}
			b.Entities[player] = effect.entity
			if found := effect.payload.Body; found != "" {
				finds[found]++
				if strings.Contains(effect.message, "never found one before") {
					firsts++
				}
				if want := map[string]string{bugsLoved: "could watch it for", bugsCreepy: "Your skin "}[b.bugFeeling(player)]; want != "" && !strings.Contains(effect.message, want) {
					t.Fatalf("a find without the player's feeling about it: %q", effect.message)
				}
				for _, bug := range b.Bugs {
					if bug.ID == found && bug.Rarity == 3 {
						rare++
					}
				}
			}
		}
	}
	e := b.Entities[player]
	t.Logf("%d looks, skill %d, %d kinds found: %v (%d rare finds)", e.BugSearches, e.BugSkill, len(finds), finds, rare)
	if len(finds) == 0 || firsts != len(finds) || len(e.BugsFound) != len(finds) {
		t.Fatalf("finds %v, first finds said %d times, %d noted", finds, firsts, len(e.BugsFound))
	}
	if e.BugSkill == 0 {
		t.Fatal("no skill from looking")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
	// How people feel about bugs: all three kinds in a large town. Those who
	// love them look on the field now and then; the creeped-out never do.
	feelings := map[string][]string{}
	for id := range b.Entities {
		if b.isTownsfolk(id) {
			f := b.bugFeeling(id)
			feelings[f] = append(feelings[f], id)
		}
	}
	t.Logf("%d love bugs, %d don't mind them, %d are creeped out", len(feelings[bugsLoved]), len(feelings[bugsFine]), len(feelings[bugsCreepy]))
	if len(feelings[bugsLoved]) == 0 || len(feelings[bugsFine]) == 0 || len(feelings[bugsCreepy]) == 0 {
		t.Fatal("not all three feelings about bugs in town")
	}
	if b.bugPace(feelings[bugsLoved][0]) >= bugPaceMost {
		t.Fatal("loving bugs doesn't make for patience")
	}
	creepy := feelings[bugsCreepy][0]
	moveTo(b, creepy, Placement{Cell: field})
	for tick := int64(0); tick < 200; tick++ {
		if _, ok := b.bugLookTurn(creepy, b.Entities[creepy], tick, func(Proposal) spatialEffect { return spatialEffect{} }); ok {
			t.Fatal("someone creeped out by bugs went looking for them")
		}
	}
	curious := feelings[bugsLoved][0]
	moveTo(b, curious, Placement{Cell: field})
	looked := 0
	for tick := int64(0); tick < 200; tick++ {
		if _, ok := b.bugLookTurn(curious, b.Entities[curious], tick, func(p Proposal) spatialEffect {
			if p.Action != ActionBugs {
				t.Fatal("not looking for bugs:", p.Action)
			}
			return spatialEffect{}
		}); ok {
			looked++
		}
	}
	if looked == 0 {
		t.Fatal("someone who loves bugs, on the field, never looked for them")
	}
}
