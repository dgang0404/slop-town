// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Joining the law: asked at the station, in its hours, by someone fit and
// with no record. A recruit on shift drills once a day with an officer, no
// further than the officer's own level, hears of fights, and takes in
// whoever started one.
func TestJoinLaw(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, nil)
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("join-", turn), action, args))
	}
	opens := int64(c.town.Law.Opens) * 60
	keeper := c.town.station().Worker
	for range 8 * 24 * 60 { // The first opening the keeper works (days_off.go).
		if m := c.town.ClockMinute(c.clock.Tick()); m >= opens+30 && m < opens+60 && !c.town.offWork(keeper, townDay(c.clock.Tick())) {
			break
		}
		submit(ActionWait, ActionArgs{})
	}
	bz := c.town.station()
	beside := func() {
		moveTo(c.town, player, Placement{Cell: c.town.Entities[keeper].Placement.Cell})
	}
	ask := func(action ActionKind, args ActionArgs, want string) Result {
		t.Helper()
		beside()
		r := submit(action, args)
		if !strings.Contains(r.Message, want) {
			t.Fatal(want, "|", r.Status, r.Message)
		}
		return r
	}
	if c.town.businessAt(c.town.Entities[keeper].Placement.Cell) != bz {
		t.Fatal("the keeper isn't at the desk", c.town.Entities[keeper].Placement.Cell)
	}
	// Not at the station.
	moveTo(c.town, player, Placement{Cell: bz.Outside})
	if r := submit(ActionJoinLaw, ActionArgs{}); !strings.Contains(r.Message, "Ask at the police station") {
		t.Fatal("asked in the street", r.Message)
	}
	// Not fit enough, then a record.
	set := func(strength, coordination int) {
		p := c.town.Entities[player]
		p.Strength, p.Coordination = strength, coordination
		c.town.Entities[player] = p
	}
	set(3, 7)
	ask(ActionJoinLaw, ActionArgs{}, "not fit enough")
	set(7, 7)
	other := ""
	for n := 1; other == ""; n++ {
		if id := c.town.TownsfolkID(n); !slices.Contains(staffOf(bz), id) {
			other = id
		}
	}
	c.town.Record = []Offence{{Offender: player, Victim: other, Officer: keeper, Harm: 1, Tick: 1}}
	ask(ActionJoinLaw, ActionArgs{}, "Not with your record")
	c.town.Record = nil
	ask(ActionJoinLaw, ActionArgs{}, "You're a police constable now")
	if !slices.Contains(c.town.Sworn, player) || !c.town.isOfficer(player) {
		t.Fatal("not sworn", c.town.Sworn)
	}
	ask(ActionJoinLaw, ActionArgs{}, "You're a police constable already")
	if line := JournalRemembered(c.town, "Keeper looks you over, and nods. “Right. You'll keep our hours, eight till six. When there's trouble, you'll hear of it.” You're a police constable now."); !strings.HasPrefix(line, "I joined the law.") {
		t.Fatal("journal", line)
	}
	// Drill: once a shift, up to the officer's level.
	ask(ActionTrain, ActionArgs{Target: keeper}, "takes you through the drill")
	if p := c.town.Entities[player]; p.FightingPractice != 1 || p.DrillDay == 0 || p.LessonDay != 0 {
		t.Fatal("no drill counted", p.FightingPractice, p.DrillDay)
	}
	for range c.town.number(lessonMinutes) {
		submit(ActionWait, ActionArgs{})
	}
	// The keeper can pick up another task as the lesson ends. Ask again
	// when they can answer, still on the same shift.
	for c.town.residentBusy(keeper, c.clock.Tick()+1) && c.town.ClockMinute(c.clock.Tick()) < int64(c.town.Law.Closes)*60 {
		submit(ActionWait, ActionArgs{})
	}
	ask(ActionTrain, ActionArgs{Target: keeper}, "One drill a shift")
	p := c.town.Entities[player]
	p.DrillDay, p.Fighting = 0, c.town.Entities[keeper].Fighting
	c.town.Entities[player] = p
	ask(ActionTrain, ActionArgs{Target: keeper}, "taught you all it can")
	// Hearing of a fight, and taking in whoever started it.
	b := c.town
	var ids []string
	for n := 1; len(ids) < 2; n++ {
		if id := b.TownsfolkID(n); !slices.Contains(staffOf(bz), id) && b.Entities[id].aware() {
			ids = append(ids, id)
		}
	}
	offender, victim := ids[0], ids[1]
	if r := submit(ActionArrest, ActionArgs{Target: offender}); r.Status == "accepted" {
		t.Fatal("arrested for nothing", r.Message)
	}
	at := b.Entities[offender].Placement.Cell
	moveTo(b, victim, Placement{Cell: at})
	moveTo(b, player, Placement{Cell: at})
	before := cloneTown(b)
	tick := c.clock.Tick()
	b.now = tick
	// The blow takes the next sequence, the one the next turn's clock event
	// will have (coordinator.go): nobody notes that, so sightings stay in order.
	history := c.History()
	blow := Event{Scope: c.scope, Sequence: history[len(history)-1].Sequence + 1, Tick: tick, ActorID: offender, Kind: "actor_attacked", Payload: EventPayload{Target: victim, Delta: 2, Destination: at}}
	b.struck(blow)
	b.witnessFight(blow)
	if line := b.dutyCall(before, player); !strings.HasPrefix(line, "Word comes from the police station: ") || !strings.Contains(line, "has started a fight") {
		t.Fatal("no word of the fight", line, b.Callouts)
	}
	if b.dutyCall(b, player) != "" {
		t.Fatal("told twice")
	}
	r := submit(ActionArrest, ActionArgs{Target: offender})
	if r.Status != "accepted" || !strings.HasPrefix(r.Message, "You take hold of ") {
		t.Fatal("no arrest", r.Status, r.Message)
	}
	b = c.town
	if b.Entities[offender].HeldUntil == 0 || b.Entities[offender].Placement.Cell != b.lockUp() {
		t.Fatal("not held", b.Entities[offender])
	}
	if i := slices.IndexFunc(b.Record, func(o Offence) bool { return o.Offender == offender }); i < 0 || b.Record[i].Officer != player {
		t.Fatal("no record", b.Record)
	}
	if line := JournalRemembered(b, r.Message); !strings.HasPrefix(line, "I took ") {
		t.Fatal("journal", line)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore")
	}
	// Off shift, no arrests.
	for range 24 * 60 {
		if m := c.town.ClockMinute(c.clock.Tick()); m >= int64(c.town.Law.Closes)*60 {
			break
		}
		submit(ActionWait, ActionArgs{})
	}
	moveTo(c.town, player, Placement{Cell: c.town.Entities[victim].Placement.Cell})
	if r := submit(ActionArrest, ActionArgs{Target: victim}); !strings.Contains(r.Message, "not on shift") {
		t.Fatal("off shift", r.Message)
	}
}
