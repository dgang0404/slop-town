// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A little cricket on the sports field (the open ground at the far end of
// the street). A few people who know each other bowl and bat for a short
// while. Each ball is one sentence. The score is said once, at the end.
// There is no diagram.
//
// The player types cricket to start or join, and cricket no to turn an
// invitation down. go to the field walks there. Townsfolk start one on
// their own, in the evening or on a day off, when they are already on the
// field. Anyone asked can say no.
//
// How a ball goes depends on coordination, strength and a hidden cricket
// skill, and on the seed. A careful person usually blocks. An easygoing
// one usually swings. Either can still do the other. The words never give
// a number. A finished game practises the skill and counts once that day
// as friendly talk.

const ActionCricket ActionKind = "cricket"
const ActionGoField ActionKind = "go_field"

const (
	cricketBallsMin = 4
	cricketBallsMax = 8
)

var cricketPhraseIDs = []string{
	"cricket-start", "cricket-ask", "cricket-no", "cricket-refused", "cricket-join", "cricket-without",
	"cricket-bowl", "cricket-block", "cricket-run", "cricket-four", "cricket-six",
	"cricket-bowled", "cricket-catch", "cricket-end", "cricket-level", "cricket-hear",
	"fail-cricket", "field-head", "field-arrive", "field-already", "fail-field",
}

// CricketMatch is one game on the sports field.
type CricketMatch struct {
	Place    string
	Cell     CellPosition
	Sides    [2][]string
	Striker  string
	Bowler   string
	Began    int64
	Until    int64
	Next     int64
	Left     int
	Runs     [2]int
	Wickets  [2]int
	Phase    string // ask, play, over
	Asked    string
	AskUntil int64
	Practice bool
}

func (g *CricketMatch) clone() *CricketMatch {
	if g == nil {
		return nil
	}
	next := *g
	next.Sides[0] = append([]string(nil), g.Sides[0]...)
	next.Sides[1] = append([]string(nil), g.Sides[1]...)
	return &next
}

func (g *CricketMatch) players() []string {
	if g == nil {
		return nil
	}
	return append(append([]string(nil), g.Sides[0]...), g.Sides[1]...)
}

