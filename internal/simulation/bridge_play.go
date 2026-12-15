// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
	"strings"
)

// Playing bridge at the table. The auction, the cards and the score are in
// bridge.go. A hand stays hidden until its owner plays it, except the dummy,
// whose cards are turned up after the opening lead.

const ActionBridge ActionKind = "bridge"

var bridgePhraseIDs = []string{
	"bridge-offer", "bridge-pass", "bridge-double", "bridge-redouble",
	"bridge-bid", "bridge-play", "bridge-nothing", "fail-bridge",
}

func (b *Town) planBridge(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if b.Euchre != nil {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-bridge-euchre", "A game of euchre is already going.")}
	}
	if b.Bridge != nil {
		return b.continueBridge(id, body)
	}
	if body != "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-euchre-choice", "Choose one of the numbered lines.")}
	}
	return b.offerBridge(id)
}

func (b *Town) bridgeOffered(id string) bool {
	if b.Euchre != nil {
		return false
	}
	if b.Bridge != nil {
		return b.Bridge.seatOf(id) >= 0
	}
	at, _, ok := b.cardTable(id)
	return ok && len(b.euchreCompany(id, at)) >= 3
}

func (b *Town) offerBridge(id string) (spatialEffect, *actionFailure) {
	at, place, ok := b.cardTable(id)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-bridge", "There is no table free for cards.")}
	}
	company := b.euchreCompany(id, at)
	for i := len(company) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, "bridge/ask/"+place, uint64(max(b.now, 1))*uint64(i+1)) % uint64(i+1))
		company[i], company[j] = company[j], company[i]
	}
	var yes, asked []string
	for _, other := range company {
		asked = append(asked, other)
		if b.acceptsEuchre(other) {
			yes = append(yes, other)
		}
		if len(yes) == 3 {
			break
		}
	}
	lines := []string{b.phrase("bridge-offer", "Shall we play a hand of bridge?")}
	for _, other := range asked {
		words := b.phrase("euchre-no", "Not just now.")
		if slicesContains(yes, other) {
			words = b.phrase("euchre-yes", "Yes, deal me in.")
		}
		lines = append(lines, capitalized(b.theName(other))+" says, “"+words+"”")
	}
	if len(yes) < 3 {
		return b.bridgeEffect(id, strings.Join(lines, "\n"), nil, "", "", ""), nil
	}
	g := &BridgeTable{Place: place, Cell: at, Declarer: -1, Dummy: -1}
	g.Seats[0] = id
	g.WasSeated[0] = b.Entities[id].Seated
	for i, other := range yes {
		g.Seats[i+1] = other
		g.WasSeated[i+1] = b.Entities[other].Seated
	}
	g.Dealer = int(seededSample(b.Seed, "bridge/dealer/"+place, uint64(max(b.now, 1))) % 4)
	g.deal(b.Seed)
	run := &bridgeRun{b: b, g: g, viewer: id, log: lines}
	run.playOut(id)
	return b.finishBridge(id, run), nil
}

func slicesContains(ids []string, id string) bool {
	for _, other := range ids {
		if other == id {
			return true
		}
	}
	return false
}

