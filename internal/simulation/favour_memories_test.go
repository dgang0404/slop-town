// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A remembered favour keeps what was brought and why it was asked for, and
// is told that way.
func TestFavoursAreRememberedSpecifically(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	giver := b.TownsfolkID(1)
	wants := b.questWantList()
	want := wants[len(wants)-1]
	carrot := "town/favour-thing"
	b.Entities[carrot] = SpatialEntity{Name: want.Item, Kind: Item, Portable: true, Placement: Placement{HolderID: giver}}
	b.Quests = append(b.Quests, Quest{ID: errandPrefix + "1-1", Giver: giver, Want: want.ID, Day: 1, Reason: reasonWork, DoneBy: player, Told: []string{player}})
	given := Event{Kind: "item_given", ActorID: player, Sequence: 7, Tick: 5, Payload: EventPayload{Target: carrot, HolderID: giver, Errand: errandPrefix + "1-1"}}
	b.remember(given, reaction{who: giver, feeling: feelPleased, steps: 2, about: player, kind: memoryHelp})
	m, ok := b.strongestMemory(giver)
	if !ok || m.Item != want.Item || m.Why != reasonWork {
		t.Fatal("the favour wasn't kept", m)
	}
	me := b.Entities[player].IdentityName
	if got, want := b.memoryReply(giver, m), "I keep thinking of the day "+me+" brought me the "+want.Item+" I'd asked for, when I couldn't get away from work."; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	m.Why = ""
	if got, want := b.memoryReply(giver, m), "I keep thinking of the day "+me+" brought me the "+want.Item+" I'd asked for."; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if data, err := b.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("a kept favour doesn't restore", err)
	}
	if b.validFavour(KeptMemory{Kind: memoryLie, Item: "carrot"}) || b.validFavour(KeptMemory{Kind: memoryHelp, Why: reasonHome}) {
		t.Fatal("a stray favour detail was accepted")
	}
	// An older town keeps and tells it as before.
	b.ContentVersion = kneadShapingVersion
	old := KeptMemory{}
	b.noteFavour(given, &old)
	if old.Item != "" {
		t.Fatal("older town kept the favour's detail")
	}
	if got := b.memoryReply(giver, KeptMemory{Kind: memoryHelp, About: player}); got != "I keep thinking of the day "+b.theName(player)+" brought me what I'd asked for." {
		t.Fatal(got)
	}
}
