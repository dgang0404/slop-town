// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// A kickabout (hobbies and play, step 8). A few people who know each other
// kick a ball about in a place the town already has: the end of the street,
// or outside a business. It is not a league. A game is a few exchanges, told
// in sentences, and the score is said once, at the end.
//
// Townsfolk start one on their own, mostly in the evening or on a day off.
// The player types football to start or join when people nearby are free.
// Anyone asked can say no, and anyone who is not there misses it.
//
// How an exchange goes depends on coordination, strength and a hidden
// football skill, and on the seed. The words never give a number. A careful
// person tends to pass or keep the ball. An easygoing one tends to shoot.
// Either can still do the other. A finished game practises that skill, and
// counts once a day as friendly talk (chat_warmth.go).

const ActionFootball ActionKind = "football"

const (
	footballSeeReach     = 4       // Squares: close enough to see who is playing.
	footballHearReach    = 8       // Squares: shouts and the ball, without a name.
	footballEveningFrom  = 17 * 60 // Minutes: townsfolk may start a game from 17:00.
	footballEveningUntil = 21 * 60 // Until 21:00, unless it is their day off.
	footballMinutesMin   = 20
	footballMinutesMax   = 60
	footballExchangesMin = 3
	footballExchangesMax = 6
	footballPlayersMax   = 6
)

var footballPhraseIDs = []string{
	"football-start", "football-ask", "football-no", "football-refused",
	"football-join", "football-without", "football-pass", "football-keep",
	"football-tackle", "football-shoot", "football-goal", "football-save",
	"football-wide", "football-end", "football-level", "football-hear",
	"fail-football",
}

// Kickabout is one game in progress. Phase "ask" is waiting on a person.
// Phase "play" is the game. "over" is only on the event that ends it.
type Kickabout struct {
	Place    string
	Cell     CellPosition
	Sides    [2][]string
	Ball     string
	Began    int64
	Until    int64
	Next     int64
	Left     int
	Goals    [2]int
	Phase    string
	Asked    string
	AskUntil int64
	Practice bool // A game that really started: skill and friendly talk at the end.
}

func (g *Kickabout) clone() *Kickabout {
	if g == nil {
		return nil
	}
	next := *g
	next.Sides[0] = append([]string(nil), g.Sides[0]...)
	next.Sides[1] = append([]string(nil), g.Sides[1]...)
	return &next
}

func (g *Kickabout) players() []string {
	if g == nil {
		return nil
	}
	return append(append([]string(nil), g.Sides[0]...), g.Sides[1]...)
}

func (g *Kickabout) sideOf(id string) int {
	if g == nil {
		return -1
	}
	if slices.Contains(g.Sides[0], id) {
		return 0
	}
	if slices.Contains(g.Sides[1], id) {
		return 1
	}
	return -1
}

func (g *Kickabout) add(id string) {
	if len(g.Sides[0]) <= len(g.Sides[1]) {
		g.Sides[0] = append(g.Sides[0], id)
		return
	}
	g.Sides[1] = append(g.Sides[1], id)
}

func (b *Town) inFootball(id string) bool {
	return teamOf(id, b.Football, b.OtherFootball) != nil
}

func (b *Town) footballPlayerID() string {
	return url.PathEscape(b.WorldID) + "/player"
}

// footballPitches are the open places a kickabout can use.
func (b *Town) footballPitches() []CellPosition {
	var spots []CellPosition
	if end := b.streetEnd(); end.FloorID != "" {
		spots = append(spots, end)
	}
	for _, bz := range b.Businesses {
		if bz.Outside.FloorID != "" {
			spots = append(spots, bz.Outside)
		}
	}
	return spots
}

func (b *Town) footballPitch(at CellPosition) (CellPosition, bool) {
	for _, spot := range b.footballPitches() {
		if at == spot || inReach(at, spot) {
			return spot, true
		}
	}
	return CellPosition{}, false
}

func (b *Town) footballPlace(spot CellPosition) string {
	if spot == b.streetEnd() {
		return "street"
	}
	return "outside"
}

// footballTime is when townsfolk get a game up: evening, or any free moment
// on a day off.
func (b *Town) footballTime(id string, tick int64) bool {
	minute := b.ClockMinute(tick)
	if minute >= footballEveningFrom && minute < footballEveningUntil {
		return true
	}
	return b.dayOff(id, townDay(tick))
}

