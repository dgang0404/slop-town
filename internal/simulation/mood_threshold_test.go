// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSpiritLinesFollowNature(t *testing.T) {
	t.Parallel()
	sawLow, sawGood := map[int]bool{}, map[int]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		if b.ContentVersion != latestContentVersion {
			t.Fatal(b.ContentVersion)
		}
		for id, e := range b.Entities {
			if e.Kind != Actor {
				if e.LowAt != 0 || e.GoodAt != 0 {
					t.Fatal("a spirit line on", id)
				}
				continue
			}
			if e.LowAt < 1 || e.LowAt > 3 || e.GoodAt < 1 || e.GoodAt > 3 {
				t.Fatal(id, e.LowAt, e.GoodAt)
			}
			if e.Nerves >= focusedLevel && e.LowAt > 2 {
				t.Fatal(id, "nervous low line", e.LowAt)
			}
			if e.Nerves > 0 && e.Nerves <= calmLevel && e.LowAt < 2 {
				t.Fatal(id, "calm low line", e.LowAt)
			}
			if b.warm(id) && e.GoodAt > 2 {
				t.Fatal(id, "warm good line", e.GoodAt)
			}
			if b.prickly(id) && e.GoodAt < 2 {
				t.Fatal(id, "prickly good line", e.GoodAt)
			}
			sawLow[e.LowAt] = true
			sawGood[e.GoodAt] = true
			e.Mood = -e.LowAt
			if !b.feelsLow(e) || b.feelsGood(e) {
				t.Fatal(id, "low", e.LowAt, e.Mood)
			}
			e.Mood = e.GoodAt
			if !b.feelsGood(e) || b.feelsLow(e) {
				t.Fatal(id, "good", e.GoodAt, e.Mood)
			}
			if seed == 1 && id == b.playerID() {
				data, err := b.Snapshot()
				if err != nil {
					t.Fatal(err)
				}
				again, err := RestoreTown(data, b.WorldID, c.clock)
				if err != nil {
					t.Fatal(err)
				}
				saved := again.Entities[id]
				if saved.LowAt != e.LowAt || saved.GoodAt != e.GoodAt {
					t.Fatal("spirit lines did not survive the save", saved.LowAt, saved.GoodAt, e.LowAt, e.GoodAt)
				}
			}
		}
	}
	if !sawLow[1] || !sawLow[3] || !sawGood[1] || !sawGood[3] {
		t.Fatal(sawLow, sawGood)
	}
}

func TestOlderTownsShareOneSpiritLine(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	const guest = "town/guest"
	person := b.Entities[guest]
	person.LowAt, person.GoodAt = 1, 1
	person.Mood = -1
	b.Entities[guest] = person
	if b.feelsLow(b.Entities[guest]) {
		t.Fatal("an older town used a personal line")
	}
	person.Mood = -moodShown
	b.Entities[guest] = person
	if !b.feelsLow(b.Entities[guest]) || b.feelsGood(b.Entities[guest]) {
		t.Fatal("the shared low line moved")
	}
	person.Mood = moodShown
	b.Entities[guest] = person
	if !b.feelsGood(b.Entities[guest]) {
		t.Fatal("the shared good line moved")
	}
}