func (g *CricketMatch) sideOf(id string) int {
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

func (g *CricketMatch) add(id string) {
	if len(g.Sides[0]) <= len(g.Sides[1]) {
		g.Sides[0] = append(g.Sides[0], id)
		return
	}
	g.Sides[1] = append(g.Sides[1], id)
}

func (b *Town) inCricket(id string) bool {
	return teamOf(id, b.Cricket, b.OtherCricket) != nil
}

// onTheField names a kickabout at the far end of the street as the sports field.
func (b *Town) onTheField(place, line string) string {
	if place == "street" && line != "" && !strings.HasPrefix(line, "On the sports field") {
		return "On the sports field, " + line
	}
	return line
}

// sportsField is the open ground at the far end of the street.
func (b *Town) sportsField() (CellPosition, bool) {
	end := b.streetEnd()
	if end.FloorID == "" {
		return CellPosition{}, false
	}
	return end, true
}

func (b *Town) onField(id string) bool {
	end, ok := b.sportsField()
	return ok && b.Entities[id].Placement.Cell == end
}

func (b *Town) fieldOffered(id string) bool {
	if !b.footballFree(id, b.now) {
		return false
	}
	_, ok := b.sportsField()
	return ok && !b.onField(id)
}

func (b *Town) planField(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	end, ok := b.sportsField()
	if !ok {
		return spatialEffect{}, b.invalidRequest("fail-field", "There is no sports field here.")
	}
	if actor.Placement.Cell == end {
		return spatialEffect{}, b.invalidRequest("field-already", "You are already on the sports field.")
	}
	if bz := b.businessAt(actor.Placement.Cell); b.atHome(actor.Placement.Cell) || bz != nil && bz.FloorID != b.FloorID {
		return b.goOut(id, actor) // Out to the street first, then along it.
	}
	arrived := func(c CellPosition) bool { return c == end }
	next, dir, ok := b.routeStep(actor.Placement.Cell, arrived)
	if !ok {
		return spatialEffect{}, b.invalidRequest("fail-field", "There is no sports field here.")
	}
	walking := b.phrase("field-head", "You head for the sports field.")
	arriving := b.phrase("field-arrive", "You reach the sports field.")
	return b.walkTowards(id, actor, next, dir, walking, arriving, arrived(next))
}

func (b *Town) cricketOffered(id string) bool {
	if !b.onField(id) || !b.footballFree(id, b.now) {
		return false
	}
	g := b.cricketFor(id)
	if g != nil && g.Phase == "ask" && g.Asked == id {
		return true
	}
	if g != nil && g.Phase == "play" && g.sideOf(id) < 0 && len(g.players()) < footballPlayersMax {
		return b.footballFree(id, b.now)
	}
	if g != nil {
		return false
	}
	yes, _ := b.cricketAnswers(id, b.now, false)
	return len(yes) > 0
}

// cricketFor is the match this person can answer or join: an invitation to
// them first, then one with room, sooner with somebody they know.
func (b *Town) cricketFor(id string) *CricketMatch {
	var open *CricketMatch
	for _, g := range matches(b.Cricket, b.OtherCricket) {
		if g.Phase == "ask" && g.Asked == id {
			return g
		}
		if g.Phase != "play" || len(g.players()) >= footballPlayersMax {
			continue
		}
		if slices.ContainsFunc(g.players(), func(other string) bool { return b.knowsForTalk(id, other) }) {
			return g
		}
		if open == nil {
			open = g
		}
	}
	if g := b.Cricket; open == nil && g != nil && g.Phase == "ask" {
		return g
	}
	return open
}

func (b *Town) cricketCompany(id string, tick int64) []string {
	var ids []string
	for _, other := range b.footballCompany(id, tick) {
		if b.onField(other) || inReach(b.Entities[other].Placement.Cell, b.Entities[id].Placement.Cell) {
			ids = append(ids, other)
		}
	}
	return ids
}

func (b *Town) planCricket(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	g := b.cricketFor(id)
	if g != nil && g.Phase == "ask" && g.Asked == id {
		if body == "no" {
			return b.answerCricket(id, false)
		}
		if body != "" && body != "yes" && body != "cricket" {
			return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
		}
		return b.answerCricket(id, true)
	}
	if g != nil && g.Phase == "play" && g.sideOf(id) < 0 {
		return b.joinCricket(id, g)
	}
	if g != nil || body != "" {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
	}
	return b.offerCricket(id, b.now)
}

func (b *Town) offerCricket(id string, tick int64) (spatialEffect, *actionFailure) {
	if !b.onField(id) || !b.footballFree(id, tick) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
	}
	yes, refused := b.cricketAnswers(id, tick, false)
	if len(yes) == 0 {
		if len(refused) == 0 {
			return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
		}
		return b.cricketEffect(id, nil, strings.Join(refused, "\n")), nil
	}
	end, _ := b.sportsField()
	g := &CricketMatch{Place: "field", Cell: end}
	g.Sides[0] = []string{id}
	for _, other := range yes {
		g.add(other)
	}
	b.beginCricket(g, tick)
	return b.cricketEffect(id, g, strings.Join(append(refused, b.cricketOpening(g)), "\n")), nil
}

func (b *Town) cricketAnswers(id string, tick int64, askPlayer bool) (yes, refused []string) {
	player := b.playerID()
	for _, other := range b.footballAskOrder(id, b.cricketCompany(id, tick), tick) {
		if askPlayer && other == player || len(yes) >= footballPlayersMax-1 {
			continue
		}
		if !b.footballKnowsAll(other, append([]string{id}, yes...)) {
			continue
		}
		if !b.acceptsFootball(other, tick) {
			refused = append(refused, b.fillPhrase("cricket-refused", "{name} says, “Not this time.”", map[string]string{"name": capitalized(b.theName(other))}))
			continue
		}
		yes = append(yes, other)
	}
	return yes, refused
}

func (b *Town) answerCricket(id string, yes bool) (spatialEffect, *actionFailure) {
	g := b.Cricket.clone()
	if !yes {
		g.Asked, g.AskUntil = "", 0
		if len(g.players()) < 2 || len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 {
			g.Phase = "over"
			return b.cricketEffect(id, g, b.phrase("cricket-no", "Not this time.")), nil
		}
		b.beginCricket(g, b.now)
		return b.cricketEffect(id, g, b.phrase("cricket-without", "The game goes on without you.")), nil
	}
	if len(g.players()) >= footballPlayersMax || !b.onField(id) || !b.footballFree(id, b.now) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
	}
	g.add(id)
	b.beginCricket(g, b.now)
	return b.cricketEffect(id, g, b.fillPhrase("cricket-join", "{name} joins the game.", map[string]string{"name": b.theName(id)})), nil
}

