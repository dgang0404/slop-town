// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Every grown-up and the player hope for something they haven't reached;
// children don't yet; every goal turns up across towns.
func TestGoalsAreDrawn(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := range int64(10) {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		b := c.town
		for _, id := range b.sortedActors() {
			e := b.Entities[id]
			switch {
			case b.isChild(id) && e.Goal != "":
				t.Fatal(seed, "a child has a goal", id)
			case !b.isChild(id) && e.Goal == "":
				t.Fatal(seed, "no goal for", id)
			case e.Goal != "" && (b.reached(id, e.Goal) || e.GoalMet != 0):
				t.Fatal(seed, id, "already has what they hope for", e.Goal)
			}
			seen[e.Goal] = true
		}
		if seed == 0 && !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
	}
	for _, g := range goals {
		if !seen[g.ID] {
			t.Fatal("nobody hopes for", g.ID)
		}
	}
}

// A goal leans on a need, and is told as a hope.
func TestGoalsColourNeedsAndTalk(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = goalLove })
	if w := b.needWeights(player); w[needCompany] != 10 {
		t.Fatal("hoping for love, company weighs", w[needCompany])
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = goalLearned })
	if w := b.needWeights(player); w[needSolitude] != strongNeed {
		t.Fatal("hoping to learn, time alone weighs", w[needSolitude])
	}
	a, _ := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Goal, e.Kept, e.Mood, e.MoodFade = goalTrusted, nil, 0, 0
		e.Pleased, e.Embarrassed, e.Irritated = 0, 0, 0
	})
	moveTo(b, player, Placement{Cell: b.Entities[a].Placement.Cell})
	view, _ := b.Observe(c.scope, a)
	if x := b.answer(player, view, DialogueChoice{Line: MindLine, Words: b.mindWords()}); x.Reply != "I'd like to be someone the whole street can trust." {
		t.Fatal(x.Reply)
	}
}

// A goal that comes true is an event, a joy and a kept memory, once.
func TestAGoalComesTrue(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, _ := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Goal, e.Kept, e.Intellect, e.Pleased, e.Mood, e.MoodFade = goalLearned, nil, learnedLevel, 0, 0, 0
		e.Embarrassed, e.Irritated = 0, 0
	})
	b.advanceGoals(600)
	if b.Entities[a].GoalMet != 600 || len(b.notes) != 1 || b.notes[0].kind != goalReached || b.notes[0].payload.Goal != goalLearned {
		t.Fatal("the goal coming true wasn't noticed", b.Entities[a].GoalMet, b.notes)
	}
	b.notes = nil
	b.advanceGoals(601)
	if len(b.notes) != 0 {
		t.Fatal("it came true twice")
	}
	b.advanceGroupFeelings([]Event{{Sequence: 50, Tick: 600, Kind: goalReached, ActorID: a, Payload: EventPayload{Goal: goalLearned}}})
	e := b.Entities[a]
	if e.Pleased == 0 || len(e.Kept) != 1 || e.Kept[0].Kind != memoryGoal || e.Kept[0].Strength != b.goalJoyFor(a) {
		t.Fatal("no joy, or no memory", e.Pleased, e.Kept)
	}
	if b.GoalOf(a) != "becoming learned, come true" {
		t.Fatal(b.GoalOf(a))
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 0, 0 })
	moveTo(b, player, Placement{Cell: b.Entities[a].Placement.Cell})
	view, _ := b.Observe(c.scope, a)
	if x := b.answer(player, view, DialogueChoice{Line: MindLine, Words: b.mindWords()}); x.Reply != "I keep thinking about it: I've learned so much." {
		t.Fatal(x.Reply)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}

// The player feels the pull on some mornings, and the narrator follows the
// goal's story on some days, until it comes true; days already told stay as
// they were.
func TestThePlayerFeelsThePull(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = goalLove })
	pulls, shaped := 0, 0
	before := map[int64]string{}
	for day := range int64(30) {
		tick := day * minutesPerDay
		if p := b.DayPull(player, tick); p != "" {
			if p != goals[0].Pull {
				t.Fatal(p)
			}
			pulls++
		}
		if b.DayPull(guest, tick) != "" {
			t.Fatal("someone else's journal felt a pull")
		}
		e := b.epigraphFor(day)
		before[day] = e.ID
		if slices.Contains(goals[0].Lines, e.ID) {
			shaped++
		}
	}
	if pulls == 0 || pulls > 20 || shaped < 10 {
		t.Fatal("pulls", pulls, "shaped", shaped)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.GoalMet = 15 * minutesPerDay })
	plain := *b
	plain.Entities = map[string]SpatialEntity{}
	for id, e := range b.Entities {
		plain.Entities[id] = e
	}
	withTraits(&plain, player, func(e *SpatialEntity) { e.Goal, e.GoalMet = "", 0 })
	metDay := townDay(15 * minutesPerDay)
	for day := range int64(30) {
		switch {
		case day < metDay && b.epigraphFor(day).ID != before[day]:
			t.Fatal("a day already told changed", day)
		case day >= metDay && b.epigraphFor(day) != plain.epigraphFor(day):
			t.Fatal("the narrator kept to a goal that came true", day)
		case day >= metDay && b.DayPull(player, day*minutesPerDay) != "":
			t.Fatal("a pull toward a goal that came true", day)
		}
	}
}

// A pack can add a goal the game has no rule for; it never comes true.
// Broken goals are rejected.
func TestPacksAndBrokenGoals(t *testing.T) {
	t.Parallel()
	shop := Goal{"own-shop", "opening a shop of their own", needWork, "I'd like a shop of my own.", "You find yourself looking at empty shopfronts.", "I opened my own shop.", nil, nil, ""}
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"shops", 1}, Goals: &ListEdit[Goal]{Entries: []Goal{shop}}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 3, TownTown, 0, -1, lists).town
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "own-shop" })
	if b.reached(player, "own-shop") || b.Validate() != nil {
		t.Fatal("a pack's goal came true, or was rejected")
	}
	for name, bad := range map[string]Goal{
		"unknown need": {"x", "x", "cake", "a", "b", "c", nil, nil, ""},
		"braces":       {"y", "{y}", "", "a", "b", "c", nil, nil, ""},
		"no hope":      {"z", "z", "", "", "b", "c", nil, nil, ""},
		"unknown beat": {"w", "w", "", "a", "b", "c", nil, []string{"duel"}, ""},
	} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Goals: &ListEdit[Goal]{Entries: []Goal{bad}}}}); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
	for name, breakIt := range map[string]func(*SpatialEntity){
		"unknown goal":   func(e *SpatialEntity) { e.Goal = "cake" },
		"met, no goal":   func(e *SpatialEntity) { e.Goal, e.GoalMet = "", 5 },
		"negative meet":  func(e *SpatialEntity) { e.GoalMet = -1 },
		"not an actor's": func(e *SpatialEntity) { e.Kind = Item },
	} {
		b := townWith(t, 1, TownTown, 0, -1, nil).town
		withTraits(b, b.TownsfolkID(1), breakIt)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	old := feelingsTown(t, 42).town
	withTraits(old, guest, func(e *SpatialEntity) { e.Goal = goalLove })
	if old.Validate() == nil {
		t.Fatal("a goal in an older town was accepted")
	}
}
