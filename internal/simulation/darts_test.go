// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDartsVisit(t *testing.T) {
	b := townWith(t, 8, TownLarge, 0, -1, nil).town
	id := b.playerID()
	if b.sportPlace(id, "darts") {
		t.Fatal("outside pub")
	}
	var floor string
	for _, bz := range b.Businesses {
		if bz.Kind == "pub" {
			floor = bz.FloorID
			break
		}
	}
	if floor == "" {
		t.Fatal("no pub")
	}
	e := b.Entities[id]
	e.Placement.Cell.FloorID = floor
	b.Entities[id] = e
	g, _ := b.startContest(id, "", "darts", 0)
	b.installContest(g)
	raw, _ := json.Marshal(b.Contests)
	b.Contests = nil
	if json.Unmarshal(raw, &b.Contests) != nil || b.validContests() != nil {
		t.Fatal("restore")
	}
	bad := g
	bad.Score[0] = 302
	b.installContest(bad)
	if b.validContests() == nil {
		t.Fatal("score")
	}
	bad = g
	bad.Players[1] = id
	b.installContest(bad)
	if b.validContests() == nil {
		t.Fatal("duplicate")
	}
	for i := 0; i < 100 && !g.Done; i++ {
		line := b.playContest(&g, "aim for the treble")
		if strings.Count(line, "throw") > 3 || strings.Contains(line, "skill") {
			t.Fatal(line)
		}
		b.installContest(g)
	}
	if !g.Done || g.Score[0] != 0 || b.SportSkills["darts"][id] != 1 {
		t.Fatal(g)
	}
}

func TestDartsBothPractise(t *testing.T) {
	b := townWith(t, 8, TownLarge, 0, -1, nil).town
	p, q := b.TownsfolkID(1), b.TownsfolkID(2)
	seen := map[int]bool{}
	for start := range 20 {
		g, _ := b.startContest(p, q, "darts", int64(start))
		b.playContest(&g, "")
		seen[g.Score[0]] = true
		for !g.Done && g.Round < 150 {
			b.playContest(&g, "")
		}
		if !g.Done {
			t.Fatal(g)
		}
		b.installContest(g)
		if b.SportSkills["darts"][p] != min(10, start+1) || b.SportSkills["darts"][p] != b.SportSkills["darts"][q] {
			t.Fatal(b.SportSkills)
		}
	}
	if len(seen) < 2 {
		t.Fatal("fixed throws")
	}
}
