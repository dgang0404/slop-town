// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func childContest(t *testing.T, name string) (*Town, string, string) {
	t.Helper()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	upAndAbout(t, b)
	id := b.playerID()
	if b.sportPlace(id, name) {
		t.Fatal("adult")
	}
	var other string
	for i := 1; i <= b.townsfolkCount(); i++ {
		if b.isChild(b.TownsfolkID(i)) {
			other = b.TownsfolkID(i)
			break
		}
	}
	if other == "" {
		t.Fatal("no child")
	}
	e := b.Entities[id]
	e.Parents = b.Entities[other].Parents
	b.Entities[id] = e
	c := b.Entities[other]
	c.Placement = e.Placement
	c.Asleep = false
	b.Entities[other] = c
	b.now = 120
	if !b.sportPlace(id, name) || !b.sportPlace(other, name) {
		t.Fatal("no play")
	}
	return b, id, other
}

func TestTag(t *testing.T) {
	b, id, other := childContest(t, "tag")
	for i := range 20 {
		g, _ := b.startContest(id, other, "tag", int64(i))
		for !g.Done {
			if !g.validPosition() {
				t.Fatal(g)
			}
			line := b.playContest(&g, g.choices()[0])
			if strings.Contains(line, "skill") || g.Round > 9 {
				t.Fatal(line)
			}
		}
		if g.Round != g.Score[1] || g.validPosition() {
			t.Fatal(g)
		}
		b.installContest(g)
	}
	if b.SportSkills["tag"][other] != 10 {
		t.Fatal("no practice")
	}
}
