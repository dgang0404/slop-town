// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Whose corner it is, then who runs with them: from a friend, not from
// someone who distrusts you, and never one of their own.
func TestTalkOfTheGangs(t *testing.T) {
	t.Parallel()
	c, _, friend := brawlTown(t)
	b := c.town
	player := b.playerID()
	b.now = c.clock.Tick()
	var folk []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != friend && !b.isChild(id) && !b.isOfficer(id) && !b.isFamily(id, friend) && len(folk) < 3 {
			folk = append(folk, id)
		}
	}
	know := func(x, y string) {
		b.changeBond(x, y, func(r *Bond) {})
		b.changeBond(y, x, func(r *Bond) {})
	}
	know(player, friend)
	for _, id := range folk {
		know(friend, id)
		know(player, id)
		withTraits(b, friend, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, id, 0) })
	}
	b.Gangs = []Gang{{Turf: b.gangTurfs()[0], Members: folk, BloodDay: 1}}
	withTraits(b, friend, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, player, 6) })
	asks := func(of string) map[string]DialogueChoice {
		out := map[string]DialogueChoice{}
		for _, c := range b.gangAsks(player, of) {
			out[strings.TrimPrefix(c.Line.Topic, gangAskTopic)] = c
		}
		return out
	}
	ask := func(of, what string) Exchange {
		c, ok := asks(of)[what]
		if !ok || b.actOf(c.Line).key != "ask" || c.Words == "" {
			t.Fatal("can't ask", what, asks(of))
		}
		x := b.personalExchange(player, of, c).payload.Dialogue
		b.noteGangTalk(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: of, Dialogue: x}})
		t.Log(x.Words, x.Reply)
		if x.Reply == "" || strings.ContainsAny(x.Reply, "{}") {
			t.Fatal(x)
		}
		return x
	}
	if _, ok := asks(friend)[gangWho]; ok {
		t.Fatal("asked who before knowing there's anyone")
	}
	withTraits(b, friend, func(e *SpatialEntity) { e.Trust = setTo(e.Trust, player, -6) })
	if x := ask(friend, gangCorner); x.Delivery != bornWont || len(b.Entities[player].GangsHeard) != 0 || len(asks(friend)) != 0 {
		t.Fatal("told someone they distrust", x)
	}
	b.now += minutesPerDay
	withTraits(b, friend, func(e *SpatialEntity) { e.Trust = nil })
	if x := ask(friend, gangCorner); !strings.Contains(strings.ToLower(x.Reply), strings.ToLower(b.cornerWords(b.Gangs[0].Turf))) || !b.gangHeard(player, 0) {
		t.Fatal("not told whose corner", x)
	}
	if _, ok := asks(friend)[gangCorner]; ok {
		t.Fatal("asked again what they know")
	}
	x := ask(friend, gangWho)
	named := b.Entities[player].GangsHeard[b.Gangs[0].Turf]
	if len(named) != 1 || !slices.Contains(folk, named[0]) || !strings.Contains(x.Reply, b.personName(named[0])) || b.gangKnown(player, named[0]) == "" {
		t.Fatal("nobody named", x, named)
	}
	for _, id := range folk {
		if id != named[0] && b.gangKnown(player, id) != "" {
			t.Fatal("known unasked", id)
		}
	}
	other := folk[(slices.Index(folk, named[0])+1)%len(folk)]
	withTraits(b, other, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, player, 6) })
	if x := ask(other, gangWho); x.Delivery != bornWont {
		t.Fatal("one of them named another", x)
	}
	if err := b.validGangsHeard(player, b.Entities[player]); err != nil {
		t.Fatal(err)
	}
	b.Gangs = nil
	if len(b.gangAsks(player, folk[2])) != 0 {
		t.Fatal("asked of gangs where there are none")
	}
}