func (b *Town) continueBridge(id, body string) (spatialEffect, *actionFailure) {
	g := b.Bridge
	if g.seatOf(id) < 0 || (b.Entities[id].Placement.Cell != g.Cell && !inReach(b.Entities[id].Placement.Cell, g.Cell)) {
		left := g.clone()
		left.Phase = "left"
		return b.bridgeEffect(id, "You left the table. The game ends.", left, "", "", ""), nil
	}
	if g.chooser() != g.seatOf(id) {
		run := &bridgeRun{b: b, g: g.clone(), viewer: id}
		run.playOut(id)
		run.remark()
		return b.finishBridge(id, run), nil
	}
	choices := b.bridgeChoices(g, g.seatOf(id))
	if b.isAuto(choices, body) { // The character plays the hand out (autoplay.go).
		run := &bridgeRun{b: b, g: g.clone(), viewer: id}
		hand := run.g.HandNo
		for range 80 {
			if run.g.Phase == "over" || run.g.Phase == "left" || run.g.Phase == "deal" || run.g.HandNo != hand {
				break
			}
			token := b.bridgeNPC(run.g, run.g.Turn)
			if token == "" || !run.step(run.g.Turn, token) {
				break
			}
		}
		run.playOut(id)
		run.log = autoTold(b.autoLead(id), run.log, "")
		return b.finishBridge(id, run), nil
	}
	if body == "" || body == "bridge" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.bridgeText(id, g, nil, choices)}
	}
	choice, ok := matchEuchre(choices, body)
	if !ok {
		choice, ok = b.matchBridgeWords(choices, body)
	}
	if !ok {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.bridgeText(id, g, nil, choices)}
	}
	run := &bridgeRun{b: b, g: g.clone(), viewer: id}
	if strings.HasPrefix(choice.Token, "say:") {
		if choice.Token == "say:none" {
			return b.bridgeEffect(id, b.bridgeText(id, run.g, []string{"You say nothing."}, choices), run.g, "", "", ""), nil
		}
		to := g.Seats[(g.seatOf(id)+1)%4]
		return b.bridgeEffect(id, b.bridgeText(id, run.g, []string{"You say, “" + choice.Label + "”"}, choices), run.g, id, to, choice.Label), nil
	}
	if !run.step(g.Turn, choice.Token) {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.bridgeText(id, g, nil, choices)}
	}
	run.playOut(id)
	run.remark()
	return b.finishBridge(id, run), nil
}

func (b *Town) matchBridgeWords(choices []euchreChoice, body string) (euchreChoice, bool) {
	body = strings.TrimSpace(body)
	for _, strain := range []struct{ word, code string }{
		{"clubs", "C"}, {"club", "C"}, {"diamonds", "D"}, {"diamond", "D"},
		{"hearts", "H"}, {"heart", "H"}, {"spades", "S"}, {"spade", "S"},
		{"no trump", "N"}, {"notrump", "N"},
	} {
		if strings.Contains(body, strain.word) {
			for level := 1; level <= 7; level++ {
				if strings.Contains(body, strconv.Itoa(level)) {
					token := "bid:" + strconv.Itoa(level) + strain.code
					for _, choice := range choices {
						if choice.Token == token {
							return choice, true
						}
					}
				}
			}
		}
	}
	return euchreChoice{}, false
}

func (b *Town) finishBridge(id string, run *bridgeRun) spatialEffect {
	var choices []euchreChoice
	if run.g.Phase != "over" && run.g.Phase != "left" && run.g.seatOf(id) >= 0 && run.g.chooser() == run.g.seatOf(id) {
		choices = b.bridgeChoices(run.g, run.g.seatOf(id))
	}
	return b.bridgeEffect(id, b.bridgeText(id, run.g, run.log, choices), run.g, run.speaker, run.spokenTo, run.speech)
}

func (b *Town) bridgeEffect(id, message string, g *BridgeTable, speaker, to, words string) spatialEffect {
	kind := "card_played"
	payload := EventPayload{}
	if g != nil {
		payload.Bridge = g.clone()
		payload.Bridge.Speaker, payload.Bridge.SpokenTo = speaker, to
	}
	if speaker != "" && words != "" {
		kind = "actors_conversed"
		payload.Target = to
		payload.Dialogue = Exchange{Words: words, Statement: SpeechLine{Topic: "cards", Intent: euchreTalkIntent, Tone: "warm"}}
	}
	return spatialEffect{kind: kind, message: message, entityID: id, entity: b.Entities[id], payload: payload}
}

type bridgeRun struct {
	b                 *Town
	g                 *BridgeTable
	viewer            string
	log               []string
	speaker, spokenTo string
	speech            string
}

func (g *BridgeTable) chooser() int {
	if g.Phase == "play" && g.DummyShown && g.Turn == g.Dummy && g.Declarer >= 0 {
		return g.Declarer
	}
	return g.Turn
}

