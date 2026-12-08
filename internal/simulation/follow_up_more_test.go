// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The dead are asked about in the past, and a lie or a wedding can be asked
// about too.
func TestFollowingTheThreadFurther(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guest, lina := "town/guest", b.TownsfolkID(1)
	name := b.Entities[lina].Name
	b.now = c.clock.Tick()
	heard := func(m KeptMemory) {
		withTraits(b, guest, func(e *SpatialEntity) { e.Kept = []KeptMemory{m} })
		withTraits(b, player, func(e *SpatialEntity) {
			e.HeardOf, e.HeardFrom, e.HeardDay, e.HeardSeq, e.HeardAt, e.HeardAsked = m.About, guest, townDay(b.now), m.Sequence, m.Tick, false
		})
	}
	// Someone who has died.
	heard(KeptMemory{Tick: -1, Kind: memoryDeath, About: lina, Feeling: feelLow, Strength: 5})
	if _, words := b.followUpLine(player, guest); words != "What's "+name+" like?" {
		t.Fatal("asked in the past while still alive", words)
	}
	withTraits(b, lina, func(e *SpatialEntity) { e.Dead = true })
	if _, words := b.followUpLine(player, guest); words != "What was "+name+" like?" {
		t.Fatal(words)
	}
	if got := b.likeReply(guest, lina); !strings.Contains(got, "didn't know") {
		t.Fatal(got)
	}
	for range 10 {
		if !b.likes(guest, lina) {
			b.warmTo(guest, lina)
		}
	}
	if got := b.likeReply(guest, lina); !strings.Contains(got, "I was fond of") || !strings.Contains(got, "I miss") {
		t.Fatal(got)
	}
	// A lie found out.
	heard(KeptMemory{Tick: -2, Kind: memoryLie, About: lina, Feeling: feelIrritated, Strength: 5})
	if _, words := b.thingLine(player, guest); words != "What did they tell you?" {
		t.Fatal(words)
	}
	if got := b.thingReply(player, guest); !strings.Contains(got, "None of it was true") {
		t.Fatal(got)
	}
	// A wedding, answered by nature.
	heard(KeptMemory{Tick: -3, Kind: memoryWed, About: lina, Feeling: feelPleased, Strength: 5})
	if _, words := b.thingLine(player, guest); words != "How did you two meet?" {
		t.Fatal(words)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Outgoing = 9 })
	if got := b.thingReply(player, guest); !strings.Contains(got, "got talking") {
		t.Fatal(got)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Outgoing = 3 })
	if got := b.thingReply(player, guest); !strings.Contains(got, "while to notice") {
		t.Fatal(got)
	}
	b.ContentVersion = followUpThingVersion
	if _, words := b.thingLine(player, guest); words != "" {
		t.Fatal("older town asked about a wedding")
	}
	heard(KeptMemory{Tick: -1, Kind: memoryDeath, About: lina, Feeling: feelLow, Strength: 5})
	if _, words := b.followUpLine(player, guest); words != "What's "+name+" like?" {
		t.Fatal("older town asked in the past", words)
	}
}
