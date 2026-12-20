// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Dominoes at a table the town already has (docs/plans/pastimes.md).
// Double-six, two players, draw when you cannot play. The first to empty
// their hand wins; a blocked game goes to the fewest pips left. Each hand
// stays private. Townsfolk play by the same rules.

const ActionDominoes ActionKind = "dominoes"

const (
	dominoHand = 7  // Tiles dealt to each player.
	dominoSet  = 28 // A double-six set.
)

var dominoPhraseIDs = []string{
	"domino-offer", "domino-start", "domino-play", "domino-draw", "domino-pass",
	"domino-win", "domino-block", "domino-draw-game", "domino-leave", "domino-broken",
	"fail-dominoes", "fail-dominoes-game", "fail-dominoes-turn", "fail-dominoes-line", "fail-dominoes-tile",
}

// Domino is one tile, low pip first.
type Domino struct {
	A, B int
}

func (d Domino) pips() int { return d.A + d.B }
func (d Domino) word() string {
	return fmt.Sprintf("%d-%d", d.A, d.B)
}

// DominoGame is one sitting. Hands stay with their owners.
type DominoGame struct {
	Place    string
	Cell     CellPosition
	Players  [2]string
	Hands    [2][]Domino
	Yard     []Domino
	Chain    []Domino
	Left     int
	Right    int
	Turn     int
	Started  int64
	Passes   int
	Done     bool
	TownGame bool
	Auto     bool
}

func (g *DominoGame) clone() *DominoGame {
	if g == nil {
		return nil
	}
	next := *g
	for i := range next.Hands {
		next.Hands[i] = slices.Clone(g.Hands[i])
	}
	next.Yard = slices.Clone(g.Yard)
	next.Chain = slices.Clone(g.Chain)
	return &next
}

func (g *DominoGame) seatOf(id string) int {
	if g == nil {
		return -1
	}
	if g.Players[0] == id {
		return 0
	}
	if g.Players[1] == id {
		return 1
	}
	return -1
}

func doubleSix() []Domino {
	var set []Domino
	for a := 0; a <= 6; a++ {
		for b := a; b <= 6; b++ {
			set = append(set, Domino{a, b})
		}
	}
	return set
}

func shuffleDominoes(seed int64, salt uint64, set []Domino) []Domino {
	out := slices.Clone(set)
	for i := len(out) - 1; i > 0; i-- {
		j := int(seededSample(seed, "dominoes/shuffle", salt+uint64(i)) % uint64(i+1))
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (b *Town) inDominoes(id string) bool {
	return b.Dominoes != nil && !b.Dominoes.Done && b.Dominoes.seatOf(id) >= 0
}

func (b *Town) tableBusy() bool {
	return b.Dominoes != nil && !b.Dominoes.Done || b.Poker != nil || b.Euchre != nil || b.Bridge != nil || b.Bingo != nil && b.Bingo.Phase != "over"
}

func (b *Town) dominoesOffered(id string) bool {
	if b.inDominoes(id) || b.tableBusy() || !b.footballFree(id, b.now) {
		return false
	}
	_, _, ok := b.gameTable(id)
	return ok && b.dominoPartner(id) != ""
}

func (b *Town) dominoPartner(id string) string {
	at, _, ok := b.gameTable(id)
	if !ok {
		return ""
	}
	var others []string
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || !e.aware() || e.WalkWith != nil || !b.footballFree(other, b.now) {
			continue
		}
		if e.Placement.Cell == at || inReach(e.Placement.Cell, at) {
			others = append(others, other)
		}
	}
	slices.Sort(others)
	if len(others) == 0 {
		return ""
	}
	return others[seededSample(b.Seed, "dominoes/partner/"+id, uint64(max(b.now, 1)))%uint64(len(others))]
}

func (b *Town) planDominoes(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if b.inDominoes(id) {
		return b.continueDominoes(id, body)
	}
	if body != "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-dominoes-game", "There is no game of dominoes here.")}
	}
	if !b.dominoesOffered(id) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-dominoes", "There is no table free for dominoes.")}
	}
	other := b.dominoPartner(id)
	g := b.dealDominoes(id, other, false)
	line := b.phrase("domino-start", "You sit down to dominoes.") + " " + capitalized(b.theName(other)) + " sits opposite."
	if g.Turn == 1 {
		line += " " + capitalized(b.theName(other)) + " leads."
	} else {
		line += " You lead."
	}
	return b.dominoEffect(id, g, b.dominoTold(id, g, line)), nil
}