func (b *Town) footballFree(id string, tick int64) bool {
	e := b.Entities[id]
	if e.Kind != Actor || !e.aware() || e.HeldUntil > tick || e.PausedUntil > tick || b.residentBusy(id, tick) || b.grieving(id) {
		return false
	}
	if b.onShift(id) {
		return false
	}
	if b.inFootball(id) || b.playingSport(id) != "" {
		return false
	}
	if b.Euchre != nil && b.Euchre.seatOf(id) >= 0 || b.Bridge != nil && b.Bridge.seatOf(id) >= 0 || b.inPoker(id) || b.inCricket(id) || b.inDominoes(id) || b.inBingo(id) {
		return false
	}
	return true
}

func (b *Town) footballCompany(id string, tick int64) []string {
	at := b.Entities[id].Placement.Cell
	var ids []string
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || !b.footballFree(other, tick) || !b.knowsForTalk(id, other) {
			continue
		}
		if e.Placement.Cell != at && !inReach(at, e.Placement.Cell) {
			continue
		}
		ids = append(ids, other)
	}
	slices.Sort(ids)
	return ids
}

func (b *Town) footballAskOrder(id string, ids []string, tick int64) []string {
	out := append([]string(nil), ids...)
	slices.SortStableFunc(out, func(a, c string) int {
		da := seededSample(b.Seed, "football/ask/"+id+"/"+a, uint64(tick))
		dc := seededSample(b.Seed, "football/ask/"+id+"/"+c, uint64(tick))
		if da < dc {
			return -1
		}
		if da > dc {
			return 1
		}
		return strings.Compare(a, c)
	})
	return out
}

// footballGatherChance is how many minutes in a thousand this person tries
// to get a game up. Outgoing and curious people try more often. An introvert,
// or someone set in their ways, tries less, and still sometimes.
func (b *Town) footballGatherChance(id string) int {
	chance := 4 + int(seededSample(b.Seed, "football/often/"+id, 0)%9) // 4 to 12.
	out := b.Entities[id].Outgoing
	switch {
	case out >= outgoingLevel:
		chance += chance / 2
	case out > 0 && out <= introvertedLevel:
		chance /= 2
	}
	switch {
	case b.curious(id):
		chance += chance / 2
	case b.setInWays(id):
		chance /= 2
	}
	if b.footballRegular(id) {
		chance *= 2 // The regular (game_chain.go).
	}
	if chance < 1 {
		chance = 1
	}
	return chance
}

// acceptsFootball is whether this person will play today. A warm, outgoing,
// easygoing person says yes more often. A prickly, introverted, careful one
// says no more often. Both still do the other.
func (b *Town) acceptsFootball(id string, tick int64) bool {
	e := b.Entities[id]
	chance := 35 + int(seededSample(b.Seed, "football/join/"+id, 0)%26) // 35 to 60.
	switch {
	case e.Outgoing >= outgoingLevel:
		chance += 18
	case e.Outgoing > 0 && e.Outgoing <= introvertedLevel:
		chance -= 14
	}
	switch {
	case b.warm(id):
		chance += 8
	case b.prickly(id):
		chance -= 8
	}
	switch {
	case b.easygoing(id):
		chance += 10
	case b.careful(id):
		chance -= 10
	}
	if chance < 8 {
		chance = 8
	}
	if chance > 92 {
		chance = 92
	}
	chance /= 1 + e.Loss.level(closedOff)
	return b.chance("football/yes/"+id, uint64(townDay(tick)), uint64(100), int64(chance))
}

// footballShoots is the bold choice. A careful person usually passes, or
// keeps the ball when there is nobody to pass to. An easygoing person usually
// shoots. Either can still do the other.
func (b *Town) footballShoots(id string, salt uint64) bool {
	draw := seededSample(b.Seed, "football/choice/"+id, salt) % 4
	switch {
	case b.careful(id):
		return draw == 0
	case b.easygoing(id):
		return draw != 0
	default:
		return draw%2 == 0
	}
}

func (b *Town) footballEdge(id string) (coord, strength, skill int) {
	e := b.Entities[id]
	coord, strength, skill = e.Coordination, e.Strength, e.FootballSkill
	if coord < 1 {
		coord = 1
	}
	if strength < 1 {
		strength = 1
	}
	return coord, strength, skill + b.BodyModifier(id, b.now)
}

