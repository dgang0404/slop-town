// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Cards at a table (hobbies and play, step 5). The seats, the turns and the
// talk live here, so a later game such as bridge can add its own rules and
// use this table. Euchre's rules are in euchre.go. A hand stays hidden until
// its owner plays it or it is turned face up. Townsfolk sit down on their
// own in cards_gather.go, and a watcher never sees a hand.
//
// Cards are a separate skill from the five hobbies. Adding a hobby kind would
// change who is dealt which interests, and the evening practice file is left
// alone. The skill stays hidden. It starts at one when a game is finished,
// then grows the way every other skill does.

const (
	ActionCards      ActionKind = "cards"
	euchreTalkIntent            = "chat" // Friendly, so ordinary talk can warm a friendship.
	euchreHigh                  = 7
)

var euchrePhraseIDs = []string{
	"euchre-offer", "euchre-yes", "euchre-no", "euchre-lead", "euchre-trick",
	"euchre-out", "euchre-heavy", "euchre-lucky", "euchre-draw", "euchre-riffle",
	"euchre-pass", "euchre-order", "euchre-alone", "euchre-name", "euchre-nothing",
	"euchre-play", "euchre-discard", "fail-euchre",
	"euchre-sit", "euchre-fourth", "euchre-alone-out", "euchre-hand", "euchre-win", "euchre-says",
}

type euchreChoice struct{ Token, Label string }

func (b *Town) planCards(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if b.Bridge != nil {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-euchre-bridge", "A game of bridge is already going.")}
	}
	if b.Euchre != nil {
		return b.continueEuchre(id, body)
	}
	if body != "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-euchre-choice", "Choose one of the numbered lines.")}
	}
	return b.offerEuchre(id)
}

func (b *Town) cardTable(id string) (CellPosition, string, bool) {
	cell, place, ok := b.gameTable(id)
	if ok && b.boardInUse(cell) {
		return CellPosition{}, "", false
	}
	return cell, place, ok
}
func (b *Town) gameTable(id string) (CellPosition, string, bool) {
	here := b.Entities[id].Placement.Cell
	if table, ok := b.tableSpot(); ok && len(b.tableCircle()) > 0 && (here == table.Cell || inReach(here, table.Cell)) {
		return table.Cell, "second", true
	}
	var at CellPosition
	place := ""
	for _, eid := range b.tablesInTown() {
		e := b.Entities[eid]
		if e.Kind == Actor || !strings.Contains(strings.ToLower(e.Name), "table") {
			continue
		}
		if here != e.Placement.Cell && !inReach(here, e.Placement.Cell) {
			continue
		}
		if place == "" || eid < place {
			at, place = e.Placement.Cell, eid
		}
	}
	if place == "" {
		return CellPosition{}, "", false
	}
	return at, place, true
}

func (b *Town) euchreCompany(id string, at CellPosition) []string {
	var ids []string
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || !e.aware() || e.HeldUntil > 0 || b.onShift(other) {
			continue
		}
		if e.Placement.Cell == at || inReach(e.Placement.Cell, at) {
			ids = append(ids, other)
		}
	}
	slices.Sort(ids)
	return ids
}

func (b *Town) acceptsEuchre(id string) bool {
	e := b.Entities[id]
	warm, out := e.Warm, e.Outgoing
	if warm == 0 {
		warm = 5
	}
	if out == 0 {
		out = 5
	}
	chance := 15 + 5*warm + 3*out
	if e.Irritated > 0 {
		chance /= 2
	}
	chance /= 1 + e.Loss.level(closedOff)
	return b.chance("euchre/join/"+id, uint64(max(b.now, 1)), uint64(100), int64(chance))
}

func (b *Town) offerEuchre(id string) (spatialEffect, *actionFailure) {
	at, place, ok := b.cardTable(id)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-euchre", "There is no table free for cards.")}
	}
	company := b.euchreCompany(id, at)
	for i := len(company) - 1; i > 0; i-- {
		j := int(seededSample(b.Seed, "euchre/ask/"+place, uint64(max(b.now, 1))*uint64(i+1)) % uint64(i+1))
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
	var lines []string
	lines = append(lines, b.phrase("euchre-offer", "Shall we play a hand of euchre?"))
	for _, other := range asked {
		words := b.phrase("euchre-no", "Not just now.")
		if slices.Contains(yes, other) {
			words = b.phrase("euchre-yes", "Yes, deal me in.")
		}
		lines = append(lines, capitalized(b.theName(other))+" says, “"+words+"”")
	}
	if len(yes) < 3 {
		return b.cardEffect(id, strings.Join(lines, "\n"), nil, "", "", ""), nil
	}
	g := &EuchreTable{Place: place, Cell: at, Maker: -1}
	g.Seats[0] = id
	g.WasSeated[0] = b.Entities[id].Seated
	for i, other := range yes {
		g.Seats[i+1] = other
		g.WasSeated[i+1] = b.Entities[other].Seated
	}
	g.Dealer = int(seededSample(b.Seed, "euchre/dealer/"+place, uint64(max(b.now, 1))) % 4)
	g.deal(b.Seed)
	run := &euchreRun{b: b, g: g, viewer: id, log: lines}
	run.dealt()
	run.playOut(id)
	return b.finishRun(id, run), nil
}

