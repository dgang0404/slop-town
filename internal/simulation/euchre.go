// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Euchre (hobbies and play, step 5). Four players, two partnerships, the
// 24-card deck from nine to ace, trump from the turned card or by naming,
// the bowers, going alone, five tricks, and points to 10. If everyone passes
// both rounds, the dealer names a suit so the hand is played. The rules are
// the same whoever is sitting there. Bridge can add its own file later and
// use the table in cards.go.

type EuchrePlay struct {
	Seat int
	Card string
}

type EuchreTable struct {
	Place     string
	Cell      CellPosition
	Seats     [4]string
	WasSeated [4]bool
	Dealer    int
	Hands     [4][]string
	Kitty     string
	Trump     string
	Maker     int // The seat who named trump. -1 before anyone has.
	Alone     bool
	Turn      int
	Phase     string // order, name, discard, play, over, left
	Passes    int
	Trick     []EuchrePlay
	Laid      []EuchrePlay // Every card played this hand, including finished tricks.
	Tricks    [2]int
	Score     [2]int
	Voids     [4]string // Suits a seat has shown out of, such as "H".
	Played    []string  // Cards everyone has seen played this hand.
	Shown     []string  // Cards that have been face up, including the turn-up.
	HandNo    int
	Took      int    // Seat that took the trick just finished. -1 if none. Not kept on the saved game.
	Award     string // How the hand just scored: alone, march, made or euchre. Cleared before the game is saved.
	AwardSide int    // Which partnership received Award. Not kept once the next hand is dealt.
	Speaker   string // Who spoke this step. Cleared before the game is saved.
	SpokenTo  string
	Practice  bool   // The game just ended, so the hand counts as practice.
	TownGame  bool   // Townsfolk sat down on their own. The player may be watching, or filling a seat.
	OneHand   bool   // They agreed to one hand, then back to the day. Otherwise they play to ten.
	Noted     bool   // The watchers have already heard one moment from this game.
	Asked     string // The person asked to make a fourth. Empty once they answer, or when nobody was asked.
	AskUntil  int64  // The minute an unanswered invitation lapses.
}

func (g *EuchreTable) clone() *EuchreTable {
	if g == nil {
		return nil
	}
	c := *g
	for i := range c.Hands {
		c.Hands[i] = append([]string(nil), g.Hands[i]...)
	}
	c.Trick = append([]EuchrePlay(nil), g.Trick...)
	c.Laid = append([]EuchrePlay(nil), g.Laid...)
	c.Played = append([]string(nil), g.Played...)
	c.Shown = append([]string(nil), g.Shown...)
	return &c
}

func euchreDeck() []string {
	var deck []string
	for _, suit := range "CDHS" {
		for _, rank := range "9TJQKA" {
			deck = append(deck, string(rank)+string(suit))
		}
	}
	return deck
}

func cardRank(card string) string {
	if card == "" {
		return ""
	}
	return card[:len(card)-1]
}

func cardSuit(card string) string { return card[len(card)-1:] }

func sameColour(suit string) string {
	switch suit {
	case "H":
		return "D"
	case "D":
		return "H"
	case "C":
		return "S"
	case "S":
		return "C"
	}
	return ""
}

func suitWord(suit string) string {
	switch suit {
	case "C":
		return "clubs"
	case "D":
		return "diamonds"
	case "H":
		return "hearts"
	case "S":
		return "spades"
	}
	return suit
}

func cardWord(card string) string {
	rank := map[string]string{
		"2": "two", "3": "three", "4": "four", "5": "five", "6": "six", "7": "seven", "8": "eight",
		"9": "nine", "T": "ten", "J": "jack", "Q": "queen", "K": "king", "A": "ace",
	}[cardRank(card)]
	if rank == "" {
		return card
	}
	return rank + " of " + suitWord(cardSuit(card))
}

func euchreCard(card string) bool {
	return len(card) == 2 && stringsContains("9TJQKA", cardRank(card)) && stringsContains("CDHS", cardSuit(card))
}

func stringsContains(set, one string) bool {
	return len(one) == 1 && slices.Contains([]byte(set), one[0])
}

func isRightBower(card, trump string) bool { return trump != "" && card == "J"+trump }

func isLeftBower(card, trump string) bool {
	return trump != "" && cardRank(card) == "J" && cardSuit(card) == sameColour(trump)
}

// follows is the suit a card is played as. The left bower is trump.
func follows(card, trump string) string {
	if isLeftBower(card, trump) {
		return trump
	}
	return cardSuit(card)
}

