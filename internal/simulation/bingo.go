// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Bingo, one evening a week (docs/plans/pastimes.md). Numbers 1 to 90, a
// card of fifteen, a line, two lines, then a full house. You must claim.
// The village hall holds it when it's open that evening, or else the pub, or
// else the street table.

const ActionBingo ActionKind = "bingo"

const (
	bingoHigh  = 90
	bingoCard  = 15
	bingoFrom  = 19 * 60
	bingoTill  = 21 * 60
	bingoSeats = 24 // Usual seats at the evening.
)

var bingoPhraseIDs = []string{
	"bingo-offer", "bingo-sit", "bingo-call", "bingo-line", "bingo-two", "bingo-house",
	"bingo-miss", "bingo-wrong", "bingo-remind", "bingo-card", "bingo-wait", "bingo-leave",
	"fail-bingo", "fail-bingo-line", "fail-bingo-stake",
}

var bingoCalls = []string{
	"the first of all", "a pair of shoes", "the garden gate", "a chair with legs", "the fingers of a hand",
	"half a dozen and one", "the week's own day", "an eight-armed walker", "the doctor's number", "a round ten",
	"eleven on the step", "a dozen even", "thirteen at the table", "a fortnight gone", "the middle of the month",
	"sixteen candles", "the lane's own bend", "coming of age", "the last of the teens", "one score",
	"the front-door key", "two ducks on the pond", "you and me", "two dozen eggs", "a silver year",
	"a quarter past fifty", "the hill path", "in a muddle", "rise and shine", "thirty even",
	"get up and run", "buckle the shoe", "all the threes", "ask for more", "jump and jive",
	"three dozen", "more than eleven twice", "the iced cake", "all the steps", "life begins",
	"time for fun", "the tin whistle", "down on one knee", "the long drawer", "halfway there",
	"up to tricks", "four and seven", "four dozen", "rise and shine again", "half a hundred",
	"the high field", "a deck of cards", "the stuck tree", "clean the floor", "all the fives",
	"was she worth it", "the mixed bag", "make them wait", "the late train", "five dozen",
	"the round bun", "all present", "tickle me", "the long climb", "the pension step",
	"the clicked latch", "made in the morning", "saving grace", "either way up", "three score and ten",
	"bang on the drum", "six dozen", "the queen bee", "still alive", "the old campaigner",
	"the brass band", "two walking sticks", "heaven's gate", "one more time", "eight and blank",
	"stop and run", "the walking stick", "time for tea", "seven dozen", "staying alive",
	"between the sticks", "almost the end", "two round ladies", "nearly there", "top of the shop",
}

// A second set of our own rhymes. Each caller keeps to one set.
var bingoCallsB = []string{
	"the start of the book", "a bicycle built for two", "the little gate", "the kitchen chair", "one hand open",
	"six and a bit", "seven days round", "legs all round", "the visit to the doctor", "count to ten",
	"the extra player", "twelve at noon", "unlucky for some", "two weeks gone", "halfway through the month",
	"sweet sixteen", "the bend in the lane", "the key of the door", "nineteen years", "score one",
	"the key in the lock", "ducks in a row", "me and you", "eggs in a box", "a silver wedding",
	"half past twenty-five", "the path up the hill", "all mixed up", "morning has come", "thirty days",
	"up and off", "buckle my shoe", "three threes", "ask again", "jump for joy",
	"three dozen even", "twice eleven and more", "candles on the cake", "count the steps", "life at forty",
	"fun at last", "the whistle on the kettle", "down on one knee now", "the long drawer open", "halfway to ninety",
	"up to no good", "four tens and seven", "four dozen even", "the sun comes up", "half of a hundred",
	"the field on the hill", "a pack of cards", "the tree that stuck", "sweep the floor", "five fives",
	"worth the wait", "a mixed bag", "wait for it", "the last train", "five dozen even",
	"the bun in the oven", "all present here", "tickle the ribs", "the long climb up", "the pension day",
	"the latch clicks", "made at dawn", "saving the day", "the same either way", "three score and ten years",
	"bang the drum", "six dozen even", "the queen of the hive", "still going", "the old soldier",
	"the band plays on", "two sticks to walk", "heaven's own gate", "once more", "eight and a blank",
	"stop then run", "the walking stick again", "tea at four", "seven dozen even", "still staying alive",
	"between two sticks", "almost home", "two round ladies there", "nearly ninety", "the top of the shop",
}

