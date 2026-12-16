// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
	"testing"
)

// fondOf gives id a starting affection for toward, as if earned earlier.
func fondOf(c *Coordinator, id, toward string, level int) {
	e := c.town.Entities[id]
	e.Affection = map[string]int{toward: level}
	e.AffectionFade = c.town.renewed(nil, e.Affection, toward, c.town.affectionStep())
	c.town.Entities[id] = e
}

// rumorDayFond is rumorDay with one person already fond of another.
func rumorDayFond(t *testing.T, seed int64, id, toward string, level int) *Coordinator {
	t.Helper()
	c := fullFeelingsTown(t, seed)
	fondOf(c, id, toward, level)
	waitUntilTick(t, c, 660)
	return c
}

// On seed 109 the clerk tells the guest a townsperson saw them sit down, and
// someone else asks that townsperson about it at 7:26. The witness didn't
// overhear it, but the question tells them their name was used. They now
// trust the clerk less, and if they liked the clerk they like them a step
// less. Who is named, and who asks, the seed decides (seed 48 while the
// workers sat by the table, workplace_floor.go).
func TestTheWitnessFindsOutWhenAsked(t *testing.T) {
	t.Parallel()
	const clerk = "town/clerk"
	_, first := rumorsIn(rumorDay(t, 109)) // Who is asked, to start them fond of the clerk.
	if len(first) != 1 {
		t.Fatal(first)
	}
	witness, asker := first[0].Payload.Target, first[0].ActorID
	c := fullFeelingsTown(t, 109)
	fondOf(c, witness, clerk, likedLevel)
	moveTo(c.town, "town/player", c.town.Entities["town/guest"].Placement)
	waitUntilTick(t, c, 660)
	told, checked := rumorsIn(c)
	if len(checked) != 1 || checked[0].Tick != first[0].Tick || checked[0].ActorID != asker || checked[0].Payload.Target != witness ||
		!isAny(c.town, checked[0].Payload.Dialogue.Reply, "reply-witness-denied") {
		t.Fatal(checked)
	}
	if i := slices.IndexFunc(told, func(e Event) bool { return e.Payload.Dialogue.RumorWitness == witness }); i > 0 {
		told = told[i:]
	}
	b := c.town
	if _, overheard := b.entryAt(witness, told[0].Sequence); overheard {
		t.Fatal("the witness overheard it")
	}
	if b.Entities[witness].Trust[clerk] != -b.lieCost(witness, "") || b.Entities[witness].Affection[clerk] != likedLevel-1 || b.likes(witness, clerk) {
		t.Fatal(b.Entities[witness].Trust, b.Entities[witness].Affection)
	}
	if b.Entities[asker].Trust[clerk] != -b.lieCost(asker, "") {
		t.Fatal(b.Entities[asker].Trust)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// A witness who overhears a rumor using their name likes the teller a step
// less, as well as trusting them less. On seed 41 the clerk names the player,
// and the player cools toward the clerk but not the guest.
func TestTheWitnessWhoOverhearsCools(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 41)
	b := c.town
	me := b.Entities[player]
	me.Affection = map[string]int{clerk: 2, guest: 2}
	me.AffectionFade = b.renewed(b.renewed(nil, me.Affection, clerk, b.affectionStepOf(player)), me.Affection, guest, b.affectionStepOf(player))
	b.Entities[player] = me
	moveTo(b, player, b.Entities[guest].Placement)
	waitUntilTick(t, c, 660)
	named, _ := namingThePlayer(c)
	if len(named) == 0 || named[0].ActorID != clerk {
		t.Fatal(named)
	}
	b = c.town
	t.Log(b.Entities[player].Trust, b.Entities[player].Affection)
	if b.Entities[player].Trust[clerk] != -b.lieCost(player, "") || b.Entities[player].Affection[clerk] != 1 || b.Entities[player].Affection[guest] != 2 {
		t.Fatal(b.Entities[player].Trust, b.Entities[player].Affection)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// A witness asked about a telling they overheard has reacted to it already.
func TestTheWitnessReactsOncePerTelling(t *testing.T) {
	t.Parallel()
	c := rumorDay(t, 109)
	b := c.town
	_, checked := rumorsIn(c)
	if len(checked) == 0 {
		t.Fatal("nobody asked the witness")
	}
	asked, _ := b.entryAt(checked[0].ActorID, checked[0].Payload.Dialogue.Statement.Source)
	baker, guest := checked[0].Payload.Target, asked.Subject // The witness asked, and the one who made it up.
	// The witness, it turns out, overheard that telling.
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
	if b.Entities[baker].Trust[guest] != before-b.lieCost(baker, "") {
		t.Fatal(before, b.Entities[baker].Trust)
	}
}