func footballChance(base, each, stat, skill, floor, ceil int) int {
	chance := base + each*stat + 3*skill
	if chance < floor {
		chance = floor
	}
	if chance > ceil {
		chance = ceil
	}
	return chance
}

// footballPassWorks is a safe pass or a kept ball. Coordination carries it.
// Low and high both still fail and succeed.
func (b *Town) footballPassWorks(id string, salt uint64) bool {
	coord, _, skill := b.footballEdge(id)
	chance := footballChance(30, 4, coord, skill, 20, 88)
	return b.chance("football/pass/"+id, salt, uint64(100), int64(chance))
}

func (b *Town) footballShotWorks(id string, salt uint64) bool {
	_, strength, skill := b.footballEdge(id)
	chance := footballChance(18, 3, strength, skill, 12, 80)
	return b.chance("football/shot/"+id, salt, uint64(100), int64(chance))
}

func (b *Town) footballSaved(id string, salt uint64) bool {
	coord, _, skill := b.footballEdge(id)
	chance := footballChance(12, 4, coord, skill, 10, 70)
	return b.chance("football/save/"+id, salt, uint64(100), int64(chance))
}

func (b *Town) footballLength(id string, tick int64) (minutes, exchanges int) {
	span := footballMinutesMax - footballMinutesMin + 1
	minutes = footballMinutesMin + int(seededSample(b.Seed, "football/length/"+id, uint64(tick))%uint64(span))
	exchanges = footballExchangesMin + int(seededSample(b.Seed, "football/exchanges/"+id, uint64(tick))%uint64(footballExchangesMax-footballExchangesMin+1))
	return minutes, exchanges
}

func (b *Town) beginFootball(g *Kickabout, tick int64) {
	lead := g.Sides[0][0]
	minutes, n := b.footballLength(lead, tick)
	gap := minutes / n
	if gap < 1 {
		gap = 1
	}
	g.Phase = "play"
	g.Asked, g.AskUntil = "", 0
	g.Began, g.Until = tick, tick+int64(minutes)
	g.Next, g.Left = tick+int64(gap), n
	g.Practice = true
	if g.Ball == "" {
		g.Ball = lead
	}
}

func (b *Town) footballNames(ids []string) string {
	return b.cardNames(ids)
}

func (b *Town) footballScoreLine(g *Kickabout) string {
	if g.Goals[0] == g.Goals[1] {
		return b.phrase("football-level", "The game ends level.")
	}
	ahead := 0
	if g.Goals[1] > g.Goals[0] {
		ahead = 1
	}
	behind := 1 - ahead
	return b.fillPhrase("football-end", "The game ends with {who} ahead, {score}.", map[string]string{
		"who":   b.footballNames(g.Sides[ahead]),
		"score": footballGoals(g.Goals[ahead]) + " to " + footballGoals(g.Goals[behind]),
	})
}

func footballGoals(n int) string {
	word := "goals"
	if n == 1 {
		word = "goal"
	}
	return strconv.Itoa(n) + " " + word
}

func (b *Town) footballEffect(id string, g *Kickabout, message string) spatialEffect {
	var payload EventPayload
	if g != nil {
		payload.Football = g
		payload.Body = message
	}
	return spatialEffect{
		kind: "football_played", payload: payload, message: message,
		entityID: id, entity: b.Entities[id],
	}
}

