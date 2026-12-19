// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"strings"
	"testing"
)

// The external roster supplies adults. Use a seeded family for child players.
func sportPair(t *testing.T, name string) (*Town, Contest) {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownLarge, Given: []GivenPerson{{Key: "partner", At: "street"}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	upAndAbout(t, b)
	id, other := b.playerID(), b.GivenID("partner")
	player := b.Entities[id]
	if streetGame(name) {
		if b.sportPlace(id, name) {
			t.Fatal("adult offered a children's game")
		}
		other = ""
		for i := 1; i <= b.townsfolkCount(); i++ {
			if child := b.TownsfolkID(i); b.isChild(child) {
				other = child
				break
			}
		}
		if other == "" {
			t.Fatal("no child")
		}
		player.Parents = b.Entities[other].Parents
	} else {
		field, ok := b.sportsField()
		if !ok {
			t.Fatal("no field")
		}
		player.Placement.Cell = field
	}
	partner := b.Entities[other]
	partner.Placement = player.Placement
	partner.Asleep = false
	b.Entities[id], b.Entities[other] = player, partner
	b.now = 120
	g, _ := b.startContest(id, other, name, b.now)
	return b, g
}

func checkSportSave(t *testing.T, b *Town, g Contest) {
	t.Helper()
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var saved Contest
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	b.installContest(saved)
	if err = b.validContests(); err != nil {
		t.Fatal(g, err)
	}
	saved.Score[0] = -1
	b.installContest(saved)
	if b.validContests() == nil {
		t.Fatal("accepted bad score")
	}
	b.installContest(g)
}

func playSportChoice(t *testing.T, b *Town, g Contest, index int) (Contest, string) {
	t.Helper()
	effect, fail := b.planSport(g.Players[0], g.Name+" "+g.choices()[index])
	if fail != nil || effect.payload.Contest == nil {
		t.Fatal(g, fail)
	}
	next := *effect.payload.Contest
	if next.Turn != 0 && !next.Done || strings.Contains(effect.message, "skill") {
		t.Fatal(next, effect.message)
	}
	return next, effect.message
}

func TestSkipping(t *testing.T) {
	t.Parallel()
	b, g := sportPair(t, "skipping")
	for i := range 3 {
		checkSportSave(t, b, g)
		before := g.Score
		var line string
		g, line = playSportChoice(t, b, g, i%2)
		if strings.Count(line, "jump") != 2 || g.Score[0] < before[0] || g.Score[1] < before[1] || g.Done != (i == 2) {
			t.Fatal(g, line)
		}
	}
	b.installContest(g)
	for _, id := range g.Players {
		if b.SportSkills[g.Name][id] != 1 {
			t.Fatal("missing practice")
		}
	}
}
