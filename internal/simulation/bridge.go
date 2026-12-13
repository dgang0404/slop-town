// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Bridge (hobbies and play). Four players, two partnerships, the 52-card
// deck, an auction, then thirteen tricks. The sitting ends when one side
// makes a game, which is 100 points from contracts. Until then nobody is
// vulnerable, as in a rubber. The seats, the turns and the talk stay with
// the table in cards.go. These are only the deal, the bids and the score.

type BridgeCall struct {
	Seat   int
	Kind   string // pass, double, redouble, bid
	Level  int
	Strain string // C, D, H, S or N
}

type BridgeTable struct {
	Place      string
	Cell       CellPosition
	Seats      [4]string
	WasSeated  [4]bool
	Dealer     int
	Hands      [4][]string
	Turn       int
	Phase      string // bid, play, over, left
	Calls      []BridgeCall
	Level      int
	Strain     string
	Doubled    int // 0, 1 or 2
	Declarer   int // -1 before the auction ends
	Dummy      int
	Passes     int
	Trick      []EuchrePlay
	Tricks     [2]int
	Below      [2]int // Contract points, toward game
	Above      [2]int // Overtricks and penalties
	Voids      [4]string
	Played     []string
	Shown      []string
	HandNo     int
	DummyShown bool
	Took       int
	Award      string // made or down. Cleared before the game is saved.
	AwardSide  int
	Speaker    string
	SpokenTo   string
	Practice   bool
}

func (g *BridgeTable) clone() *BridgeTable {
	if g == nil {
		return nil
	}
	c := *g
	for i := range c.Hands {
		c.Hands[i] = append([]string(nil), g.Hands[i]...)
	}
	c.Calls = append([]BridgeCall(nil), g.Calls...)
	c.Trick = append([]EuchrePlay(nil), g.Trick...)
	c.Played = append([]string(nil), g.Played...)
	c.Shown = append([]string(nil), g.Shown...)
	return &c
}

func (g *BridgeTable) seatOf(id string) int {
	for i, seat := range g.Seats {
		if seat == id {
			return i
		}
	}
	return -1
}

func bridgeDeck() []string {
	var deck []string
	for _, suit := range "CDHS" {
		for _, rank := range "23456789TJQKA" {
			deck = append(deck, string(rank)+string(suit))
		}
	}
	return deck
}

func bridgeCard(card string) bool {
	return len(card) == 2 && stringsContains("23456789TJQKA", cardRank(card)) && stringsContains("CDHS", cardSuit(card))
}

func bridgeRank(card string) int {
	return stringsIndex("23456789TJQKA", cardRank(card))
}

func stringsIndex(set, one string) int {
	for i, r := range set {
		if string(r) == one {
			return i
		}
	}
	return -1
}

func strainRank(strain string) int {
	return stringsIndex("CDHSN", strain)
}

func strainWord(strain string) string {
	switch strain {
	case "C":
		return "club"
	case "D":
		return "diamond"
	case "H":
		return "heart"
	case "S":
		return "spade"
	case "N":
		return "no trump"
	}
	return strain
}

func (g *BridgeTable) higherBid(level int, strain string) bool {
	if level < 1 || level > 7 || strainRank(strain) < 0 {
		return false
	}
	if g.Level == 0 {
		return true
	}
	if level != g.Level {
		return level > g.Level
	}
	return strainRank(strain) > strainRank(g.Strain)
}

func (g *BridgeTable) canDouble(seat int) bool {
	if g.Phase != "bid" || g.Level == 0 || g.Doubled != 0 {
		return false
	}
	bidder := g.lastBidder()
	return bidder >= 0 && bidder%2 != seat%2
}

func (g *BridgeTable) canRedouble(seat int) bool {
	if g.Phase != "bid" || g.Doubled != 1 {
		return false
	}
	doubler := -1
	for i := len(g.Calls) - 1; i >= 0; i-- {
		if g.Calls[i].Kind == "double" {
			doubler = g.Calls[i].Seat
			break
		}
	}
	return doubler >= 0 && doubler%2 != seat%2
}

func (g *BridgeTable) lastBidder() int {
	for i := len(g.Calls) - 1; i >= 0; i-- {
		if g.Calls[i].Kind == "bid" {
			return g.Calls[i].Seat
		}
	}
	return -1
}