func (r *bridgeRun) step(seat int, token string) bool {
	award := ""
	if !r.g.applyBridge(seat, token) {
		return false
	}
	r.note(seat, token)
	if r.g.Award != "" {
		award = r.b.bridgeAward(r.viewer, r.g)
	}
	if r.g.Phase == "deal" {
		r.g.deal(r.b.Seed)
		if award == "" {
			r.log = append(r.log, "Passed out. The cards are dealt again.")
		}
	}
	if award != "" {
		r.log = append(r.log, award)
	}
	return true
}

func (r *bridgeRun) note(seat int, token string) {
	you := r.g.Seats[seat] == r.viewer
	name := capitalized(r.b.theName(r.g.Seats[seat]))
	var line string
	switch {
	case token == "pass":
		line = name + " passes."
		if you {
			line = "You pass."
		}
	case token == "double":
		line = name + " doubles."
		if you {
			line = "You double."
		}
	case token == "redouble":
		line = name + " redoubles."
		if you {
			line = "You redouble."
		}
	case strings.HasPrefix(token, "bid:"):
		level, strain, _ := parseBridgeBid(token[4:])
		word := strainWord(strain)
		if level > 1 && strain != "N" {
			word += "s"
		}
		line = name + " bids " + strconv.Itoa(level) + " " + word + "."
		if you {
			line = "You bid " + strconv.Itoa(level) + " " + word + "."
		}
	case strings.HasPrefix(token, "play:"):
		line = name + " plays the " + cardWord(token[5:]) + "."
		if you {
			line = "You play the " + cardWord(token[5:]) + "."
		}
	}
	if line != "" {
		r.log = append(r.log, line)
	}
}

func (r *bridgeRun) playOut(player string) {
	for range 28 {
		if r.g.Phase == "over" || r.g.Phase == "left" {
			return
		}
		if r.g.Phase == "deal" {
			r.g.deal(r.b.Seed)
			r.log = append(r.log, "Passed out. The cards are dealt again.")
			return
		}
		if r.g.seatOf(player) >= 0 && r.g.chooser() == r.g.seatOf(player) {
			return
		}
		token := r.b.bridgeNPC(r.g, r.g.Turn)
		if token == "" || !r.step(r.g.Turn, token) {
			return
		}
	}
}

func (r *bridgeRun) remark() {
	if r.speaker != "" || r.g.Phase != "play" || len(r.g.Played) < 4 {
		return
	}
	for _, seat := range []int{0, 1, 2, 3} {
		id := r.g.Seats[seat]
		if id == "" || id == r.viewer {
			continue
		}
		e := r.b.Entities[id]
		out := e.Outgoing
		if out == 0 {
			out = 5
		}
		if int(seededSample(r.b.Seed, "bridge/talk/"+id, uint64(max(r.b.now, 1))+uint64(len(r.g.Played)))%100) >= 12+3*out {
			continue
		}
		line := r.b.phrase("euchre-trick", "Nice trick.")
		r.log = append(r.log, capitalized(r.b.theName(id))+" says, “"+line+"”")
		r.speaker, r.speech = id, line
		r.spokenTo = r.viewer
		if r.spokenTo == "" || r.spokenTo == id {
			r.spokenTo = r.g.Seats[(seat+1)%4]
		}
		return
	}
}

func (b *Town) bridgeChoices(g *BridgeTable, actor int) []euchreChoice {
	var choices []euchreChoice
	seat := g.Turn
	switch g.Phase {
	case "bid":
		choices = append(choices, euchreChoice{"pass", b.phrase("bridge-pass", "I'll pass.")})
		if g.canDouble(seat) {
			choices = append(choices, euchreChoice{"double", b.phrase("bridge-double", "Double.")})
		}
		if g.canRedouble(seat) {
			choices = append(choices, euchreChoice{"redouble", b.phrase("bridge-redouble", "Redouble.")})
		}
		for level := 1; level <= 7; level++ {
			for _, strain := range []string{"C", "D", "H", "S", "N"} {
				if !g.higherBid(level, strain) {
					continue
				}
				word := strainWord(strain)
				if level > 1 && strain != "N" {
					word += "s"
				}
				label := b.fillPhrase("bridge-bid", strconv.Itoa(level)+" "+word+".", map[string]string{"bid": strconv.Itoa(level) + " " + word})
				choices = append(choices, euchreChoice{"bid:" + strconv.Itoa(level) + strain, label})
			}
		}
	case "play":
		for _, card := range bridgeOrder(bridgeLegal(g, seat), g.Strain) {
			label := b.fillPhrase("bridge-play", "Play the "+cardWord(card)+".", map[string]string{"card": cardWord(card)})
			choices = append(choices, euchreChoice{"play:" + card, label})
		}
	}
	if g.Phase == "play" && len(g.Trick) == 0 && g.chooser() != seat {
		choices = append(choices, euchreChoice{"say:lead", b.phrase("euchre-lead", "Your lead.")})
	}
	if len(g.Played) >= 4 {
		choices = append(choices, euchreChoice{"say:trick", b.phrase("euchre-trick", "Nice trick.")})
	}
	choices = append(choices, euchreChoice{"say:none", b.phrase("bridge-nothing", "Say nothing.")})
	_ = actor
	return choices
}

