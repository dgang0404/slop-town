// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A hand of poker at a table the town already has. Two to six people, two
// cards each, then the flop, the turn and the river. One stake, and only
// what someone can spare: they always keep a reserve, so a hand cannot take
// what they need for the day. A later pack can lower that reserve. The same
// choices for the player and for everyone else. A hand stays hidden until
// the showdown, and the showdown names the hand, not the cards still hidden
// from a watcher.
//
// Up and Down and Enter reach the choices, the same way as any other
// command: each one is "poker check", "poker bet", "poker call" or
// "poker fold". A numbered line works too.

const ActionPoker ActionKind = "poker"

const (
	spareReserve = 4  // Kept back. A stake never spends this.
	spareStake   = 1  // The only bet in the base game.
	spareMost    = 80 // A purse after a few hands. Validation, not a number the player sees.
)

var pokerPhraseIDs = []string{
	"poker-offer", "poker-yes", "poker-no", "poker-sit",
	"poker-check", "poker-bet", "poker-call", "poker-fold",
	"poker-npc-check", "poker-npc-bet", "poker-npc-call", "poker-npc-fold",
	"poker-hole", "poker-board", "poker-none",
	"poker-flop", "poker-turncard", "poker-river", "poker-pair",
	"poker-win", "poker-lose", "poker-folds", "poker-take", "poker-lucky",
	"poker-see", "poker-hear", "fail-poker", "poker-spare",
}

// HoldemTable is one hand. Street 0 is before the flop, then 1, 2 and 3.
type HoldemTable struct {
	Place    string
	Cell     CellPosition
	Seats    []string
	Hole     [][]string
	Folded   []bool
	Paid     []bool
	Board    []string
	Deck     []string
	Pot      int
	Purse    []int // What each seat still has, including the reserve. Applied when the hand is saved.
	Street   int
	Owed     int // 0, or one stake someone has bet this street.
	Stake    int `json:",omitempty"` // The one bet, for this hand (pokerStakes).
	Reserve  int `json:",omitempty"` // What each player keeps back, for this hand (pokerReserves).
	Turn     int
	Phase    string // bet, over
	Public   string // What a watcher may hear. Empty on an ordinary betting step.
	TownGame bool
	Practice bool
}

func (g *HoldemTable) clone() *HoldemTable {
	if g == nil {
		return nil
	}
	next := *g
	next.Seats = append([]string(nil), g.Seats...)
	next.Hole = make([][]string, len(g.Hole))
	for i := range g.Hole {
		next.Hole[i] = append([]string(nil), g.Hole[i]...)
	}
	next.Folded = append([]bool(nil), g.Folded...)
	next.Paid = append([]bool(nil), g.Paid...)
	next.Board = append([]string(nil), g.Board...)
	next.Deck = append([]string(nil), g.Deck...)
	next.Purse = append([]int(nil), g.Purse...)
	return &next
}

func (g *HoldemTable) canPay(seat int) bool {
	return g != nil && seat >= 0 && seat < len(g.Purse) && g.Purse[seat]-g.stake() >= g.reserve()
}

// stake and reserve are this hand's, or the allowance's in a town without money.
func (g *HoldemTable) stake() int {
	if g.Stake > 0 {
		return g.Stake
	}
	return spareStake
}

func (g *HoldemTable) reserve() int {
	if g.Stake > 0 {
		return g.Reserve
	}
	return spareReserve
}

func (g *HoldemTable) pay(seat int) bool {
	if !g.canPay(seat) {
		return false
	}
	g.Purse[seat] -= g.stake()
	g.Pot += g.stake()
	return true
}

func (g *HoldemTable) seatOf(id string) int {
	if g == nil {
		return -1
	}
	return slices.Index(g.Seats, id)
}

func (g *HoldemTable) alive() int {
	n := 0
	for i := range g.Seats {
		if !g.Folded[i] {
			n++
		}
	}
	return n
}

func (b *Town) inPoker(id string) bool {
	return b.Poker != nil && b.Poker.seatOf(id) >= 0
}