func rankStrength(card, trump string) int {
	if trump != "" && follows(card, trump) == trump {
		switch {
		case isRightBower(card, trump):
			return 20
		case isLeftBower(card, trump):
			return 19
		case cardRank(card) == "A":
			return 18
		case cardRank(card) == "K":
			return 17
		case cardRank(card) == "Q":
			return 16
		case cardRank(card) == "T":
			return 15
		default:
			return 14
		}
	}
	switch cardRank(card) {
	case "A":
		return 6
	case "K":
		return 5
	case "Q":
		return 4
	case "J":
		return 3
	case "T":
		return 2
	default:
		return 1
	}
}

func (g *EuchreTable) sittingOut(seat int) bool {
	return g.Alone && g.Phase == "play" && seat != g.Maker && seat%2 == g.Maker%2
}

func (g *EuchreTable) nextActive(from int) int {
	for step := 1; step <= 4; step++ {
		seat := (from + step) % 4
		if !g.sittingOut(seat) {
			return seat
		}
	}
	return from
}

func trickLead(g *EuchreTable) string {
	if len(g.Trick) == 0 {
		return ""
	}
	return follows(g.Trick[0].Card, g.Trump)
}

func cardBeats(card, other, trump, lead string) bool {
	cardTrump, otherTrump := follows(card, trump) == trump && trump != "", follows(other, trump) == trump && trump != ""
	if cardTrump != otherTrump {
		return cardTrump
	}
	if cardTrump {
		return rankStrength(card, trump) > rankStrength(other, trump)
	}
	cardLead, otherLead := follows(card, trump) == lead, follows(other, trump) == lead
	if cardLead != otherLead {
		return cardLead
	}
	if !cardLead {
		return false
	}
	return rankStrength(card, trump) > rankStrength(other, trump)
}

func trickWinner(g *EuchreTable) int {
	best := 0
	for i := 1; i < len(g.Trick); i++ {
		lead := trickLead(g)
		if cardBeats(g.Trick[i].Card, g.Trick[best].Card, g.Trump, lead) {
			best = i
		}
	}
	return g.Trick[best].Seat
}

func legalPlays(g *EuchreTable, seat int) []string {
	hand := g.Hands[seat]
	if len(g.Trick) == 0 || g.Trump == "" {
		return append([]string(nil), hand...)
	}
	lead := trickLead(g)
	var follow []string
	for _, card := range hand {
		if follows(card, g.Trump) == lead {
			follow = append(follow, card)
		}
	}
	if len(follow) > 0 {
		return follow
	}
	return append([]string(nil), hand...)
}

func (g *EuchreTable) deal(seed int64) {
	deck := euchreDeck()
	for i := len(deck) - 1; i > 0; i-- {
		j := int(seededSample(seed, "euchre/shuffle/"+g.Place, uint64(g.HandNo)*32+uint64(i)) % uint64(i+1))
		deck[i], deck[j] = deck[j], deck[i]
	}
	g.Hands = [4][]string{}
	n := 0
	for step := 0; step < 4; step++ {
		seat := (g.Dealer + 1 + step) % 4
		g.Hands[seat] = append([]string(nil), deck[n:n+5]...)
		n += 5
	}
	g.Kitty = deck[n]
	g.Trump = ""
	g.Maker = -1
	g.Alone = false
	g.Phase = "order"
	g.Passes = 0
	g.Trick = nil
	g.Laid = nil
	g.Tricks = [2]int{}
	g.Voids = [4]string{}
	g.Played = nil
	g.Shown = []string{g.Kitty}
	g.Turn = (g.Dealer + 1) % 4
	g.Took = -1
	g.Award = ""
}

func (g *EuchreTable) stuck() bool {
	return g.Phase == "name" && g.Turn == g.Dealer && g.Passes == 3
}

func removeCard(hand []string, card string) []string {
	i := slices.Index(hand, card)
	if i < 0 {
		return hand
	}
	return append(hand[:i], hand[i+1:]...)
}

func (g *EuchreTable) orderUp(seat int, alone bool) {
	g.Maker = seat
	g.Alone = alone
	g.Trump = cardSuit(g.Kitty)
	g.Hands[g.Dealer] = append(g.Hands[g.Dealer], g.Kitty)
	g.Kitty = ""
	g.Phase = "discard"
	g.Turn = g.Dealer
	g.Passes = 0
}

