// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
	"testing"
)

// Nobody's age or birthday is known until they say, a friend says, someone who
// distrusts you won't, and the Creep Sheet has it all along.
func TestAskingAgesAndBirthdays(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player, other := b.playerID(), workerID(t, b, 0)
	b.now = tickAt(1, 600)
	b.changeBond(player, other, func(r *Bond) {})
	withTraits(b, player, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, other, 6) })
	withTraits(b, other, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, player, 6) })
	asks := func() map[string]DialogueChoice {
		out := map[string]DialogueChoice{}
		for _, c := range b.bornAsks(player, other) {
			out[strings.TrimPrefix(c.Line.Topic, bornAskTopic)] = c
		}
		return out
	}
	ask := func(what string) Exchange {
		c, ok := asks()[what]
		if !ok || b.actOf(c.Line).key != "ask" || c.Words == "" {
			t.Fatal("can't ask", what, asks())
		}
		x := b.personalExchange(player, other, c).payload.Dialogue
		b.noteBorn(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
		t.Log(x.Words, x.Reply)
		if x.Reply == "" || strings.ContainsAny(x.Reply, "{}") {
			t.Fatal(x)
		}
		return x
	}
	age := strconv.Itoa(b.Age(other, b.now))
	if b.bornKnown(player, other) != "" {
		t.Fatal("known unasked")
	}
	sheet := ""
	for _, f := range b.WholePerson(other, b.now) {
		if f.Label == "Age" {
			sheet = strings.Join(f.Items, ", ")
		}
	}
	born, _ := b.Birthday(other)
	if !strings.Contains(sheet, age) || !strings.Contains(sheet, birthdayWords(born)) {
		t.Fatal("not on the Creep Sheet", sheet)
	}
	withTraits(b, other, func(e *SpatialEntity) { e.Trust = setTo(e.Trust, player, -6) })
	if x := ask(bornToldAge); x.Delivery != bornWont || strings.Contains(x.Reply, age) || len(asks()) != 0 || b.bornKnown(player, other) != "" {
		t.Fatal("told someone they distrust", x)
	}
	b.now += minutesPerDay
	withTraits(b, other, func(e *SpatialEntity) { e.Trust = nil })
	if x := ask(bornToldAge); !strings.Contains(x.Reply, age) || !strings.Contains(b.bornKnown(player, other), age) || strings.Contains(b.bornKnown(player, other), born.Season) {
		t.Fatal("not told", x)
	}
	if ask(bornToldDay); asks()[bornToldAge].Words != "" || asks()[bornToldDay].Words != "" || !strings.Contains(b.bornKnown(player, other), birthdayWords(born)) {
		t.Fatal("asked again", asks())
	}
	for _, c := range b.bornAsks(other, player) {
		t.Fatal("the player's own is theirs to tell", c)
	}
}
