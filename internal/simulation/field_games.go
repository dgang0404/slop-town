// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
)

var fieldIDs = []string{"sport-archery", "sport-rounders", "sport-hockey", "arrow-hit", "arrow-miss", "run-full", "run-half", "run-out", "run-caught", "shot-wide", "shot-saved", "shot-goal", "run-empty", "field-solo", "field-winner", "field-level"}

func shortFieldGame(name string) bool {
	_, court := courtSportOf(name) // court_sports.go
	return court || name == "baseball" || name == gridironName || name == "rounders" || name == "hockey" || name == "archery"
}

// hasFieldGames reports whether the town was made with these games. An
// older save has neither their words nor their rules.
func (b *Town) hasFieldGames() bool { return b.Phrases["sport-archery"] != "" }

func (g Contest) fieldChoices() []string {
	var moves []string
	switch g.Name {
	case "archery":
		moves = []string{"hold steady", "aim for gold"}
	case "hockey":
		moves = []string{"shoot left", "shoot right"}
		if g.Round%2 != 0 {
			moves = []string{"guard left", "guard right"}
		}
	case "rounders":
		moves = []string{"stop at second", "run for fourth"}
		if g.Round%2 != 0 {
			moves = []string{"throw to second", "throw to fourth"}
		}
	}
	return append(moves, "leave game")
}

// A round is one delivery, penalty or arrow. For paired play the sides
// alternate. Rounders scores are stored in half-rounders.
func (g Contest) fieldLimit() int {
	turns := g.Goal
	if g.Players[1] != "" {
		turns *= 2
	}
	return turns
}

func (g Contest) validField() bool {
	if g.Turn != 0 || g.Round >= g.fieldLimit() || g.Goal < 1 {
		return false
	}
	top := 1
	switch g.Name {
	case "archery":
		top = 10
	case "rounders":
		top = 2
	}
	for i, points := range g.Score {
		taken := (g.Round + 1 - i) / 2
		if g.Players[1] == "" {
			taken = g.Round
			if i == 1 {
				taken = 0
			}
		}
		if points < 0 || points > top*taken {
			return false
		}
	}
	return true
}

func (b *Town) fieldLength(name string) int {
	if s, ok := courtSportOf(name); ok {
		return s.to
	}
	switch name {
	case "archery":
		return 3 * b.number(seededNumber{"archery/ends", 1, 2})
	case "baseball":
		return 2 // Innings: a short game, a pitch a turn.
	case gridironName:
		return b.number(seededNumber{"gridiron/drives", 2, 3}) // Turns with the ball each.
	case "hockey":
		return 5 // Five attempts per side in a shoot-out.
	default:
		return b.number(seededNumber{"rounders/deliveries", 3, 6})
	}
}