func bridgeOrder(hand []string, strain string) []string {
	out := append([]string(nil), hand...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && bridgeShowBefore(out[j], out[j-1], strain); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func bridgeShowBefore(a, c, strain string) bool {
	if strain != "" && strain != "N" {
		if cardSuit(a) == strain && cardSuit(c) != strain {
			return true
		}
		if cardSuit(a) != strain && cardSuit(c) == strain {
			return false
		}
	}
	if cardSuit(a) != cardSuit(c) {
		return cardSuit(a) < cardSuit(c)
	}
	return bridgeRank(a) > bridgeRank(c)
}

func (b *Town) bridgeText(id string, g *BridgeTable, log []string, choices []euchreChoice) string {
	var lines []string
	lines = append(lines, log...)
	if g.Phase == "over" {
		side := 0
		if g.Below[1] > g.Below[0] {
			side = 1
		}
		lines = append(lines, b.bridgeWin(id, g, side))
		lines = append(lines, "That's the game.")
		return strings.Join(lines, "\n")
	}
	seat := g.seatOf(id)
	partner := g.Seats[(seat+2)%4]
	left, right := g.Seats[(seat+1)%4], g.Seats[(seat+3)%4]
	lines = append(lines, "Bridge. You and "+b.theName(partner)+" against "+b.theName(left)+" and "+b.theName(right)+".")
	lines = append(lines, "Toward game, "+strconv.Itoa(g.Below[seat%2])+" to "+strconv.Itoa(g.Below[(seat+1)%2])+".")
	if g.Phase == "bid" {
		if g.Level == 0 {
			lines = append(lines, "No bid yet.")
		} else {
			lines = append(lines, "The bid is "+b.bidWords(g.Level, g.Strain, g.Doubled)+".")
		}
	} else if g.Phase == "play" {
		lines = append(lines, capitalized(b.theName(g.Seats[g.Declarer]))+" plays "+b.bidWords(g.Level, g.Strain, g.Doubled)+". Tricks "+strconv.Itoa(g.Tricks[seat%2])+" to "+strconv.Itoa(g.Tricks[(seat+1)%2])+".")
		if g.DummyShown && g.Dummy != seat {
			lines = append(lines, "Dummy, "+b.theName(g.Seats[g.Dummy])+": "+b.handWords(g.Hands[g.Dummy], g.Strain)+".")
		}
		if len(g.Trick) > 0 {
			var trick []string
			for _, play := range g.Trick {
				trick = append(trick, b.theName(g.Seats[play.Seat])+" played the "+cardWord(play.Card))
			}
			lines = append(lines, "On the table: "+strings.Join(trick, ". ")+".")
		}
	}
	if seat >= 0 && len(g.Hands[seat]) > 0 {
		lines = append(lines, "Your hand: "+b.handWords(g.Hands[seat], g.Strain)+".")
	}
	if g.chooser() == seat && g.Phase == "play" && g.Turn == g.Dummy && g.Dummy != seat {
		lines = append(lines, "You play from the dummy.")
	}
	lines = append(lines, "")
	choices = b.withAuto(choices) // autoplay.go
	for i, choice := range choices {
		lines = append(lines, strconv.Itoa(i+1)+". "+choice.Label)
	}
	return strings.Join(lines, "\n")
}

func (b *Town) bidWords(level int, strain string, doubled int) string {
	word := strainWord(strain)
	if level > 1 && strain != "N" {
		word += "s"
	}
	out := strconv.Itoa(level) + " " + word
	switch doubled {
	case 1:
		out += ", doubled"
	case 2:
		out += ", redoubled"
	}
	return out
}

func (b *Town) handWords(hand []string, strain string) string {
	var words []string
	for _, card := range bridgeOrder(hand, strain) {
		words = append(words, cardWord(card))
	}
	return strings.Join(words, ", ")
}

func (b *Town) bridgeWin(viewer string, g *BridgeTable, side int) string {
	seat := g.seatOf(viewer)
	if seat >= 0 && seat%2 == side {
		return "Your side wins the game, " + strconv.Itoa(g.Below[side]) + " to " + strconv.Itoa(g.Below[1-side]) + "."
	}
	names := b.theName(g.Seats[side]) + " and " + b.theName(g.Seats[side+2])
	return names + " win the game, " + strconv.Itoa(g.Below[side]) + " to " + strconv.Itoa(g.Below[1-side]) + "."
}

func (b *Town) bridgeAward(viewer string, g *BridgeTable) string {
	if g.Award == "" {
		return ""
	}
	seat := g.seatOf(viewer)
	ours := seat >= 0 && seat%2 == g.AwardSide
	switch g.Award {
	case "made":
		if ours {
			return "Your side makes the contract."
		}
		return "The other side makes the contract."
	case "down":
		if ours {
			return "Your side takes the penalty."
		}
		return "The other side goes down."
	}
	return ""
}

func (b *Town) bridgeNPC(g *BridgeTable, seat int) string {
	id := g.Seats[seat]
	if g.Phase == "play" {
		return "play:" + b.bridgeCardChoice(g, seat)
	}
	if g.Phase != "bid" {
		return "pass"
	}
	hand := g.Hands[seat]
	points := hcp(hand) + suitLength(hand)
	if b.bridgeMiss(id, len(g.Calls)+len(g.Played)) {
		return "pass"
	}
	if g.Level == 0 {
		if points >= b.bridgeOpenAt(id) {
			if bid := b.bridgeOpen(id, hand); bid != "" && g.higherBid(bidLevel(bid), bid[len(bid)-1:]) {
				return bid
			}
		}
		return "pass"
	}
	if g.canDouble(seat) && points >= b.bridgeDoubleAt(id) && suitLength(hand) < 2 {
		return "double"
	}
	partner := (seat + 2) % 4
	if g.lastBidder() == partner {
		if bid := b.bridgeRaise(id, g, hand, points); bid != "" {
			return bid
		}
	}
	if points >= b.bridgeOpenAt(id) {
		if bid := b.bridgeCompete(id, g, hand, points); bid != "" {
			return bid
		}
	}
	return "pass"
}

func bidLevel(token string) int {
	level, _, ok := parseBridgeBid(token[4:])
	if !ok {
		return 0
	}
	return level
}

func hcp(hand []string) int {
	n := 0
	for _, card := range hand {
		switch cardRank(card) {
		case "A":
			n += 4
		case "K":
			n += 3
		case "Q":
			n += 2
		case "J":
			n += 1
		}
	}
	return n
}

func suitCount(hand []string) map[string]int {
	n := map[string]int{}
	for _, card := range hand {
		n[cardSuit(card)]++
	}
	return n
}

func suitLength(hand []string) int {
	n := 0
	for _, count := range suitCount(hand) {
		if count > 4 {
			n += count - 4
		}
	}
	return n
}

func balanced(hand []string) bool {
	count := suitCount(hand)
	for _, suit := range []string{"C", "D", "H", "S"} {
		if count[suit] < 2 || count[suit] > 5 {
			return false
		}
	}
	return true
}

func longestSuit(hand []string) string {
	best, bestN := "C", 0
	for _, suit := range []string{"S", "H", "D", "C"} {
		n := suitCount(hand)[suit]
		if n > bestN {
			best, bestN = suit, n
		}
	}
	return best
}

func (b *Town) bridgeOpenAt(id string) int {
	n := 13
	switch {
	case b.careful(id):
		n = 14
	case b.easygoing(id):
		n = 11
	}
	switch {
	case b.curious(id):
		n--
	case b.setInWays(id):
		n++
	}
	if n < 8 {
		n = 8
	}
	return n
}

func (b *Town) bridgeDoubleAt(id string) int {
	switch {
	case b.careful(id):
		return 15
	case b.easygoing(id):
		return 11
	default:
		return 13
	}
}

func (b *Town) bridgeGameAt(id string) int {
	n := 16
	switch {
	case b.careful(id):
		n = 18
	case b.easygoing(id):
		n = 14
	}
	switch {
	case b.curious(id):
		n -= 2
	case b.setInWays(id):
		n += 2
	}
	if n < 12 {
		n = 12
	}
	return n
}

func (b *Town) bridgeMiss(id string, salt int) bool {
	e := b.Entities[id]
	edge := max(e.Intellect, e.CardsSkill, 1)
	miss := 36 - 3*edge
	if miss < 4 {
		miss = 4
	}
	return int(seededSample(b.Seed, "bridge/miss/"+id, uint64(max(b.now, 1))+uint64(salt))%100) < miss
}

func (b *Town) bridgeOpen(id string, hand []string) string {
	points := hcp(hand)
	low, high := 15, 17
	switch {
	case b.careful(id):
		low, high = 16, 17
	case b.easygoing(id):
		low, high = 14, 18
	}
	if b.curious(id) {
		high++
	}
	if b.setInWays(id) && low < high {
		low++
	}
	if balanced(hand) && points >= low && points <= high {
		return "bid:1N"
	}
	return "bid:1" + longestSuit(hand)
}

func (b *Town) bridgeRaise(id string, g *BridgeTable, hand []string, points int) string {
	if points < 6 {
		return ""
	}
	count := suitCount(hand)
	if g.Strain != "N" && count[g.Strain] >= 3 {
		level := g.Level + 1
		if points >= b.bridgeGameAt(id) && level < 4 {
			level = 4
		}
		if level > 5 && points < 20 {
			return ""
		}
		if g.higherBid(level, g.Strain) {
			return "bid:" + strconv.Itoa(level) + g.Strain
		}
	}
	return ""
}

func (b *Town) bridgeCompete(id string, g *BridgeTable, hand []string, points int) string {
	suit := longestSuit(hand)
	if suitCount(hand)[suit] < 5 && g.lastBidder()%2 != g.Turn%2 {
		return ""
	}
	if g.lastBidder()%2 == g.Turn%2 && points < b.bridgeGameAt(id) {
		return ""
	}
	for level := max(g.Level, 1); level <= 4; level++ {
		if g.higherBid(level, suit) {
			return "bid:" + strconv.Itoa(level) + suit
		}
	}
	_ = id
	return ""
}

func (b *Town) bridgeCardChoice(g *BridgeTable, seat int) string {
	legal := bridgeLegal(g, seat)
	if len(legal) == 0 {
		return ""
	}
	id := g.Seats[g.chooser()]
	e := b.Entities[id]
	edge := max(e.Intellect, e.CardsSkill, 1)
	if int(seededSample(b.Seed, "bridge/play/"+id, uint64(max(b.now, 1))+uint64(len(g.Played)))%100) < 30+6*edge {
		if card := bridgeSmart(g, legal); card != "" {
			return card
		}
	}
	if b.careful(id) {
		return bridgeLowest(legal)
	}
	return legal[int(seededSample(b.Seed, "bridge/card/"+id, uint64(max(b.now, 1))+uint64(len(g.Played)))%uint64(len(legal)))]
}

func bridgeLowest(hand []string) string {
	best := hand[0]
	for _, card := range hand[1:] {
		if bridgeRank(card) < bridgeRank(best) {
			best = card
		}
	}
	return best
}

func bridgeSmart(g *BridgeTable, legal []string) string {
	if len(g.Trick) == 0 {
		return bridgeHighest(legal)
	}
	win := ""
	for _, card := range legal {
		next := append(append([]EuchrePlay{}, g.Trick...), EuchrePlay{Card: card})
		if bridgeTrickWinner(next, g.Strain) == g.Turn && (win == "" || bridgeRank(card) < bridgeRank(win)) {
			win = card
		}
	}
	if win != "" {
		return win
	}
	return bridgeLowest(legal)
}

func bridgeHighest(hand []string) string {
	best := hand[0]
	for _, card := range hand[1:] {
		if bridgeRank(card) > bridgeRank(best) {
			best = card
		}
	}
	return best
}

func (b *Town) installBridge(g *BridgeTable, tick int64) {
	if g == nil {
		return
	}
	if tick == 0 {
		tick = b.now
	}
	saved := g.clone()
	saved.Speaker, saved.SpokenTo = "", ""
	saved.Took = -1
	saved.Award = ""
	if saved.Phase == "left" || saved.Phase == "over" {
		b.clearBridge(saved, saved.Practice, tick)
		return
	}
	for i, id := range saved.Seats {
		if id == "" {
			continue
		}
		e := b.Entities[id]
		b.toTable(&e, saved.Cell)
		if !saved.WasSeated[i] && e.Fatigue == 0 && e.Strides == 0 {
			e.Seated = true
		}
		if b.isTownsfolk(id) {
			e.PausedUntil = tick + 240
		}
		b.Entities[id] = e
	}
	b.Bridge = saved
}

func (b *Town) clearBridge(g *BridgeTable, practice bool, tick int64) {
	for i, id := range g.Seats {
		if id == "" {
			continue
		}
		e := b.Entities[id]
		if b.isTownsfolk(id) && e.PausedUntil > tick {
			e.PausedUntil = 0
		}
		if !g.WasSeated[i] {
			e.Seated = false
		}
		b.Entities[id] = e
		if practice {
			b.practiseCards(id, tick)
		}
	}
	b.Bridge = nil
}

func (b *Town) validBridge() error {
	g := b.Bridge
	if g == nil {
		return nil
	}
	switch g.Phase {
	case "bid", "play":
	default:
		return fmt.Errorf("invalid bridge")
	}
	if g.Dealer < 0 || g.Dealer > 3 || g.Turn < 0 || g.Turn > 3 || g.HandNo < 0 {
		return fmt.Errorf("invalid bridge turn")
	}
	if g.Doubled < 0 || g.Doubled > 2 || g.Level < 0 || g.Level > 7 || g.Declarer < -1 || g.Declarer > 3 || g.Dummy < -1 || g.Dummy > 3 {
		return fmt.Errorf("invalid bridge contract")
	}
	if g.Phase == "play" && (g.Declarer < 0 || g.Dummy < 0 || g.Dummy != (g.Declarer+2)%4 || g.Level < 1) {
		return fmt.Errorf("invalid bridge contract")
	}
	if g.Strain != "" && strainRank(g.Strain) < 0 {
		return fmt.Errorf("invalid bridge contract")
	}
	seen := map[string]bool{}
	for _, id := range g.Seats {
		if id == "" || b.Entities[id].Kind != Actor || seen[id] {
			return fmt.Errorf("invalid bridge seats")
		}
		seen[id] = true
	}
	known := map[string]bool{}
	n := 0
	check := func(card string) error {
		if card == "" || !bridgeCard(card) || known[card] {
			return fmt.Errorf("invalid bridge cards")
		}
		known[card] = true
		n++
		return nil
	}
	for _, hand := range g.Hands {
		for _, card := range hand {
			if err := check(card); err != nil {
				return err
			}
		}
	}
	for _, card := range g.Played {
		if err := check(card); err != nil {
			return err
		}
	}
	for _, play := range g.Trick {
		if !known[play.Card] {
			return fmt.Errorf("invalid bridge cards")
		}
	}
	if n != 52 {
		return fmt.Errorf("invalid bridge cards")
	}
	for _, side := range []int{0, 1} {
		if g.Below[side] < 0 || g.Below[side] > 2000 || g.Above[side] < 0 || g.Above[side] > 5000 || g.Tricks[side] < 0 || g.Tricks[side] > 13 {
			return fmt.Errorf("invalid bridge score")
		}
	}
	return nil
}