func (b *Town) canStake(id string) bool {
	if b.hasMoney() {
		return b.Entities[id].Money-int64(b.pokerStake()) >= int64(b.pokerReserve()) // money.go
	}
	return b.Entities[id].Spare-spareStake >= spareReserve
}

// Poker for money (docs/plans/money.md, step 3). In a town with money,
// stakes are paid from each player's own money and winnings go back to it.
// The stake, and the reserve nobody can bet, are the town's: seeded picks
// from these lists. A pack may lower the reserve (a later step).
var (
	pokerStakes   = []int{1, 2, 3, 5}
	pokerReserves = []int{15, 20, 25, 30}
)

func (b *Town) pokerStake() int {
	return pokerStakes[seededSample(b.Seed, "poker/stake", 0)%uint64(len(pokerStakes))] * int(b.coin())
}

func (b *Town) pokerReserve() int {
	return pokerReserves[seededSample(b.Seed, "poker/reserve", 0)%uint64(len(pokerReserves))] * int(b.coin())
}

// pokerFunds is what someone has to play with: their money, or in a town
// without money, the old allowance.
func (b *Town) pokerFunds(id string) int {
	if b.hasMoney() {
		return int(b.Entities[id].Money)
	}
	return b.Entities[id].Spare
}

func (b *Town) setPokerFunds(e *SpatialEntity, n int) {
	if b.hasMoney() {
		e.Money = int64(n)
		return
	}
	e.Spare = n
}

func (b *Town) giveSpare() {
	if b.hasMoney() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || b.isChild(id) {
			continue
		}
		// 4 to 12. At 4 there is nothing to spare, which the seed can choose.
		e.Spare = spareReserve + int(seededSample(b.Seed, "spare/"+id, 0)%9)
		b.Entities[id] = e
	}
}

func (b *Town) awardPot(g *HoldemTable, seats []int) {
	if len(seats) == 0 || g.Pot == 0 {
		return
	}
	share := g.Pot / len(seats)
	left := g.Pot - share*len(seats)
	for i, seat := range seats {
		g.Purse[seat] += share
		if i == 0 {
			g.Purse[seat] += left
		}
		if g.Stake == 0 && g.Purse[seat] > spareMost {
			g.Purse[seat] = spareMost
		}
	}
	g.Pot = 0
}

func pokerDeck() []string {
	var deck []string
	for _, suit := range "CDHS" {
		for _, rank := range "23456789TJQKA" {
			deck = append(deck, string(rank)+string(suit))
		}
	}
	return deck
}

func (b *Town) shufflePoker(g *HoldemTable) {
	deck := pokerDeck()
	key := fmt.Sprintf("poker/shuffle/%s/%d", g.Place, b.now)
	for i := len(deck) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, key, uint64(i)) % uint64(i+1))
		deck[i], deck[j] = deck[j], deck[i]
	}
	g.Deck = deck
}

func (g *HoldemTable) draw() string {
	if len(g.Deck) == 0 {
		return ""
	}
	card := g.Deck[0]
	g.Deck = g.Deck[1:]
	return card
}

func (b *Town) pokerOffered(id string) bool {
	if b.Poker != nil || b.Euchre != nil || b.Bridge != nil || !b.canStake(id) {
		return false
	}
	at, _, ok := b.cardTable(id)
	if !ok || !b.footballFree(id, b.now) {
		return false
	}
	for _, other := range b.euchreCompany(id, at) { // The table's company, as offerPoker deals to.
		if b.canStake(other) && b.footballFree(other, b.now) {
			return true
		}
	}
	return false
}

func (b *Town) pokerChoices(g *HoldemTable, seat int) []euchreChoice {
	if g == nil || g.Phase != "bet" || seat < 0 || g.Folded[seat] || g.Turn != seat {
		return nil
	}
	var choices []euchreChoice
	if g.Owed == 0 {
		choices = append(choices, euchreChoice{"check", b.phrase("poker-check", "Check.")})
		if g.canPay(seat) {
			choices = append(choices, euchreChoice{"bet", b.fillPhrase("poker-bet", "Bet {amount}.", map[string]string{"amount": b.amount(int64(g.stake()))})})
		}
	} else {
		if g.canPay(seat) {
			choices = append(choices, euchreChoice{"call", b.phrase("poker-call", "Call.")})
		}
		choices = append(choices, euchreChoice{"fold", b.phrase("poker-fold", "Fold.")})
	}
	return choices
}

