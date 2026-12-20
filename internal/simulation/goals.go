// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Life goals and desires (docs/plans/inner-life.md, step 7). Each grown-up,
// the player too, hopes for one thing in life, drawn by the seed from the
// town's list of goals they haven't already reached:
//   - Finding someone to love: they have a partner.
//   - Being well liked: three people like them.
//   - Being trusted: a seeded quarter to third of the townsfolk trust them.
//   - Becoming learned: their intellect reaches 9.
//
// A pack can change the list, and add goals of its own; a goal the game has
// no rule for can't come true, and nothing forces any goal. A goal:
//   - Colours their needs. While it's unmet, the need it leans on weighs more:
//     company for love, liking and trust, time alone for learning.
//   - Is told as a hope. Asked what's been on their mind, someone with
//     nothing pressing and no memory to tell speaks of it.
//   - Is felt, by the player. On some mornings, the player's journal opens
//     the day with a pull toward it, told as a feeling, never as a task.
//   - Guides the narrator. While the player's goal is unmet, the day's line
//     from Shakespeare is drawn, on half the days, from the lines that suit
//     its story: the course of true love, a good deed's little candle.
//   - Comes true when its rule holds. That is an event, a strong good
//     feeling and a kept memory (memories.go).
const (
	goalReached   = "goal_reached"
	wellLikedBy   = 3
	learnedLevel  = 9
	memoryGoal    = "goal"
	goalLove      = "find-love"
	goalLiked     = "well-liked"
	goalTrusted   = "trusted"
	goalLearned   = "learned"
	maxGoalLines  = 8
	goalLineLimit = 200
)

// Seeded: each draws its own (seeded_number.go).
var (
	shapeEvery = seededNumber{"shape every", 2, 3} // The narrator follows the goal's story on one day in about this many.
	pullEvery  = seededNumber{"pull every", 2, 4}  // The player feels the pull on one morning in about this many.
)

// Goal is something a person may hope for in life.
type Goal struct {
	ID      string
	Name    string   // What it is, for developer tools: “finding someone to love”.
	Need    string   // The need it leans on (needs.go), or "".
	Hope    string   // How someone tells it: “I'd like to find someone to love, one day.”
	Pull    string   // How the player feels it: “You find yourself wondering who you might love.”
	Done    string   // How someone remembers it coming true: “I found someone to love.”
	Lines   []string // The epigraphs (narrator.go) that suit its story.
	Touches []string `json:",omitempty"` // The kinds of beat (beats.go) that bear on it, which weigh more in its story (story.go).
	Play    string   `json:",omitempty"` // The play (plays.go) its story follows, on a tie.
}

// goals is the base game's list.
var goals = []Goal{
	{goalLove, "finding someone to love", needCompany,
		"I'd like to find someone to love, one day.",
		"You find yourself wondering who, in this town, you might come to love.",
		"I found someone to love.",
		[]string{"course-of-true-love", "food-of-love", "whats-in-a-name"},
		[]string{BeatMet, BeatLetIn, BeatFelt}, "twelfth-night"},
	{goalLiked, "being well liked", needCompany,
		"I'd like people round here to think well of me.",
		"You find yourself wondering what the people on the street make of you.",
		"People round here like me now.",
		[]string{"touch-of-nature", "little-candle", "worlds-a-stage"},
		[]string{BeatMet, BeatLetIn, BeatFelt}, "as-you-like-it"},
	{goalTrusted, "being trusted by the whole street", needCompany,
		"I'd like to be someone the whole street can trust.",
		"You find yourself thinking how good it would be to have this street's trust.",
		"The whole street trusts me.",
		[]string{"love-all", "little-candle", "three-hours-too-soon"},
		[]string{BeatRumor, BeatLieFound, BeatSlip, BeatAccused, BeatSolved, BeatAccusedBy}, "much-ado"},
	{goalLearned, "becoming learned", needSolitude,
		"I'd like to know a great deal more than I do.",
		"You find yourself longing to understand more than you do.",
		"I've learned so much.",
		[]string{"thinking-makes-it-so", "wise-man", "such-stuff"},
		[]string{BeatPlace, BeatRumor}, "the-tempest"},
}

