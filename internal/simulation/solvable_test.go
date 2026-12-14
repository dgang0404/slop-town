// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"sync/atomic"
	"testing"
)

// The tuning check: over 300 seeds, every crime happens, the body is found,
// and the mystery can be solved: the harm tells the weapon, and the culprit's
// alibi names a witness who is there to ask.
func TestEverySeedIsSolvable(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("the tuning check plays 300 crime nights")
	}
	// Each seed is its own town, so they run side by side, one per core
	// (docs/plans/test-speed.md).
	var redrawn atomic.Int64
	t.Run("seeds", func(t *testing.T) {
		for seed := range int64(300) {
			t.Run(fmt.Sprint("seed-", seed), func(t *testing.T) {
				t.Parallel()
				c, found := untilFound(t, seed)
				b := c.town
				m := b.Mystery
				if !found || !m.Done {
					t.Fatal(seed, "the crime never came to light", m)
				}
				if why := b.Unsolvable(); why != "" {
					t.Fatal(seed, why)
				}
				if w := b.alibiWitness(player); !b.Entities[w].aware() && !b.Entities[w].Asleep { // Asleep, they can be asked once they wake (night.go).
					t.Fatal(seed, "the alibi's witness can't be asked")
				}
				if m.Draw > 0 {
					redrawn.Add(1)
				}
			})
		}
	})
	t.Log(redrawn.Load(), "of 300 seeds drew again")
}

// A draw that can't be solved is drawn again: with two weapons that leave the
// same harm, the murder weapon is always the third, whose harm tells it.
func TestAnUnsolvableDrawIsDrawnAgain(t *testing.T) {
	t.Parallel()
	p := mysteryPack()
	p.Weapons = &ListEdit[Weapon]{Entries: []Weapon{
		{"rolling-pin", "rolling pin", "a bruise at the temple", "a smear of flour on its handle", ""},
		{"flat-iron", "flat iron", "a bruise at the temple", "a fresh scuff on its base", ""},
		{"trowel", "garden trowel", "a scrape along the arm", "fresh soil under its rim", ""},
	}}
	lists, err := ComposeContent([]Pack{p})
	if err != nil {
		t.Fatal(err)
	}
	drew := false
	for seed := range int64(12) {
		c := townWith(t, seed, TownTown, 0, -1, lists)
		b := c.town
		if b.Mystery.Weapon != "town/weapon-trowel" || b.Unsolvable() != "" {
			t.Fatal(seed, "an unsolvable mystery was kept", b.Mystery.Weapon, b.Unsolvable())
		}
		drew = drew || b.Mystery.Draw > 0
		if !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
		withMystery(b, func(m *Mystery) { m.Draw = maxDraws + 1 })
		if b.Validate() == nil {
			t.Fatal("too many draws were accepted")
		}
	}
	if !drew {
		t.Fatal("no seed drew again")
	}
	if again := townWith(t, 3, TownTown, 0, -1, lists).town; again.Mystery.Victim != townWith(t, 3, TownTown, 0, -1, lists).town.Mystery.Victim {
		t.Fatal("drawing again isn't deterministic")
	}
}

// withMystery changes a town's mystery on a copy, as a save would hold it.
func withMystery(b *Town, change func(*Mystery)) {
	m := *b.Mystery
	change(&m)
	b.Mystery = &m
}
