// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A meeting promised and agreed: at the time, the player there sees whether
// it was kept. Kept, they trust each other more; broken, the one who came
// trusts the other less.
func TestPromisesToMeet(t *testing.T) {
	t.Parallel()
	for _, keep := range []bool{true, false} {
		c := villageAt(t, Easy, 42)
		b := c.town
		var other string
		for _, id := range b.Residents() {
			if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
				other = id
				break
			}
		}
		if other == "" {
			t.Skip("no townsfolk")
		}
		here := b.Entities[player].Placement
		here.Cell = b.workplaceDoorstep() // On the street.
		putAt(c, player, here, false)
		putAt(c, other, here, false)
		b = c.town
		o := b.Entities[other]
		o.Asleep, o.HeldUntil, o.Affection = false, 0, map[string]int{player: 8}
		b.Entities[other] = o
		k := b.Entities[player]
		k.Affection = map[string]int{other: 8}
		b.Entities[player] = k
		lines := b.promiseLines(player, other)
		if len(lines) != 1 || b.actOf(lines[0].Line).key != "promise" || !strings.Contains(lines[0].Words, ":") {
			t.Fatalf("%+v", lines)
		}
		b.notePromise(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other,
			Dialogue: Exchange{Statement: lines[0].Line, Delivery: "yes"}}})
		mine, theirs := b.Entities[player].Promise, b.Entities[other].Promise
		if mine == nil || theirs == nil || mine.Meet != theirs.Meet || mine.Meet <= b.now {
			t.Fatalf("%+v %+v", mine, theirs)
		}
		o = b.Entities[other]
		o.Promise.Coming = keep
		o.PausedUntil = 0
		if keep {
			o.PausedUntil = mine.Meet
		}
		b.Entities[other] = o
		trustBefore := b.Entities[player].Trust[other]
		meet, said := mine.Meet, ""
		for minute := 0; b.now < meet+1 && minute < 120; minute++ {
			if !keep && minute == 1 {
				far := c.town.Entities[other]
				far.Placement.Cell.FloorID = "nowhere-near"
				c.town.Entities[other] = far
			}
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(r)
			}
			said += r.Message
			b = c.town
		}
		name := b.Entities[other].Name
		after := b.Entities[player].Trust[other]
		switch {
		case b.Entities[player].Promise != nil || b.Entities[other].Promise != nil:
			t.Fatal("still promised after the time")
		case keep && (!strings.Contains(said, name+" is here, as promised.") || after <= trustBefore):
			t.Fatal("kept:", after, trustBefore, said[max(0, len(said)-300):])
		case !keep && (!strings.Contains(said, "didn't come") || after >= trustBefore):
			t.Fatal("broken:", after, trustBefore, said[max(0, len(said)-300):])
		}
	}
}