func (b *Town) fieldTurn(g *Contest, move string, salt uint64) string {
	side := (g.Round - 1) % 2
	if g.Players[1] == "" {
		side = 0
	}
	id, other := g.Players[side], g.Players[1-side]
	second := func(who string) bool {
		if who == b.playerID() && move != "" {
			before := *g
			before.Round--
			return move == before.fieldChoices()[1]
		}
		e := b.Entities[who]
		return b.check(g.Name+"/choice/"+who, salt, b.rangeFor("choice/"+who, 9, 12), modifier(e.Outgoing)-modifier(e.Careful))
	}
	edge := func(who string) int {
		return modifier(b.Entities[who].Coordination) + b.eye(who) + b.sportEdge(g.Name, who)
	}
	roll := func(key, who string, bonus int) bool {
		return b.check(g.Name+"/"+key+"/"+who, salt, b.rangeFor(g.Name+"/"+key, 8, 13), edge(who), bonus)
	}
	vars := map[string]string{"who": capitalized(b.sportName(id))}
	line := func(key string) string {
		return b.lineAt(key, "", vars, wordMoment{person: id, key: fmt.Sprint(g.Started, "/", g.Round), tick: b.now})
	}
	attack := second(id)
	result := ""
	switch g.Name {
	case "archery":
		low, high, penalty := 1, 8, 0
		if attack {
			low, high, penalty = 7, 10, -b.rangeFor("gold/"+id, 2, 4)
		}
		result = "arrow-miss"
		if roll("arrow", id, penalty) {
			points := low + int(seededSample(b.Seed, "ring/"+id, salt)%uint64(high-low+1))
			g.Score[side] += points
			vars["points"] = strconv.Itoa(points)
			result = "arrow-hit"
		}
	case "hockey":
		result = "shot-wide"
		if roll("shot", id, 0) {
			if attack == second(other) && roll("save", other, 0) {
				result = "shot-saved"
			} else {
				result = "shot-goal"
				g.Score[side]++
			}
		}
	case "rounders":
		hit := roll("bat", id, 0)
		fourth := second(other)
		switch {
		case hit && roll("catch", other, -b.rangeFor("catch/"+other, 4, 7)):
			result = "run-caught"
		case (!fourth || attack) && roll("stump", other, -modifier(b.Entities[id].Strength)):
			result = "run-out"
		case hit && attack:
			g.Score[side] += 2
			result = "run-full"
		case hit || attack:
			g.Score[side]++
			result = "run-half"
		default:
			result = "run-empty"
		}
	}
	text := line(result)
	g.Done = g.Round == g.fieldLimit()
	if !g.Done {
		return text
	}
	score := func(n int) string {
		if g.Name == "rounders" {
			return strconv.FormatFloat(float64(n)/2, 'f', -1, 64)
		}
		return strconv.Itoa(n)
	}
	vars["left"], vars["right"] = score(g.Score[0]), score(g.Score[1])
	if g.Players[1] == "" {
		return text + " " + line("field-solo")
	}
	winner := 0
	if g.Score[1] > g.Score[0] {
		winner = 1
	}
	vars["winner"] = b.sportName(g.Players[winner])
	ending := "field-winner"
	if g.Score[0] == g.Score[1] {
		ending = "field-level"
	}
	return text + " " + line(ending)
}

// A free evening sometimes includes a visit to the field. The window is
// stable for the day and still leaves time to walk there or miss a match.
func (b *Town) fieldVisit(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	minute := int(b.ClockMinute(tick))
	if minute < footballEveningFrom || minute >= footballEveningUntil || e.TripKind != "" || e.VisitUntil > tick || e.SmallTalkWith != "" || b.sportDuty(id, tick) || b.inFootball(id) || !b.footballFree(id, tick) || b.exhausted(e) || e.needsToilet(tick) {
		return spatialEffect{}, false
	}
	day := townDay(tick)
	// Keep existing plans and leave room to recover after a draining day.
	if b.wornOut(e) || e.Outing != "" && e.OutingDay == day && e.VisitedDay < day {
		return spatialEffect{}, false
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return spatialEffect{}, false
	}
	if !b.check("field/visit/"+id, uint64(day), b.numberOf(id, seededNumber{"field interest", 10, 15}), modifier(e.Outgoing), modifier(e.Curious), b.BodyModifier(id, tick)) {
		return spatialEffect{}, false
	}
	from := footballEveningFrom + int(seededSample(b.Seed, "field/when/"+id, uint64(day))%tripSpread)
	if minute < from || minute >= from+b.numberOf(id, seededNumber{"field stay", tripStayMin, tripStayMax}) {
		return spatialEffect{}, false
	}
	if b.onField(id) {
		return spatialEffect{}, true
	}
	at := e.Placement.Cell
	if !b.inPlace(at, b.StreetID) && b.homeAt(at) != b.homeOf(id) {
		return spatialEffect{}, false
	}
	effect, failure := b.planField(id, e)
	return effect, failure == nil
}

func (b *Town) offersFieldGame(id, name string, tick int64) bool {
	if !b.hasFieldGames() || !b.footballTime(id, tick) || !b.sportFree(id, name, tick) {
		return false
	}
	e := b.Entities[id]
	return b.check("field/offer/"+name+"/"+id, uint64(tick), b.numberOf(id, seededNumber{"field offer " + name, 17, 20}), modifier(e.Outgoing), modifier(e.Curious), b.BodyModifier(id, tick))
}
