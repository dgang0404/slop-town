// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
	"testing"
)

// fondOf gives id a starting affection for toward, as if earned earlier.
func fondOf(c *Coordinator, id, toward string, level int) {
	e := c.bakery.Entities[id]
	e.Affection = map[string]int{toward: level}
	e.AffectionFade = c.bakery.renewed(nil, e.Affection, toward, c.bakery.affectionStep())
	c.bakery.Entities[id] = e
}

// rumorDayFond is rumorDay with one person already fond of another.
func rumorDayFond(t *testing.T, seed int64, version int, id, toward string, level int) *Coordinator {
	t.Helper()
	c := feelingsTown(t, seed)
	c.bakery.ContentVersion = version
	fondOf(c, id, toward, level)
	walkTo(t, c, South, South)
	waitUntilTick(t, c, 660)
	return c
}

// On seed 1 the guest tells the clerk the baker saw them sit down, and the
// porter asks the baker about it at 9:04. The baker didn't overhear it, but
// the question tells them their name was used. They now trust the guest two
// steps less, and a baker who liked the guest likes them a step less.
func TestTheWitnessFindsOutWhenAsked(t *testing.T) {
	const guest, baker, porter = "bakery/guest", "bakery/baker", "bakery/porter"
	c := rumorDayFond(t, 1, latestTableVersion, baker, guest, likedLevel)
	_, checked := rumorsIn(c)
	if len(checked) != 1 || checked[0].Tick != 124 || checked[0].ActorID != porter || checked[0].Payload.Target != baker ||
		checked[0].Payload.Dialogue.Reply != deniedReply {
		t.Fatal(checked)
	}
	b := c.bakery
	if b.Entities[baker].Trust[guest] != -lieCost || b.Entities[baker].Affection[guest] != likedLevel-1 || b.likes(baker, guest) {
		t.Fatal(b.Entities[baker].Trust, b.Entities[baker].Affection)
	}
	if b.Entities[porter].Trust[guest] != -lieCost {
		t.Fatal(b.Entities[porter].Trust)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	// Before version 56 the witness asked about it didn't react.
	old := rumorDayFond(t, 1, correctionVersion, baker, guest, likedLevel)
	if e := old.bakery.Entities[baker]; e.Trust[guest] != 0 || e.Affection[guest] != likedLevel {
		t.Fatal(e.Trust, e.Affection)
	}
}

// A witness who overhears a rumor using their name likes the teller a step
// less, as well as trusting them less. On seed 7 the player hears the clerk
// name them at 10:34.
func TestTheWitnessWhoOverhearsCools(t *testing.T) {
	const player, clerk = "bakery/player", "bakery/clerk"
	c := rumorDayFond(t, 7, latestTableVersion, player, clerk, 1)
	b := c.bakery
	if b.Entities[player].Trust[clerk] != -lieCost || b.Entities[player].Affection != nil {
		t.Fatal(b.Entities[player].Trust, b.Entities[player].Affection)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// A witness asked about a telling they overheard has reacted to it already.
func TestTheWitnessReactsOncePerTelling(t *testing.T) {
	const guest, baker = "bakery/guest", "bakery/baker"
	c := rumorDay(t, 1, latestTableVersion)
	b := c.bakery
	_, checked := rumorsIn(c)
	asked, _ := b.entryAt(checked[0].ActorID, checked[0].Payload.Dialogue.Statement.Source)
	// The baker, it turns out, overheard that telling.
	notes := b.Notebooks[baker]
	at, _ := slices.BinarySearchFunc(notes, asked.SourceSequence, func(e NotebookEntry, seq uint64) int { return cmp.Compare(e.SourceSequence, seq) })
	b.Notebooks[baker] = slices.Insert(slices.Clone(notes), at, NotebookEntry{SourceSequence: asked.SourceSequence, Subject: guest, Witness: baker})
	before := b.Entities[baker].Trust[guest]
	b.witnessFindsOut(baker, asked)
	if b.Entities[baker].Trust[guest] != before {
		t.Fatal(before, b.Entities[baker].Trust)
	}
	b.Notebooks[baker] = notes
	b.witnessFindsOut(baker, asked)
	if b.Entities[baker].Trust[guest] != before-lieCost {
		t.Fatal(before, b.Entities[baker].Trust)
	}
}