func (b *Town) dealDominoes(a, c string, town bool) *DominoGame {
	at, place, _ := b.gameTable(a)
	set := shuffleDominoes(b.Seed, uint64(max(b.now, 1)), doubleSix())
	g := &DominoGame{Place: place, Cell: at, Players: [2]string{a, c}, Started: b.now, TownGame: town, Left: -1, Right: -1}
	g.Hands[0] = slices.Clone(set[:dominoHand])
	g.Hands[1] = slices.Clone(set[dominoHand : 2*dominoHand])
	g.Yard = slices.Clone(set[2*dominoHand:])
	g.Turn = leadDomino(g)
	return g
}

func leadDomino(g *DominoGame) int {
	best, seat := Domino{-1, -1}, 0
	for s := 0; s < 2; s++ {
		for _, d := range g.Hands[s] {
			if betterLead(d, best) {
				best, seat = d, s
			}
		}
	}
	return seat
}

func betterLead(d, best Domino) bool {
	if best.A < 0 {
		return true
	}
	dDouble, bDouble := d.A == d.B, best.A == best.B
	if dDouble != bDouble {
		return dDouble
	}
	if d.pips() != best.pips() {
		return d.pips() > best.pips()
	}
	return d.B > best.B
}

func (b *Town) continueDominoes(id, body string) (spatialEffect, *actionFailure) {
	g := b.Dominoes.clone()
	if body == "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.dominoTold(id, g, b.dominoBoardLine(g))}
	}
	if g.Turn != g.seatOf(id) && body != "hand" && body != "board" && body != "leave game" && body != autoToken {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-dominoes-turn", "It isn't your turn.")}
	}
	choices := b.dominoChoices(g, id)
	if b.isAuto(choices, body) || body == autoToken || g.Auto && id == b.playerID() {
		return b.autoDominoes(id, g)
	}
	choice, ok := matchEuchre(b.withAuto(choices), body)
	if !ok {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-dominoes-line", "Choose one of the numbered lines.")}
	}
	switch choice.Token {
	case "hand":
		return b.dominoEffect(id, g, b.dominoHandLine(id, g)), nil
	case "board":
		return b.dominoEffect(id, g, b.dominoBoardLine(g)), nil
	case "leave game":
		g.Done = true
		return b.dominoEffect(id, g, b.phrase("domino-leave", "You leave the game.")), nil
	case "draw":
		line := b.drawDomino(g, id)
		return b.dominoEffect(id, g, b.dominoTold(id, g, line)), nil
	case "pass":
		line := b.passDomino(g, id)
		return b.dominoEffect(id, g, b.dominoTold(id, g, line)), nil
	default:
		line, ok := b.playDomino(g, id, choice.Token)
		if !ok {
			return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-dominoes-tile", "That tile doesn't fit.")}
		}
		return b.dominoEffect(id, g, b.dominoTold(id, g, line)), nil
	}
}

func (b *Town) autoDominoes(id string, g *DominoGame) (spatialEffect, *actionFailure) {
	g.Auto = true
	lead := b.autoLead(id)
	var log []string
	for n := 0; n < 80 && !g.Done; n++ {
		who := g.Players[g.Turn]
		log = append(log, b.dominoAI(g, who))
	}
	ending := ""
	if g.Done && len(log) > 0 {
		ending = log[len(log)-1]
	}
	return b.dominoEffect(id, g, strings.Join(autoTold(lead, log, ending), "\n")), nil
}