// BingoSeat is one player's card and claims.
type BingoSeat struct {
	ID     string
	Card   []int
	Grid   [3][9]int
	Seat   int
	Line   bool
	Two    bool
	House  bool
	Missed bool
}

// BingoNight is one evening's game.
type BingoNight struct {
	Day     int64
	Place   string
	Cell    CellPosition
	Caller  string
	Seats   []BingoSeat
	Bag     []int
	Called  []int
	Phase   string
	Stake   int
	Pot     int
	Reserve int
	Paid    []int
	Funds   []int // Each seat's money after this step. Applied when the night is saved.
	Last    int
}

func (g *BingoNight) clone() *BingoNight {
	if g == nil {
		return nil
	}
	next := *g
	next.Seats = slices.Clone(g.Seats)
	for i := range next.Seats {
		next.Seats[i].Card = slices.Clone(g.Seats[i].Card)
	}
	next.Bag = slices.Clone(g.Bag)
	next.Called = slices.Clone(g.Called)
	next.Paid = slices.Clone(g.Paid)
	next.Funds = slices.Clone(g.Funds)
	return &next
}

// bingoNow is the evening as it stands, to change, with what everyone has in
// their purse this minute: they may have been paid, or bought something, since
// the last number.
func (b *Town) bingoNow() *BingoNight {
	g := b.Bingo.clone()
	if g != nil && g.Phase != "over" {
		g.Funds = make([]int, len(g.Seats))
		for i, s := range g.Seats {
			g.Funds[i] = b.pokerFunds(s.ID)
		}
	}
	return g
}

func (g *BingoNight) seatOf(id string) int {
	if g == nil {
		return -1
	}
	return slices.IndexFunc(g.Seats, func(s BingoSeat) bool { return s.ID == id })
}

func (b *Town) inBingo(id string) bool {
	return b.Bingo != nil && b.Bingo.Phase != "over" && b.Bingo.seatOf(id) >= 0 && b.atBingoPlace(id)
}

func (b *Town) bingoWeekday() int64 {
	return int64(seededSample(b.Seed, "bingo/day", 0) % 7)
}

func (b *Town) bingoEvening(tick int64) bool {
	if !b.MinuteClock {
		return false
	}
	day := townDay(tick)
	if (day-1)%7 != b.bingoWeekday() {
		return false
	}
	minute := b.ClockMinute(tick)
	return minute >= bingoFrom && minute < bingoTill
}

func (b *Town) bingoPlace() (CellPosition, string, bool) {
	if hall := b.hallOn(b.now - b.ClockMinute(b.now) + bingoFrom); hall != nil { // village_hall.go
		return hall.Entry, hall.FloorID, true
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind == "pub" && !bz.Shut {
			return bz.Entry, bz.FloorID, true
		}
	}
	if spot, ok := b.tableSpot(); ok {
		return spot.Cell, "street", true
	}
	return CellPosition{}, "", false
}

func (b *Town) atBingoPlace(id string) bool {
	at, place, ok := b.bingoPlace()
	if !ok {
		return false
	}
	here := b.Entities[id].Placement.Cell
	if place == "street" {
		return here == at || inReach(here, at)
	}
	return here.FloorID == place
}

var bingoStakeRange = seededNumber{"bingo-stake", 1, 3}

func (b *Town) bingoStake() int {
	return b.number(bingoStakeRange) * int(b.coin())
}

func (b *Town) canBingo(id string) bool {
	stake, reserve := b.bingoStake(), b.pokerReserve()
	if b.hasMoney() {
		return b.Entities[id].Money-int64(stake) >= int64(reserve)
	}
	return b.Entities[id].Spare-stake >= spareReserve
}

func (b *Town) bingoHeldToday() bool {
	return b.Bingo != nil && b.Bingo.Day == townDay(b.now) && b.Bingo.Phase == "over"
}

func (b *Town) bingoOffered(id string) bool {
	return b.bingoEvening(b.now) && !b.bingoHeldToday() && b.atBingoPlace(id) && !b.inBingo(id) && b.footballFree(id, b.now) && b.canBingo(id) && !b.isChild(id)
}

