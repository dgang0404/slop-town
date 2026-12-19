// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A game of cards played to the end is noted by those who played, in their
// own words, and not by someone who couldn't see it. When one player tells
// another about it, the other was there, so it checks out and trust grows
// (shared_events.go).
func TestAGameBothPlayedChecksOut(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	upAndAbout(t, b)
	players := townPlayers(b, 4)
	// Someone at home, as far down the street from the table as anyone lives.
	away, far := "", -1
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if d := manhattanDistance(b.homeOf(id).Outside, b.Entities[guest].Placement.Cell); !slices.Contains(players, id) && d > far {
			away, far = id, d
		}
	}
	seatFriends(b, players)
	for _, id := range players {
		e := b.Entities[id]
		e.Trust = nil
		e.TrustFade = nil
		b.Entities[id] = e
	}
	moveTo(b, away, Placement{Cell: b.homeOf(away).Outside})
	seq := uint64(1 << 40)
	over := Event{Scope: Scope{WorldID: "town", TimelineID: "main"}, Sequence: seq, Tick: b.now, Kind: "card_played",
		ActorID: players[0], Payload: EventPayload{Euchre: &EuchreTable{Seats: [4]string(players), Phase: "over"}}}
	b.noteGameWitnesses(over)
	for _, id := range players {
		got, ok := b.firsthandAt(id, seq)
		if !ok || got.Action != ActionCards || !got.Joined || got.Subject == id || got.Target == id {
			t.Fatal("a player didn't note the game:", id, got, ok)
		}
	}
	for id := range b.Entities {
		if _, ok := b.firsthandAt(id, seq); !ok || strings.Contains(strings.Join(players, " "), id) {
			continue
		}
		view, err := b.sightOf(over.Scope, id)
		if err != nil || !view.hasTarget(players[0]) && !view.hasTarget(players[1]) && !view.hasTarget(players[2]) && !view.hasTarget(players[3]) {
			t.Fatal("noted a game out of sight:", id)
		}
	}
	if _, ok := b.firsthandAt(away, seq); ok {
		t.Fatal("noted a game from their own doorstep:", away)
	}
	// Seen again through its last turns, the same game isn't noted twice.
	again := over
	again.Sequence++
	b.noteGameWitnesses(again)
	if _, ok := b.firsthandAt(players[1], again.Sequence); ok {
		t.Fatal("the same game noted twice")
	}
	fact, _ := b.firsthandAt(players[0], seq)
	words := b.perceivedActTold(fact, players[0], players[1])
	if !strings.HasPrefix(words, "played cards with ") || strings.Contains(words, "saw") {
		t.Fatal("a player tells it as a watcher:", words)
	}
	watcher := fact
	watcher.Joined = false
	if words := b.perceivedActTold(watcher, players[0], players[1]); !strings.HasPrefix(words, "saw ") || !strings.HasSuffix(words, "playing cards") {
		t.Fatal("a watcher's words:", words)
	}
	told := Event{Scope: over.Scope, Sequence: seq + 10, Tick: b.now + 30, Kind: "actors_conversed", ActorID: players[0],
		Payload: EventPayload{Target: players[1], Dialogue: Exchange{SpeakerSource: seq, Statement: fact.speechLine("share", "plain")}}}
	b.advanceTrust([]Event{told})
	if b.Entities[players[1]].Trust[players[0]] != 1 {
		t.Fatal("a game both played didn't check out:", b.Entities[players[1]].Trust)
	}
}