func (b *Town) dominoChoices(g *DominoGame, id string) []euchreChoice {
	var choices []euchreChoice
	seat := g.seatOf(id)
	if seat == g.Turn && !g.Done {
		plays := legalDominoes(g, seat)
		for _, p := range plays {
			choices = append(choices, euchreChoice{p.token, p.label})
		}
		if len(plays) == 0 && len(g.Yard) > 0 {
			choices = append(choices, euchreChoice{"draw", "Draw a tile."})
		}
		if len(plays) == 0 && len(g.Yard) == 0 {
			choices = append(choices, euchreChoice{"pass", "Pass."})
		}
	}
	choices = append(choices, euchreChoice{"hand", "Read your hand."}, euchreChoice{"board", "Read the board."}, euchreChoice{"leave game", "Leave the game."})
	return choices
}

type dominoPlay struct {
	token, label string
	tile         Domino
	end          string
}

func legalDominoes(g *DominoGame, seat int) []dominoPlay {
	var plays []dominoPlay
	if g.Left < 0 {
		for _, d := range g.Hands[seat] {
			plays = append(plays, dominoPlay{d.word() + " lead", "Lead with " + d.word() + ".", d, "lead"})
		}
		return plays
	}
	for _, d := range g.Hands[seat] {
		if d.A == g.Left || d.B == g.Left {
			plays = append(plays, dominoPlay{d.word() + " left", "Play " + d.word() + " on the left.", d, "left"})
		}
		if (d.A == g.Right || d.B == g.Right) && g.Right != g.Left {
			plays = append(plays, dominoPlay{d.word() + " right", "Play " + d.word() + " on the right.", d, "right"})
		} else if (d.A == g.Right || d.B == g.Right) && g.Right == g.Left && !(d.A == g.Left || d.B == g.Left) {
			plays = append(plays, dominoPlay{d.word() + " right", "Play " + d.word() + " on the right.", d, "right"})
		} else if (d.A == g.Right || d.B == g.Right) && !slices.ContainsFunc(plays, func(p dominoPlay) bool { return p.tile == d && p.end == "left" }) {
			plays = append(plays, dominoPlay{d.word() + " right", "Play " + d.word() + " on the right.", d, "right"})
		}
	}
	return plays
}

func (b *Town) playDomino(g *DominoGame, id, token string) (string, bool) {
	seat := g.seatOf(id)
	for _, p := range legalDominoes(g, seat) {
		if p.token != token {
			continue
		}
		i := slices.Index(g.Hands[seat], p.tile)
		if i < 0 {
			return "", false
		}
		g.Hands[seat] = slices.Delete(slices.Clone(g.Hands[seat]), i, i+1)
		placeTile(g, p.tile, p.end)
		g.Passes = 0
		who := "You"
		if id != b.playerID() {
			who = capitalized(b.theName(id))
		}
		line := who + " " + strings.ToLower(p.label[:len(p.label)-1]) + "."
		if id != b.playerID() {
			line = capitalized(b.theName(id)) + " plays " + p.tile.word() + "."
		}
		b.finishDomino(g, seat, line)
		if !g.Done {
			g.Turn = 1 - seat
		}
		return line, true
	}
	return "", false
}

func placeTile(g *DominoGame, d Domino, end string) {
	if end == "lead" || len(g.Chain) == 0 {
		g.Chain = []Domino{d}
		g.Left, g.Right = d.A, d.B
		return
	}
	if end == "left" {
		if d.B == g.Left {
			g.Left = d.A
		} else {
			g.Left = d.B
		}
		g.Chain = append([]Domino{d}, g.Chain...)
		return
	}
	if d.A == g.Right {
		g.Right = d.B
	} else {
		g.Right = d.A
	}
	g.Chain = append(g.Chain, d)
}