func (b *Town) planFootball(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	g := b.footballFor(id)
	if g != nil && g.Phase == "ask" && g.Asked == id {
		if body == "no" {
			return b.answerFootball(id, false)
		}
		if body != "" && body != "yes" {
			return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
		}
		return b.answerFootball(id, true)
	}
	if g != nil && g.Phase == "play" && g.sideOf(id) < 0 {
		if body != "" {
			return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
		}
		return b.joinFootball(id, g)
	}
	if g != nil {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	if body != "" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	return b.offerFootball(id, b.now)
}

func (b *Town) footballOffered(id string) bool {
	if !b.footballFree(id, b.now) {
		return false
	}
	g := b.footballFor(id)
	if g != nil && g.Phase == "ask" && g.Asked == id {
		return true
	}
	if g != nil && g.Phase == "play" && g.sideOf(id) < 0 {
		return b.canJoinFootball(id, g)
	}
	if g != nil {
		return false
	}
	if _, ok := b.footballPitch(b.Entities[id].Placement.Cell); !ok {
		return false
	}
	yes, _ := b.footballAnswers(id, b.now, false)
	return len(yes) > 0
}

// footballFor is the game this person can answer or join: an invitation to
// them first, then whichever match beside them has room. While somebody else
// is being asked, nobody starts another.
func (b *Town) footballFor(id string) *Kickabout {
	for _, g := range matches(b.Football, b.OtherFootball) {
		if g.Phase == "ask" && g.Asked == id || b.canJoinFootball(id, g) {
			return g
		}
	}
	if g := b.Football; g != nil && g.Phase == "ask" {
		return g
	}
	return nil
}

func (b *Town) canJoinFootball(id string, g *Kickabout) bool {
	if g == nil || g.Phase != "play" || len(g.players()) >= footballPlayersMax || !b.footballFree(id, b.now) {
		return false
	}
	at := b.Entities[id].Placement.Cell
	if at != g.Cell && !inReach(at, g.Cell) {
		return false
	}
	for _, other := range g.players() {
		if b.knowsForTalk(id, other) {
			return true
		}
	}
	return false
}

func (b *Town) offerFootball(id string, tick int64) (spatialEffect, *actionFailure) {
	spot, ok := b.footballPitch(b.Entities[id].Placement.Cell)
	if !ok || !b.footballFree(id, tick) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	yes, refused := b.footballAnswers(id, tick, false)
	if len(yes) == 0 {
		if len(refused) == 0 {
			return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
		}
		return b.footballEffect(id, nil, strings.Join(refused, "\n")), nil
	}
	g := &Kickabout{Place: b.footballPlace(spot), Cell: spot}
	g.Sides[0] = []string{id}
	for _, other := range yes {
		g.add(other)
	}
	b.beginFootball(g, tick)
	var lines []string
	lines = append(lines, refused...)
	lines = append(lines, b.onTheField(b.footballPlace(spot), b.fillPhrase("football-start", "{name} kicks a ball about with {who}.", map[string]string{
		"name": b.theName(id), "who": b.footballNames(yes),
	})))
	return b.footballEffect(id, g, strings.Join(lines, "\n")), nil
}

// footballAnswers asks people nearby. The player is left out when askPlayer
// is set, so a townsfolk game can invite them instead of answering for them.
func (b *Town) footballAnswers(id string, tick int64, askPlayer bool) (yes, refused []string) {
	player := b.footballPlayerID()
	var company []string
	for _, other := range b.footballAskOrder(id, b.footballCompany(id, tick), tick) {
		if askPlayer && other == player {
			continue
		}
		company = append(company, other)
	}
	for _, other := range company {
		if len(yes) >= footballPlayersMax-1 {
			break
		}
		if !b.footballKnowsAll(other, append([]string{id}, yes...)) {
			continue
		}
		if !b.acceptsFootball(other, tick) && !b.regularYes(id, other, tick) { // game_chain.go
			refused = append(refused, b.fillPhrase("football-refused", "{name} says, “Not this time.”", map[string]string{
				"name": b.theName(other),
			}))
			continue
		}
		yes = append(yes, other)
	}
	return yes, refused
}

func (b *Town) footballKnowsAll(id string, others []string) bool {
	for _, other := range others {
		if other != id && !b.knowsForTalk(id, other) {
			return false
		}
	}
	return true
}

func (b *Town) answerFootball(id string, yes bool) (spatialEffect, *actionFailure) {
	g := b.Football.clone()
	at := b.Entities[id].Placement.Cell
	if at != g.Cell && !inReach(at, g.Cell) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	if !yes {
		g.Asked, g.AskUntil = "", 0
		if len(g.players()) < 2 || len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 {
			g.Phase = "over"
			return b.footballAside(id, g, b.phrase("football-no", "Not this time."))
		}
		b.beginFootball(g, b.now)
		return b.footballAside(id, g, b.phrase("football-without", "The game goes on without you."))
	}
	if len(g.players()) >= footballPlayersMax || !b.footballFree(id, b.now) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	g.add(id)
	b.beginFootball(g, b.now)
	return b.footballEffect(id, g, b.fillPhrase("football-join", "{name} joins the game.", map[string]string{"name": b.theName(id)})), nil
}

func (b *Town) joinFootball(id string, g *Kickabout) (spatialEffect, *actionFailure) {
	if !b.canJoinFootball(id, g) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-football", "Nobody here is free for a game.")}
	}
	next := g.clone()
	next.add(id)
	return b.footballEffect(id, next, b.fillPhrase("football-join", "{name} joins the game.", map[string]string{"name": b.theName(id)})), nil
}

