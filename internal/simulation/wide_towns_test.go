// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// unfilled reports words that never got made: an empty slot, or two spaces
// where one was left out.
func unfilled(text string) bool {
	return strings.ContainsAny(text, "{}") || strings.Contains(strings.TrimSpace(text), "  ")
}

// Any town the game can make is one people can live in: everyone has a home,
// everyone with a shift has a workplace open to them, nothing said is left
// unfilled, what's offered can be done, and the save opens again all day.
// One town of each kind here, spread over sizes, seeds and settings; a city
// is made only in the long run.
func TestAnyTownCanBeLivedIn(t *testing.T) {
	t.Parallel()
	towns := []struct {
		seed       int64
		town       string
		difficulty string
		vegan      bool
	}{
		{1, TownVillage, Easy, false}, {3, TownVillage, Medium, true}, {12, TownVillage, Hard, false},
		{5, TownTown, Medium, false}, {19, TownTown, SuperHard, true}, {23, TownTown, Easy, false},
		{8, TownLarge, Medium, false}, {31, TownCity, Medium, false},
	}
	for _, at := range towns {
		t.Run(fmt.Sprint(at.town, "-", at.seed), func(t *testing.T) {
			t.Parallel()
			if at.town == TownCity && testing.Short() {
				t.Skip("a city is made in the long run")
			}
			c, err := fullTown(TownSetup{Town: at.town, Difficulty: at.difficulty, Vegan: at.vegan}).NewCoordinator(Scope{"town", "main"}, at.seed)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			for _, id := range b.sortedActors() {
				if id != b.playerID() && !b.Entities[id].Dead && b.homeOf(id) == nil {
					t.Error("no home:", id)
				}
				if b.worksShifts(id) && b.workplaceOf(id) == nil && !b.isStaffMember(id) && b.handOf(id) == nil && b.Entities[id].Contract == nil {
					t.Error("a shift and nowhere to work it:", id)
				}
			}
			end := tickAt(2, 8*60)
			if at.town == TownLarge || at.town == TownCity {
				end = tickAt(1, 12*60) // Big towns cost more a minute, and have more going on in each.
			}
			done, asked, nextSave := map[ActionKind]int{}, 0, int64(0)
			for turn := 0; c.clock.Tick() < end; turn++ {
				if turn > 2000 {
					t.Fatal("the day never passes")
				}
				scene, err := c.Scene(player)
				if err != nil {
					t.Fatal(err)
				}
				if unfilled(scene.Text) {
					t.Fatal("words left unfilled:", scene.Text)
				}
				options, err := c.AvailableActions(player)
				if err != nil || len(options) == 0 {
					t.Fatal("nothing to do", err, scene.Text)
				}
				// The action done least so far, so the day tries as many kinds
				// as it's offered, with a quarter of an hour now and then.
				pick := options[turn%len(options)]
				for _, o := range options {
					if done[o.Action] < done[pick.Action] {
						pick = o
					}
				}
				done[pick.Action]++
				if pick.Action == ActionMove && pick.Args.Direction == "" {
					pick.Args.Direction = []Direction{North, East, South, West}[done[ActionMove]%4]
				}
				if pick.Action == ActionGoInto && pick.Args.Target != "" { // Places are named as the terminal names them.
					pick.Args.Target = b.worldPrefix() + strings.NewReplacer(" ", "-", "'", "", "’", "").Replace(pick.Args.Target)
				}
				p := spatialProposal(c, fmt.Sprint("turn-", turn), pick.Action, pick.Args)
				p.ByName = p.Args.Target != "" && pick.Action != ActionGoInto // A menu names things; the game finds them.
				r := c.Submit(player, p)
				if turn%2 == 1 {
					for n := range 15 {
						was := c.clock.Tick()
						r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", turn, "-", n), ActionWait, ActionArgs{}))
						if r.Status != "accepted" {
							t.Fatal("couldn't wait:", r.Message)
						}
						if c.clock.Tick() <= was {
							t.Fatal("a wait took no time, after", pick.Action, r.Message)
						}
					}
				}
				if unfilled(r.Message) {
					t.Fatal("words left unfilled:", pick, r.Message)
				}
				switch {
				case r.Status == "accepted":
				case r.Code == "ambiguous_target", pick.Action == ActionGoInto && pick.Args.Target == "", pick.Action == ActionAskTable:
					asked++ // Two things of one name, or a place or a line left to choose: the player's asked which.
				case r.Code == "line_unavailable" && pick.Args.Body == "" && strings.Contains(r.Message, "\n1. "):
					asked++ // A game in progress: the player sees their hand, with numbered plays to choose from.
				default:
					t.Error("offered, then refused:", pick.Action, pick.Args, r.Message)
				}
				if c.clock.Tick() >= nextSave {
					if !restores(t, c.town, c) {
						t.Fatal("the save doesn't open at", c.clock.Tick(), "after", pick.Action)
					}
					nextSave = c.clock.Tick() + 3*60
				}
			}
			if !restores(t, c.town, c) {
				t.Fatal("the save doesn't open at the end")
			}
			t.Log(len(done), "kinds of action,", asked, "asked again")
		})
	}
}
