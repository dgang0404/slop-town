// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func TestBridgeFollowsSuitAndTrump(t *testing.T) {
	t.Parallel()
	g := &BridgeTable{Phase: "play", Strain: "H", Turn: 0, Declarer: 3, Dummy: 1}
	g.Hands[0] = []string{"2C", "AS"}
	g.Trick = []EuchrePlay{{Seat: 3, Card: "KC"}}
	if legal := bridgeLegal(g, 0); len(legal) != 1 || legal[0] != "2C" {
		t.Fatal("must follow", legal)
	}
	if !bridgeBeats("2H", "AS", "S", "H") || bridgeBeats("2C", "AS", "S", "H") {
		t.Fatal("trump")
	}
	if !bridgeBeats("AS", "KS", "S", "N") || bridgeBeats("2H", "AS", "S", "N") {
		t.Fatal("no trump")
	}
}

func TestBridgeScoresAContract(t *testing.T) {
	t.Parallel()
	made := func(level int, strain string, doubled, tricks int) (below, above int) {
		g := &BridgeTable{Declarer: 0, Level: level, Strain: strain, Doubled: doubled, Tricks: [2]int{tricks, 13 - tricks}}
		g.scoreHand()
		return g.Below[0], g.Above[0]
	}
	if below, above := made(2, "H", 1, 8); below != 120 || above != 0 {
		t.Fatal("doubled two hearts", below, above)
	}
	if below, _ := made(3, "N", 0, 9); below != 100 {
		t.Fatal("three no trump", below)
	}
	down := &BridgeTable{Declarer: 0, Level: 2, Strain: "H", Doubled: 1, Tricks: [2]int{6, 7}}
	down.scoreHand()
	if down.Above[1] != 300 || down.Below[0] != 0 {
		t.Fatal("two down doubled", down.Above, down.Below)
	}
	game := &BridgeTable{Declarer: 0, Level: 1, Strain: "N", Tricks: [2]int{7, 6}, Below: [2]int{90, 0}}
	game.scoreHand()
	if game.Phase != "over" || !game.Practice || game.Below[0] != 130 {
		t.Fatal("game", game.Phase, game.Below)
	}
}

func TestBridgeAuctionNamesTheDeclarer(t *testing.T) {
	t.Parallel()
	g := &BridgeTable{Phase: "bid", Turn: 1, Declarer: -1, Dummy: -1}
	if !g.applyBridge(1, "bid:1C") || g.applyBridge(1, "bid:1D") || g.applyBridge(2, "bid:1C") {
		t.Fatal("a later bid was accepted")
	}
	g = &BridgeTable{Phase: "bid", Turn: 1, Declarer: -1, Dummy: -1}
	if !g.applyBridge(1, "bid:1H") || !g.applyBridge(2, "pass") || !g.applyBridge(3, "bid:2H") || !g.applyBridge(0, "pass") || !g.applyBridge(1, "pass") || !g.applyBridge(2, "pass") {
		t.Fatal("auction")
	}
	if g.Phase != "play" || g.Declarer != 1 || g.Dummy != 3 || g.Turn != 2 || g.Level != 2 || g.Strain != "H" {
		t.Fatal("contract", g.Phase, g.Declarer, g.Dummy, g.Turn, g.Level, g.Strain)
	}
}

func TestBridgeHandStaysPrivateAndRestores(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	b.now = tickAt(1, 20*60)
	cell := b.Entities[guest].Placement.Cell
	for _, id := range []string{player, guest, clerk, freeTownsperson(b)} {
		moveTo(b, id, Placement{Cell: cell})
		willingToPlay(b, id)
	}
	r := c.Submit(player, spatialProposal(c, "deal-bridge", ActionBridge, ActionArgs{}))
	b = c.town
	if r.Status != "accepted" || b.Bridge == nil || strings.Contains(r.Message, "Dummy,") {
		t.Fatal(r.Status, r.Message)
	}
	seat := b.Bridge.seatOf(player)
	mine := map[string]bool{}
	for _, card := range b.Bridge.Hands[seat] {
		mine[cardWord(card)] = true
	}
	for other := 0; other < 4; other++ {
		if other == seat {
			continue
		}
		for _, card := range b.Bridge.Hands[other] {
			word := cardWord(card)
			if mine[word] {
				continue
			}
			if strings.Contains(r.Message, word) {
				t.Fatal("another hand is showing", word)
			}
		}
	}
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.Bridge == nil || strings.Join(restored.Bridge.Hands[0], "") != strings.Join(b.Bridge.Hands[0], "") {
		t.Fatal(err)
	}
	bad := b.Bridge.clone()
	bad.Hands[0] = append(bad.Hands[0], bad.Hands[1][0])
	b.Bridge = bad
	if saved, err = b.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("duplicate card loaded")
	}
}

