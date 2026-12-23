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

// A secret told on, within its owner's earshot, is a falling-out at once;
// told out of earshot, it comes back round when the one told lets it slip to
// its owner, who then knows who told.
func TestTellingOnASecret(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && !b.holds(id, valuePrivacy) {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few townsfolk")
	}
	owner, listener, about := others[0], others[1], others[2]
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		e.Placement.Cell.FloorID = "elsewhere-" + id
		b.Entities[id] = e
	}
	put := func(id string, p Placement) {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.HeldUntil, e.PausedUntil, e.BusyUntil = p, false, 0, 0, 0
		b.Entities[id] = e
	}
	put(player, street)
	put(listener, street)
	secret := Secret{From: owner, Kind: secretFond, About: about, Tick: 1}
	p := b.Entities[player]
	p.Secrets = []Secret{secret}
	b.Entities[player] = p
	lines := b.tellSecretLines(player, listener)
	if len(lines) != 1 || b.actOf(lines[0].Line).key != "tell" || !strings.Contains(lines[0].Words, b.Entities[owner].Name) || strings.Contains(lines[0].Words, "{") {
		t.Fatalf("%+v", lines)
	}
	told := Event{Kind: "actors_conversed", ActorID: player, Tick: 10, Payload: EventPayload{Target: listener, Dialogue: Exchange{Statement: lines[0].Line, Words: lines[0].Words}}}

	// Out of the owner's earshot: kept by the listener, who knows who told.
	trustBefore := b.Entities[owner].Trust[player]
	b.noteToldOn(told)
	if kept := b.Entities[listener].Secrets; len(kept) != 1 || kept[0].By != player || b.Entities[owner].Trust[player] != trustBefore {
		t.Fatalf("%+v, trust %d → %d", kept, trustBefore, b.Entities[owner].Trust[player])
	}

	// It comes back round: beside the owner, the listener lets it slip.
	put(owner, street)
	l := b.Entities[listener]
	l.Outgoing = 10
	b.Entities[listener] = l
	var slip spatialEffect
	for day := int64(0); day < 60 && slip.kind == ""; day++ {
		b.now = 20*60 + day*24*60 // Evenings, off shift.
		slip = b.gossipTurn(listener, b.now, spatialEffect{})
		if slip.kind != "" && slip.payload.Dialogue.Statement.Intent != letSlipIntent {
			slip = spatialEffect{} // Told on to someone else nearby: not this test's road.
		}
	}
	if slip.payload.Target != owner || !strings.Contains(slip.payload.Dialogue.Words, b.Entities[player].Name) {
		t.Fatalf("no slip: shift %v busy %v aware %v reach %v words %q", b.onShift(listener), b.residentBusy(listener, b.now), b.Entities[listener].aware(), inReach(b.Entities[listener].Placement.Cell, b.Entities[owner].Placement.Cell), slip.payload.Dialogue.Words)
	}
	b.noteToldOn(Event{Kind: "actors_conversed", ActorID: listener, Tick: b.now, Payload: slip.payload})
	if b.Entities[owner].Trust[player] >= trustBefore {
		t.Fatal("found out who told, but trusts them as before")
	}
	if _, row := b.Entities[owner].Rows[player]; !row {
		t.Fatal("found out who told, and no falling-out")
	}
}

// Confided in, they promised to keep it: kept for its owner's few days, the
// owner, beside them, trusts them more, once; a second-hand holder earns
// nothing, having promised nothing.
func TestASecretKeptIsAPromiseKept(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few townsfolk")
	}
	owner, keeper, about := others[0], others[1], others[2]
	street := b.Entities[owner].Placement
	street.Cell = b.workplaceDoorstep()
	for _, id := range []string{owner, keeper} {
		e := b.Entities[id]
		e.Placement, e.Asleep, e.Rows = street, false, nil
		b.Entities[id] = e
	}
	b.holdSecret(keeper, Secret{From: owner, Kind: secretFond, About: about, Tick: 100})
	before := b.Entities[owner].Trust[keeper]
	b.secretKeptTurn(owner, 200)
	if b.Entities[owner].Trust[keeper] != before {
		t.Fatal("trusted for keeping it the same day")
	}
	b.secretKeptTurn(owner, 100+8*24*60)
	if b.Entities[owner].Trust[keeper] <= before || !b.Entities[keeper].Secrets[0].Kept {
		t.Fatal("kept for eight days, no more trusted", b.Entities[owner].Trust[keeper], before)
	}
	again := b.Entities[owner].Trust[keeper]
	b.secretKeptTurn(owner, 100+9*24*60)
	if b.Entities[owner].Trust[keeper] != again {
		t.Fatal("trusted more twice for one secret kept")
	}
}