// footballAside is a line for the person who was asked, not for anyone watching.
func (b *Town) footballAside(id string, g *Kickabout, message string) (spatialEffect, *actionFailure) {
	effect := b.footballEffect(id, g, message)
	effect.payload.Body = ""
	return effect, nil
}

func (b *Town) footballTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if b.inFootball(id) {
		return spatialEffect{} // Stay with the game. The exchange is its own event.
	}
	if planned.kind != "" || b.Football != nil && b.Football.Phase == "ask" {
		return planned
	}
	return b.maybeStartFootball(id, tick)
}

func (b *Town) maybeStartFootball(id string, tick int64) spatialEffect {
	if !b.isTownsfolk(id) || !b.footballFree(id, tick) || !b.footballTime(id, tick) {
		return spatialEffect{}
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return spatialEffect{}
	}
	if _, ok := b.footballPitch(b.Entities[id].Placement.Cell); !ok {
		return spatialEffect{}
	}
	if !b.chance("football/gather/"+id, uint64(tick), uint64(1000), int64(b.footballGatherChance(id))) {
		return spatialEffect{}
	}
	return b.gatherFootball(id, tick)
}

func (b *Town) gatherFootball(id string, tick int64) spatialEffect {
	spot, ok := b.footballPitch(b.Entities[id].Placement.Cell)
	if !ok {
		return spatialEffect{}
	}
	player := b.footballPlayerID()
	playerNear := b.footballFree(player, tick) && b.knowsForTalk(id, player) && b.Entities[player].Kind == Actor
	if playerNear {
		at := b.Entities[player].Placement.Cell
		playerNear = (at == b.Entities[id].Placement.Cell || inReach(at, b.Entities[id].Placement.Cell)) &&
			(at == spot || inReach(at, spot)) // Near enough the pitch to say yes (answerFootball).
	}
	yes, _ := b.footballAnswers(id, tick, true)
	if len(yes) == 0 && !playerNear {
		return spatialEffect{}
	}
	g := &Kickabout{Place: b.footballPlace(spot), Cell: spot}
	g.Sides[0] = []string{id}
	for _, other := range yes {
		g.add(other)
	}
	if playerNear {
		wait := int64(3 + seededSample(b.Seed, "football/wait/"+id, uint64(tick))%3) // Three to five minutes.
		g.Phase, g.Asked, g.AskUntil = "ask", player, tick+wait
		line := b.phrase("football-ask", "Shall we kick a ball about?")
		return b.footballEffect(id, g, line)
	}
	if len(g.Sides[1]) == 0 {
		return spatialEffect{}
	}
	b.beginFootball(g, tick)
	line := b.onTheField(b.footballPlace(spot), b.fillPhrase("football-start", "{name} kicks a ball about with {who}.", map[string]string{
		"name": b.theName(id), "who": b.footballNames(yes),
	}))
	return b.footballEffect(id, g, line)
}

func (b *Town) applyFootball(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	for _, match := range matches(b.Football, b.OtherFootball) {
		effect := b.dueFootball(match, clock.Tick())
		if effect.kind == "" {
			continue
		}
		action := primary.child(primary.Sequence+uint64(len(events))+1, effect.entityID, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, err
		}
		events = append(events, action)
	}
	return events, nil
}

func (b *Town) dueFootball(g *Kickabout, tick int64) spatialEffect {
	if g == nil {
		return spatialEffect{}
	}
	if g.Phase == "ask" && tick > g.AskUntil {
		return b.missedFootball(tick)
	}
	if g.Phase != "play" {
		return spatialEffect{}
	}
	if g.Left <= 0 || tick >= g.Until && tick < g.Next {
		return b.finishFootball(g, tick, "")
	}
	if tick < g.Next {
		return spatialEffect{}
	}
	return b.exchange(g, tick)
}

