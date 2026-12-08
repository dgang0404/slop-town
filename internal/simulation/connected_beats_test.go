// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestConnectedBeatsAreVersionedAndValid(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	porter := "town/" + b.staffPosts()[1].LocalID()
	withTraits(b, player, func(e *SpatialEntity) { e.TalkedTo, e.TalkedAt = porter, 3 })
	if err := b.validTalk(player, b.Entities[player]); err != nil {
		t.Fatal(err)
	}
	if err := b.validTalk(player, SpatialEntity{Kind: Actor, TalkedTo: player, TalkedAt: 3}); err == nil {
		t.Fatal("talked to themselves")
	}
	before := *b
	if got := b.backToWork(c.scope, player, &before, 4); got != "" {
		t.Fatal("back to work without moving on", got)
	}
	b.ContentVersion = shortMenuVersion
	if b.ConnectsBeats() || b.looksUpMessage(c.scope, player, porter) != "" {
		t.Fatal("older town told beats")
	}
	if err := b.validTalk(player, b.Entities[player]); err == nil {
		t.Fatal("older town kept a last talk")
	}
}
