// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Looking changes nothing: the scene, the menu and what could be said are
// asked for at any time, and by turns kept in memory (storage/kept_state.go),
// so a town is the same before and after. A refused turn changes nothing
// either.
func TestLookingChangesNothing(t *testing.T) {
	t.Parallel()
	for _, at := range []struct {
		seed int64
		town string
	}{{12, TownVillage}, {3, TownVillage}, {5, TownTown}} {
		t.Run(fmt.Sprint(at.town, "-", at.seed), func(t *testing.T) {
			t.Parallel()
			c, err := fullTown(TownSetup{Town: at.town}).NewCoordinator(Scope{"town", "main"}, at.seed)
			if err != nil {
				t.Fatal(err)
			}
			was := func() string {
				data, err := c.town.Snapshot()
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			broken := map[string]bool{}
			same := func(name, before string) {
				t.Helper()
				after := was()
				if after == before || broken[name] {
					return
				}
				broken[name] = true
				n := 0
				for n < min(len(before), len(after)) && before[n] == after[n] {
					n++
				}
				around := func(s string) string { return s[max(0, n-160):min(len(s), n+160)] }
				t.Errorf("%s changed the town at %d\nbefore: %s\n after: %s", name, c.clock.Tick(), around(before), around(after))
			}
			done := map[ActionKind]int{}
			for turn := 0; turn < 150; turn++ {
				before := was()
				if _, err := c.Scene(player); err != nil {
					t.Fatal(err)
				}
				same("the scene", before)
				before = was()
				options, err := c.AvailableActions(player)
				if err != nil {
					t.Fatal(err)
				}
				same("the menu", before)
				before = was()
				for _, p := range mustObserve(t, c.town, player).People {
					c.DialogueChoices(player, p.Ref)
				}
				same("what could be said", before)
				before = was()
				c.TableChoices(player)
				same("the table's talk", before)
				pick := options[turn%len(options)]
				for _, o := range options {
					if done[o.Action] < done[pick.Action] {
						pick = o
					}
				}
				done[pick.Action]++
				before = was()
				p := spatialProposal(c, fmt.Sprint("turn-", turn), pick.Action, pick.Args)
				p.ByName = p.Args.Target != ""
				if r := c.Submit(player, p); r.Status != "accepted" {
					same("being refused "+string(pick.Action), before)
				}
				for n := range 4 {
					c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", turn, "-", n), ActionWait, ActionArgs{}))
				}
			}
		})
	}
}