func (b *Town) missedFootball(tick int64) spatialEffect {
	g := b.Football.clone()
	id := g.Asked
	if id == "" && len(g.Sides[0]) > 0 {
		id = g.Sides[0][0]
	}
	g.Asked, g.AskUntil = "", 0
	if len(g.players()) < 2 || len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 {
		g.Phase = "over"
		return b.footballEffect(id, g, "")
	}
	b.beginFootball(g, tick)
	return b.footballEffect(id, g, "")
}

func (b *Town) finishFootball(g *Kickabout, tick int64, line string) spatialEffect {
	next := g.clone()
	next.Phase = "over"
	end := b.footballScoreLine(next)
	if line != "" {
		line += "\n" + end
	} else {
		line = end
	}
	id := next.Ball
	if id == "" && len(next.Sides[0]) > 0 {
		id = next.Sides[0][0]
	}
	return b.footballEffect(id, next, line)
}

func (b *Town) exchange(match *Kickabout, tick int64) spatialEffect {
	g := match.clone()
	side := g.sideOf(g.Ball)
	if side < 0 {
		return b.finishFootball(g, tick, "")
	}
	id := g.Ball
	if !b.Entities[id].aware() {
		return b.finishFootball(g, tick, "")
	}
	salt := uint64(tick)
	var mates, opps []string
	for _, other := range g.Sides[side] {
		if other != id {
			mates = append(mates, other)
		}
	}
	for _, other := range g.Sides[1-side] {
		opps = append(opps, other)
	}
	if len(opps) == 0 {
		return b.finishFootball(g, tick, "")
	}
	other := opps[seededSample(b.Seed, "football/who/"+id, salt)%uint64(len(opps))]
	var line string
	shoot := b.footballShoots(id, salt)
	if !shoot && len(mates) > 0 {
		mate := mates[seededSample(b.Seed, "football/mate/"+id, salt)%uint64(len(mates))]
		if b.footballPassWorks(id, salt) {
			g.Ball = mate
			line = b.fillPhrase("football-pass", "{name} passes to {other}.", map[string]string{
				"name": b.theName(id), "other": b.theName(mate),
			})
		} else {
			g.Ball = other
			line = b.fillPhrase("football-tackle", "{other} tackles {name}.", map[string]string{
				"name": b.theName(id), "other": b.theName(other),
			})
		}
	} else if !shoot {
		if b.footballPassWorks(id, salt) {
			line = b.fillPhrase("football-keep", "{name} keeps the ball.", map[string]string{"name": b.theName(id)})
		} else {
			g.Ball = other
			line = b.fillPhrase("football-tackle", "{other} tackles {name}.", map[string]string{
				"name": b.theName(id), "other": b.theName(other),
			})
		}
	} else {
		shot := b.fillPhrase("football-shoot", "{name} shoots.", map[string]string{"name": b.theName(id)})
		switch {
		case b.footballShotWorks(id, salt) && !b.footballSaved(other, salt):
			g.Goals[side]++
			line = shot + " " + b.phrase("football-goal", "The ball goes in.")
		case b.footballShotWorks(id, salt):
			g.Ball = other
			line = shot + " " + b.fillPhrase("football-save", "{other} keeps it out.", map[string]string{"other": b.theName(other)})
		default:
			g.Ball = other
			line = shot + " " + b.phrase("football-wide", "The shot goes wide.")
		}
	}
	g.Left--
	if g.Left <= 0 || tick >= g.Until {
		return b.finishFootball(g, tick, line)
	}
	remain := g.Until - tick
	step := int64(1)
	if g.Left > 0 && remain > 0 {
		step = remain / int64(g.Left)
		if step < 1 {
			step = 1
		}
	}
	g.Next = tick + step
	return b.footballEffect(id, g, line)
}

func (b *Town) installFootball(g *Kickabout, tick int64) {
	if g == nil {
		return
	}
	if tick == 0 {
		tick = b.now
	}
	saved := g.clone()
	if saved.Phase == "over" {
		if saved.Practice {
			for _, id := range saved.players() {
				b.practiseFootball(id, tick)
			}
			b.footballWarmth(saved, tick)
			b.gotGameUp(saved) // game_chain.go
		}
	}
	b.Football, b.OtherFootball = recordMatch(b.Football, b.OtherFootball, saved, saved.Phase)
}

