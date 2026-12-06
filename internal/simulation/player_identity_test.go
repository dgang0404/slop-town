// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestSeededPlayerIdentitySeed42(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	player := c.bakery.Entities[c.bakery.playerID()]
	if player.IdentityName == "" || player.PlayerRole == "" || player.PronounSubject == "" {
		t.Fatal(player)
	}
	if intro := c.bakery.playerIntroLine(); !strings.Contains(intro, player.IdentityName) || !strings.Contains(intro, player.PlayerRole) {
		t.Fatal(intro)
	}
}

func TestQuestTaskWordingSeed42(t *testing.T) {
	c := townWith(t, 42, TownVillage, 8, 1, nil)
	b := c.bakery
	if len(b.Quests) == 0 {
		t.Fatal("no quests")
	}
	q := b.Quests[0]
	q.Told = []string{b.playerID()}
	open := b.formatOpenTask(q)
	if !strings.Contains(open, b.theName(q.Giver)) {
		t.Fatal(open)
	}
}