func (g *EuchreTable) nameTrump(seat int, suit string, alone bool) {
	g.Maker = seat
	g.Alone = alone
	g.Trump = suit
	g.Kitty = ""
	g.Phase = "play"
	g.Passes = 0
	g.Turn = g.nextActive(g.Dealer)
}

func (g *EuchreTable) discard(card string) {
	g.Hands[g.Dealer] = removeCard(g.Hands[g.Dealer], card)
	g.Phase = "play"
	g.Turn = g.nextActive(g.Dealer)
}

func (g *EuchreTable) play(seat int, card string) {
	g.Took = -1
	g.Hands[seat] = removeCard(g.Hands[seat], card)
	if lead := trickLead(g); lead != "" && follows(card, g.Trump) != lead && !slices.Contains([]byte(g.Voids[seat]), lead[0]) {
		g.Voids[seat] += lead
	}
	g.Trick = append(g.Trick, EuchrePlay{Seat: seat, Card: card})
	g.Laid = append(g.Laid, EuchrePlay{Seat: seat, Card: card})
	g.Played = append(g.Played, card)
	g.Shown = append(g.Shown, card)
	need := 4
	if g.Alone {
		need = 3
	}
	if len(g.Trick) < need {
		g.Turn = g.nextActive(seat)
		return
	}
	winner := trickWinner(g)
	g.Tricks[winner%2]++
	g.Took = winner
	g.Trick = nil
	if g.Tricks[0]+g.Tricks[1] == 5 {
		g.scoreHand()
		return
	}
	g.Turn = winner
}

func (g *EuchreTable) scoreHand() {
	makers := g.Maker % 2
	got := g.Tricks[makers]
	switch {
	case got == 5 && g.Alone:
		g.Score[makers] += 4
		g.Award, g.AwardSide = "alone", makers
	case got == 5:
		g.Score[makers] += 2
		g.Award, g.AwardSide = "march", makers
	case got >= 3:
		g.Score[makers] += 1
		g.Award, g.AwardSide = "made", makers
	default:
		g.Score[1-makers] += 2
		g.Award, g.AwardSide = "euchre", 1-makers
	}
	if g.Score[0] >= 10 || g.Score[1] >= 10 {
		g.Phase = "over"
		g.Practice = true
		return
	}
	g.Dealer = (g.Dealer + 1) % 4
	g.HandNo++
	g.Phase = "deal"
}

func (g *EuchreTable) pass(seat int) {
	g.Passes++
	if g.Phase == "order" && g.Passes == 4 {
		g.Phase = "name"
		g.Passes = 0
		g.Turn = (g.Dealer + 1) % 4
		return
	}
	g.Turn = (seat + 1) % 4
}

// applyEuchre plays one legal choice. It reports whether the token was legal.
func (g *EuchreTable) applyEuchre(seat int, token string) bool {
	if seat != g.Turn || g.sittingOut(seat) {
		return false
	}
	switch {
	case token == "pass" && (g.Phase == "order" || g.Phase == "name") && !g.stuck():
		g.pass(seat)
	case token == "order" && g.Phase == "order":
		g.orderUp(seat, false)
	case token == "alone" && g.Phase == "order":
		g.orderUp(seat, true)
	case len(token) > 5 && token[:5] == "name:" && g.Phase == "name" && token[5:] != cardSuit(g.shownKitty()):
		g.nameTrump(seat, token[5:], false)
	case len(token) > 9 && token[:9] == "namealone:" && g.Phase == "name" && token[9:] != cardSuit(g.shownKitty()):
		g.nameTrump(seat, token[9:], true)
	case len(token) > 8 && token[:8] == "discard:" && g.Phase == "discard" && seat == g.Dealer && slices.Contains(g.Hands[seat], token[8:]):
		g.discard(token[8:])
	case len(token) > 5 && token[:5] == "play:" && g.Phase == "play" && slices.Contains(legalPlays(g, seat), token[5:]):
		g.play(seat, token[5:])
	default:
		return false
	}
	return true
}

// shownKitty is the turned suit during the naming round, kept on Shown.
func (g *EuchreTable) shownKitty() string {
	if g.Kitty != "" {
		return g.Kitty
	}
	if len(g.Shown) > 0 && g.Phase == "name" {
		return g.Shown[0]
	}
	return ""
}

func countTrump(hand []string, trump string) int {
	n := 0
	for _, card := range hand {
		if follows(card, trump) == trump {
			n++
		}
	}
	return n
}
