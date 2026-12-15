// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The town's story pulls only after a stage has had room to breathe, starts
// weak, grows each day, and never goes above three in four.
func TestTheTownsPullGrowsSlowly(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownTown, 0, nil)
	b := c.town
	const reached = 10 * 24 * 60 // A tick on day 11.
	day := townDay(reached)
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "as-you-like-it", Reached: []int64{1, reached}, Kinds: []string{BeatPlace, BeatMet}}}}
	if _, ok := b.townPull(b.playerID(), day+1); ok {
		t.Fatal("a pull the day after the stage was reached")
	}
	first, ok := b.townPull(b.playerID(), day+pullRestMax)
	if !ok {
		t.Fatal("no pull after the rest")
	}
	if first.Play != "as-you-like-it" || first.Stage != 2 || !slices.Equal(first.Wants, []string{pullVisit}) {
		t.Fatal("the wrong want for “A welcome”:", first)
	}
	if first.Strength < pullStartMin || first.Strength > pullStartMax+pullGrowthMax*(pullRestMax-pullRestMin) {
		t.Fatal("the pull didn't start weak:", first.Strength)
	}
	next, _ := b.townPull(b.playerID(), day+pullRestMax+1)
	if next.Strength <= first.Strength {
		t.Fatal("the pull didn't grow:", first.Strength, next.Strength)
	}
	late, _ := b.townPull(b.playerID(), day+200)
	if late.Strength != pullCap {
		t.Fatal("the pull isn't capped at three in four:", late.Strength)
	}
	// A stage reached by a goal pulls toward people's own goals
	// (goal_pull.go); a play told out pulls nobody.
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "much-ado", Reached: []int64{1, 2}, Kinds: []string{BeatRumor, BeatLieFound}}}}
	if p, ok := b.townPull(b.playerID(), day+200); !ok || !slices.Equal(p.Wants, []string{pullGoal}) {
		t.Fatal("“Trust mended” doesn't pull toward goals:", p)
	}
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "much-ado", Reached: []int64{1, 2, reached}, Kinds: []string{BeatRumor, BeatLieFound, BeatGoal}}}}
	if p, ok := b.townPull(b.playerID(), day+200); ok {
		t.Fatal("a play told out pulled:", p)
	}
	// Nobody follows a pull more than three times in four, and a pull
	// against someone's nature is followed less.
	for _, id := range b.townsfolkIDs() {
		for _, want := range []string{pullTell, pullCheck, pullConfront, pullVisit} {
			if n := b.pullChance(id, want, pullCap); n > pullCap || n < pullCap/2 {
				t.Fatal("a pull's chance out of bounds:", id, want, n)
			}
		}
	}
}

// Townsfolk the town's story pulls toward a visit go to see someone they
// like, some and not all of them, and a stage that asks for the same people
// pulls only toward them.
func TestPulledTownsfolkSeekWhomTheyLike(t *testing.T) {
	t.Parallel()
	c := townOf(t, 5, TownTown, 0, nil)
	b := c.town
	const reached = 10 * 24 * 60
	day := townDay(reached) + 200
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "as-you-like-it", Reached: []int64{1, reached}, Kinds: []string{BeatPlace, BeatMet}}}}
	ids := b.townsfolkIDs()
	for i, id := range ids { // Everyone likes the next one along.
		e := b.Entities[id]
		e.Affection = map[string]int{ids[(i+1)%len(ids)]: likedLevel}
		b.Entities[id] = e
	}
	pulled := 0
	for _, id := range ids {
		who := b.pulledToSeek(id, day)
		if who == "" {
			continue
		}
		if !b.likes(id, who) {
			t.Fatal(id, "pulled toward someone they don't like:", who)
		}
		pulled++
	}
	if pulled == 0 || pulled == len(ids) {
		t.Fatal("pulled", pulled, "of", len(ids), "; want some and not all")
	}
	// Twelfth Night's “Fond of someone” is with the same person as “A new face”.
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "twelfth-night", Reached: []int64{1, reached}, Kinds: []string{BeatPlace, BeatMet}, With: []string{ids[0], ids[1]}}}}
	for _, id := range ids {
		if who := b.pulledToSeek(id, day); who != "" && id != ids[0] && id != ids[1] && who != ids[0] && who != ids[1] {
			t.Fatal(id, "pulled toward", who, "outside the stage's pair")
		}
	}
	// The want is an outing beside the others; some choose it.
	seeks := 0
	for d := day; d < day+10; d++ {
		for _, id := range ids {
			if who := b.pulledToSeek(id, d); who != "" && b.chooseOuting(id, (d-1)*24*60+10*60) == seekPrefix+who {
				seeks++
			}
		}
	}
	if seeks == 0 {
		t.Fatal("nobody chose the outing the story pulled them toward")
	}
	t.Log(pulled, len(ids), seeks)
}

func (b *Town) townsfolkIDs() []string {
	var ids []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		ids = append(ids, b.TownsfolkID(n))
	}
	return ids
}