// pokerMenu is the command word for each choice, for the arrow-key menu.
func (b *Town) pokerMenu(id string) []string {
	g := b.Poker
	seat := g.seatOf(id)
	var words []string
	for _, choice := range b.withAuto(b.pokerChoices(g, seat)) {
		words = append(words, choice.Token)
	}
	return words
}

func (b *Town) planPoker(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if b.Poker == nil {
		if body != "" {
			return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-poker", "There is no table free for a hand of poker.")}
		}
		return b.offerPoker(id)
	}
	return b.continuePoker(id, body)
}

func (b *Town) offerPoker(id string) (spatialEffect, *actionFailure) {
	if !b.pokerOffered(id) {
		if !b.canStake(id) {
			return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("poker-spare", "You haven't enough to spare, and you still have enough for the day.")}
		}
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-poker", "There is no table free for a hand of poker.")}
	}
	at, place, _ := b.cardTable(id)
	company := b.euchreCompany(id, at)
	var yes, refused []string
	for _, other := range company {
		if len(yes) >= 5 {
			break
		}
		if !b.canStake(other) || !b.footballFree(other, b.now) {
			continue
		}
		if !b.acceptsEuchre(other) {
			refused = append(refused, b.fillPhrase("poker-no", "{name} says, “Not just now.”", map[string]string{"name": capitalized(b.theName(other))}))
			continue
		}
		yes = append(yes, other)
	}
	if len(yes) == 0 {
		if len(refused) == 0 {
			return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-poker", "There is no table free for a hand of poker.")}
		}
		return b.pokerEffect(id, nil, strings.Join(refused, "\n")), nil
	}
	g := &HoldemTable{Place: place, Cell: at, Phase: "bet", Seats: append([]string{id}, yes...)}
	b.shufflePoker(g)
	g.Hole = make([][]string, len(g.Seats))
	g.Folded = make([]bool, len(g.Seats))
	g.Paid = make([]bool, len(g.Seats))
	g.Purse = make([]int, len(g.Seats))
	if b.hasMoney() {
		g.Stake, g.Reserve = b.pokerStake(), b.pokerReserve()
	}
	for i, seat := range g.Seats {
		g.Purse[i] = b.pokerFunds(seat)
		if !g.pay(i) {
			return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("poker-spare", "You haven't enough to spare, and you still have enough for the day.")}
		}
		g.Hole[i] = []string{g.draw(), g.draw()}
	}
	g.Public = b.fillPhrase("poker-sit", "{name} deals a hand of poker with {who}.", map[string]string{
		"name": b.theName(id), "who": b.cardNames(yes),
	})
	b.openPokerStreet(g)
	lines := append(append([]string{}, refused...), g.Public)
	text := b.pokerText(id, g, lines, b.pokerChoices(g, 0))
	if g.Seats[g.Turn] != id {
		text = b.playPokerOut(id, g, lines)
	}
	return b.pokerEffect(id, g, text), nil
}

func (b *Town) continuePoker(id, body string) (spatialEffect, *actionFailure) {
	g := b.Poker.clone()
	seat := g.seatOf(id)
	if seat < 0 {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-poker", "There is no table free for a hand of poker.")}
	}
	if g.Phase != "bet" || g.Folded[seat] || g.Turn != seat {
		text := b.playPokerOut(id, g, nil)
		return b.pokerEffect(id, g, text), nil
	}
	choices := b.pokerChoices(g, seat)
	if b.isAuto(choices, body) { // The character plays the hand out (autoplay.go).
		var log []string
		for range 60 {
			if g.Phase != "bet" {
				break
			}
			turn := g.Turn
			line := b.pokerAct(g, turn, b.pokerNPC(g, turn), g.Seats[turn] == id)
			if line == "" {
				break
			}
			log = append(log, line)
		}
		if g.Phase == "over" {
			log = nil // The text tells how it ended.
		}
		return b.pokerEffect(id, g, b.pokerText(id, g, autoTold(b.autoLead(id), log, ""), nil)), nil
	}
	if body == "" || body == "poker" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.pokerText(id, g, nil, choices)}
	}
	choice, ok := matchEuchre(choices, body)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.pokerText(id, g, nil, choices)}
	}
	line := b.pokerAct(g, seat, choice.Token, true)
	if line == "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.pokerText(id, g, nil, choices)}
	}
	text := b.playPokerOut(id, g, []string{line})
	return b.pokerEffect(id, g, text), nil
}

