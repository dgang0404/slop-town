// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestPokerHandsRank(t *testing.T) {
	t.Parallel()
	pair := pokerBest([]string{"KH", "KD", "2C", "5S", "9H"})
	high := pokerBest([]string{"AH", "KD", "2C", "5S", "9H"})
	two := pokerBest([]string{"KH", "KD", "5C", "5S", "9H"})
	trips := pokerBest([]string{"7H", "7D", "7C", "5S", "9H"})
	straight := pokerBest([]string{"5H", "6D", "7C", "8S", "9H"})
	wheel := pokerBest([]string{"AH", "2D", "3C", "4S", "5H"})
	flush := pokerBest([]string{"2H", "5H", "7H", "9H", "KH"})
	full := pokerBest([]string{"KH", "KD", "KC", "5S", "5H"})
	four := pokerBest([]string{"7H", "7D", "7C", "7S", "9H"})
	straightFlush := pokerBest([]string{"5H", "6H", "7H", "8H", "9H"})
	order := []pokerScore{high, pair, two, trips, wheel, straight, flush, full, four, straightFlush}
	for i := 1; i < len(order); i++ {
		if !pokerBeats(order[i], order[i-1]) {
			t.Fatal("rank", order[i].name, order[i-1].name)
		}
	}
	if wheel.cat != 4 || straightFlush.cat != 8 || !strings.Contains(pair.name, "kings") {
		t.Fatal(wheel, straightFlush, pair.name)
	}
	best := pokerBest([]string{"AS", "KS", "2H", "2D", "2C", "9S", "3S"})
	if best.cat < 1 {
		t.Fatal("seven cards", best)
	}
}

func TestCareerLeanIsSeededAndWorkersStay(t *testing.T) {
	t.Parallel()
	var sawZero, sawExtra bool
	for seed := int64(1); seed <= 40 && (!sawZero || !sawExtra); seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for id, e := range b.Entities {
			if id == b.playerID() || b.careerJob(id) != "bookseller" {
				continue
			}
			base := 2 + int(seededSample(b.Seed, "intellect/"+id, 0)%7)
			extra := int(seededSample(b.Seed, "lean/intellect/"+id, 0) % 3)
			want := base
			if extra > 0 && base < 8 {
				want = base + extra
				if want > 8 {
					want = 8
				}
			}
			if e.Intellect != want {
				t.Fatal(seed, id, e.Intellect, want)
			}
			if extra == 0 || base >= 8 {
				sawZero = true
			} else {
				sawExtra = true
			}
		}
	}
	if !sawZero || !sawExtra {
		t.Fatal("seed never varied the bookseller's lean", sawZero, sawExtra)
	}
	b := townOf(t, 42, TownVillage, 0, nil).town
	for id, e := range b.Entities {
		if !b.experiencedAt(id, "intellect") {
			continue
		}
		band := 4 + int(seededSample(b.Seed, "intellect/"+id, 0)%4)
		if e.Intellect != band {
			t.Fatal("catalog band moved", id, e.Intellect, band)
		}
	}
}

func TestCricketFollowsNature(t *testing.T) {
	t.Parallel()
	b := townOf(t, 4, TownVillage, 0, nil).town
	id := b.TownsfolkID(1)
	swings := func(careful int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = careful })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketSwings(id, salt) {
				n++
			}
		}
		return n
	}
	if swings(9) >= swings(2) {
		t.Fatal("a careful batter swings as often as an easygoing one")
	}
	kept := func(coord int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Coordination, e.CricketSkill = coord, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketKept(id, salt) {
				n++
			}
		}
		return n
	}
	if kept(1) >= kept(10) || kept(1) == 0 || kept(10) == 40 {
		t.Fatal("block", kept(1), kept(10))
	}
	fours := func(strength int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Strength, e.CricketSkill = strength, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketBoundary(id, salt) {
				n++
			}
		}
		return n
	}
	if fours(1) >= fours(10) {
		t.Fatal("boundary", fours(1), fours(10))
	}
}

func TestCricketSoloWicket(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	g := &CricketMatch{Sides: [2][]string{{player}, {"town/guest"}}}
	b.beginCricket(g, 1)
	b.cricketNextBatter(g)
	if g.Striker != "town/guest" || g.Bowler != player {
		t.Fatal("a wicket should change ends")
	}
	balls := 0
	for g.Phase == "play" && balls <= cricketBallsMax {
		g = b.cricketBall(g, g.Next).payload.Cricket
		balls++
	}
	if balls < cricketBallsMin || balls > cricketBallsMax || g.Phase != "over" {
		t.Fatal("balls", balls)
	}
}

// An invitation is optional. Both answers have to be offered by the menu.
func TestCricketMenuAnswers(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{"yes", "no"} {
		c := townOf(t, 42, TownVillage, 0, nil)
		b := c.town
		end, _ := b.sportsField()
		other := b.TownsfolkID(1)
		for _, id := range []string{player, other} {
			moveTo(b, id, Placement{Cell: end})
		}
		b.Cricket = &CricketMatch{Place: "field", Cell: end, Phase: "ask", Asked: player, AskUntil: 4, Sides: [2][]string{{other}, nil}}
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, option := range options {
			if option.Action == ActionCricket && option.Args.Body == answer {
				found = true
				r := c.Submit(player, spatialProposal(c, "reply", option.Action, option.Args))
				if r.Status != "accepted" || c.town.inCricket(player) != (answer == "yes") || !restores(t, c.town, c) {
					t.Fatal(answer, r.Message, c.town.Validate())
				}
			}
		}
		if !found {
			t.Fatal("missing cricket answer", answer)
		}
	}
}
