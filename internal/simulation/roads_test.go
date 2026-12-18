// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// The roads through a mystery (docs/plans/depth.md, step 3). Each road is
// played by a simple investigator who uses that road alone, over many seeds,
// to name the culprit:
//   - watching: waiting on the street through the evening, they see who is
//     beside the victim when the victim falls;
//   - asking: they ask every grown-up what they saw last night, check each
//     alibi with its witness, and name the one whose alibi fell through;
//   - things: they find the weapon that fits the wound and carries a fresh
//     trace, and name the only grown-up of the home it's in, or who holds it.
// A road solves a seed when it names the culprit and nobody else. The check
// keeps every road solving a fair share of seeds on its own, so a change
// can't quietly narrow the game back to one road.

// roadsPack is the murder mystery mod's weapons, with their looks, for the
// simulation's own tests (content/murder-mystery holds the real pack).
func roadsPack() Pack {
	p := mysteryPack()
	p.Weapons = &ListEdit[Weapon]{Entries: []Weapon{
		{"rolling-pin", "rolling pin", "a long, rounded bruise at the temple", "a smear of flour on its handle, and a dent in the wood", "long and round, and heavy at the ends"},
		{"flat-iron", "flat iron", "a bruise at the back of the head, flat, and pointed at one end", "a fresh scuff on its base", "heavy, with a flat base that narrows to a point"},
		{"garden-trowel", "garden trowel", "a thin scrape along the arm, as from an edge, and a bruise above the ear", "fresh soil packed under its rim", "a thin metal blade with a hard edge, on a wooden handle"},
		{"marble-bookend", "marble bookend", "a bruise on the brow, with a small cut where a corner struck", "a chip off one corner, freshly broken", "a heavy block of marble, with sharp corners"},
		{"copper-kettle", "copper kettle", "a round bruise at the shoulder, and another at the jaw", "a new dent in its side, still bright", "round-bellied copper, heavy when full"},
	}}
	return p
}

func roadsTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	lists, err := ComposeContent([]Pack{roadsPack()})
	if err != nil {
		t.Fatal(err)
	}
	return townWith(t, seed, TownVillage, 0, -1, lists)
}

// grownUps are the townsfolk a road could name: grown-ups other than the victim.
func grownUps(b *Town) []string {
	var out []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != b.Mystery.Victim && !b.isChild(id) {
			out = append(out, id)
		}
	}
	return out
}

// playUntil waits minute by minute, calling each after every minute, until
// done says so or three days pass.
func playUntil(t *testing.T, c *Coordinator, each func(), done func() bool) bool {
	t.Helper()
	for minute := range 3 * minutesPerDay {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("road-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if each != nil {
			each()
		}
		if done() {
			return true
		}
	}
	return false
}

// watching: the investigator waits on the street by the workplace, where a new
// player starts, and names whoever they see beside the victim in the minute
// the victim falls. Standing close by would stop the crime: the culprit
// strikes only unseen by anyone within three squares.
func roadWatching(t *testing.T, seed int64) (named []string) {
	c := roadsTown(t, seed)
	m := func() *Mystery { return c.town.Mystery }
	seen := false
	playUntil(t, c, func() {
		if seen || !c.town.Entities[m().Victim].Dead {
			return
		}
		seen = true
		scene, err := c.town.Observe(c.scope, player)
		if err != nil || !scene.hasTarget(m().Victim) {
			return
		}
		at := c.town.Entities[m().Victim].Placement.Cell
		for _, id := range grownUps(c.town) {
			if scene.hasTarget(id) && manhattanDistance(c.town.Entities[id].Placement.Cell, at) <= 2 {
				named = append(named, id)
			}
		}
	}, func() bool { return seen })
	return named
}