func (b *Town) continueEuchre(id, body string) (spatialEffect, *actionFailure) {
	g := b.Euchre
	if g.Phase == "ask" {
		return b.answerFourth(id, body)
	}
	if g.seatOf(id) < 0 || (b.Entities[id].Placement.Cell != g.Cell && !inReach(b.Entities[id].Placement.Cell, g.Cell)) {
		left := g.clone()
		left.Phase = "left"
		return b.cardEffect(id, "You left the table. The game ends.", left, "", "", ""), nil
	}
	seat := g.seatOf(id)
	if g.Seats[g.Turn] != id || g.sittingOut(seat) {
		run := &euchreRun{b: b, g: g.clone(), viewer: id}
		run.playOut(id)
		run.remark()
		return b.finishRun(id, run), nil
	}
	choices := b.euchreChoices(g, seat)
	if b.isAuto(choices, body) { // The character plays the hand out (autoplay.go).
		run := &euchreRun{b: b, g: g.clone(), viewer: id}
		hand := run.g.HandNo
		for range 60 {
			if run.g.Phase == "over" || run.g.Phase == "left" || run.g.HandNo != hand {
				break
			}
			token := b.npcToken(run.g, run.g.Turn)
			if token == "" || !run.step(run.g.Turn, token) {
				break
			}
		}
		run.playOut(id)
		run.log = autoTold(b.autoLead(id), run.log, "")
		return b.finishRun(id, run), nil
	}
	if body == "" || body == "euchre" || body == "cards" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.euchreText(id, g, nil, choices)}
	}
	choice, ok := matchEuchre(choices, body)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.euchreText(id, g, nil, choices)}
	}
	run := &euchreRun{b: b, g: g.clone(), viewer: id}
	if strings.HasPrefix(choice.Token, "say:") {
		if choice.Token == "say:none" {
			return b.cardEffect(id, b.euchreText(id, run.g, []string{"You say nothing."}, choices), run.g, "", "", ""), nil
		}
		run.speech, run.speaker, run.spokenTo = choice.Label, id, g.Seats[g.nextActive(seat)]
		if run.spokenTo == id {
			run.spokenTo = g.Seats[(seat+1)%4]
		}
		// A riffle is how the deal looks, not a line of talk.
		if choice.Token == "say:riffle" {
			return b.cardEffect(id, b.euchreText(id, run.g, []string{choice.Label}, choices), run.g, "", "", ""), nil
		}
		lines := []string{"You say, “" + choice.Label + "”"}
		return b.cardEffect(id, b.euchreText(id, run.g, lines, choices), run.g, id, run.spokenTo, choice.Label), nil
	}
	if !run.step(seat, choice.Token) {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.euchreText(id, g, nil, choices)}
	}
	run.playOut(id)
	run.remark()
	text := b.euchreText(id, run.g, run.log, nil)
	if run.g.Phase != "over" && run.g.Phase != "left" && run.g.seatOf(id) >= 0 && (run.g.Seats[run.g.Turn] == id || run.g.Phase == "over") {
		text = b.euchreText(id, run.g, run.log, b.euchreChoices(run.g, run.g.seatOf(id)))
	}
	return b.cardEffect(id, text, run.g, run.speaker, run.spokenTo, run.speech), nil
}

func (b *Town) finishRun(id string, run *euchreRun) spatialEffect {
	choices := []euchreChoice{}
	if run.g.Phase != "over" && run.g.seatOf(id) >= 0 && run.g.Seats[run.g.Turn] == id {
		choices = b.euchreChoices(run.g, run.g.seatOf(id))
	}
	return b.cardEffect(id, b.euchreText(id, run.g, run.log, choices), run.g, run.speaker, run.spokenTo, run.speech)
}

