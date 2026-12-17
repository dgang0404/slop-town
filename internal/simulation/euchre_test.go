// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestEuchreHandIsLegal(t *testing.T) {
	t.Parallel()
	g := &EuchreTable{Trump: "H", Maker: 0, Phase: "play", Turn: 0}
	g.Hands = [4][]string{{"9C", "AH"}, {"KC", "9D"}, {"AC", "KS"}, {"9H", "QD"}}
	if !g.applyEuchre(0, "play:9C") || !g.applyEuchre(1, "play:KC") || !g.applyEuchre(2, "play:AC") || !g.applyEuchre(3, "play:9H") {
		t.Fatal("trick rejected")
	}
	if g.Took != 3 || g.Tricks[1] != 1 {
		t.Fatal("trump should take the trick", g.Took, g.Tricks)
	}
	// A card that doesn't follow is refused while a club remains.
	g.Turn = 0
	g.Trick = nil
	g.Hands[0] = []string{"AH", "9D"}
	g.Hands[1] = []string{"KC"}
	if g.applyEuchre(0, "play:KS") {
		t.Fatal("played a card they don't hold")
	}
	if !g.applyEuchre(0, "play:AH") {
		t.Fatal("lead")
	}
	g.Hands[1] = []string{"KH", "9S"}
	if legal := legalPlays(g, 1); len(legal) != 1 || legal[0] != "KH" {
		t.Fatal("must follow trump", legal)
	}
}

func TestBowersAloneAndScore(t *testing.T) {
	t.Parallel()
	if !cardBeats("JH", "AH", "H", "H") || !cardBeats("JD", "AH", "H", "H") || cardBeats("JD", "JH", "H", "H") {
		t.Fatal("bowers")
	}
	g := &EuchreTable{Trump: "H", Phase: "play", Turn: 0}
	g.Hands[0] = []string{"JD", "9C"}
	g.Trick = []EuchrePlay{{Seat: 3, Card: "9H"}}
	legal := legalPlays(g, 0)
	if len(legal) != 1 || legal[0] != "JD" {
		t.Fatal("left bower should follow trump", legal)
	}
	score := func(tricks [2]int, maker int, alone bool) [2]int {
		h := &EuchreTable{Maker: maker, Alone: alone, Tricks: tricks, Phase: "play"}
		h.scoreHand()
		return h.Score
	}
	if score([2]int{5, 0}, 0, true) != [2]int{4, 0} || score([2]int{5, 0}, 0, false) != [2]int{2, 0} ||
		score([2]int{3, 2}, 0, false) != [2]int{1, 0} || score([2]int{2, 3}, 0, true) != [2]int{0, 2} {
		t.Fatal("scoring")
	}
}

func TestEuchreChoicesAreTheSameForAnyone(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	a, other := player, freeTownsperson(b)
	for _, id := range []string{a, other} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Intellect, e.Charm, e.Coordination, e.Careful, e.Curious = 8, 4, 4, 5, 5
		})
	}
	g := &EuchreTable{Phase: "play", Trump: "S", Turn: 2, Maker: 1, Seats: [4]string{a, other, guest, clerk}}
	g.Hands[0] = []string{"AS", "9C", "KD"}
	g.Hands[1] = []string{"AS", "9C", "KD"}
	if strings.Join(tokens(b.euchreChoices(g, 0)), " ") != strings.Join(tokens(b.euchreChoices(g, 1)), " ") {
		t.Fatal("different choices", b.euchreChoices(g, 0), b.euchreChoices(g, 1))
	}
}

func tokens(choices []euchreChoice) []string {
	var out []string
	for _, choice := range choices {
		if strings.HasPrefix(choice.Token, "play:") || strings.HasPrefix(choice.Token, "say:") {
			out = append(out, choice.Token)
		}
	}
	return out
}

func TestEuchreTalkFollowsStats(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	g := &EuchreTable{Phase: "order", Trump: "", Passes: 0, Dealer: 1, Maker: -1, Kitty: "JH", Seats: [4]string{player, guest, clerk, freeTownsperson(b)}}
	g.Voids[2] = "H"
	g.Shown = []string{"JH"}
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect, e.Charm, e.Coordination = 1, 1, 1 })
	low := tokens(b.euchreTalk(g, 0))
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect = 8 })
	if !strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:out") || strings.Contains(strings.Join(low, " "), "say:out") {
		t.Fatal("intellect", low, b.euchreTalk(g, 0))
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect, e.Charm = 1, 8 })
	if strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:lucky") {
		t.Fatal("lucky before a trick")
	}
	g.Tricks[0] = 1
	if !strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:lucky") {
		t.Fatal("charm")
	}
	g.Tricks[0] = 0
	withTraits(b, player, func(e *SpatialEntity) { e.Charm, e.Coordination = 1, 8 })
	if !strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:riffle") {
		t.Fatal("coordination")
	}
	g.Laid = []EuchrePlay{{Seat: 1, Card: "9H"}, {Seat: 1, Card: "TH"}}
	g.Trump = "H"
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect, e.Coordination = 8, 1 })
	if !strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:heavy") {
		t.Fatal("heavy")
	}
	g.Laid = nil
	if strings.Contains(strings.Join(tokens(b.euchreTalk(g, 0)), " "), "say:heavy") {
		t.Fatal("heavy without the cards")
	}
}

func TestCardPlayFollowsIntellect(t *testing.T) {
	t.Parallel()
	c := townOf(t, 3, TownVillage, 0, nil)
	b := c.town
	id := player
	g := &EuchreTable{Trump: "S", Phase: "play", Seats: [4]string{id, guest, clerk, freeTownsperson(b)}}
	g.Hands[0] = []string{"AH", "9C", "KD", "QC", "9D"}
	smart := smartLead(g, g.Hands[0])
	count := func(intellect, careful int) int {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Intellect, e.Careful, e.CardsSkill = intellect, careful, 0
		})
		n := 0
		for i := 0; i < 40; i++ {
			b.now = int64(i+1) * 80
			if b.chooseCard(g, 0) == smart {
				n++
			}
		}
		return n
	}
	low, high := count(1, 5), count(10, 5)
	if low == 0 || high == 40 || high <= low {
		t.Fatal("intellect", low, high, smart)
	}
	alone := func(curious int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Curious, e.Intellect, e.Careful = curious, 6, 4 })
		hand := []string{"JH", "JD", "AH", "KH", "9C"}
		n := 0
		for i := 0; i < 40; i++ {
			b.now = int64(i + 1)
			if b.wantsAlone(id, hand, "H") {
				n++
			}
		}
		return n
	}
	shy, bold := alone(1), alone(10)
	if shy == 40 || bold == 0 || bold <= shy {
		t.Fatal("alone", shy, bold)
	}
}

// willingToPlay makes someone likely to sit down, and keeps the outgoing
// level a save can still explain: it stays the seeded start plus growth.
func willingToPlay(b *Town, id string) {
	withTraits(b, id, func(e *SpatialEntity) {
		e.Warm = 10
		// A resident's outgoing is checked against the seed with no saved
		// start, so only the cast can be nudged and still load.
		if b.isTownsfolk(id) {
			return
		}
		start := e.Outgoing - e.Grown
		e.Outgoing = 10
		e.Grown = 10 - start
	})
}
