// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Grief and sympathy differ by person: the ways of grieving lean on nature
// but aren't fixed by it, and the words of sympathy come from the speaker.
func TestGriefDiffersByPerson(t *testing.T) {
	t.Parallel()
	ways := map[string]int{}
	words := map[string]bool{}
	type lean struct{ way, of int }
	introverts, others := lean{}, lean{}
	for seed := range int64(10) {
		c := mysteryTown(t, seed)
		b := c.town
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			way := b.griefWay(id)
			if way != b.griefWay(id) {
				t.Fatal(seed, "the way of grieving isn't fixed for a person")
			}
			ways[way]++
			words[b.condoleWords(id, "Arjun")] = true
			l := &others
			if o := b.Entities[id].Outgoing; o > 0 && o <= introvertedLevel {
				l = &introverts
			}
			l.of++
			if way == griefQuiet {
				l.way++
			}
		}
	}
	if len(ways) != 4 {
		t.Fatal("not every way of grieving is drawn", ways)
	}
	if len(words) < 4 {
		t.Fatal("too few ways of offering sympathy", words)
	}
	if introverts.of == 0 || introverts.way*others.of <= others.way*introverts.of {
		t.Fatal("introverts don't lean to quiet grief", introverts, others)
	}
	for way, replies := range griefReplyFallbackByWay {
		for _, r := range replies {
			if strings.Contains(r, "Thank") {
				t.Fatal(way, "thanks for sympathy pleases the giver:", r)
			}
		}
	}
}

// The day after a death, some townsfolk call on the bereaved, say their word
// of sympathy once each, are answered in the bereaved's own way, and go on
// with their day. Both remember it.
func TestTownsfolkCallOnTheBereaved(t *testing.T) {
	t.Parallel()
	called, replies := 0, map[string]bool{}
	// Keep the original twelve towns. A person who lived alone may
	// leave nobody to call on, and the death may go undiscovered.
	// Sample more shared homes until four have had a chance of a visit.
	// Count opportunities before seeing whether anyone actually calls.
	homes := 0
	for seed := int64(0); seed < 48 && (seed < 12 || homes < 4); seed++ {
		c := mysteryTown(t, seed)
		if seed >= 12 && len(c.town.homeOf(c.town.Mystery.Victim).household()) < 2 {
			continue
		}
		c, found := untilFoundIn(t, c)
		if !found {
			continue
		}
		if len(c.town.homeOf(c.town.Mystery.Victim).household()) > 1 {
			homes++
		}
		mark := len(c.events)
		for minute := range 10 * 60 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("day-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
		}
		b := c.town
		by := map[string]int{}
		for _, e := range c.events[mark:] {
			if e.Kind != "actors_conversed" || e.Payload.Dialogue.Statement.Intent != condoleIntent {
				continue
			}
			x := e.Payload.Dialogue
			if !b.isTownsfolk(e.ActorID) || b.mourns(e.Payload.Target) == "" || strings.Contains(x.Reply, "Thank") {
				t.Fatal(seed, "sympathy misdirected or thanked", e.ActorID, e.Payload.Target, x.Reply)
			}
			if by[e.ActorID]++; by[e.ActorID] > 1 {
				t.Fatal(seed, b.theName(e.ActorID), "called twice")
			}
			replies[x.Reply] = true
			for who, kind := range map[string]string{e.ActorID: BeatCondoled, e.Payload.Target: BeatCondoledBy} {
				beats, err := b.Beats(who, historyVisit(c))
				if err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(beats, func(bt Beat) bool { return bt.Kind == kind }) {
					t.Fatal(seed, "sympathy isn't a moment of", b.theName(who), "'s story")
				}
			}
		}
		if len(by) > 0 {
			called++
		}
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			// Callers go on with their day; a visit of one's own, to a partner or someone sought, is another thing (seek.go).
			if h := b.homeAt(b.Entities[id].Placement.Cell); h != nil && h != b.homeOf(id) && !h.livesIn(b.Entities[id].Partner) && !strings.HasPrefix(b.Entities[id].Outing, seekPrefix) {
				t.Fatal(seed, b.theName(id), "never left someone else's home")
			}
		}
		if !restores(t, b, c) {
			t.Fatal(seed, b.Validate())
		}
	}
	if homes < 4 {
		t.Fatal("too few shared homes to check visits", homes)
	}
	if called < 3 {
		t.Fatal("the bereaved were called on in only", called, "towns")
	}
	if len(replies) < 4 {
		t.Fatal("the bereaved answer in too few ways", replies)
	}
}