func TestABridgeGameCanFinish(t *testing.T) {
	t.Parallel()
	c := townOf(t, 9, TownVillage, 0, nil)
	b := c.town
	b.now = tickAt(1, 20*60)
	cell := b.Entities[guest].Placement.Cell
	for _, id := range []string{player, guest, clerk, freeTownsperson(b)} {
		moveTo(b, id, Placement{Cell: cell})
		willingToPlay(b, id)
		withTraits(b, id, func(e *SpatialEntity) { e.Intellect, e.Careful = 8, 5 })
	}
	r := c.Submit(player, spatialProposal(c, "bridge-start", ActionBridge, ActionArgs{}))
	b = c.town
	if r.Status != "accepted" || b.Bridge == nil {
		t.Fatal(r.Status, r.Message)
	}
	b.Bridge.Below = [2]int{90, 90}
	for i := 0; i < 80 && c.town.Bridge != nil; i++ {
		b = c.town
		g := b.Bridge
		body := "say:none"
		for _, choice := range b.bridgeChoices(g, g.seatOf(player)) {
			if !strings.HasPrefix(choice.Token, "say:") {
				body = choice.Token
				break
			}
		}
		r = c.Submit(player, spatialProposal(c, fmt.Sprintf("bridge-%d", i), ActionBridge, ActionArgs{Body: body}))
		if r.Status != "accepted" {
			t.Fatal(r.Status, r.Message)
		}
	}
	if c.town.Bridge != nil || c.town.Entities[player].CardsSkill < 1 {
		t.Fatal("unfinished", c.town.Bridge, c.town.Entities[player].CardsSkill)
	}
}

func TestBridgeBiddingFollowsNature(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownVillage, 0, nil)
	b := c.town
	id := freeTownsperson(b)
	withTraits(b, id, func(e *SpatialEntity) { e.Careful, e.Curious = 9, 2 })
	high := b.bridgeOpenAt(id)
	withTraits(b, id, func(e *SpatialEntity) { e.Careful, e.Curious = 2, 9 })
	low := b.bridgeOpenAt(id)
	if low < 8 || high <= low {
		t.Fatal("opening", low, high)
	}
	misses := func(intellect int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Intellect, e.CardsSkill = intellect, 0 })
		n := 0
		for salt := 0; salt < 40; salt++ {
			b.now = int64(salt + 1)
			if b.bridgeMiss(id, salt) {
				n++
			}
		}
		return n
	}
	shy, sure := misses(1), misses(10)
	if shy == 0 || shy == 40 || sure == 40 || sure >= shy {
		t.Fatal("intellect", shy, sure)
	}
}

func TestDummyIsShownAfterTheLead(t *testing.T) {
	t.Parallel()
	g := &BridgeTable{Phase: "play", Strain: "S", Turn: 0, Declarer: 3, Dummy: 1, DummyShown: false}
	g.Seats = [4]string{"a", "b", "c", "d"}
	g.Hands[0] = []string{"2C"}
	g.Hands[1] = []string{"AS", "KH"}
	if !g.applyBridge(0, "play:2C") || !g.DummyShown {
		t.Fatal("lead")
	}
	for _, card := range []string{"AS", "KH"} {
		if !containsCard(g.Shown, card) {
			t.Fatal("dummy hidden", g.Shown)
		}
	}
}