// footballWarmth lets the game count once today as friendly talk, so the
// people who played can warm to each other. chatWarmth already stops at one
// talk a day for each pair.
func (b *Town) footballWarmth(g *Kickabout, tick int64) {
	ids := g.players()
	for _, a := range ids {
		for _, c := range ids {
			if a == c || b.Entities[a].Kind != Actor || b.Entities[c].Kind != Actor {
				continue
			}
			b.chatWarmth(Event{
				ActorID: a, Tick: tick,
				Payload: EventPayload{Target: c, Dialogue: Exchange{Statement: SpeechLine{Intent: "chat", Topic: "football"}}},
			})
		}
	}
}

func (b *Town) practiseFootball(id string, tick int64) {
	e := b.Entities[id]
	if e.Kind != Actor {
		return
	}
	if e.FootballSkill == 0 {
		e.FootballSkill = 1
	}
	b.Entities[id] = e
	e = b.Entities[id]
	b.practice(&e.FootballSkill, &e.FootballSessions, &e.FootballTick, maxStat, tick)
	b.Entities[id] = e
}

func (b *Town) nearFootball(id string, g *Kickabout) bool {
	if g == nil {
		return false
	}
	at := b.Entities[id].Placement.Cell
	return at == g.Cell || inReach(at, g.Cell)
}

func (b *Town) footballSees(scope Scope, id string, g *Kickabout) bool {
	if g == nil || !b.Entities[id].aware() {
		return false
	}
	at := b.Entities[id].Placement.Cell
	if at.FloorID != g.Cell.FloorID || manhattanDistance(at, g.Cell) > footballSeeReach {
		return false
	}
	view, err := b.sightOf(scope, id)
	if err != nil {
		return false
	}
	for _, other := range g.players() {
		if other != id && view.hasTarget(other) {
			return true
		}
	}
	return false
}

// footballHeard is what this person catches of an exchange. Someone in the
// game, close enough, hears who did what. Someone who can see a player does
// too. Further off, within earshot, there are only shouts and a ball.
func (b *Town) footballHeard(viewer string, e Event) string {
	g := e.Payload.Football
	if e.Kind != "football_played" || g == nil || e.Payload.Body == "" {
		return ""
	}
	if g.Asked == viewer || g.sideOf(viewer) >= 0 && b.nearFootball(viewer, g) || b.footballSees(e.Scope, viewer, g) {
		return e.Payload.Body
	}
	if b.withinEarshot(viewer, g.Cell, footballHearReach) {
		return b.phrase("football-hear", "You hear shouts and a ball.")
	}
	return ""
}

func (b *Town) validFootball() error {
	return validateMatches(b.Football, b.OtherFootball, b.validateFootball)
}
func (b *Town) validateFootball(g *Kickabout) error {
	if g == nil {
		return nil
	}
	if (g.Phase != "ask" && g.Phase != "play") || g.Cell.FloorID == "" {
		return fmt.Errorf("invalid football")
	}
	ids := g.players()
	if len(ids) < 1 || len(ids) > footballPlayersMax {
		return fmt.Errorf("invalid football")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] || b.Entities[id].Kind != Actor {
			return fmt.Errorf("invalid football")
		}
		seen[id] = true
	}
	if g.Phase == "ask" && (g.Asked == "" || seen[g.Asked] || b.Entities[g.Asked].Kind != Actor || g.AskUntil <= 0) {
		return fmt.Errorf("invalid football")
	}
	if g.Phase == "play" {
		if len(ids) < 2 || len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 || g.sideOf(g.Ball) < 0 {
			return fmt.Errorf("invalid football")
		}
		if g.Left < 0 || g.Left > footballExchangesMax || g.Goals[0] < 0 || g.Goals[1] < 0 || g.Goals[0] > 12 || g.Goals[1] > 12 {
			return fmt.Errorf("invalid football")
		}
		if g.Began < 0 || g.Until < g.Began || g.Next < 0 {
			return fmt.Errorf("invalid football")
		}
	}
	return nil
}

func (b *Town) validFootballSkill(id string, e SpatialEntity) error {
	if e.FootballSkill == 0 && e.FootballSessions == 0 && e.FootballTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.FootballSkill < 1 || e.FootballSkill > maxStat || e.FootballSessions < 0 || e.FootballSessions >= b.sessionsFor(e.FootballSkill) || e.FootballTick < 0 {
		return fmt.Errorf("invalid football skill for %q", id)
	}
	return nil
}