func (b *Town) playPokerOut(viewer string, g *HoldemTable, log []string) string {
	for range 30 {
		if g.Phase != "bet" {
			break
		}
		seat := g.Turn
		if g.Seats[seat] == viewer && !g.Folded[seat] {
			break
		}
		token := b.pokerNPC(g, seat)
		line := b.pokerAct(g, seat, token, false)
		if line == "" {
			break
		}
		log = append(log, line)
	}
	choices := b.pokerChoices(g, g.seatOf(viewer))
	return b.pokerText(viewer, g, log, choices)
}

func (b *Town) pokerAct(g *HoldemTable, seat int, token string, you bool) string {
	if g.Phase != "bet" || seat < 0 || g.Turn != seat || g.Folded[seat] {
		return ""
	}
	id := g.Seats[seat]
	var line string
	switch token {
	case "check":
		if g.Owed != 0 {
			return ""
		}
		g.Paid[seat] = true
		if you {
			line = b.phrase("poker-check", "Check.")
		} else {
			line = b.fillPhrase("poker-npc-check", "{name} checks.", map[string]string{"name": capitalized(b.theName(id))})
		}
	case "bet":
		if g.Owed != 0 || !g.pay(seat) {
			return ""
		}
		g.Owed = g.stake()
		for i := range g.Paid {
			g.Paid[i] = g.Folded[i]
		}
		g.Paid[seat] = true
		if you {
			line = b.fillPhrase("poker-bet", "Bet {amount}.", map[string]string{"amount": b.amount(int64(g.Owed))})
		} else {
			line = b.fillPhrase("poker-npc-bet", "{name} bets {amount}.", map[string]string{"name": capitalized(b.theName(id)), "amount": b.amount(int64(g.Owed))})
		}
	case "call":
		if g.Owed == 0 || !g.pay(seat) {
			return ""
		}
		g.Paid[seat] = true
		if you {
			line = b.phrase("poker-call", "Call.")
		} else {
			line = b.fillPhrase("poker-npc-call", "{name} matches it.", map[string]string{"name": capitalized(b.theName(id))})
		}
	case "fold":
		if g.Owed == 0 {
			return ""
		}
		g.Folded[seat] = true
		g.Paid[seat] = true
		if you {
			line = b.phrase("poker-fold", "Fold.")
		} else {
			line = b.fillPhrase("poker-npc-fold", "{name} folds.", map[string]string{"name": capitalized(b.theName(id))})
		}
	default:
		return ""
	}
	b.pokerAdvance(g)
	return line
}

func (b *Town) pokerAdvance(g *HoldemTable) {
	if g.alive() <= 1 {
		b.pokerAwardLast(g)
		return
	}
	if !b.pokerStreetDone(g) {
		g.Turn = b.pokerNext(g, g.Turn+1)
		return
	}
	if g.Street >= 3 {
		b.pokerShowdown(g)
		return
	}
	b.pokerDealStreet(g)
	b.openPokerStreet(g)
}

func (b *Town) pokerStreetDone(g *HoldemTable) bool {
	for i := range g.Seats {
		if !g.Folded[i] && !g.Paid[i] {
			return false
		}
	}
	return true
}

func (b *Town) pokerNext(g *HoldemTable, from int) int {
	for step := 0; step < len(g.Seats); step++ {
		i := (from + step) % len(g.Seats)
		if !g.Folded[i] && !g.Paid[i] {
			return i
		}
	}
	return 0
}