func (b *Town) cardEffect(id, message string, g *EuchreTable, speaker, to, words string) spatialEffect {
	kind := "card_played"
	payload := EventPayload{}
	if g != nil {
		payload.Euchre = g.clone()
		payload.Euchre.Speaker, payload.Euchre.SpokenTo = speaker, to
	}
	if speaker != "" && words != "" {
		kind = "actors_conversed"
		payload.Target = to
		payload.Dialogue = Exchange{Words: words, Statement: SpeechLine{Topic: "cards", Intent: euchreTalkIntent, Tone: "warm"}}
	}
	return spatialEffect{kind: kind, message: message, entityID: id, entity: b.Entities[id], payload: payload}
}

type euchreRun struct {
	b                 *Town
	g                 *EuchreTable
	viewer            string
	log               []string
	speaker, spokenTo string
	speech            string
}

func (g *EuchreTable) seatOf(id string) int {
	for i, seat := range g.Seats {
		if seat == id {
			return i
		}
	}
	return -1
}

func (r *euchreRun) step(seat int, token string) bool {
	kitty := r.g.Kitty
	dealer := r.g.Seats[r.g.Dealer]
	if !r.g.applyEuchre(seat, token) {
		return false
	}
	r.note(seat, token)
	if (token == "order" || token == "alone") && kitty != "" {
		r.log = append(r.log, r.pickedUp(dealer, kitty))
	}
	if line := r.b.awardLine(r.viewer, r.g); line != "" {
		r.log = append(r.log, line)
	}
	if r.g.Phase == "deal" {
		if r.g.OneHand {
			r.g.Phase = "over"
			r.g.Practice = true
		} else {
			r.g.deal(r.b.Seed)
			r.dealt()
		}
	}
	return true
}

func (r *euchreRun) pickedUp(dealer, card string) string {
	if dealer == r.viewer {
		return "You pick up the " + cardWord(card) + "."
	}
	return capitalized(r.b.theName(dealer)) + " picks up the " + cardWord(card) + "."
}

func (r *euchreRun) playOut(player string) {
	for range 24 {
		if r.g.Phase == "over" || r.g.Phase == "left" {
			return
		}
		seat := r.g.seatOf(player)
		if seat >= 0 && r.g.Seats[r.g.Turn] == player && !r.g.sittingOut(seat) {
			return
		}
		token := r.b.npcToken(r.g, r.g.Turn)
		if token == "" || !r.step(r.g.Turn, token) {
			return
		}
	}
}

func (r *euchreRun) dealt() {
	dealer := r.g.Seats[r.g.Dealer]
	if r.b.Entities[dealer].Coordination >= euchreHigh {
		line := r.b.fillPhrase("euchre-riffle", capitalized(r.b.theName(dealer))+" deals with a quick riffle.", map[string]string{"name": capitalized(r.b.theName(dealer))})
		r.log = append(r.log, line)
		if r.speaker == "" && dealer != r.viewer {
			r.speaker, r.spokenTo, r.speech = dealer, r.g.Seats[r.g.nextActive(r.g.Dealer)], line
		}
	}
	if r.g.Kitty != "" {
		r.log = append(r.log, "The "+cardWord(r.g.Kitty)+" is turned up.")
	}
}

func (r *euchreRun) note(seat int, token string) {
	id := r.g.Seats[seat]
	you := id == r.viewer
	name := capitalized(r.b.theName(id))
	switch {
	case token == "pass":
		if you {
			r.log = append(r.log, "You pass.")
		} else {
			r.log = append(r.log, name+" passes.")
		}
	case token == "order":
		if you {
			r.log = append(r.log, "You tell the dealer to pick it up.")
		} else {
			r.log = append(r.log, name+" tells the dealer to pick it up.")
		}
	case token == "alone" || strings.HasPrefix(token, "namealone:"):
		if you {
			r.log = append(r.log, "You go alone.")
		} else {
			r.log = append(r.log, name+" goes alone.")
		}
	case strings.HasPrefix(token, "name:"):
		suit := suitWord(token[5:])
		if you {
			r.log = append(r.log, "You name "+suit+".")
		} else {
			r.log = append(r.log, name+" names "+suit+".")
		}
	case strings.HasPrefix(token, "discard:"):
		if you {
			r.log = append(r.log, "You discard the "+cardWord(token[8:])+".")
		} else {
			r.log = append(r.log, name+" discards.")
		}
	case strings.HasPrefix(token, "play:"):
		card := cardWord(token[5:])
		if you {
			r.log = append(r.log, "You play the "+card+".")
		} else {
			r.log = append(r.log, name+" plays the "+card+".")
		}
		if r.g.Took >= 0 {
			winner := r.g.Seats[r.g.Took]
			if winner == r.viewer {
				r.log = append(r.log, "You take the trick.")
			} else {
				r.log = append(r.log, capitalized(r.b.theName(winner))+" takes the trick.")
			}
		}
	}
}