func (b *Town) joinCricket(id string, g *CricketMatch) (spatialEffect, *actionFailure) {
	if g == nil || g.Phase != "play" || len(g.players()) >= footballPlayersMax || !b.onField(id) || !b.footballFree(id, b.now) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-cricket", "Nobody here is free for a game.")}
	}
	next := g.clone()
	next.add(id)
	if next.sideOf(next.Striker) < 0 {
		next.Striker = id
	}
	return b.cricketEffect(id, next, b.fillPhrase("cricket-join", "{name} joins the game.", map[string]string{"name": b.theName(id)})), nil
}

func (b *Town) beginCricket(g *CricketMatch, tick int64) {
	lead := g.Sides[0][0]
	minutes, n := b.footballLength(lead, tick)
	if n < cricketBallsMin {
		n = cricketBallsMin
	}
	if n > cricketBallsMax {
		n = cricketBallsMax
	}
	gap := minutes / n
	if gap < 1 {
		gap = 1
	}
	g.Phase = "play"
	g.Asked, g.AskUntil = "", 0
	g.Began, g.Until = tick, tick+int64(minutes)
	g.Next, g.Left = tick+int64(gap), n
	g.Practice = true
	if g.sideOf(g.Striker) < 0 {
		g.Striker = g.Sides[0][0]
	}
	if g.sideOf(g.Bowler) < 0 && len(g.Sides[1]) > 0 {
		g.Bowler = g.Sides[1][0]
	}
}

// cricketSwings is the bold shot. A careful batter usually blocks. An
// easygoing one usually swings. Either can still do the other.
func (b *Town) cricketSwings(id string, salt uint64) bool {
	return b.footballShoots(id, salt)
}

func (b *Town) cricketEdge(id string) (coord, strength, skill int) {
	e := b.Entities[id]
	coord, strength, skill = e.Coordination, e.Strength, e.CricketSkill
	if coord < 1 {
		coord = 1
	}
	if strength < 1 {
		strength = 1
	}
	return coord, strength, skill + b.BodyModifier(id, b.now)
}

func (b *Town) cricketKept(id string, salt uint64) bool {
	coord, _, skill := b.cricketEdge(id)
	return b.chance("cricket/keep/"+id, salt, uint64(100), int64(footballChance(28, 4, coord, skill, 18, 86)))
}

func (b *Town) cricketBoundary(id string, salt uint64) bool {
	_, strength, skill := b.cricketEdge(id)
	return b.chance("cricket/four/"+id, salt, uint64(100), int64(footballChance(16, 4, strength, skill, 10, 78)))
}

func (b *Town) cricketSix(id string, salt uint64) bool {
	_, strength, skill := b.cricketEdge(id)
	return b.chance("cricket/six/"+id, salt, uint64(100), int64(footballChance(8, 3, strength, skill, 4, 55)))
}

func (b *Town) cricketEffect(id string, g *CricketMatch, message string) spatialEffect {
	var payload EventPayload
	if g != nil {
		payload.Cricket = g
		payload.Body = message
	}
	return spatialEffect{kind: "cricket_played", payload: payload, message: message, entityID: id, entity: b.Entities[id]}
}

func (b *Town) cricketTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if b.inCricket(id) {
		return spatialEffect{}
	}
	if planned.kind != "" || b.Cricket != nil && b.Cricket.Phase == "ask" {
		return planned
	}
	return b.maybeStartCricket(id, tick)
}

func (b *Town) maybeStartCricket(id string, tick int64) spatialEffect {
	if !b.isTownsfolk(id) || !b.onField(id) || !b.footballFree(id, tick) || !b.footballTime(id, tick) {
		return spatialEffect{}
	}
	if !b.chance("cricket/gather/"+id, uint64(tick), uint64(1000), int64(b.cricketGatherChance(id))) {
		return spatialEffect{}
	}
	return b.gatherCricket(id, tick)
}

func (b *Town) cricketGatherChance(id string) int {
	chance := b.footballGatherChance(id) / 2
	if chance < 1 {
		chance = 1
	}
	return chance
}

func (b *Town) gatherCricket(id string, tick int64) spatialEffect {
	player := b.playerID()
	playerNear := b.onField(player) && b.footballFree(player, tick) && b.knowsForTalk(id, player)
	yes, _ := b.cricketAnswers(id, tick, true)
	if len(yes) == 0 && !playerNear {
		return spatialEffect{}
	}
	end, _ := b.sportsField()
	g := &CricketMatch{Place: "field", Cell: end, Sides: [2][]string{{id}, nil}}
	for _, other := range yes {
		g.add(other)
	}
	if playerNear {
		wait := int64(3 + seededSample(b.Seed, "cricket/wait/"+id, uint64(tick))%3)
		g.Phase, g.Asked, g.AskUntil = "ask", player, tick+wait
		return b.cricketEffect(id, g, b.phrase("cricket-ask", "Shall we play a little cricket?"))
	}
	if len(g.Sides[1]) == 0 {
		return spatialEffect{}
	}
	b.beginCricket(g, tick)
	return b.cricketEffect(id, g, b.cricketOpening(g))
}