func (b *Town) openPokerStreet(g *HoldemTable) {
	for i := range g.Paid {
		g.Paid[i] = g.Folded[i]
	}
	g.Owed = 0
	g.Turn = b.pokerNext(g, 0)
}

func (b *Town) pokerDealStreet(g *HoldemTable) {
	g.draw() // The burn, the same for everyone.
	switch g.Street {
	case 0:
		g.Board = append(g.Board, g.draw(), g.draw(), g.draw())
		g.Street = 1
	case 1:
		g.Board = append(g.Board, g.draw())
		g.Street = 2
	default:
		g.Board = append(g.Board, g.draw())
		g.Street = 3
	}
}

func (b *Town) pokerAwardLast(g *HoldemTable) {
	winner := -1
	for i := range g.Seats {
		if !g.Folded[i] {
			winner = i
		}
	}
	if winner < 0 {
		g.Phase = "over"
		return
	}
	b.awardPot(g, []int{winner})
	g.Phase = "over"
	g.Practice = true
	g.Public = b.fillPhrase("poker-folds", "Everyone else folds. {name} takes the stake, and still has enough for the day.", map[string]string{"name": capitalized(b.theName(g.Seats[winner]))})
}

func (b *Town) pokerShowdown(g *HoldemTable) {
	best := pokerScore{cat: -1}
	var winners []int
	for i := range g.Seats {
		if g.Folded[i] {
			continue
		}
		score := pokerBest(append(append([]string{}, g.Hole[i]...), g.Board...))
		if best.cat < 0 || pokerBeats(score, best) {
			best = score
			winners = []int{i}
		} else if !pokerBeats(best, score) {
			winners = append(winners, i)
		}
	}
	b.awardPot(g, winners)
	g.Phase = "over"
	g.Practice = true
	var names []string
	for _, seat := range winners {
		names = append(names, g.Seats[seat])
	}
	name := capitalized(b.theName(names[0]))
	if len(names) > 1 {
		name = b.cardNames(names)
	}
	g.Public = b.fillPhrase("poker-take", "{name} takes the hand, with {hand}. Everyone still has enough for the day.", map[string]string{
		"name": name, "hand": best.name,
	})
	for _, id := range g.Seats {
		if b.Entities[id].Charm >= euchreHigh {
			g.Public += " " + b.fillPhrase("poker-lucky", "{name} says, “Lucky again.”", map[string]string{"name": capitalized(b.theName(id))})
			break
		}
	}
}

func (b *Town) pokerNPC(g *HoldemTable, seat int) string {
	id := g.Seats[seat]
	choices := b.pokerChoices(g, seat)
	if len(choices) == 1 {
		return choices[0].Token
	}
	good := b.pokerLikes(g, seat)
	edge := b.cardEdge(id)
	roll := int(seededSample(b.Seed, "poker/play/"+id, uint64(max(b.now, 1))+uint64(g.Street)*10+uint64(len(g.Board))) % 100)
	if g.Owed == 0 {
		if good && roll < 20+5*edge || !good && roll < 8 {
			return "bet"
		}
		return "check"
	}
	if g.canPay(seat) && (good && roll < 30+6*edge || !good && roll < 12) {
		return "call"
	}
	return "fold"
}

func (b *Town) pokerLikes(g *HoldemTable, seat int) bool {
	cards := append([]string{}, g.Hole[seat]...)
	if len(g.Board) == 0 {
		return cardRank(cards[0]) == cardRank(cards[1]) || rankValue(cards[0]) >= 14 || rankValue(cards[1]) >= 14 ||
			rankValue(cards[0]) >= 11 && rankValue(cards[1]) >= 11
	}
	return pokerBest(append(cards, g.Board...)).cat >= 1
}

