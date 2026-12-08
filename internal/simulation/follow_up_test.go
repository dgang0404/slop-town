// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// After someone tells a memory about another person, you can ask what that
// person is like, and they answer from their own view.
func TestFollowingTheThreadOfAMemory(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guest, lina := "town/guest", b.TownsfolkID(1)
	withTraits(b, guest, func(e *SpatialEntity) {
		e.Pleased, e.Embarrassed, e.Irritated = 0, 0, 0
		e.Kept = []KeptMemory{{Sequence: 0, Tick: -1, Kind: memoryHelp, About: lina, Feeling: feelPleased, Strength: 5}}
	})
	for range 10 {
		if !b.likes(guest, lina) {
			b.warmTo(guest, lina)
		}
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect = thoughtfulLevel }) // Thoughtful enough to ask what's on their mind.
	at := b.Entities[guest].Placement.Cell
	at.X++
	moveTo(b, player, Placement{Cell: at})
	r := c.Submit(player, spatialProposal(c, "mind", ActionSpeak, ActionArgs{Target: guest, Speech: MindLine}))
	if r.Status != "accepted" || !strings.Contains(r.Message, b.Entities[lina].Name) {
		t.Fatal(r.Message)
	}
	if e := c.town.Entities[player]; e.HeardOf != lina || e.HeardFrom != guest {
		t.Fatal("the mention wasn't kept", e.HeardOf, e.HeardFrom)
	}
	choices, err := c.DialogueChoices(player, guest)
	if err != nil {
		t.Fatal(err)
	}
	var ask *DialogueChoice
	for i, ch := range choices {
		if ch.Line.Intent == likeIntent {
			ask = &choices[i]
		}
	}
	if ask == nil || ask.Words != "What's "+b.Entities[lina].Name+" like?" {
		t.Fatal("no follow-up offered", choices)
	}
	moveTo(c.town, player, Placement{Cell: at})
	r = c.Submit(player, spatialProposal(c, "like", ActionSpeak, ActionArgs{Target: guest, Speech: ask.Line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "fond of") {
		t.Fatal(r.Message)
	}
	if c.town.Entities[player].HeardOf != "" {
		t.Fatal("asking didn't close the thread")
	}
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore", err)
	}
	// Their own view: wary, trusting or unsure.
	b = c.town
	withTraits(b, guest, func(e *SpatialEntity) {
		e.Affection, e.AffectionFade, e.Trust = nil, nil, map[string]int{lina: -trustedLevel}
	})
	if got := b.likeReply(guest, lina); !strings.Contains(got, "wary") {
		t.Fatal(got)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Trust = map[string]int{lina: trustedLevel} })
	if got := b.likeReply(guest, lina); !strings.Contains(got, "trust") {
		t.Fatal(got)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Trust = nil })
	if got := b.likeReply(guest, lina); !strings.Contains(got, "all that well") {
		t.Fatal(got)
	}
	// Another day, or another listener, and the thread has gone.
	withTraits(b, player, func(e *SpatialEntity) { e.HeardOf, e.HeardFrom, e.HeardDay = lina, guest, townDay(b.now) })
	if _, words := b.followUpLine(player, "town/clerk"); words != "" {
		t.Fatal("offered to the wrong listener")
	}
	b.now += minutesPerDay
	if _, words := b.followUpLine(player, guest); words != "" {
		t.Fatal("offered the next day")
	}
	b.ContentVersion = tableSeatVersion
	b.now -= minutesPerDay
	if _, words := b.followUpLine(player, guest); words != "" {
		t.Fatal("older town offered a follow-up")
	}
}
