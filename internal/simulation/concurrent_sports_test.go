// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"testing"
)

func TestIndependentContests(t *testing.T) {
	b, pair := sportPair(t, "athletics")
	a, c := pair.Players[0], pair.Players[1]
	first, _ := b.startContest(c, "", "athletics", b.now)
	second, _ := b.startContest(a, "", "athletics", b.now)
	b.installContest(first)
	b.installContest(second)
	data, err := json.Marshal(b.Contests)
	if err != nil {
		t.Fatal(err)
	}
	b.Contests = nil
	if err = json.Unmarshal(data, &b.Contests); err != nil || len(b.Contests) != 2 || b.validContests() != nil {
		t.Fatal(err, b.validContests())
	}
	if b.gameOf(a) != "athletics" || b.gameOf(c) != "athletics" {
		t.Fatal("wrong needs")
	}
	next, _ := playSportChoice(t, b, second, 0)
	b.installContest(next)
	if b.Contests[b.playingSport(c)].Round != 0 || b.Contests[b.playingSport(a)].Round != 1 {
		t.Fatal("crossed games")
	}
	first.Done, first.Quit = true, true
	b.installContest(first)
	if len(b.Contests) != 1 || b.playingSport(c) != "" || b.validContests() != nil {
		t.Fatal(b.Contests)
	}
}

func TestIndependentTeamMatches(t *testing.T) {
	b := townOf(t, 4, TownVillage, 0, nil).town
	cell, _ := b.sportsField()
	for _, i := range []int{1, 3} {
		sides := [2][]string{{b.TownsfolkID(i)}, {b.TownsfolkID(i + 1)}}
		g := &Kickabout{Cell: cell, Place: "field", Sides: sides}
		b.beginFootball(g, b.now)
		b.installFootball(g, b.now)
	}
	id := b.TownsfolkID(4)
	if !b.inFootball(id) || b.footballFree(id, b.now) || b.validFootball() != nil || len(b.OtherFootball) != 1 {
		t.Fatal("lost parallel kickabout", b.validFootball())
	}
	first := b.Football
	done := b.OtherFootball[0].clone()
	done.Phase = "over"
	b.installFootball(done, b.now)
	if b.Football != first || b.inFootball(id) {
		t.Fatal("wrong match ended")
	}
	done = first.clone()
	done.Phase = "over"
	b.installFootball(done, b.now)
	for _, i := range []int{1, 3} {
		g := &CricketMatch{Cell: cell, Place: "field", Sides: [2][]string{{b.TownsfolkID(i)}, {b.TownsfolkID(i + 1)}}}
		b.beginCricket(g, b.now)
		b.installCricket(g, b.now)
	}
	if b.validCricket() != nil || !b.inCricket(id) || len(b.OtherCricket) != 1 {
		t.Fatal("missing match", b.validCricket())
	}
	over := b.Cricket.clone()
	over.Phase = "over"
	b.installCricket(over, b.now)
	if !b.inCricket(id) || b.inCricket(b.TownsfolkID(1)) || len(b.OtherCricket) != 0 {
		t.Fatal("wrong match promoted")
	}
}
