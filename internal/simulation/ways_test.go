// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

const player, guest, clerk = "town/player", "town/guest", "town/clerk"

// say has the player, beside them, say a line to someone.
func say(t *testing.T, c *Coordinator, request, to string, line SpeechLine) Result {
	t.Helper()
	moveTo(c.town, player, Placement{Cell: c.town.Entities[to].Placement.Cell})
	return c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: to, Speech: line}))
}

// offered reports whether the player is offered these words with someone.
func offered(c *Coordinator, to, words string) bool {
	moveTo(c.town, player, Placement{Cell: c.town.Entities[to].Placement.Cell})
	choices, _ := c.town.DialogueChoices(c.scope, player, to)
	return slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Words == words })
}

// Someone prickly speaks plainly, and a careful listener trusts them for it.
func TestSpeakingPlainly(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	if got := b.plainly(player, "I saw the porter sit down."); got != "I saw the porter sit down." {
		t.Fatal("a player of middling warmth spoke plainly:", got)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 2 })
	if got := b.plainly(player, "I saw the porter sit down."); got != "To be plain with you, I saw the porter sit down." {
		t.Fatal(got)
	}
	share := Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: guest, Dialogue: Exchange{Statement: SpeechLine{Intent: "share"}}}}
	withTraits(b, guest, func(e *SpatialEntity) { e.Careful = 5 })
	b.plainTrust(share)
	if b.Entities[guest].Trust[player] != 0 {
		t.Fatal("a listener of middling care trusted them for it")
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Careful = 8 })
	b.plainTrust(share)
	if b.Entities[guest].Trust[player] != 1 {
		t.Fatal("a careful listener didn't trust a plain speaker", b.Entities[guest].Trust)
	}
}