// cricketOpening names the bowler and the batter, so the first line matches the balls that follow.
func (b *Town) cricketOpening(g *CricketMatch) string {
	return b.fillPhrase("cricket-start", "On the sports field, {name} bowls to {who}.", map[string]string{
		"name": b.theName(g.Bowler), "who": b.theName(g.Striker),
	})
}

func (b *Town) applyCricket(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	for _, match := range matches(b.Cricket, b.OtherCricket) {
		effect := b.dueCricket(match, clock.Tick())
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

func (b *Town) dueCricket(g *CricketMatch, tick int64) spatialEffect {
	if g == nil {
		return spatialEffect{}
	}
	if g.Phase == "ask" && tick >= g.AskUntil {
		return b.missedCricket(tick)
	}
	if g.Phase != "play" || tick < g.Next {
		return spatialEffect{}
	}
	return b.cricketBall(g.clone(), tick)
}

func (b *Town) missedCricket(tick int64) spatialEffect {
	g := b.Cricket.clone()
	g.Asked, g.AskUntil = "", 0
	if len(g.players()) < 2 || len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 {
		g.Phase = "over"
		return b.cricketEffect(g.Sides[0][0], g, "")
	}
	b.beginCricket(g, tick)
	return b.cricketEffect(g.Sides[0][0], g, b.phrase("cricket-without", "The game goes on without you."))
}

func (b *Town) cricketBall(g *CricketMatch, tick int64) spatialEffect {
	if g.Striker == "" || g.sideOf(g.Striker) < 0 || g.Bowler == "" || g.sideOf(g.Bowler) < 0 {
		return b.finishCricket(g, tick, "")
	}
	batSide := g.sideOf(g.Striker)
	salt := uint64(tick)
	bowl := b.fillPhrase("cricket-bowl", "{name} bowls to {other}.", map[string]string{
		"name": b.theName(g.Bowler), "other": b.theName(g.Striker),
	})
	var line string
	switch {
	case !b.cricketSwings(g.Striker, salt):
		if b.cricketKept(g.Striker, salt) {
			line = bowl + " " + b.fillPhrase("cricket-block", "{other} blocks it.", map[string]string{"other": b.theName(g.Striker)})
		} else {
			g.Wickets[batSide]++
			line = bowl + " " + b.fillPhrase("cricket-bowled", "{other} is bowled.", map[string]string{"other": b.theName(g.Striker)})
			b.cricketNextBatter(g)
		}
	case b.cricketSix(g.Striker, salt) && b.cricketBoundary(g.Striker, salt+1):
		g.Runs[batSide] += 6
		line = bowl + " " + b.phrase("cricket-six", "The ball goes for six.")
	case b.cricketBoundary(g.Striker, salt):
		g.Runs[batSide] += 4
		line = bowl + " " + b.phrase("cricket-four", "The ball runs away for four.")
	case b.cricketKept(g.Striker, salt):
		g.Runs[batSide]++
		line = bowl + " " + b.fillPhrase("cricket-run", "{other} takes a run.", map[string]string{"other": b.theName(g.Striker)})
	default:
		g.Wickets[batSide]++
		line = bowl + " " + b.fillPhrase("cricket-catch", "{name} catches it.", map[string]string{"name": b.theName(g.Bowler)})
		b.cricketNextBatter(g)
	}
	g.Left--
	if g.Left <= 0 || tick >= g.Until || g.Striker == "" {
		return b.finishCricket(g, tick, line)
	}
	step := int64(1)
	if g.Left > 0 && g.Until > tick {
		step = (g.Until - tick) / int64(g.Left)
		if step < 1 {
			step = 1
		}
	}
	g.Next = tick + step
	return b.cricketEffect(g.Bowler, g, line)
}

func (b *Town) cricketNextBatter(g *CricketMatch) {
	side := g.sideOf(g.Striker)
	if side < 0 {
		g.Striker = ""
		return
	}
	for _, id := range g.Sides[side] {
		if id != g.Striker {
			g.Striker = id
			return
		}
	}
	// With one batter on a side, a wicket hands the bat to the bowler.
	g.Striker, g.Bowler = g.Bowler, g.Striker
}

func (b *Town) finishCricket(g *CricketMatch, tick int64, line string) spatialEffect {
	g.Phase = "over"
	g.Left = 0
	end := b.cricketScore(g)
	if line != "" {
		end = line + " " + end
	}
	return b.cricketEffect(g.Bowler, g, end)
}

func (b *Town) cricketScore(g *CricketMatch) string {
	if g.Runs[0] == g.Runs[1] {
		return b.fillPhrase("cricket-level", "The game ends level, {score} each.", map[string]string{"score": strconv.Itoa(g.Runs[0])})
	}
	ahead := 0
	if g.Runs[1] > g.Runs[0] {
		ahead = 1
	}
	return b.fillPhrase("cricket-end", "The game ends with {who} ahead, {score}.", map[string]string{
		"who":   b.footballNames(g.Sides[ahead]),
		"score": strconv.Itoa(g.Runs[ahead]) + " to " + strconv.Itoa(g.Runs[1-ahead]),
	})
}

func (b *Town) installCricket(g *CricketMatch, tick int64) {
	if g == nil {
		return
	}
	saved := g.clone()
	if saved.Phase == "over" {
		if saved.Practice {
			for _, id := range saved.players() {
				b.practiseCricket(id, tick)
			}
			b.cricketWarmth(saved, tick)
		}
	}
	b.Cricket, b.OtherCricket = recordMatch(b.Cricket, b.OtherCricket, saved, saved.Phase)
}

func (b *Town) practiseCricket(id string, tick int64) {
	e := b.Entities[id]
	if e.Kind != Actor {
		return
	}
	if e.CricketSkill == 0 {
		e.CricketSkill = 1
	}
	b.Entities[id] = e
	e = b.Entities[id]
	b.practice(&e.CricketSkill, &e.CricketSessions, &e.CricketTick, maxStat, tick)
	b.Entities[id] = e
}

func (b *Town) cricketWarmth(g *CricketMatch, tick int64) {
	for _, a := range g.players() {
		for _, c := range g.players() {
			if a == c || b.Entities[a].Kind != Actor || b.Entities[c].Kind != Actor {
				continue
			}
			b.chatWarmth(Event{
				ActorID: a, Tick: tick,
				Payload: EventPayload{Target: c, Dialogue: Exchange{Statement: SpeechLine{Intent: "chat", Topic: "cricket"}}},
			})
		}
	}
}

func (b *Town) cricketHeard(viewer string, e Event) string {
	g := e.Payload.Cricket
	if e.Kind != "cricket_played" || g == nil || e.Payload.Body == "" {
		return ""
	}
	if g.Asked == viewer || g.sideOf(viewer) >= 0 && (b.Entities[viewer].Placement.Cell == g.Cell || inReach(b.Entities[viewer].Placement.Cell, g.Cell)) {
		return e.Payload.Body
	}
	if b.footballSees(e.Scope, viewer, &Kickabout{Cell: g.Cell, Sides: g.Sides}) {
		return e.Payload.Body
	}
	if b.withinEarshot(viewer, g.Cell, footballHearReach) {
		return b.phrase("cricket-hear", "You hear a bat and a ball.")
	}
	return ""
}

func (b *Town) validCricket() error {
	return validateMatches(b.Cricket, b.OtherCricket, b.validateCricket)
}
func (b *Town) validateCricket(g *CricketMatch) error {
	if g == nil {
		return nil
	}
	if (g.Phase != "ask" && g.Phase != "play") || g.Cell.FloorID == "" {
		return fmt.Errorf("invalid cricket")
	}
	ids := g.players()
	if len(ids) < 1 || len(ids) > footballPlayersMax {
		return fmt.Errorf("invalid cricket")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] || b.Entities[id].Kind != Actor {
			return fmt.Errorf("invalid cricket")
		}
		seen[id] = true
	}
	if g.Phase == "play" && (len(g.Sides[0]) == 0 || len(g.Sides[1]) == 0 || g.Left < 0 || g.Left > cricketBallsMax) {
		return fmt.Errorf("invalid cricket")
	}
	return nil
}

func (b *Town) validCricketSkill(id string, e SpatialEntity) error {
	if e.CricketSkill == 0 && e.CricketSessions == 0 && e.CricketTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.CricketSkill < 1 || e.CricketSkill > maxStat || e.CricketSessions < 0 || e.CricketSessions >= b.sessionsFor(e.CricketSkill) || e.CricketTick < 0 {
		return fmt.Errorf("invalid cricket skill for %q", id)
	}
	return nil
}