func (b *Town) planBingo(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if b.inBingo(id) {
		return b.continueBingo(id, body)
	}
	if body != "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-bingo", "Bingo isn't on just now.")}
	}
	if !b.bingoOffered(id) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-bingo", "Bingo isn't on here just now.")}
	}
	g := b.openBingo()
	if g.Phase == "over" {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-bingo", "Bingo isn't on here just now.")}
	}
	if !b.sitBingo(g, id) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-bingo-stake", "You can't spare the stake.")}
	}
	line := b.phrase("bingo-sit", "You buy a card and sit down.")
	return b.bingoEffect(id, g, b.bingoTold(id, g, line)), nil
}

func (b *Town) openBingo() *BingoNight {
	if b.Bingo != nil && b.Bingo.Day == townDay(b.now) {
		return b.bingoNow()
	}
	at, place, _ := b.bingoPlace()
	g := &BingoNight{Day: townDay(b.now), Place: place, Cell: at, Phase: "play", Stake: b.bingoStake(), Reserve: b.pokerReserve()}
	g.Caller = b.bingoCaller()
	bag := make([]int, bingoHigh)
	for i := range bag {
		bag[i] = i + 1
	}
	for i := len(bag) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, "bingo/bag", uint64(g.Day)*100+uint64(i)) % uint64(i+1))
		bag[i], bag[j] = bag[j], bag[i]
	}
	g.Bag = bag
	return g
}

func (b *Town) bingoCaller() string {
	var ids []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if !b.isChild(id) && !b.Entities[id].Dead {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return b.playerID()
	}
	return ids[seededSample(b.Seed, "bingo/caller", 0)%uint64(len(ids))]
}

func (b *Town) sitBingo(g *BingoNight, id string) bool {
	if g.seatOf(id) >= 0 {
		return true
	}
	if !b.canBingo(id) {
		return false
	}
	stake := g.Stake
	g.Pot += stake
	card, grid := dealBingoCard(b.Seed, id, g.Day)
	seat := int(seededSample(b.Seed, "bingo/seat/"+id, 0) % bingoSeats)
	g.Seats = append(g.Seats, BingoSeat{ID: id, Card: card, Grid: grid, Seat: seat})
	g.Paid = append(g.Paid, stake)
	g.Funds = append(g.Funds, b.pokerFunds(id)-stake)
	return true
}

func dealBingoCard(seed int64, id string, day int64) ([]int, [3][9]int) {
	var grid [3][9]int
	var cols [9][]int
	for c := 0; c < 9; c++ {
		least, most := c*10+1, c*10+10
		if c == 0 {
			least = 1
		}
		if c == 8 {
			most = 90
		}
		for n := least; n <= most; n++ {
			cols[c] = append(cols[c], n)
		}
		for i := len(cols[c]) - 1; i > 0; i-- {
			j := int(seededSample(seed, "bingo/col/"+id, uint64(day)*20+uint64(c*10+i)) % uint64(i+1))
			cols[c][i], cols[c][j] = cols[c][j], cols[c][i]
		}
	}
	// Five numbers on each row, fifteen in all, from the nine columns.
	need := [3]int{5, 5, 5}
	order := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	for i := len(order) - 1; i > 0; i-- {
		j := int(seededSample(seed, "bingo/order/"+id, uint64(day)+uint64(i)) % uint64(i+1))
		order[i], order[j] = order[j], order[i]
	}
	taken := [9]int{}
	for _, c := range order {
		for r := 0; r < 3 && taken[c] < 1; r++ {
			if need[r] == 0 {
				continue
			}
			grid[r][c] = cols[c][taken[c]]
			taken[c]++
			need[r]--
		}
	}
	for r := 0; r < 3; r++ {
		for need[r] > 0 {
			placed := false
			for _, c := range order {
				if need[r] == 0 {
					break
				}
				if grid[r][c] != 0 || taken[c] >= len(cols[c]) || taken[c] >= 3 {
					continue
				}
				grid[r][c] = cols[c][taken[c]]
				taken[c]++
				need[r]--
				placed = true
			}
			if !placed {
				break
			}
		}
	}
	var card []int
	for r := 0; r < 3; r++ {
		for c := 0; c < 9; c++ {
			if grid[r][c] != 0 {
				card = append(card, grid[r][c])
			}
		}
	}
	slices.Sort(card)
	return card, grid
}