// asking: after the body is found, the investigator introduces themselves to
// and asks every grown-up about
// last night, checks each alibi with its witness, and names whoever's fell through.
func roadAsking(t *testing.T, seed int64) (named []string) {
	c, found := untilFoundIn(t, roadsTown(t, seed))
	if !found {
		return nil
	}
	for i, id := range grownUps(c.town) {
		if c.town.Entities[id].aware() {
			// Introduced first: a private person tells only people they know (values.go).
			moveTo(c.town, player, Placement{Cell: c.town.Entities[id].Placement.Cell})
			c.Submit(player, spatialProposal(c, fmt.Sprint("hello-", i), ActionIntroduce, ActionArgs{Target: id}))
			ask(t, c, id, fmt.Sprint("night-", i), LastNightLine)
		}
	}
	for i, n := range c.town.Notebooks[player] {
		if !n.Alibi || !c.town.Entities[n.Witness].aware() {
			continue
		}
		moveTo(c.town, player, Placement{Cell: c.town.Entities[n.Witness].Placement.Cell})
		choices, _ := c.town.DialogueChoices(c.scope, player, n.Witness)
		j := slices.IndexFunc(choices, func(d DialogueChoice) bool {
			return d.Line.Intent == "ask_witness" && d.Line.Source == n.SourceSequence
		})
		if j < 0 {
			continue
		}
		ask(t, c, n.Witness, fmt.Sprint("check-", i), choices[j].Line)
	}
	for _, lie := range c.town.Notebooks[player] {
		if lie.Checked != 0 && lie.Denied {
			if claim, ok := c.town.entryAt(player, lie.Checked); ok && claim.Alibi && !slices.Contains(named, claim.Subject) {
				named = append(named, claim.Subject)
			}
		}
	}
	return named
}

// things: after the body is found, the investigator examines the body and
// every weapon in town. The one whose look fits the wound and carries a fresh
// trace is the murder weapon; whoever holds it, or the only grown-up of the
// home it's in, is named.
func roadThings(t *testing.T, seed int64) (named []string) {
	c, found := untilFoundIn(t, roadsTown(t, seed))
	if !found {
		return nil
	}
	b := c.town
	wound := b.Entities[b.Mystery.Victim].CloseDetail
	for id, e := range b.Entities {
		w, ok := b.weaponKind(e)
		if !ok || e.CloseDetail == "" || b.weaponHarmText(w) != wound {
			continue
		}
		if holder := e.Placement.HolderID; holder != "" && b.Entities[holder].Kind == Actor {
			return []string{holder}
		}
		cell, _ := b.PositionOf(id)
		home := b.homeAt(cell)
		if home == nil {
			return nil
		}
		for _, who := range grownUps(b) {
			if home.livesIn(who) {
				named = append(named, who)
			}
		}
	}
	return named
}

// untilFoundIn plays a town from its start until the morning after the body is found.
func untilFoundIn(t *testing.T, c *Coordinator) (*Coordinator, bool) {
	t.Helper()
	awayFromIt(c)
	found := playUntil(t, c, nil, func() bool {
		return c.town.Mystery.Found && c.town.ClockMinute(c.clock.Tick()) >= 9*60
	})
	return c, found
}

func TestEveryRoadSolvesItsShare(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("the road check plays each town three times")
	}
	const seeds = 30
	roads := []struct {
		name  string
		play  func(*testing.T, int64) []string
		floor int // The fewest seeds of 30 it must solve alone.
	}{
		{"watching", roadWatching, 10},
		{"asking", roadAsking, 25},
		{"things", roadThings, 16}, // 18 of 30 since the staff were hired (step 3, part 3): every miss is a home of two grown-ups, the culprit and their partner.
	}
	solved := map[string]int{}
	any := 0
	for seed := range int64(seeds) {
		culprit := roadsTown(t, seed).town.Mystery.Culprit
		some := false
		for _, r := range roads {
			if named := r.play(t, seed); len(named) == 1 && named[0] == culprit {
				solved[r.name]++
				some = true
			} else if slices.Contains(named, culprit) == false && len(named) == 1 {
				t.Fatal(seed, r.name, "named the wrong person:", named, "not", culprit)
			}
		}
		if some {
			any++
		}
	}
	t.Logf("of %d seeds: watching %d, asking %d, things %d; at least one road %d", seeds, solved["watching"], solved["asking"], solved["things"], any)
	for _, r := range roads {
		if solved[r.name] < r.floor {
			t.Fatalf("%s solved %d of %d seeds alone, fewer than %d", r.name, solved[r.name], seeds, r.floor)
		}
	}
	if any < seeds {
		t.Fatalf("only %d of %d seeds could be solved by some road", any, seeds)
	}
}