func TestBridgeRedoubleAndAVoid(t *testing.T) {
	t.Parallel()
	g := &BridgeTable{Phase: "bid", Turn: 0, Declarer: -1, Dummy: -1}
	if !g.applyBridge(0, "bid:1H") || !g.applyBridge(1, "double") {
		t.Fatal("double")
	}
	if g.canRedouble(1) || !g.canRedouble(2) || !g.applyBridge(2, "redouble") || g.Doubled != 2 {
		t.Fatal("the bidder's partner redoubles")
	}
	void := []string{"AS", "KS", "QS", "JS", "TS", "9S", "8S", "7S", "6S", "5S", "4H", "3H", "2H"}
	if balanced(void) {
		t.Fatal("a void is balanced")
	}
	flat := []string{"AS", "KS", "QS", "AH", "KH", "QH", "AD", "KD", "QD", "AC", "KC", "QC", "2C"}
	if !balanced(flat) {
		t.Fatal("4-3-3-3")
	}
}

func TestTheSameBridgeHandOffersTheSamePlays(t *testing.T) {
	t.Parallel()
	c := townOf(t, 4, TownVillage, 0, nil)
	b := c.town
	hand := []string{"TH", "JH", "QH", "KH", "AH", "2C", "3C", "4C", "5C", "6D", "7D", "8D", "9D"}
	g := &BridgeTable{Phase: "play", Strain: "S", Declarer: 1, Dummy: 3}
	g.Hands[0] = append([]string(nil), hand...)
	g.Hands[2] = append([]string(nil), hand...)
	g.Trick = []EuchrePlay{{Seat: 3, Card: "2H"}}
	tokens := func(seat int) string {
		g.Turn = seat
		var out []string
		for _, choice := range b.bridgeChoices(g, seat) {
			if !strings.HasPrefix(choice.Token, "say:") {
				out = append(out, choice.Token)
			}
		}
		return strings.Join(out, " ")
	}
	if tokens(0) == "" || tokens(0) != tokens(2) {
		t.Fatal(tokens(0), tokens(2))
	}
}

func TestEuchreAndBridgeDoNotRunTogether(t *testing.T) {
	t.Parallel()
	start := func(kind ActionKind) (*Coordinator, string) {
		c := townOf(t, 42, TownVillage, 0, nil)
		b := c.town
		b.now = tickAt(1, 20*60)
		cell := b.Entities[guest].Placement.Cell
		for _, id := range []string{player, guest, clerk, freeTownsperson(b)} {
			moveTo(b, id, Placement{Cell: cell})
			willingToPlay(b, id)
		}
		r := c.Submit(player, spatialProposal(c, "cards-start", kind, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(kind, r.Status, r.Message)
		}
		return c, r.Message
	}
	c, _ := start(ActionCards)
	r := c.Submit(player, spatialProposal(c, "bridge-during", ActionBridge, ActionArgs{}))
	if r.Status == "accepted" || !strings.Contains(r.Message, "euchre") {
		t.Fatal("bridge during euchre", r.Status, r.Message)
	}
	c, _ = start(ActionBridge)
	r = c.Submit(player, spatialProposal(c, "euchre-during", ActionCards, ActionArgs{}))
	if r.Status == "accepted" || !strings.Contains(r.Message, "bridge") {
		t.Fatal("euchre during bridge", r.Status, r.Message)
	}
}

func TestDummyIsNamedOnlyAfterTheLead(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	g := &BridgeTable{Phase: "play", Strain: "S", Turn: 0, Declarer: 3, Dummy: 1}
	g.Seats = [4]string{player, guest, clerk, freeTownsperson(b)}
	g.Hands[0] = []string{"2C"}
	g.Hands[1] = []string{"AS", "KH"}
	before := b.bridgeText(player, g, nil, nil)
	if strings.Contains(before, "ace of spades") || strings.Contains(before, "king of hearts") {
		t.Fatal("dummy shown early", before)
	}
	if !g.applyBridge(0, "play:2C") {
		t.Fatal("lead")
	}
	after := b.bridgeText(player, g, nil, nil)
	if !strings.Contains(after, "ace of spades") || !strings.Contains(after, "king of hearts") {
		t.Fatal("dummy still hidden", after)
	}
}

func containsCard(cards []string, card string) bool {
	for _, held := range cards {
		if held == card {
			return true
		}
	}
	return false
}