func (b *Town) pokerText(viewer string, g *HoldemTable, log []string, choices []euchreChoice) string {
	var lines []string
	lines = append(lines, log...)
	if g.Phase == "over" {
		if g.Public != "" {
			lines = append(lines, g.Public)
		}
		return strings.TrimSpace(strings.Join(lines, "\n"))
	}
	if seat := g.seatOf(viewer); seat >= 0 && !g.Folded[seat] {
		var hand []string
		for _, card := range g.Hole[seat] {
			hand = append(hand, cardWord(card))
		}
		lines = append(lines, b.fillPhrase("poker-hole", "Your cards: {cards}.", map[string]string{"cards": strings.Join(hand, ", ")}))
	}
	if len(g.Board) == 0 {
		lines = append(lines, b.phrase("poker-none", "Nothing is on the table yet."))
	} else {
		var board []string
		for _, card := range g.Board {
			board = append(board, cardWord(card))
		}
		lines = append(lines, b.fillPhrase("poker-board", "On the table: {cards}.", map[string]string{"cards": strings.Join(board, ", ")}))
		if rank, ok := boardPair(g.Board); ok {
			for _, id := range g.Seats {
				if b.Entities[id].Intellect >= euchreHigh {
					lines = append(lines, b.fillPhrase("poker-pair", "{name} says, “There's a pair of {rank} on the table.”", map[string]string{
						"name": capitalized(b.theName(id)), "rank": rankWord(rank),
					}))
					break
				}
			}
		}
	}
	if len(choices) > 0 {
		choices = b.withAuto(choices) // autoplay.go
		lines = append(lines, "")
		for i, choice := range choices {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, choice.Label))
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func boardPair(board []string) (string, bool) {
	count := map[string]int{}
	for _, card := range board {
		count[cardRank(card)]++
		if count[cardRank(card)] >= 2 {
			return cardRank(card), true
		}
	}
	return "", false
}

func (b *Town) pokerEffect(id string, g *HoldemTable, message string) spatialEffect {
	var payload EventPayload
	if g != nil {
		payload.Poker = g
		payload.Body = message
	}
	return spatialEffect{kind: "poker_played", payload: payload, message: message, entityID: id, entity: b.Entities[id]}
}

func (b *Town) pokerTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if b.Poker != nil && b.gamePaused(id, tick) {
		return planned
	}
	if b.inPoker(id) {
		if b.Poker.TownGame && b.Poker.Phase == "bet" && b.Poker.Seats[b.Poker.Turn] == id {
			g := b.Poker.clone()
			line := b.pokerAct(g, g.Turn, b.pokerNPC(g, g.Turn), false)
			if line == "" {
				return spatialEffect{}
			}
			if g.Phase == "over" {
				g.Public = strings.TrimSpace(line + " " + g.Public)
			} else {
				g.Public = ""
			}
			return b.pokerEffect(id, g, line)
		}
		return spatialEffect{}
	}
	if planned.kind != "" || b.Poker != nil {
		return planned
	}
	return b.maybeGatherPoker(id, tick)
}

func (b *Town) maybeGatherPoker(id string, tick int64) spatialEffect {
	if !b.isTownsfolk(id) || !b.canStake(id) || !b.footballFree(id, tick) {
		return spatialEffect{}
	}
	player := b.playerID()
	if b.Entities[player].Kind == Actor {
		at := b.Entities[id].Placement.Cell
		pt := b.Entities[player].Placement.Cell
		if pt == at || inReach(pt, at) {
			return spatialEffect{} // Leave the table to the player.
		}
	}
	if !b.chance("poker/gather/"+id, uint64(tick), uint64(1000), int64(4+int(seededSample(b.Seed, "poker/often/"+id, 0)%5))) {
		return spatialEffect{}
	}
	effect, fail := b.offerPoker(id)
	if fail != nil || effect.payload.Poker == nil {
		return spatialEffect{}
	}
	effect.payload.Poker.TownGame = true
	return effect
}