func (r *euchreRun) remark() {
	if r.speaker != "" || r.g.Phase == "over" {
		return
	}
	for _, seat := range []int{0, 1, 2, 3} {
		id := r.g.Seats[seat]
		if id == r.viewer {
			continue
		}
		talk := r.b.euchreTalk(r.g, seat)
		var usable []euchreChoice
		for _, choice := range talk {
			if choice.Token != "say:none" {
				usable = append(usable, choice)
			}
		}
		if len(usable) == 0 {
			continue
		}
		e := r.b.Entities[id]
		out := e.Outgoing
		if out == 0 {
			out = 5
		}
		if !r.b.chance("euchre/talk/"+id, uint64(max(r.b.now, 1))+uint64(len(r.g.Played)), uint64(100), int64(12+3*out)) {
			continue
		}
		pick := usable[int(seededSample(r.b.Seed, "euchre/line/"+id, uint64(max(r.b.now, 1)))%uint64(len(usable)))]
		r.log = append(r.log, capitalized(r.b.theName(id))+" says, “"+pick.Label+"”")
		r.speaker, r.speech = id, pick.Label
		r.spokenTo = r.viewer
		return
	}
}

func (b *Town) euchreChoices(g *EuchreTable, seat int) []euchreChoice {
	var choices []euchreChoice
	switch g.Phase {
	case "order":
		choices = append(choices,
			euchreChoice{"pass", b.phrase("euchre-pass", "I'll pass.")},
			euchreChoice{"order", b.phrase("euchre-order", "Pick it up.")},
			euchreChoice{"alone", b.phrase("euchre-alone", "I'll go alone.")})
	case "name":
		if !g.stuck() {
			choices = append(choices, euchreChoice{"pass", b.phrase("euchre-pass", "I'll pass.")})
		}
		turned := ""
		if g.shownKitty() != "" {
			turned = cardSuit(g.shownKitty())
		}
		for _, suit := range []string{"C", "D", "H", "S"} {
			if suit == turned {
				continue
			}
			choices = append(choices, euchreChoice{"name:" + suit, b.fillPhrase("euchre-name", "Make it "+suitWord(suit)+".", map[string]string{"suit": suitWord(suit)})})
		}
	case "discard":
		for _, card := range orderedCards(g.Hands[seat], g.Trump) {
			choices = append(choices, euchreChoice{"discard:" + card, b.fillPhrase("euchre-discard", "Discard the "+cardWord(card)+".", map[string]string{"card": cardWord(card)})})
		}
	case "play":
		for _, card := range orderedCards(legalPlays(g, seat), g.Trump) {
			choices = append(choices, euchreChoice{"play:" + card, b.fillPhrase("euchre-play", "Play the "+cardWord(card)+".", map[string]string{"card": cardWord(card)})})
		}
	}
	choices = append(choices, b.euchreTalk(g, seat)...)
	return choices
}

func (b *Town) euchreTalk(g *EuchreTable, seat int) []euchreChoice {
	id := g.Seats[seat]
	e := b.Entities[id]
	var talk []euchreChoice
	// "Your lead" is for someone else. The person about to lead does not say it.
	if g.Phase == "play" && len(g.Trick) == 0 && g.Turn != seat {
		talk = append(talk, euchreChoice{"say:lead", b.phrase("euchre-lead", "Your lead.")})
	}
	if len(g.Laid) >= 4 {
		talk = append(talk, euchreChoice{"say:trick", b.phrase("euchre-trick", "Nice trick.")})
	}
	if e.Intellect >= euchreHigh {
		for other := 0; other < 4; other++ {
			if other == seat || g.Voids[other] == "" {
				continue
			}
			suit := g.Voids[other][:1]
			name := capitalized(b.theName(g.Seats[other]))
			label := b.fillPhrase("euchre-out", name+" is out of "+suitWord(suit)+".", map[string]string{"name": name, "suit": suitWord(suit)})
			talk = append(talk, euchreChoice{"say:out", label})
			break
		}
		if g.Trump != "" && trumpHeavy(g, seat) {
			word := capitalized(suitWord(g.Trump))
			label := b.fillPhrase("euchre-heavy", word+" look heavy over there.", map[string]string{"suit": word})
			talk = append(talk, euchreChoice{"say:heavy", label})
		}
	}
	if e.Charm >= euchreHigh && g.Tricks[seat%2] > 0 {
		talk = append(talk, euchreChoice{"say:lucky", b.phrase("euchre-lucky", "Lucky again.")})
		for other := 0; other < 4; other++ {
			out := b.Entities[g.Seats[other]].Outgoing
			if other != seat && out > 0 && out <= introvertedLevel {
				label := b.fillPhrase("euchre-draw", "Come on, "+b.theName(g.Seats[other])+", your turn.", map[string]string{"name": b.theName(g.Seats[other])})
				talk = append(talk, euchreChoice{"say:draw", label})
				break
			}
		}
	}
	if e.Coordination >= euchreHigh && g.Phase == "order" && g.Passes == 0 && len(g.Played) == 0 {
		label := b.fillPhrase("euchre-riffle", capitalized(b.theName(g.Seats[g.Dealer]))+" deals with a quick riffle.", map[string]string{"name": capitalized(b.theName(g.Seats[g.Dealer]))})
		talk = append(talk, euchreChoice{"say:riffle", label})
	}
	talk = append(talk, euchreChoice{"say:none", b.phrase("euchre-nothing", "Say nothing.")})
	return talk
}