// The player feels the town's story by the same rule as anyone: on some
// days and not others, once a day, from the morning, as a thought.
func TestThePlayerFeelsTheTownsPull(t *testing.T) {
	t.Parallel()
	c := townOf(t, 6, TownTown, 0, nil)
	b := c.town
	const reached = 10 * 24 * 60
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "as-you-like-it", Reached: []int64{1, reached}, Kinds: []string{BeatPlace, BeatMet}}}}
	player := b.playerID()
	e := b.Entities[player]
	affection := e.Affection
	e.Affection = map[string]int{}
	for _, id := range b.townsfolkIDs()[:3] {
		e.Affection[id] = likedLevel
	}
	b.Entities[player] = e
	felt := 0
	from := townDay(reached) + 100
	for day := from; day < from+20; day++ {
		morning := (day-1)*24*60 + 7*60 - dayStartMinute
		if line := b.feelStoryPull(player, (day-1)*24*60+5*60-dayStartMinute); line != "" {
			t.Fatal("felt before six in the morning:", line)
		}
		line := b.feelStoryPull(player, morning)
		if line == "" {
			continue
		}
		felt++
		if !strings.HasPrefix(line, "You find yourself wondering how ") {
			t.Fatal("not a thought about a visit:", line)
		}
		if again := b.feelStoryPull(player, morning+60); again != "" {
			t.Fatal("felt twice in a day:", again)
		}
		if b.feelStoryPull(b.townsfolkIDs()[0], morning) != "" {
			t.Fatal("a townsperson read a line of narration")
		}
	}
	if felt == 0 || felt == 20 {
		t.Fatal("felt on", felt, "of 20 days; want some and not all")
	}
	e = b.Entities[player]
	e.Affection = affection // Set by hand above, without its fading (affection.go).
	b.Entities[player] = e
	if b.Entities[player].PullFeltDay == 0 {
		t.Fatal("the day felt wasn't marked")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log(felt)
}

// A stage only a goal can reach pulls each person still hoping toward their
// own goal: the hopeful to be liked, toward someone who doesn't like them
// yet; the hopeful to be trusted, toward a townsperson who doesn't trust
// them yet. Love and learning pull nobody.
func TestGoalStagesPullTowardOwnGoals(t *testing.T) {
	t.Parallel()
	c := townOf(t, 5, TownTown, 0, nil)
	b := c.town
	const reached = 10 * 24 * 60
	day := townDay(reached) + 200
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "as-you-like-it", Reached: []int64{1, 2, reached}, Kinds: []string{BeatPlace, BeatMet, BeatLetIn}}}}
	pull, ok := b.townPull(b.playerID(), day)
	if !ok || !slices.Equal(pull.Wants, []string{pullGoal}) {
		t.Fatal("“A place among them” doesn't pull toward goals:", pull, ok)
	}
	ids := b.townsfolkIDs()
	setGoal := func(id, goal string) {
		e := b.Entities[id]
		e.Goal, e.GoalMet = goal, 0
		b.Entities[id] = e
	}
	counts := map[string]int{}
	for i, id := range ids {
		goal := []string{goalLiked, goalTrusted, goalLove, goalLearned}[i%4]
		setGoal(id, goal)
		want, who := b.pulled(id, day)
		if who == "" {
			continue
		}
		if want != pullGoal {
			t.Fatal(id, "pulled toward", want)
		}
		switch goal {
		case goalLiked:
			if b.likes(who, id) {
				t.Fatal(id, "pulled toward someone who already likes them")
			}
		case goalTrusted:
			if b.trusts(who, id) || !b.isTownsfolk(who) {
				t.Fatal(id, "pulled toward someone who already trusts them, or no townsperson")
			}
		default:
			t.Fatal(id, "pulled by a goal with no pull:", goal)
		}
		counts[goal]++
	}
	if counts[goalLiked]+counts[goalTrusted] == 0 {
		t.Fatal("nobody hoping to be liked or trusted was pulled")
	}
	t.Log(counts)
}

// Developer tools show the pull: resting, pulling with everyone it fits and
// whether they follow today, a stage nothing pulls toward, and a play told
// out. None of it is in the player's view.
func TestThePullsNumbersForDevelopers(t *testing.T) {
	t.Parallel()
	c := townOf(t, 5, TownTown, 0, nil)
	b := c.town
	const reached = 10 * 24 * 60
	at := func(day int64) int64 { return (day-1)*24*60 + 12*60 - dayStartMinute }
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "as-you-like-it", Reached: []int64{1, reached}, Kinds: []string{BeatPlace, BeatMet}}}}
	if lines := b.TownPullLines(at(townDay(reached) + 1)); len(lines) != 1 || !strings.Contains(lines[0], "rests until day") {
		t.Fatal("resting:", lines)
	}
	ids := b.townsfolkIDs()
	for i, id := range ids {
		e := b.Entities[id]
		e.Affection = map[string]int{ids[(i+1)%len(ids)]: likedLevel}
		b.Entities[id] = e
	}
	lines := b.TownPullLines(at(townDay(reached) + 200))
	if len(lines) < 2 || !strings.Contains(lines[0], "Pull: toward visit for \"A welcome\", 75 in 100") {
		t.Fatal("pulling:", lines)
	}
	follows := 0
	for _, l := range lines[1:] {
		if strings.HasSuffix(l, "follows today") {
			follows++
		}
	}
	if !strings.Contains(lines[0], fmt.Sprintf("%d of %d fitting follow today", follows, len(lines)-1)) {
		t.Fatal("the count doesn't match:", lines[0], follows)
	}
	b.TownStory = &TownStory{Plays: []TownPlay{{Play: "much-ado", Reached: []int64{1, 2, reached}, Kinds: []string{BeatRumor, BeatLieFound, BeatGoal}}}}
	if lines := b.TownPullLines(at(townDay(reached) + 200)); len(lines) != 1 || lines[0] != "Pull: none; the play is told out" {
		t.Fatal("told out:", lines)
	}
	view, err := c.Observe("town/player")
	if err != nil || strings.Contains(view.Text, "in 100") {
		t.Fatal("the pull's numbers in the player's view", err)
	}
	t.Log(lines)
}