func (b *Town) installPoker(g *HoldemTable, tick int64) {
	if g == nil {
		return
	}
	if tick == 0 {
		tick = b.now
	}
	saved := g.clone()
	if saved.Phase == "over" {
		if saved.Practice {
			for _, id := range saved.Seats {
				b.practiseCards(id, tick)
			}
		}
		for i, id := range saved.Seats {
			e := b.Entities[id]
			if i < len(saved.Purse) {
				b.setPokerFunds(&e, saved.Purse[i])
			}
			if b.isTownsfolk(id) && !saved.TownGame && e.PausedUntil > tick {
				e.PausedUntil = tick
			}
			b.Entities[id] = e
		}
		b.Poker = nil
		return
	}
	for i, id := range saved.Seats {
		e := b.Entities[id]
		b.toTable(&e, saved.Cell)
		if i < len(saved.Purse) {
			b.setPokerFunds(&e, saved.Purse[i])
		}
		if b.isTownsfolk(id) && !saved.TownGame {
			e.PausedUntil = tick + 40
		}
		b.Entities[id] = e
	}
	b.Poker = saved
}

func (b *Town) pokerHeard(viewer string, e Event) string {
	g := e.Payload.Poker
	if e.Kind != "poker_played" || g == nil || g.Public == "" || g.seatOf(viewer) >= 0 {
		return ""
	}
	at := b.Entities[viewer].Placement.Cell
	if view, err := b.sightOf(e.Scope, viewer); err == nil && b.Entities[viewer].aware() && view.hasTarget(e.ActorID) && manhattanDistance(at, g.Cell) <= footballSeeReach {
		return g.Public
	}
	if b.withinEarshot(viewer, g.Cell, footballHearReach) {
		return b.phrase("poker-hear", "You hear a game of cards.")
	}
	return ""
}

func (b *Town) validPoker() error {
	g := b.Poker
	if g == nil {
		return nil
	}
	if g.Phase != "bet" || len(g.Seats) < 2 || len(g.Seats) > 6 || len(g.Hole) != len(g.Seats) {
		return fmt.Errorf("invalid poker")
	}
	n := len(g.Seats)
	if len(g.Purse) != n || len(g.Folded) != n || len(g.Paid) != n {
		return fmt.Errorf("invalid poker seats")
	}
	seen := map[string]bool{}
	for i, id := range g.Seats {
		if id == "" || seen[id] || b.Entities[id].Kind != Actor || len(g.Hole[i]) != 2 {
			return fmt.Errorf("invalid poker")
		}
		seen[id] = true
		// With money, someone may spend below the reserve during a hand, on
		// bread, say: then they just can't bet again (canPay).
		if g.Stake == 0 && b.pokerFunds(id) < g.reserve() || g.Purse[i] != b.pokerFunds(id) {
			return fmt.Errorf("invalid poker stake for %q", id)
		}
	}
	if g.Street < 0 || g.Street > 3 || g.Pot < 0 || g.Owed < 0 || g.Owed > g.stake() || g.Stake < 0 || (g.Stake > 0) != b.hasMoney() || g.Turn < 0 || g.Turn >= len(g.Seats) {
		return fmt.Errorf("invalid poker")
	}
	return nil
}

func (b *Town) validSpare(id string, e SpatialEntity) error {
	if e.Spare == 0 {
		return nil
	}
	if e.Kind != Actor || e.Spare < 0 || e.Spare > spareMost || b.hasMoney() {
		return fmt.Errorf("invalid spare for %q", id)
	}
	return nil
}

// pokerScore is a hand's rank. cat is the kind, tb the tiebreak, high first.
type pokerScore struct {
	cat  int
	tb   [5]int
	name string
}

func pokerBeats(a, b pokerScore) bool {
	if a.cat != b.cat {
		return a.cat > b.cat
	}
	for i := range a.tb {
		if a.tb[i] != b.tb[i] {
			return a.tb[i] > b.tb[i]
		}
	}
	return false
}

func rankValue(card string) int {
	switch cardRank(card) {
	case "A":
		return 14
	case "K":
		return 13
	case "Q":
		return 12
	case "J":
		return 11
	case "T":
		return 10
	default:
		n, _ := strconv.Atoi(cardRank(card))
		return n
	}
}

func rankWord(rank string) string {
	return map[string]string{
		"2": "twos", "3": "threes", "4": "fours", "5": "fives", "6": "sixes", "7": "sevens", "8": "eights",
		"9": "nines", "T": "tens", "J": "jacks", "Q": "queens", "K": "kings", "A": "aces",
	}[rank]
}