func (b *Town) continueBingo(id, body string) (spatialEffect, *actionFailure) {
	g := b.bingoNow()
	choices := b.bingoChoices(g, id)
	if body == "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.bingoTold(id, g, b.bingoCardLine(id, g))}
	}
	if b.isAuto(choices, body) || body == autoToken {
		return b.autoBingo(id, g)
	}
	choice, ok := matchEuchre(b.withAuto(choices), body)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-bingo-line", "Choose one of the numbered lines.")}
	}
	switch choice.Token {
	case "card":
		return b.bingoEffect(id, g, b.bingoCardLine(id, g)), nil
	case "wait":
		return b.bingoEffect(id, g, b.bingoTold(id, g, b.phrase("bingo-wait", "You wait for the next number."))), nil
	case "leave game":
		b.leaveBingo(g, id)
		return b.bingoEffect(id, g, b.phrase("bingo-leave", "You leave the bingo.")), nil
	case "line", "two", "house":
		line := b.claimBingo(g, id, choice.Token)
		return b.bingoEffect(id, g, b.bingoTold(id, g, line)), nil
	default:
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-bingo-line", "Choose one of the numbered lines.")}
	}
}

func (b *Town) autoBingo(id string, g *BingoNight) (spatialEffect, *actionFailure) {
	lead := b.autoLead(id)
	var log []string
	for n := 0; n < 100 && g.Phase != "over"; n++ {
		if kind := b.bingoReady(g, id); kind != "" && b.bingoNotices(id, g) {
			before := g.Phase
			line, two, house := g.Seats[g.seatOf(id)].Line, g.Seats[g.seatOf(id)].Two, g.Seats[g.seatOf(id)].House
			log = append(log, b.claimBingo(g, id, kind))
			seat := g.seatOf(id)
			if seat < 0 || g.Phase == before && g.Seats[seat].Line == line && g.Seats[seat].Two == two && g.Seats[seat].House == house {
				break
			}
			continue
		}
		if len(g.Bag) == 0 {
			b.endBingo(g)
			break
		}
		log = append(log, b.callBingo(g))
	}
	ending := ""
	if len(log) > 0 {
		ending = log[len(log)-1]
	}
	return b.bingoEffect(id, g, strings.Join(autoTold(lead, log, ending), "\n")), nil
}

func (b *Town) bingoChoices(g *BingoNight, id string) []euchreChoice {
	var choices []euchreChoice
	if kind := b.bingoReady(g, id); kind != "" && (id != b.playerID() || b.difficulty() == Easy) {
		if kind == "house" {
			choices = append(choices, euchreChoice{"house", "Claim a full house."})
		}
		if (kind == "house" || kind == "two") && !anyClaimed(g, "two") {
			choices = append(choices, euchreChoice{"two", "Claim two lines."})
		}
		if !anyClaimed(g, "line") {
			choices = append(choices, euchreChoice{"line", "Claim a line."})
		}
	} else {
		// Whether a claim would be right is for the player to see (bingoTold reminds them on easy).
		for _, c := range []euchreChoice{{"line", "Claim a line."}, {"two", "Claim two lines."}, {"house", "Claim a full house."}} {
			if !anyClaimed(g, c.Token) {
				choices = append(choices, c)
			}
		}
	}
	choices = append(choices, euchreChoice{"card", "Read your card."}, euchreChoice{"wait", "Wait for the next number."}, euchreChoice{"leave game", "Leave the bingo."})
	return choices
}

func (b *Town) bingoReady(g *BingoNight, id string) string {
	seat := g.seatOf(id)
	if seat < 0 {
		return ""
	}
	s := g.Seats[seat]
	lines := bingoLines(s, g.Called)
	if lines == 3 && !s.House && !anyClaimed(g, "house") {
		return "house"
	}
	if lines >= 2 && !s.Two && !anyClaimed(g, "two") {
		return "two"
	}
	if lines >= 1 && !s.Line && !anyClaimed(g, "line") {
		return "line"
	}
	return ""
}

func bingoLines(s BingoSeat, called []int) int {
	n := 0
	for r := 0; r < 3; r++ {
		need, got := 0, 0
		for c := 0; c < 9; c++ {
			if s.Grid[r][c] == 0 {
				continue
			}
			need++
			if slices.Contains(called, s.Grid[r][c]) {
				got++
			}
		}
		if need > 0 && got == need {
			n++
		}
	}
	return n
}

func bingoHouse(s BingoSeat, called []int) bool {
	for _, n := range s.Card {
		if !slices.Contains(called, n) {
			return false
		}
	}
	return len(s.Card) == bingoCard
}