func validGoalEntry(g Goal) bool {
	if !plainText(g.Name, 80) || !plainText(g.Hope, goalLineLimit) || !plainText(g.Pull, goalLineLimit) || !plainText(g.Done, goalLineLimit) ||
		strings.ContainsAny(g.Name+g.Hope+g.Pull+g.Done, "{}") || g.Need != "" && !slices.Contains(needOrder, g.Need) || len(g.Lines) > maxGoalLines {
		return false
	}
	for _, l := range g.Lines {
		if !plainText(l, 40) {
			return false
		}
	}
	for _, k := range g.Touches {
		if _, ok := beatWeights[k]; !ok {
			return false
		}
	}
	return true
}

func (b *Town) goalList() []Goal {
	if b.Content != nil && len(b.Content.Goals) > 0 {
		return b.Content.Goals
	}
	return goals
}

func (b *Town) hasGoals() bool { return true }

// goalOf is someone's goal, if they have one.
func (b *Town) goalOf(id string) (Goal, bool) {
	g := b.Entities[id].Goal
	if g == "" || !b.hasGoals() {
		return Goal{}, false
	}
	i := slices.IndexFunc(b.goalList(), func(x Goal) bool { return x.ID == g })
	if i < 0 {
		return Goal{}, false
	}
	return b.catalogGoal(b.goalList()[i]), true
}

func (b *Town) catalogGoal(g Goal) Goal {
	if b.Phrases == nil {
		return g
	}
	g.Hope = b.phrase("goal-"+g.ID+"-hope", g.Hope)
	g.Pull = b.phrase("goal-"+g.ID+"-pull", g.Pull)
	g.Done = b.phrase("goal-"+g.ID+"-done", g.Done)
	return g
}

// hoping reports whether someone's goal is still to come true.
func (b *Town) hoping(id string) (Goal, bool) {
	g, ok := b.goalOf(id)
	return g, ok && b.Entities[id].GoalMet == 0
}

// reached reports whether a goal's rule holds for someone now. A goal the
// game has no rule for never does.
func (b *Town) reached(id, goal string) bool {
	e := b.Entities[id]
	switch goal {
	case goalLove:
		return e.Partner != ""
	case goalLiked:
		n := 0
		for _, other := range b.sortedActors() {
			if b.likes(other, id) && !b.Entities[other].Dead {
				n++
			}
		}
		return n >= wellLikedBy
	case goalTrusted:
		others, trusting := 0, 0
		for n := 1; n <= b.townsfolkCount(); n++ {
			other := b.TownsfolkID(n)
			if other == id || b.Entities[other].Dead {
				continue
			}
			others++
			if b.trusts(other, id) {
				trusting++
			}
		}
		return others > 0 && trusting*100 >= others*b.trustedShare(id)
	case goalLearned:
		return e.Intellect >= learnedLevel
	}
	return false
}

// trustedShare is how much of the street, in a hundred, must trust someone
// for them to count as trusted by it: a seeded quarter to third each (the
// owner's decisions: every townsperson at once never came true, 12 December
// 2026; half to two thirds was still out of reach, 13 December 2026).
func (b *Town) trustedShare(id string) int {
	return trustedShareMin + int(seededSample(b.Seed, "goal/trusted-share/"+id, 0)%(trustedShareMax-trustedShareMin+1))
}

const trustedShareMin, trustedShareMax = 25, 33

