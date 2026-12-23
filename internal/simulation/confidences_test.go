// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A fondness or a falling-out is a secret to confide, only out of anyone
// else's earshot, under Confide; heard, it's kept, once.
func TestConfidingASecret(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && !b.isFamily(player, id) && !b.related(player, id) {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few townsfolk")
	}
	listener, kai, ana := others[0], others[1], others[2]
	p := b.Entities[player]
	p.Affection = map[string]int{kai: 9, listener: 5}
	p.Rows = map[string]int64{ana: 1}
	b.Entities[player] = p
	secrets := b.secretsOf(player, listener)
	if len(secrets) != 2 || secrets[0].Kind != secretFond || secrets[0].About != kai || secrets[1].Kind != secretRow || secrets[1].About != ana {
		t.Fatalf("%+v", secrets)
	}
	// Alone together, it's offered; with someone else in earshot, it isn't.
	far := b.Entities[player].Placement
	far.Cell = b.workplaceDoorstep() // On the street, with everyone else elsewhere.
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		e.Placement.Cell.FloorID = "elsewhere-" + id
		b.Entities[id] = e
	}
	for _, id := range []string{player, listener} {
		e := b.Entities[id]
		e.Placement, e.Asleep = far, false
		b.Entities[id] = e
	}
	if !b.knowsForTalk(player, listener) {
		t.Skip("they don't know each other")
	}
	lines := b.confideLines(player, listener)
	if len(lines) != 2 || b.actOf(lines[0].Line).key != "confide" || !strings.Contains(lines[0].Words, b.Entities[kai].Name) || strings.Contains(lines[0].Words, "{") {
		t.Fatalf("%+v", lines)
	}
	e := b.Entities[kai]
	e.Placement, e.Asleep = far, false
	b.Entities[kai] = e
	if len(b.confideLines(player, listener)) != 0 {
		t.Fatal("confided with someone else in earshot")
	}
	b.keepSecret(Event{Kind: "actors_conversed", ActorID: player, Tick: 5, Payload: EventPayload{Target: listener, Dialogue: Exchange{Statement: lines[0].Line}}})
	b.keepSecret(Event{Kind: "actors_conversed", ActorID: player, Tick: 6, Payload: EventPayload{Target: listener, Dialogue: Exchange{Statement: lines[0].Line}}})
	if kept := b.Entities[listener].Secrets; len(kept) != 1 || kept[0].From != player || kept[0].About != kai || kept[0].Tick != 5 {
		t.Fatalf("%+v", kept)
	}
}