func trumpHeavy(g *EuchreTable, seat int) bool {
	n := 0
	for _, play := range g.Laid {
		if play.Seat%2 != seat%2 && follows(play.Card, g.Trump) == g.Trump {
			n++
		}
	}
	return n >= 2
}

func matchEuchre(choices []euchreChoice, body string) (euchreChoice, bool) {
	if n, err := strconv.Atoi(body); err == nil && n >= 1 && n <= len(choices) {
		return choices[n-1], true
	}
	for _, choice := range choices {
		if strings.EqualFold(body, choice.Token) || body == strings.ToLower(choice.Label) {
			return choice, true
		}
	}
	return euchreChoice{}, false
}

func sortedCards(hand []string) []string {
	out := append([]string(nil), hand...)
	slices.Sort(out)
	return out
}

// orderedCards shows trump first, high cards first, then the other suits.
func orderedCards(hand []string, trump string) []string {
	out := append([]string(nil), hand...)
	slices.SortStableFunc(out, func(a, b string) int {
		return cardSortKey(a, trump) - cardSortKey(b, trump)
	})
	return out
}

func cardSortKey(card, trump string) int {
	suit := follows(card, trump)
	group := strings.Index("CDHS", suit)
	if group < 0 {
		group = 4
	}
	if trump != "" && suit == trump {
		group = -1
	}
	return group*100 - rankStrength(card, trump)
}