func (b *Town) claimBingo(g *BingoNight, id, kind string) string {
	seat := g.seatOf(id)
	if seat < 0 {
		return b.phrase("fail-bingo-line", "You aren't in this game.")
	}
	s := &g.Seats[seat]
	ok := false
	switch kind {
	case "line":
		ok = bingoLines(*s, g.Called) >= 1 && !s.Line && !anyClaimed(g, "line")
	case "two":
		ok = bingoLines(*s, g.Called) >= 2 && !s.Two && !anyClaimed(g, "two")
	case "house":
		ok = bingoHouse(*s, g.Called) && !s.House && !anyClaimed(g, "house")
	}
	who, verb := "You", "claim"
	wrong := "call wrongly, and the hall laughs."
	if id != b.playerID() {
		who = capitalized(b.theName(id))
		verb = "claims"
		wrong = "calls wrongly, and the hall laughs."
	}
	if !ok {
		s.Missed = true
		if id == b.playerID() {
			return who + " " + b.phrase("bingo-wrong", wrong)
		}
		return who + " " + wrong
	}
	s.Missed = false
	switch kind {
	case "line":
		s.Line = true
		b.payBingo(g, id, g.Pot/6)
		return who + " " + verb + " a line."
	case "two":
		s.Two = true
		b.payBingo(g, id, g.Pot/3)
		return who + " " + verb + " two lines."
	default:
		s.House = true
		b.payBingo(g, id, g.Pot)
		g.Phase = "over"
		return who + " " + verb + " a full house."
	}
}

func anyClaimed(g *BingoNight, kind string) bool {
	for _, s := range g.Seats {
		switch kind {
		case "line":
			if s.Line {
				return true
			}
		case "two":
			if s.Two {
				return true
			}
		case "house":
			if s.House {
				return true
			}
		}
	}
	return false
}

func (b *Town) payBingo(g *BingoNight, id string, amount int) {
	if amount <= 0 {
		return
	}
	if amount > g.Pot {
		amount = g.Pot
	}
	g.Pot -= amount
	if seat := g.seatOf(id); seat >= 0 && seat < len(g.Funds) {
		g.Funds[seat] += amount
	}
}

func (b *Town) callBingo(g *BingoNight) string {
	if len(g.Bag) == 0 {
		b.endBingo(g)
		return "The bag is empty."
	}
	n := g.Bag[0]
	g.Bag = g.Bag[1:]
	g.Called = append(g.Called, n)
	g.Last = n
	call := bingoCalls[n-1]
	if g.Caller != "" && seededSample(b.Seed, "bingo/rhymes/"+g.Caller, 0)%2 == 1 {
		call = bingoCallsB[n-1]
	}
	line := fmt.Sprintf("%s calls %d, %s.", capitalized(b.theName(g.Caller)), n, strings.TrimSpace(call))
	for i := range g.Seats {
		id := g.Seats[i].ID
		if id == b.playerID() {
			continue
		}
		if kind := b.bingoReady(g, id); kind != "" {
			if b.bingoNotices(id, g) {
				line += " " + b.claimBingo(g, id, kind)
			} else if !g.Seats[i].Missed { // Laughed at once, not at every number.
				g.Seats[i].Missed = true
				line += " " + capitalized(b.theName(id)) + " misses it, and the hall laughs."
			}
		}
	}
	if len(g.Bag) == 0 && g.Phase != "over" {
		b.endBingo(g)
		line += " The bag is empty."
	}
	return line
}

func (b *Town) bingoNotices(id string, g *BingoNight) bool {
	target := b.rangeFor("bingo/notice/"+id, 10, 14) - b.tableSkill("bingo", id)
	return b.check("bingo/notice/"+id, uint64(g.Day)*100+uint64(len(g.Called)), target, b.eye(id), modifier(b.Entities[id].Perception), b.BodyModifier(id, b.now))
}

func (b *Town) endBingo(g *BingoNight) {
	if g.Pot > 0 && len(g.Seats) > 0 {
		share := g.Pot / len(g.Seats)
		left := g.Pot % len(g.Seats)
		for i, s := range g.Seats {
			pay := share
			if i < left {
				pay++
			}
			b.payBingo(g, s.ID, pay)
		}
	}
	g.Phase = "over"
}