func (b *Town) drawDomino(g *DominoGame, id string) string {
	seat := g.seatOf(id)
	if len(g.Yard) == 0 {
		return b.passDomino(g, id)
	}
	tile := g.Yard[0]
	g.Yard = g.Yard[1:]
	g.Hands[seat] = append(slices.Clone(g.Hands[seat]), tile)
	who := "You draw a tile."
	if id != b.playerID() {
		who = capitalized(b.theName(id)) + " draws a tile."
	}
	if len(legalDominoes(g, seat)) == 0 {
		if len(g.Yard) > 0 {
			return who
		}
		return who + " " + b.passDomino(g, id)
	}
	return who
}

func (b *Town) passDomino(g *DominoGame, id string) string {
	g.Passes++
	who := "You pass."
	if id != b.playerID() {
		who = capitalized(b.theName(id)) + " passes."
	}
	if g.Passes >= 2 {
		b.blockDomino(g)
		return who + " " + b.dominoEnding(g)
	}
	g.Turn = 1 - g.seatOf(id)
	return who
}

func (b *Town) finishDomino(g *DominoGame, seat int, line string) {
	if len(g.Hands[seat]) == 0 {
		g.Done = true
	}
}

func (b *Town) blockDomino(g *DominoGame) {
	g.Done = true
}

func (b *Town) dominoEnding(g *DominoGame) string {
	if !g.Done {
		return ""
	}
	if len(g.Hands[0]) == 0 {
		return b.dominoWinnerLine(g.Players[0], false)
	}
	if len(g.Hands[1]) == 0 {
		return b.dominoWinnerLine(g.Players[1], false)
	}
	p0, p1 := handPips(g.Hands[0]), handPips(g.Hands[1])
	if p0 == p1 {
		return b.phrase("domino-draw-game", "The game is drawn.")
	}
	winner := g.Players[0]
	if p1 < p0 {
		winner = g.Players[1]
	}
	return b.dominoWinnerLine(winner, true)
}

func (b *Town) dominoWinnerLine(id string, blocked bool) string {
	who := capitalized(b.theName(id))
	verb := "wins"
	if id == b.playerID() {
		who, verb = "You", "win"
	}
	if blocked {
		return who + " " + verb + ", with fewer pips left."
	}
	return who + " " + verb + "."
}

func handPips(hand []Domino) int {
	n := 0
	for _, d := range hand {
		n += d.pips()
	}
	return n
}

func (b *Town) dominoAI(g *DominoGame, id string) string {
	seat := g.seatOf(id)
	plays := legalDominoes(g, seat)
	for len(plays) == 0 && len(g.Yard) > 0 {
		b.drawDomino(g, id)
		plays = legalDominoes(g, seat)
	}
	if len(plays) == 0 {
		return b.passDomino(g, id)
	}
	skill := b.tableSkill("dominoes", id) + b.BodyModifier(id, b.now)
	pick := plays[0]
	if int(seededSample(b.Seed, "dominoes/move/"+id, uint64(g.Started)+uint64(len(g.Chain)))%100) < min(95, 22+5*b.Entities[id].Intellect+3*skill) {
		best := plays[0]
		for _, p := range plays[1:] {
			if p.tile.pips() > best.tile.pips() || p.tile.A == p.tile.B && best.tile.A != best.tile.B {
				best = p
			}
		}
		pick = best
	} else {
		pick = plays[int(seededSample(b.Seed, "dominoes/any/"+id, uint64(len(g.Chain)))%uint64(len(plays)))]
	}
	line, _ := b.playDomino(g, id, pick.token)
	if g.Done {
		line += " " + b.dominoEnding(g)
	}
	return line
}