func (g *BridgeTable) deal(seed int64) {
	deck := bridgeDeck()
	for i := len(deck) - 1; i > 0; i-- {
		j := int(seededSample(seed, "bridge/shuffle/"+g.Place, uint64(g.HandNo)*64+uint64(i)) % uint64(i+1))
		deck[i], deck[j] = deck[j], deck[i]
	}
	g.Hands = [4][]string{}
	for seat := 0; seat < 4; seat++ {
		g.Hands[seat] = append([]string(nil), deck[seat*13:(seat+1)*13]...)
	}
	g.Calls = nil
	g.Level, g.Strain, g.Doubled = 0, "", 0
	g.Declarer, g.Dummy = -1, -1
	g.Passes = 0
	g.Trick = nil
	g.Tricks = [2]int{}
	g.Voids = [4]string{}
	g.Played = nil
	g.Shown = nil
	g.DummyShown = false
	g.Took = -1
	g.Award = ""
	g.Phase = "bid"
	g.Turn = (g.Dealer + 1) % 4
}

func (g *BridgeTable) applyBridge(seat int, token string) bool {
	if g == nil || seat < 0 || seat > 3 || g.Turn != seat {
		return false
	}
	switch {
	case token == "pass" && g.Phase == "bid":
		g.Calls = append(g.Calls, BridgeCall{Seat: seat, Kind: "pass"})
		g.Passes++
		g.Turn = (seat + 1) % 4
		if g.Level == 0 && g.Passes >= 4 {
			g.Dealer = (g.Dealer + 1) % 4
			g.HandNo++
			g.Phase = "deal"
		}
		if g.Level > 0 && g.Passes >= 3 {
			g.closeAuction()
		}
		return true
	case token == "double" && g.canDouble(seat):
		g.Calls = append(g.Calls, BridgeCall{Seat: seat, Kind: "double"})
		g.Doubled, g.Passes = 1, 0
		g.Turn = (seat + 1) % 4
		return true
	case token == "redouble" && g.canRedouble(seat):
		g.Calls = append(g.Calls, BridgeCall{Seat: seat, Kind: "redouble"})
		g.Doubled, g.Passes = 2, 0
		g.Turn = (seat + 1) % 4
		return true
	case len(token) >= 5 && token[:4] == "bid:":
		level, strain, ok := parseBridgeBid(token[4:])
		if !ok || g.Phase != "bid" || !g.higherBid(level, strain) {
			return false
		}
		g.Calls = append(g.Calls, BridgeCall{Seat: seat, Kind: "bid", Level: level, Strain: strain})
		g.Level, g.Strain, g.Doubled, g.Passes = level, strain, 0, 0
		g.Turn = (seat + 1) % 4
		return true
	case len(token) > 5 && token[:5] == "play:" && g.Phase == "play":
		return g.play(seat, token[5:])
	default:
		return false
	}
}

func parseBridgeBid(body string) (int, string, bool) {
	if len(body) < 2 || body[0] < '1' || body[0] > '7' {
		return 0, "", false
	}
	strain := body[1:]
	if strainRank(strain) < 0 {
		return 0, "", false
	}
	return int(body[0] - '0'), strain, true
}

func (g *BridgeTable) closeAuction() {
	side := g.lastBidder() % 2
	g.Declarer = -1
	for _, call := range g.Calls {
		if call.Kind == "bid" && call.Strain == g.Strain && call.Seat%2 == side {
			g.Declarer = call.Seat
			break
		}
	}
	g.Dummy = (g.Declarer + 2) % 4
	g.Phase = "play"
	g.Turn = (g.Declarer + 1) % 4
	g.Trick = nil
	g.Tricks = [2]int{}
}