// addGoals gives each grown-up, and the player, a goal in a new town.
func (b *Town) addGoals() {
	if !b.hasGoals() {
		return
	}
	for _, id := range b.sortedActors() {
		if b.isChild(id) || b.Entities[id].Dead {
			continue
		}
		var open []Goal
		for _, g := range b.goalList() {
			if !b.reached(id, g.ID) {
				open = append(open, g)
			}
		}
		if len(open) == 0 {
			continue
		}
		e := b.Entities[id]
		e.Goal = open[seededSample(b.Seed, "goal/"+id, 0)%uint64(len(open))].ID
		if hope := b.asked().Hope; id == b.playerID() && slices.ContainsFunc(open, func(g Goal) bool { return g.ID == hope }) {
			e.Goal = hope // self.go
		}
		b.Entities[id] = e
	}
}

// advanceGoals notices any goal that has come true, as an event.
func (b *Town) advanceGoals(tick int64) {
	if !b.hasGoals() {
		return
	}
	for _, id := range b.sortedActors() {
		g, ok := b.hoping(id)
		if !ok || b.Entities[id].Dead || !b.reached(id, g.ID) {
			continue
		}
		e := b.Entities[id]
		e.GoalMet = tick
		b.Entities[id] = e
		b.note(id, goalReached, EventPayload{Goal: g.ID})
	}
}

// goalWeight raises the weight of the need an unmet goal leans on.
func (b *Town) goalWeight(id string, w map[string]int) {
	g, ok := b.hoping(id)
	if !ok || g.Need == "" {
		return
	}
	switch cur := w[g.Need]; {
	case cur == 0 && (g.Need == needFamily || g.Need == needWork):
		// No family or no job: nothing to lean on.
	case cur < strongNeed:
		w[g.Need] = strongNeed
	default:
		w[g.Need] = 10
	}
}

// hopedOn reports whether, on this town day, the person was still hoping.
func (b *Town) hopedOn(id string, day int64) (Goal, bool) {
	g, ok := b.goalOf(id)
	if !ok {
		return Goal{}, false
	}
	met := b.Entities[id].GoalMet
	return g, met == 0 || townDay(met) > day
}

// DayPull is the pull the player feels toward their goal on this morning,
// or "". It tells a feeling, never a task.
func (b *Town) DayPull(actor string, tick int64) string {
	day := townDay(tick)
	if actor != b.playerID() || !b.MinuteClock || seededSample(b.Seed, "goal/pull", uint64(day))%uint64(b.number(pullEvery)) != 0 {
		return ""
	}
	if g, ok := b.hopedOn(actor, day); ok {
		return g.Pull
	}
	return ""
}

// shapedEpigraph is the day's line drawn from the player's goal's story, if
// the narrator follows it today.
func (b *Town) shapedEpigraph(day int64) (Epigraph, bool) {
	g, ok := b.hopedOn(b.playerID(), day)
	if !ok || seededSample(b.Seed, "epigraph/shape", uint64(day))%uint64(b.number(shapeEvery)) != 0 {
		return Epigraph{}, false
	}
	var suit []Epigraph
	for _, e := range b.epigraphList() {
		if slices.Contains(g.Lines, e.ID) {
			suit = append(suit, e)
		}
	}
	if len(suit) == 0 {
		return Epigraph{}, false
	}
	return b.catalogEpigraph(suit[seededSample(b.Seed, "epigraph/shaped", uint64(day))%uint64(len(suit))]), true
}

// GoalOf describes someone's goal, for developer tools.
func (b *Town) GoalOf(id string) string {
	g, ok := b.goalOf(id)
	switch {
	case !ok:
		return ""
	case b.Entities[id].GoalMet != 0:
		return g.Name + ", come true"
	}
	return g.Name
}

func (b *Town) validGoal(id string, e SpatialEntity) error {
	if e.Goal == "" && e.GoalMet == 0 {
		return nil
	}
	if !b.hasGoals() || e.Kind != Actor || e.GoalMet < 0 || e.Goal == "" ||
		!slices.ContainsFunc(b.goalList(), func(g Goal) bool { return g.ID == e.Goal }) {
		return fmt.Errorf("invalid goal for %q", id)
	}
	return nil
}