func (b *Town) leaveBingo(g *BingoNight, id string) {
	seat := g.seatOf(id)
	if seat < 0 {
		return
	}
	if len(g.Seats) == 1 { // Nobody is left to play for it.
		b.payBingo(g, id, g.Pot)
		g.Phase = "over"
		return
	}
	g.Seats = slices.Delete(slices.Clone(g.Seats), seat, seat+1)
	if seat < len(g.Paid) {
		g.Paid = slices.Delete(slices.Clone(g.Paid), seat, seat+1)
	}
	if seat < len(g.Funds) {
		g.Funds = slices.Delete(slices.Clone(g.Funds), seat, seat+1)
	}
}

func (b *Town) bingoCardLine(id string, g *BingoNight) string {
	seat := g.seatOf(id)
	if seat < 0 {
		return b.phrase("fail-bingo-line", "You aren't in this game.")
	}
	s := g.Seats[seat]
	var rows []string
	for r := 0; r < 3; r++ {
		var cells []string
		for c := 0; c < 9; c++ {
			if s.Grid[r][c] == 0 {
				cells = append(cells, "·")
				continue
			}
			mark := strconv.Itoa(s.Grid[r][c])
			if slices.Contains(g.Called, s.Grid[r][c]) {
				mark = "[" + mark + "]"
			}
			cells = append(cells, mark)
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	return "Your card:\n" + strings.Join(rows, "\n")
}

func (b *Town) bingoTold(id string, g *BingoNight, line string) string {
	lines := []string{line}
	if g.Last > 0 {
		lines = append(lines, fmt.Sprintf("Last call: %d.", g.Last))
	}
	if id == b.playerID() && b.difficulty() == Easy {
		if kind := b.bingoReady(g, id); kind != "" {
			lines = append(lines, b.phrase("bingo-remind", "You can claim now."))
		}
	}
	if g.Phase != "over" && id == b.playerID() {
		lines = append(lines, "")
		for i, c := range b.withAuto(b.bingoChoices(g, id)) {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, c.Label))
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (b *Town) bingoEffect(id string, g *BingoNight, message string) spatialEffect {
	return spatialEffect{kind: "bingo_played", payload: EventPayload{Bingo: g, Body: message}, message: message, entityID: id, entity: b.Entities[id]}
}

// bingoHeard is the call, or a claim, as someone in the room hears it.
func (b *Town) bingoHeard(viewer string, e Event) string {
	g := e.Payload.Bingo
	if e.Kind != "bingo_played" || g == nil || e.ActorID == viewer || e.Payload.Body == "" {
		return ""
	}
	if g.seatOf(viewer) < 0 && !b.atBingoPlace(viewer) {
		return ""
	}
	line := tableHeardLine(e.Payload.Body)
	if viewer == b.playerID() && b.difficulty() == Easy && b.Bingo != nil && b.Bingo.seatOf(viewer) >= 0 {
		if b.bingoReady(b.Bingo, viewer) != "" && !strings.Contains(line, "You can claim now.") {
			remind := b.phrase("bingo-remind", "You can claim now.")
			if line == "" {
				return remind
			}
			line += " " + remind
		}
	}
	return line
}

func (b *Town) installBingo(g *BingoNight, tick int64) {
	if g == nil {
		return
	}
	saved := g.clone()
	for i, s := range saved.Seats {
		if i < len(saved.Funds) {
			e := b.Entities[s.ID]
			b.setPokerFunds(&e, saved.Funds[i])
			b.Entities[s.ID] = e
		}
	}
	if saved.Phase == "over" {
		if b.Bingo == nil || b.Bingo.Phase != "over" {
			for _, s := range saved.Seats {
				b.practiseTable("bingo", s.ID, tick)
			}
			b.BingoHeld++
		}
		saved.Funds = nil
		b.Bingo = saved
		return
	}
	b.Bingo = saved
}

func (b *Town) validBingo() error {
	g := b.Bingo
	if g == nil {
		return nil
	}
	if g.Phase != "play" && g.Phase != "over" {
		return fmt.Errorf("bingo phase is invalid")
	}
	for _, s := range g.Seats {
		if len(s.Card) != bingoCard {
			return fmt.Errorf("bingo card is incomplete")
		}
	}
	return nil
}

var bingoHabit = seededNumber{"bingo-habit", 18, 36}

func (b *Town) bingoRegular(id string) bool {
	if b.isChild(id) {
		return false
	}
	return seededSample(b.Seed, "bingo/habit/"+id, 0)%100 < uint64(b.numberOf(id, bingoHabit)+b.Entities[id].Outgoing)
}

// bingoTurn walks a regular to the evening and plays their card.
func (b *Town) bingoTurn(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.bingoEvening(tick) || b.bingoHeldToday() || !b.bingoRegular(id) && id != b.bingoCaller() || b.isChild(id) {
		if b.inBingo(id) && !b.bingoEvening(tick) {
			g := b.bingoNow()
			b.leaveBingo(g, id)
			return b.bingoEffect(id, g, "")
		}
		return planned
	}
	if b.Entities[id].WalkWith != nil {
		return planned // They have company already (walk_together.go).
	}
	if b.inBingo(id) {
		return spatialEffect{} // Stay with the card while the numbers are called.
	}
	if !b.footballFree(id, tick) {
		return planned
	}
	if !b.atBingoPlace(id) {
		at, place, ok := b.bingoPlace()
		if !ok {
			return planned
		}
		here := b.Entities[id].Placement.Cell
		if here.FloorID != b.StreetID && here.FloorID != place {
			effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionGoOut})
			if fail == nil {
				return effect
			}
		}
		if place != "street" && here.FloorID != place {
			effect, fail := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionGoInto, Args: ActionArgs{Target: place}})
			if fail == nil {
				return effect
			}
		}
		if step := b.stepToward(scope, id, at); step.kind != "" {
			return step
		}
		return planned
	}
	if id == b.bingoCaller() && !b.bingoRegular(id) {
		return spatialEffect{} // The caller stays to call, without a card.
	}
	if !b.canBingo(id) {
		return planned
	}
	g := b.openBingo()
	if g == nil || g.Phase == "over" {
		return planned
	}
	if !b.sitBingo(g, id) {
		return planned
	}
	return b.bingoEffect(id, g, capitalized(b.theName(id))+" sits down to bingo.")
}

