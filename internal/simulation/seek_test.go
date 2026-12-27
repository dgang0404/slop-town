// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Someone who comes to see you says why: a favour they haven't asked you
// yet, news if they have any, or else just to see how you are. Each reason
// puts its own answer first.
func TestCameToSeeSaysWhy(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	var seeker string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.warm(id) && !b.hasNewsFor(c.scope, id, player) {
			if _, ok := b.openRequest(id); !ok {
				seeker = id
				break
			}
		}
	}
	if seeker == "" {
		t.Fatal("nobody without news, warmth or a request")
	}
	words, why := b.cameToSeeWords(c.scope, seeker, player)
	if why != seekForChat || !strings.Contains(words, b.Entities[seeker].Name+" comes up to you. “") || cameAbout(why) != greetingLine {
		t.Fatal("with nothing to tell or ask, they didn't come to chat:", why, words)
	}
	b.Quests = append(b.Quests, Quest{ID: "test-favour", Giver: seeker, Want: "x"})
	if words, why = b.cameToSeeWords(c.scope, seeker, player); why != seekForFavour || !strings.Contains(words, b.spelled("favour", b.region())) || cameAbout(why) != HelpLine {
		t.Fatal("with a favour to ask, they didn't ask it:", why, words)
	}
	b.Quests[len(b.Quests)-1].Told = []string{player}
	if _, why = b.cameToSeeWords(c.scope, seeker, player); why == seekForFavour {
		t.Fatal("asked again for a favour the player has heard")
	}
}

// A townsperson who finds the townsperson they came to see talks with them,
// by the rules two people at work together keep, and not over and over.
func TestSeekersTalkWithWhomTheySought(t *testing.T) {
	t.Parallel()
	talks, kinds := 0, map[string]bool{}
	for seed := range int64(8) {
		c := townOf(t, seed, TownTown, 0, nil)
		seen := len(c.History())
		last := map[[2]string]int64{}
		for minute := range 14 * 60 {
			if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("s-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
			history := c.History()
			for _, e := range history[seen:] {
				if e.Kind != "actors_conversed" || !c.town.isTownsfolk(e.ActorID) || !c.town.isTownsfolk(e.Payload.Target) {
					continue
				}
				if s := e.Payload.Dialogue.Statement; s.Intent == "bond" || s.Intent == walkOutIntent || strings.HasPrefix(s.Topic, walkTopic) ||
					c.town.Entities[e.ActorID].WalkWith != nil || c.town.Entities[e.Payload.Target].WalkWith != nil {
					continue // A walk together, asked for or under way, keeps its own talk (walk_together.go).
				}
				if e.ActorID == e.Payload.Target {
					t.Fatal(seed, "someone talked to themselves", e.ActorID)
				}
				if e.Payload.Dialogue.Statement.Topic == heldTopic {
					continue // A late answer to what was already asked (held_answer.go).
				}
				pair := [2]string{min(e.ActorID, e.Payload.Target), max(e.ActorID, e.Payload.Target)}
				if !c.town.cameToSee(pair[0], pair[1], e.Tick) && !c.town.cameToSee(pair[1], pair[0], e.Tick) {
					continue
				}
				every := min(c.town.minutesOf(pair[0], seekTalkEvery), c.town.minutesOf(pair[1], seekTalkEvery)) // Each has their own.
				if before, ok := last[pair]; ok && e.Tick-before < every {
					t.Fatal(seed, "the same two talk again too soon", pair, before, e.Tick)
				}
				last[pair] = e.Tick
				talks++
				kinds[e.Payload.Dialogue.Statement.Intent] = true
			}
			seen = len(history)
		}
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err != nil {
			t.Fatal(seed, "doesn't restore:", err)
		}
	}
	if talks == 0 {
		t.Fatal("no seeker talked with whom they sought")
	}
	t.Log(talks, kinds)
}

// A seeker who didn't find someone where they looked goes on to their home
// by a roll, likelier the closer the two are, at most once a day.
func TestSeekersTryTheHomeByCloseness(t *testing.T) {
	t.Parallel()
	b := townOf(t, 3, TownTown, 0, nil).town
	seeker, target := freeTownsperson(b), freeTownspeople(b)[1]
	if b.homeOf(seeker) == b.homeOf(target) {
		target = b.TownsfolkID(3)
	}
	tries := func(level int) int {
		e := b.Entities[seeker]
		e.Affection, e.SeekHomeDay = map[string]int{target: level}, 0
		if level == 0 {
			e.Affection = nil
		}
		b.Entities[seeker] = e
		n := 0
		for day := int64(1); day <= 200; day++ {
			if b.tryTheirHome(seeker, target, b.InteriorID, (day-1)*24*60) {
				n++
			}
		}
		return n
	}
	strangers, friends := tries(0), tries(5)
	if strangers == 0 || friends <= strangers || friends == 200 {
		t.Fatal("going on to the home doesn't follow closeness:", strangers, friends)
	}
	if b.tryTheirHome(seeker, target, b.homeOf(target).FloorID, 0) {
		t.Fatal("went on to the home from the home")
	}
	e := b.Entities[seeker]
	e.SeekHomeDay = 1
	b.Entities[seeker] = e
	if b.tryTheirHome(seeker, target, b.InteriorID, 10) {
		t.Fatal("went on to the home twice in a day")
	}
	t.Log(strangers, friends)
}