func (g *BridgeTable) play(seat int, card string) bool {
	if !bridgeCard(card) || !slices.Contains(g.Hands[seat], card) {
		return false
	}
	if len(g.Trick) > 0 {
		led := cardSuit(g.Trick[0].Card)
		if cardSuit(card) != led && holdsSuit(g.Hands[seat], led) {
			return false
		}
	}
	g.Hands[seat] = removeCard(g.Hands[seat], card)
	g.Trick = append(g.Trick, EuchrePlay{Seat: seat, Card: card})
	g.Played = append(g.Played, card)
	g.Shown = append(g.Shown, card)
	if len(g.Trick) == 1 {
		g.DummyShown = true
		for _, held := range g.Hands[g.Dummy] {
			if !slices.Contains(g.Shown, held) {
				g.Shown = append(g.Shown, held)
			}
		}
	}
	if len(g.Trick) > 1 && cardSuit(card) != cardSuit(g.Trick[0].Card) && !stringsContains(g.Voids[seat], cardSuit(g.Trick[0].Card)) {
		g.Voids[seat] += cardSuit(g.Trick[0].Card)
	}
	if len(g.Trick) < 4 {
		g.Turn = (seat + 1) % 4
		return true
	}
	winner := bridgeTrickWinner(g.Trick, g.Strain)
	g.Tricks[winner%2]++
	g.Took = winner
	g.Trick = nil
	g.Turn = winner
	if g.Tricks[0]+g.Tricks[1] == 13 {
		g.scoreHand()
	}
	return true
}

func holdsSuit(hand []string, suit string) bool {
	for _, card := range hand {
		if cardSuit(card) == suit {
			return true
		}
	}
	return false
}

func bridgeTrickWinner(trick []EuchrePlay, strain string) int {
	best := trick[0]
	led := cardSuit(trick[0].Card)
	for _, play := range trick[1:] {
		if bridgeBeats(play.Card, best.Card, led, strain) {
			best = play
		}
	}
	return best.Seat
}

func bridgeBeats(card, other, led, strain string) bool {
	cs, os := cardSuit(card), cardSuit(other)
	if strain != "N" && strain != "" {
		if cs == strain && os != strain {
			return true
		}
		if cs != strain && os == strain {
			return false
		}
		if cs == strain && os == strain {
			return bridgeRank(card) > bridgeRank(other)
		}
	}
	if cs == led && os != led {
		return true
	}
	if cs != led && os == led {
		return false
	}
	if cs == led && os == led {
		return bridgeRank(card) > bridgeRank(other)
	}
	return false
}

func bridgeLegal(g *BridgeTable, seat int) []string {
	hand := append([]string(nil), g.Hands[seat]...)
	if len(g.Trick) == 0 {
		return hand
	}
	led := cardSuit(g.Trick[0].Card)
	var follow []string
	for _, card := range hand {
		if cardSuit(card) == led {
			follow = append(follow, card)
		}
	}
	if len(follow) > 0 {
		return follow
	}
	return hand
}

func (g *BridgeTable) scoreHand() {
	dec := g.Declarer % 2
	def := 1 - dec
	need := 6 + g.Level
	got := g.Tricks[dec]
	if got >= need {
		g.Below[dec] += contractPoints(g.Level, g.Strain) * doubleMult(g.Doubled)
		g.Above[dec] += overtrickPoints(got-need, g.Strain, g.Doubled)
		g.Award, g.AwardSide = "made", dec
	} else {
		g.Above[def] += undertrickPoints(need-got, g.Doubled)
		g.Award, g.AwardSide = "down", def
	}
	if g.Below[0] >= 100 || g.Below[1] >= 100 {
		g.Phase = "over"
		g.Practice = true
		return
	}
	g.Dealer = (g.Dealer + 1) % 4
	g.HandNo++
	g.Phase = "deal"
}

func doubleMult(doubled int) int {
	switch doubled {
	case 1:
		return 2
	case 2:
		return 4
	default:
		return 1
	}
}

func contractPoints(level int, strain string) int {
	switch strain {
	case "C", "D":
		return 20 * level
	case "H", "S":
		return 30 * level
	case "N":
		return 40 + 30*(level-1)
	default:
		return 0
	}
}

func trickRate(strain string) int {
	if strain == "C" || strain == "D" {
		return 20
	}
	return 30
}

func overtrickPoints(over int, strain string, doubled int) int {
	switch doubled {
	case 1:
		return 100 * over
	case 2:
		return 200 * over
	default:
		return trickRate(strain) * over
	}
}

// undertrickPoints is the non-vulnerable penalty. The first doubled
// undertrick is 100, the next two are 200 each, and any further one is 300.
// A redouble doubles that again.
func undertrickPoints(down, doubled int) int {
	if doubled == 0 {
		return 50 * down
	}
	n := 0
	for i := 1; i <= down; i++ {
		switch {
		case i == 1:
			n += 100
		case i <= 3:
			n += 200
		default:
			n += 300
		}
	}
	if doubled == 2 {
		n *= 2
	}
	return n
}