// advanceBingo calls the next number once a minute while the evening is on.
func (b *Town) advanceBingo(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	t := clock.Tick()
	b.now = t
	if !b.bingoEvening(t) {
		if b.Bingo != nil && b.Bingo.Phase != "over" {
			g := b.bingoNow()
			b.endBingo(g)
			effect := b.bingoEffect(g.Caller, g, "The bingo evening ends.")
			event := primary.child(primary.Sequence+uint64(len(events))+1, g.Caller, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&event, effect, clock); err != nil {
				return nil, err
			}
			return append(events, event), nil
		}
		if b.Bingo != nil && b.Bingo.Phase == "over" {
			b.Bingo = nil
		}
		return events, nil
	}
	if b.Bingo == nil || b.Bingo.Phase == "over" || len(b.Bingo.Seats) == 0 {
		return events, nil
	}
	g := b.bingoNow()
	for _, s := range slices.Clone(g.Seats) {
		if !b.atBingoPlace(s.ID) {
			b.leaveBingo(g, s.ID)
		}
	}
	if g.Phase == "over" || len(g.Seats) == 0 {
		effect := b.bingoEffect(g.Caller, g, "")
		event := primary.child(primary.Sequence+uint64(len(events))+1, g.Caller, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&event, effect, clock); err != nil {
			return nil, err
		}
		return append(events, event), nil
	}
	// A missed claim: the player had one and did not take it before this call.
	missed := false
	if seat := g.seatOf(b.playerID()); seat >= 0 && g.Last > 0 && !g.Seats[seat].Missed && b.bingoReady(g, b.playerID()) != "" {
		g.Seats[seat].Missed, missed = true, true
	}
	line := b.callBingo(g)
	if missed {
		line += " You miss it, and the hall laughs."
	}
	if b.difficulty() == Easy && g.seatOf(b.playerID()) >= 0 {
		if kind := b.bingoReady(g, b.playerID()); kind != "" {
			line += " " + b.phrase("bingo-remind", "You can claim now.")
		}
	}
	effect := b.bingoEffect(g.Caller, g, line)
	event := primary.child(primary.Sequence+uint64(len(events))+1, g.Caller, "spatial", effect.kind, effect.payload)
	if err := b.applySpatial(&event, effect, clock); err != nil {
		return nil, err
	}
	return append(events, event), nil
}