func highCardName(v int) string {
	word := map[int]string{
		14: "ace", 13: "king", 12: "queen", 11: "jack", 10: "ten",
		9: "nine", 8: "eight", 7: "seven", 6: "six", 5: "five", 4: "four", 3: "three", 2: "two",
	}[v]
	return word + " high"
}

func pokerBest(cards []string) pokerScore {
	if len(cards) <= 5 {
		return scoreFive(cards)
	}
	best := pokerScore{cat: -1}
	var pick []string
	var walk func(start int)
	walk = func(start int) {
		if len(pick) == 5 {
			score := scoreFive(pick)
			if best.cat < 0 || pokerBeats(score, best) {
				best = score
			}
			return
		}
		for i := start; i <= len(cards)-(5-len(pick)); i++ {
			pick = append(pick, cards[i])
			walk(i + 1)
			pick = pick[:len(pick)-1]
		}
	}
	walk(0)
	return best
}

func scoreFive(cards []string) pokerScore {
	ranks := map[int]int{}
	suits := map[string]int{}
	var values []int
	for _, card := range cards {
		v := rankValue(card)
		ranks[v]++
		suits[cardSuit(card)]++
		values = append(values, v)
	}
	slices.Sort(values)
	slices.Reverse(values)
	flush := false
	for _, n := range suits {
		flush = flush || n == 5
	}
	straight, high := pokerStraight(ranks)
	groups := map[int][]int{}
	for v, n := range ranks {
		groups[n] = append(groups[n], v)
	}
	for n := range groups {
		slices.Sort(groups[n])
		slices.Reverse(groups[n])
	}
	switch {
	case straight && flush:
		return pokerScore{8, [5]int{high}, "a straight flush"}
	case len(groups[4]) == 1:
		return pokerScore{7, [5]int{groups[4][0], groups[1][0]}, "four " + rankWord(valueRank(groups[4][0]))}
	case len(groups[3]) == 1 && len(groups[2]) == 1:
		return pokerScore{6, [5]int{groups[3][0], groups[2][0]}, "a full house, " + rankWord(valueRank(groups[3][0])) + " over " + rankWord(valueRank(groups[2][0]))}
	case flush:
		return pokerScore{5, fiveTB(values), "a flush"}
	case straight:
		return pokerScore{4, [5]int{high}, "a straight"}
	case len(groups[3]) == 1:
		tb := [5]int{groups[3][0]}
		copy(tb[1:], groups[1])
		return pokerScore{3, tb, "three " + rankWord(valueRank(groups[3][0]))}
	case len(groups[2]) == 2:
		tb := [5]int{groups[2][0], groups[2][1], groups[1][0]}
		return pokerScore{2, tb, "two pair, " + rankWord(valueRank(groups[2][0])) + " and " + rankWord(valueRank(groups[2][1]))}
	case len(groups[2]) == 1:
		tb := [5]int{groups[2][0]}
		copy(tb[1:], groups[1])
		return pokerScore{1, tb, "a pair of " + rankWord(valueRank(groups[2][0]))}
	default:
		return pokerScore{0, fiveTB(values), highCardName(values[0])}
	}
}

func fiveTB(values []int) [5]int {
	var tb [5]int
	for i := 0; i < len(values) && i < 5; i++ {
		tb[i] = values[i]
	}
	return tb
}

func valueRank(v int) string {
	return map[int]string{14: "A", 13: "K", 12: "Q", 11: "J", 10: "T", 9: "9", 8: "8", 7: "7", 6: "6", 5: "5", 4: "4", 3: "3", 2: "2"}[v]
}

func pokerStraight(ranks map[int]int) (bool, int) {
	if ranks[14] > 0 && ranks[5] > 0 && ranks[4] > 0 && ranks[3] > 0 && ranks[2] > 0 && ranks[13] == 0 {
		return true, 5
	}
	for high := 14; high >= 6; high-- {
		ok := true
		for v := high; v > high-5; v-- {
			ok = ok && ranks[v] > 0
		}
		if ok {
			return true, high
		}
	}
	return false, 0
}