func (b *Town) euchreText(viewer string, g *EuchreTable, log []string, choices []euchreChoice) string {
	var lines []string
	lines = append(lines, log...)
	if g.Phase == "over" {
		lines = append(lines, b.euchreScore(viewer, g), "That's the game.")
		return strings.TrimSpace(strings.Join(lines, "\n"))
	}
	lines = append(lines, b.euchreScore(viewer, g))
	if g.Trump != "" {
		lines = append(lines, capitalized(suitWord(g.Trump))+" are trump.")
	}
	if g.Alone && g.Phase == "play" {
		out := (g.Maker + 2) % 4
		if g.Seats[out] == viewer {
			lines = append(lines, "You sit this hand out.")
		} else {
			lines = append(lines, capitalized(b.theName(g.Seats[out]))+" sits this hand out.")
		}
	}
	if len(g.Trick) > 0 {
		var trick []string
		for _, play := range g.Trick {
			who := capitalized(b.theName(g.Seats[play.Seat]))
			if g.Seats[play.Seat] == viewer {
				who = "You"
			}
			trick = append(trick, who+" played the "+cardWord(play.Card))
		}
		lines = append(lines, "On the table: "+strings.Join(trick, ". ")+".")
	}
	seat := g.seatOf(viewer)
	if seat >= 0 && !g.sittingOut(seat) {
		var hand []string
		for _, card := range orderedCards(g.Hands[seat], g.Trump) {
			hand = append(hand, cardWord(card))
		}
		lines = append(lines, "Your hand: "+strings.Join(hand, ", ")+".")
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

func (b *Town) awardLine(viewer string, g *EuchreTable) string {
	if g.Award == "" {
		return ""
	}
	seat := g.seatOf(viewer)
	ours := seat >= 0 && seat%2 == g.AwardSide
	switch g.Award {
	case "alone":
		if ours {
			return "Your side takes all five alone, for four points."
		}
		return "The other side takes all five alone, for four points."
	case "march":
		if ours {
			return "Your side takes all five, for two points."
		}
		return "The other side takes all five, for two points."
	case "made":
		if ours {
			return "Your side makes it, for one point."
		}
		return "The other side makes it, for one point."
	case "euchre":
		if ours {
			return "Your side euchres them, for two points."
		}
		return "The other side euchres you, for two points."
	}
	return ""
}

func (b *Town) euchreScore(viewer string, g *EuchreTable) string {
	seat := g.seatOf(viewer)
	if seat < 0 {
		seat = 0
	}
	partner := g.Seats[(seat+2)%4]
	left := g.Seats[(seat+1)%4]
	right := g.Seats[(seat+3)%4]
	return "Euchre. You and " + b.theName(partner) + " against " + b.theName(left) + " and " + b.theName(right) + ". " + strconv.Itoa(g.Score[seat%2]) + " to " + strconv.Itoa(g.Score[(seat+1)%2]) + "."
}

func (b *Town) cardEdge(id string) int {
	e := b.Entities[id]
	edge := e.Intellect
	if e.CardsSkill > edge {
		edge = e.CardsSkill
	}
	if edge < 1 {
		return 1
	}
	return max(1, edge+b.BodyModifier(id, b.now))
}

func (b *Town) wantsOrder(id string, hand []string, kitty string) bool {
	n := countTrump(hand, cardSuit(kitty))
	e := b.Entities[id]
	need := 3
	if e.Careful >= euchreHigh {
		need = 4
	} else if e.Careful > 0 && e.Careful <= 3 {
		need = 2
	}
	if e.Intellect >= euchreHigh && cardRank(kitty) == "9" && n <= need {
		return false
	}
	return n >= need
}

func (b *Town) wantsAlone(id string, hand []string, trump string) bool {
	if trump == "" {
		return false
	}
	n := countTrump(hand, trump)
	right := slices.Contains(hand, "J"+trump)
	left := slices.Contains(hand, "J"+sameColour(trump))
	if !(n >= 4 || (right && left) || (right && n >= 3)) {
		return false
	}
	e := b.Entities[id]
	chance := 8 + 4*max(e.Curious, 1) + max(e.Intellect, 1)
	if e.Careful >= euchreHigh {
		chance /= 2
	}
	return b.chance("euchre/alone/"+id, uint64(max(b.now, 1)), uint64(100), int64(chance))
}

func (b *Town) chooseCard(g *EuchreTable, seat int) string {
	legal := legalPlays(g, seat)
	smart := smartLead(g, legal)
	if len(g.Trick) > 0 {
		if partnerWinning(g, seat) {
			smart = lowestCard(legal, g.Trump)
		} else if beat := lowestWinner(g, legal); beat != "" {
			smart = beat
		} else {
			smart = lowestCard(legal, g.Trump)
		}
	}
	id := g.Seats[seat]
	roll := int(seededSample(b.Seed, "euchre/play/"+id, uint64(max(b.now, 1))+uint64(g.HandNo)*20+uint64(len(g.Played))) % 100)
	if roll < 30+6*b.cardEdge(id) {
		return smart
	}
	if b.Entities[id].Careful >= euchreHigh {
		return lowestCard(legal, g.Trump)
	}
	n := int(seededSample(b.Seed, "euchre/any/"+id, uint64(max(b.now, 1))+uint64(len(g.Played))) % uint64(len(legal)))
	return legal[n]
}

func smartLead(g *EuchreTable, legal []string) string {
	var off []string
	for _, card := range legal {
		if g.Trump == "" || follows(card, g.Trump) != g.Trump {
			off = append(off, card)
		}
	}
	if len(off) == 0 {
		return lowestCard(legal, g.Trump)
	}
	for _, card := range off {
		if cardRank(card) == "A" {
			return card
		}
	}
	return lowestCard(off, g.Trump)
}

func lowestCard(cards []string, trump string) string {
	best := cards[0]
	for _, card := range cards[1:] {
		if rankStrength(card, trump) < rankStrength(best, trump) {
			best = card
		}
	}
	return best
}

func lowestWinner(g *EuchreTable, legal []string) string {
	win := g.Trick[0].Card
	lead := trickLead(g)
	for _, play := range g.Trick[1:] {
		if cardBeats(play.Card, win, g.Trump, lead) {
			win = play.Card
		}
	}
	var beats []string
	for _, card := range legal {
		if cardBeats(card, win, g.Trump, lead) {
			beats = append(beats, card)
		}
	}
	if len(beats) == 0 {
		return ""
	}
	return lowestCard(beats, g.Trump)
}

func partnerWinning(g *EuchreTable, seat int) bool {
	if len(g.Trick) == 0 {
		return false
	}
	winner := trickWinner(g)
	if g.Alone && seat == g.Maker {
		return false
	}
	return winner != seat && winner%2 == seat%2
}

func (b *Town) npcToken(g *EuchreTable, seat int) string {
	id := g.Seats[seat]
	switch g.Phase {
	case "discard":
		return "discard:" + b.discardCard(g, seat)
	case "play":
		return "play:" + b.chooseCard(g, seat)
	case "order":
		if b.wantsOrder(id, g.Hands[seat], g.Kitty) {
			hand := append(append([]string{}, g.Hands[seat]...), g.Kitty)
			if b.wantsAlone(id, hand, cardSuit(g.Kitty)) {
				return "alone"
			}
			return "order"
		}
		return "pass"
	case "name":
		suit := b.bestSuit(g, seat)
		if suit == "" {
			if !g.stuck() {
				return "pass"
			}
			suit = b.fallbackSuit(g, seat)
		}
		if b.wantsAlone(id, g.Hands[seat], suit) {
			return "namealone:" + suit
		}
		return "name:" + suit
	default:
		return ""
	}
}

func (b *Town) bestSuit(g *EuchreTable, seat int) string {
	turned := ""
	if g.shownKitty() != "" {
		turned = cardSuit(g.shownKitty())
	}
	id := g.Seats[seat]
	need := 3
	if b.Entities[id].Careful >= euchreHigh {
		need = 4
	} else if b.Entities[id].Careful > 0 && b.Entities[id].Careful <= 3 {
		need = 2
	}
	best, n := "", 0
	for _, suit := range []string{"C", "D", "H", "S"} {
		if suit == turned {
			continue
		}
		count := 0
		for _, card := range g.Hands[seat] {
			if cardSuit(card) == suit {
				count++
			}
		}
		if count >= need && count > n {
			best, n = suit, count
		}
	}
	return best
}

func (b *Town) fallbackSuit(g *EuchreTable, seat int) string {
	turned := ""
	if g.shownKitty() != "" {
		turned = cardSuit(g.shownKitty())
	}
	best, n := "C", -1
	if best == turned {
		best = "D"
	}
	for _, suit := range []string{"C", "D", "H", "S"} {
		if suit == turned {
			continue
		}
		count := 0
		for _, card := range g.Hands[seat] {
			if cardSuit(card) == suit {
				count++
			}
		}
		if count > n {
			best, n = suit, count
		}
	}
	return best
}

func (b *Town) discardCard(g *EuchreTable, seat int) string {
	var off []string
	for _, card := range g.Hands[seat] {
		if follows(card, g.Trump) != g.Trump {
			off = append(off, card)
		}
	}
	if len(off) > 0 {
		return lowestCard(off, g.Trump)
	}
	return lowestCard(g.Hands[seat], g.Trump)
}

func (b *Town) cardsOffered(id string) bool {
	if b.Bridge != nil {
		return false
	}
	if b.Euchre != nil {
		if b.Euchre.Phase == "ask" {
			return b.Euchre.Asked == id
		}
		return b.Euchre.seatOf(id) >= 0
	}
	_, _, ok := b.cardTable(id)
	if !ok {
		return false
	}
	at, _, _ := b.cardTable(id)
	return len(b.euchreCompany(id, at)) >= 3
}

// DeveloperEuchre lists every hand. It is for developer tools, not the player's view.
func (b *Town) DeveloperEuchre() string {
	g := b.Euchre
	if g == nil {
		return ""
	}
	var lines []string
	lines = append(lines, "Euchre hands:")
	for seat, id := range g.Seats {
		var hand []string
		for _, card := range sortedCards(g.Hands[seat]) {
			hand = append(hand, cardWord(card))
		}
		lines = append(lines, b.theName(id)+": "+strings.Join(hand, ", "))
	}
	return strings.Join(lines, "\n")
}

func (b *Town) installEuchre(g *EuchreTable, tick int64) {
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
		b.clearEuchre(saved, saved.Practice, tick)
		return
	}
	b.pullUpTo(saved, tick)
	b.Euchre = saved
}

func (b *Town) pullUpTo(g *EuchreTable, tick int64) {
	for i, id := range g.Seats {
		if id == "" {
			continue
		}
		e := b.Entities[id]
		b.toTable(&e, g.Cell)
		if !g.WasSeated[i] && e.Fatigue == 0 && e.Strides == 0 {
			e.Seated = true
		}
		// A game the townsfolk started is stepped on their own turn, so a
		// pause would skip the only hook that plays the cards.
		if b.isTownsfolk(id) && !g.TownGame {
			e.PausedUntil = tick + 240
		}
		b.Entities[id] = e
	}
}

func (b *Town) clearEuchre(g *EuchreTable, practice bool, tick int64) {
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
	b.Euchre = nil
}

func (b *Town) practiseCards(id string, tick int64) {
	e := b.Entities[id]
	if e.Kind != Actor {
		return
	}
	if e.CardsSkill == 0 {
		e.CardsSkill = 1
	}
	b.Entities[id] = e
	e = b.Entities[id]
	b.practice(&e.CardsSkill, &e.CardsSessions, &e.CardsTick, maxStat, tick)
	b.Entities[id] = e
}

func (b *Town) validEuchre() error {
	g := b.Euchre
	if g == nil {
		return nil
	}
	switch g.Phase {
	case "order", "name", "discard", "play", "deal":
	case "ask":
		return b.validEuchreAsk(g)
	default:
		return fmt.Errorf("invalid euchre")
	}
	if g.Asked != "" || g.AskUntil < 0 {
		return fmt.Errorf("invalid euchre")
	}
	seen := map[string]bool{}
	for _, id := range g.Seats {
		if id == "" || b.Entities[id].Kind != Actor || seen[id] {
			return fmt.Errorf("invalid euchre seats")
		}
		seen[id] = true
	}
	known := map[string]bool{}
	check := func(card string) error {
		if card == "" {
			return nil
		}
		if !euchreCard(card) || known[card] {
			return fmt.Errorf("invalid euchre cards")
		}
		known[card] = true
		return nil
	}
	for _, hand := range g.Hands {
		for _, card := range hand {
			if err := check(card); err != nil {
				return err
			}
		}
	}
	if err := check(g.Kitty); err != nil {
		return err
	}
	for _, play := range g.Trick {
		if err := check(play.Card); err != nil {
			return err
		}
	}
	if g.Dealer < 0 || g.Dealer > 3 || g.Turn < 0 || g.Turn > 3 || g.Maker < -1 || g.Maker > 3 {
		return fmt.Errorf("invalid euchre turn")
	}
	if g.Score[0] < 0 || g.Score[1] < 0 || g.Score[0] > 13 || g.Score[1] > 13 {
		return fmt.Errorf("invalid euchre score")
	}
	return nil
}

func (b *Town) validEuchreAsk(g *EuchreTable) error {
	if g.Asked == "" || b.Entities[g.Asked].Kind != Actor || g.AskUntil <= 0 {
		return fmt.Errorf("invalid euchre")
	}
	n := 0
	seen := map[string]bool{}
	for _, id := range g.Seats {
		if id == "" {
			continue
		}
		if b.Entities[id].Kind != Actor || id == g.Asked || seen[id] {
			return fmt.Errorf("invalid euchre seats")
		}
		seen[id] = true
		n++
	}
	if n != 3 {
		return fmt.Errorf("invalid euchre seats")
	}
	for _, hand := range g.Hands {
		if len(hand) > 0 {
			return fmt.Errorf("invalid euchre cards")
		}
	}
	if g.Kitty != "" || len(g.Trick) > 0 {
		return fmt.Errorf("invalid euchre cards")
	}
	return nil
}

func (b *Town) validCardsSkill(id string, e SpatialEntity) error {
	if e.CardsSkill == 0 && e.CardsSessions == 0 && e.CardsTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.CardsSkill < 1 || e.CardsSkill > maxStat || e.CardsSessions < 0 || e.CardsSessions >= b.sessionsFor(e.CardsSkill) || e.CardsTick < 0 {
		return fmt.Errorf("invalid cards skill for %q", id)
	}
	return nil
}

// toTable brings someone to a card table's square. Coming up to the table
// is a step taken, like any other: it goes on their walk since they last
// rested, so the walk still adds up (endurance.go).
func (b *Town) toTable(e *SpatialEntity, at CellPosition) {
	if e.Placement.Cell != at && e.Placement.Cell.FloorID == at.FloorID && e.WalkedCells != 0 {
		e.walkStep(b.ContentVersion, at, b.stridesPerLevel())
	}
	e.Placement.Cell = at
}

// tablesInTown are the things named as a table, worked out again with the
// cache of things by kind (observation.go): looking through everything in
// town for one each time someone thought of a game was a twentieth of a big
// town's turn. Callers still check each one as it is now.
func (b *Town) tablesInTown() []string {
	b.idsOfKind(Actor) // Renews the cache key if the turn or the town has changed.
	if b.tableCache == nil || b.tableCacheKey != b.kindCacheKey {
		ids := []string{}
		for id, e := range b.Entities {
			if e.Kind != Actor && strings.Contains(strings.ToLower(e.Name), "table") {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		b.tableCache, b.tableCacheKey = ids, b.kindCacheKey
	}
	return b.tableCache
}
