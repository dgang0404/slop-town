// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The sorting game says which tray is which, how far along it is, and whether
// the last one went where it should.
func TestSortingExplainsItself(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	e := b.Entities[player]
	d := catalog.Duty{Kind: "making", Action: "make"}
	_, prompt, _ := b.taskChoice(player, &e, d, catalog.TaskWords{Sorting: true}, "sort")
	for step := 1; prompt != ""; step++ {
		if !strings.Contains(prompt, fmt.Sprintf("(%d of %d)", step, e.Choice.Total)) || strings.ContainsAny(prompt, "{}") {
			t.Fatal(prompt)
		}
		var said string
		wrong := map[string]string{"left": "right", "right": "left"}[e.Choice.Answer]
		q := e.Choice
		if good, bad := b.choiceTold(player, q, catalog.TaskWords{}, true), b.choiceTold(player, q, catalog.TaskWords{}, false); good == bad || good == "" || bad == "" {
			t.Fatal(good, bad)
		} else if _, prompt, said = b.taskChoice(player, &e, d, catalog.TaskWords{Sorting: true}, wrong); !strings.HasPrefix(said+prompt, bad) {
			t.Fatal("it didn't say they were wrong:", prompt, said)
		}
	}
}

// Every task that isn't serving has moments of its own: at least two, the
// better thing to do isn't always offered first, and what's told fits the
// answer given.
func TestWorkHasMomentsOfItsOwn(t *testing.T) {
	t.Parallel()
	rows, err := lexicon.StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	c := villageAt(t, Easy, 42)
	b := c.town
	firsts, seconds := 0, 0
	for _, row := range rows {
		for _, task := range row.Work {
			d, m := task.Duty, task.Words
			if d.Kind == "serving" {
				continue
			}
			if len(m.Moments) < 2 {
				t.Errorf("%s at %s has %d moments", d.Action, row.ID, len(m.Moments))
				continue
			}
			e := b.Entities[player]
			e.Choice = TaskChoice{}
			_, prompt, _ := b.taskChoice(player, &e, d, m, "choices")
			seen := map[string]bool{}
			score, said := 0, ""
			for step := 0; prompt != ""; step++ {
				q := e.Choice
				if len(q.Options) != 2 || seen[q.Options[0]] || seen[q.Options[1]] || !strings.Contains(prompt, b.spelled(q.Options[0], b.region())) { // A Midwest town's spelling (region.go).
					t.Fatal(row.ID, d.Action, prompt)
				}
				seen[q.Options[0]], seen[q.Options[1]] = true, true
				if q.Answer == "1" {
					firsts++
				} else {
					seconds++
				}
				i := slices.IndexFunc(m.Moments, func(x catalog.Moment) bool {
					return slices.Contains(q.Options, x.Better) && slices.Contains(q.Options, x.Worse)
				})
				if i < 0 || map[string]string{"1": q.Options[0], "2": q.Options[1]}[q.Answer] != m.Moments[i].Better {
					t.Fatal("the better one isn't the answer:", prompt, q.Answer)
				}
				score, prompt, said = b.taskChoice(player, &e, d, m, q.Answer)
				if !strings.HasPrefix(said+prompt, m.Moments[i].BetterTold) {
					t.Fatal("not told how it went:", said, prompt)
				}
			}
			if score != len(seen)/2 {
				t.Fatal(row.ID, d.Action, score, len(seen))
			}
		}
	}
	if firsts == 0 || seconds == 0 {
		t.Fatal("the better one is always in the same place", firsts, seconds)
	}
}

// At a shop, the work's done at its own station, and that's what they're told.
func TestAShopsStationHasItsOwnName(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if e, ok := b.Entities[bz.FloorID+"/station"]; ok && e.Name != "" {
			if got := b.shopStationName(bz, "bench"); got != e.Name {
				t.Error(got, "isn't", e.Name)
			}
		}
	}
}

// How the choices went shows in how the work ends.
func TestChoicesDecideHowWorkEnds(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	d := b.Postings[0].Duty
	for tick := range int64(200) {
		e := b.Entities[player]
		if got := b.resolveTask(player, &e, d, tick, "1", -1); got > partial {
			t.Fatal("wrong choices came out well", got)
		}
		e = b.Entities[player]
		if got := b.resolveTask(player, &e, d, tick, "2", 2); got < sound {
			t.Fatal("right choices came out badly", got)
		}
	}
}