func (b *Town) dominoHandLine(id string, g *DominoGame) string {
	seat := g.seatOf(id)
	if seat < 0 {
		return b.phrase("fail-dominoes-game", "You aren't in this game.")
	}
	var words []string
	for _, d := range g.Hands[seat] {
		words = append(words, d.word())
	}
	if len(words) == 0 {
		return "Your hand is empty."
	}
	return "Your hand: " + strings.Join(words, ", ") + "."
}

func (b *Town) dominoBoardLine(g *DominoGame) string {
	if len(g.Chain) == 0 {
		return "The board is empty."
	}
	var words []string
	for _, d := range g.Chain {
		words = append(words, d.word())
	}
	return "On the table: " + strings.Join(words, " · ") + ". Open ends " + strconv.Itoa(g.Left) + " and " + strconv.Itoa(g.Right) + "."
}

func (b *Town) dominoTold(id string, g *DominoGame, line string) string {
	lines := []string{line}
	if g.Done {
		if end := b.dominoEnding(g); end != "" && !strings.Contains(line, end) {
			lines = append(lines, end)
		}
		return strings.Join(lines, "\n")
	}
	if id == b.playerID() && !g.Auto {
		lines = append(lines, b.dominoHandLine(id, g), b.dominoBoardLine(g), "")
		for i, c := range b.withAuto(b.dominoChoices(g, id)) {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, c.Label))
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (b *Town) dominoEffect(id string, g *DominoGame, message string) spatialEffect {
	return spatialEffect{kind: "dominoes_played", payload: EventPayload{Dominoes: g, Body: message}, message: message, entityID: id, entity: b.Entities[id]}
}

// dominoHeard is a tile, a draw or a pass as the other player, or someone
// beside the table, hears it. Hands stay private.
func (b *Town) dominoHeard(viewer string, e Event) string {
	g := e.Payload.Dominoes
	if e.Kind != "dominoes_played" || g == nil || e.ActorID == viewer || e.Payload.Body == "" {
		return ""
	}
	if g.seatOf(viewer) < 0 {
		here := b.Entities[viewer].Placement.Cell
		if here != g.Cell && !inReach(here, g.Cell) {
			return ""
		}
	}
	return tableHeardLine(e.Payload.Body)
}

func (b *Town) installDominoes(g *DominoGame, tick int64) {
	if g == nil {
		return
	}
	saved := g.clone()
	if saved.Done {
		for _, id := range saved.Players {
			b.practiseTable("dominoes", id, tick)
		}
		b.Dominoes = nil
		return
	}
	b.Dominoes = saved
}

func (b *Town) validDominoes() error {
	g := b.Dominoes
	if g == nil {
		return nil
	}
	if g.Players[0] == "" || g.Players[1] == "" || g.Players[0] == g.Players[1] {
		return fmt.Errorf("dominoes needs two players")
	}
	n := len(g.Hands[0]) + len(g.Hands[1]) + len(g.Yard) + len(g.Chain)
	if n != dominoSet {
		return fmt.Errorf("dominoes set is incomplete")
	}
	if g.Turn < 0 || g.Turn > 1 {
		return fmt.Errorf("dominoes turn is invalid")
	}
	return nil
}

func (b *Town) tableSkill(name, id string) int {
	if b.TableSkills[name] == nil {
		return 0
	}
	return b.TableSkills[name][id]
}

func (b *Town) practiseTable(name, id string, tick int64) {
	if b.Entities[id].Kind != Actor {
		return
	}
	if b.TableSkills == nil {
		b.TableSkills = map[string]map[string]int{}
	} else {
		b.TableSkills = mapsCloneSkills(b.TableSkills)
	}
	if b.TableSkills[name] == nil {
		b.TableSkills[name] = map[string]int{}
	} else {
		b.TableSkills[name] = mapsCloneInts(b.TableSkills[name])
	}
	if b.TableSkills[name][id] == 0 {
		b.TableSkills[name][id] = 1
		return
	}
	if b.TableSkills[name][id] < maxStat && seededSample(b.Seed, name+"/learn/"+id, uint64(max(tick, 1)))%4 != 0 {
		b.TableSkills[name][id]++
	}
}

func mapsCloneSkills(in map[string]map[string]int) map[string]map[string]int {
	out := make(map[string]map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func mapsCloneInts(in map[string]int) map[string]int {
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (b *Town) tableGameChoices(id string) []GameChoice {
	if b.inDominoes(id) {
		var out []GameChoice
		for _, c := range b.withAuto(b.dominoChoices(b.Dominoes, id)) {
			out = append(out, GameChoice{ActionDominoes, c.Token, c.Label})
		}
		return out
	}
	if b.inBingo(id) {
		var out []GameChoice
		for _, c := range b.withAuto(b.bingoChoices(b.Bingo, id)) {
			out = append(out, GameChoice{ActionBingo, c.Token, c.Label})
		}
		return out
	}
	return nil
}

// dominoSitting is how long, in minutes, two people sit over one game.
var dominoSitting = seededNumber{"domino-sitting", 60, 120}

// dominoBroken reports whether a game can't go on: someone walked off, is due
// at work, or has sat over it long enough.
func (b *Town) dominoBroken(g *DominoGame, tick int64) bool {
	for _, id := range g.Players {
		e := b.Entities[id]
		if !e.aware() || e.HeldUntil > tick || b.onShift(id) || e.Placement.Cell != g.Cell && !inReach(e.Placement.Cell, g.Cell) {
			return true
		}
	}
	return tick-g.Started >= int64(b.number(dominoSitting))
}

// advanceDominoes lets townsfolk start and play without the player.
func (b *Town) advanceDominoes(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	t := clock.Tick()
	b.now = t
	if g := b.Dominoes; g != nil && !g.Done {
		if b.groupAway(g.Players[:], t) {
			return events, nil // Back in a minute (pastime_needs.go).
		}
		if b.dominoBroken(g, t) {
			next := g.clone()
			next.Done = true
			effect := b.dominoEffect(g.Players[1], next, b.phrase("domino-broken", "The game of dominoes breaks up."))
			event := primary.child(primary.Sequence+uint64(len(events))+1, g.Players[1], "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&event, effect, clock); err != nil {
				return nil, err
			}
			return append(events, event), nil
		}
		if g.Players[0] == b.playerID() || g.Players[1] == b.playerID() {
			if g.Auto && g.seatOf(b.playerID()) == g.Turn {
				id := b.playerID()
				effect := b.dominoEffect(id, g.clone(), "")
				next := g.clone()
				line := b.dominoAI(next, id)
				effect = b.dominoEffect(id, next, line)
				event := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
				if err := b.applySpatial(&event, effect, clock); err != nil {
					return nil, err
				}
				return append(events, event), nil
			}
			if g.seatOf(b.playerID()) == g.Turn {
				return events, nil
			}
		}
		id := g.Players[g.Turn]
		next := g.clone()
		line := b.dominoAI(next, id)
		effect := b.dominoEffect(id, next, line)
		event := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&event, effect, clock); err != nil {
			return nil, err
		}
		return append(events, event), nil
	}
	if t%5 != 0 || b.tableBusy() {
		return events, nil
	}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.Entities[id].WalkWith != nil || !b.dominoesOffered(id) {
			continue
		}
		if seededSample(b.Seed, "dominoes/start/"+id, uint64(t))%1000 >= 36 {
			continue
		}
		other := b.dominoPartner(id)
		if other == "" || other == b.playerID() {
			continue
		}
		g := b.dealDominoes(id, other, true)
		line := capitalized(b.theName(id)) + " and " + b.theName(other) + " sit down to dominoes."
		effect := b.dominoEffect(id, g, line)
		event := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&event, effect, clock); err != nil {
			return nil, err
		}
		return append(events, event), nil
	}
	return events, nil
}
