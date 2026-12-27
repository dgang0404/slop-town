// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Court sports (owner, 24 December 2026: "one shared engine, with each sport
// as data"). One side has the ball and picks a play, the other picks how to
// meet it, and each is a check on their own stats and practice. Reading the
// play right helps a good deal. In a rally sport a play that's met comes
// back, and the other side has it; at a hoop it's lost, and so is the ball
// after a score or a miss. A new sport of either kind is a row in
// courtSports and its words. They're played on the sports field, by the same
// rules for the player and everyone else.

// courtPlay is a play, and how whoever meets it stands for it.
type courtPlay struct {
	move, said  string
	guard       string
	strong      bool // Goes by strength, not only by coordination.
	need, worth int  // Harder by this much; worth this many points.
}

type courtSport struct {
	name      string
	words     string // Whose word lists tell it: court, hoop, wall or ring.
	to, clear int    // Points to win, and clear by how many.
	most      int    // First to this wins, clear or not.
	rally     bool   // A play that's met comes back.
	wins      bool   // Whoever wins the point has the next ball; or else it goes by turns.
	first     []courtPlay
	then      []courtPlay // After the first of a rally.
}

var courtSports = []courtSport{
	{name: "tennis", words: "court", to: 7, clear: 2, most: 11, rally: true,
		first: []courtPlay{{move: "serve wide", said: "a serve out wide", guard: "stand out wide", need: 1, worth: 1},
			{move: "serve down the middle", said: "a serve down the middle", guard: "stand in the middle", strong: true, worth: 1}},
		then: []courtPlay{{move: "drive it deep", said: "deep to the back line", guard: "stay back", strong: true, worth: 1},
			{move: "drop it short", said: "a drop shot", guard: "come forward", need: 1, worth: 1}}},
	{name: "badminton", words: "court", to: 11, clear: 2, most: 15, rally: true, wins: true,
		first: []courtPlay{{move: "serve long", said: "a long high serve", guard: "stand back", worth: 1},
			{move: "serve short", said: "a serve that just clears the net", guard: "stand in", need: 1, worth: 1}},
		then: []courtPlay{{move: "smash it", said: "a smash", guard: "stay low for a smash", strong: true, need: 1, worth: 1},
			{move: "tip it over", said: "a tip over the net", guard: "move up to the net", worth: 1}}},
	{name: "basketball", words: "hoop", to: 11, clear: 1, most: 12,
		first: []courtPlay{{move: "drive to the basket", said: "a run at the basket", guard: "hang back", strong: true, worth: 1},
			{move: "shoot from distance", said: "a long shot", guard: "press close", need: 3, worth: 2}}},
	{name: "volleyball", words: "court", to: 11, clear: 2, most: 15, rally: true, wins: true,
		first: []courtPlay{{move: "serve it hard", said: "a hard overarm serve", guard: "wait near the back", strong: true, need: 1, worth: 1},
			{move: "float the serve", said: "a slow floating serve", guard: "wait halfway", worth: 1}},
		then: []courtPlay{{move: "spike it", said: "a spike", guard: "jump to block", strong: true, need: 1, worth: 1},
			{move: "push it over the top", said: "a soft push over the top", guard: "hang back to dig", worth: 1}}},
	{name: "squash", words: "wall", to: 9, clear: 2, most: 13, rally: true, wins: true,
		first: []courtPlay{{move: "lob the serve", said: "a high serve into the back corner", guard: "watch the corner", need: 1, worth: 1},
			{move: "serve it low and hard", said: "a low hard serve", guard: "stand off the wall", strong: true, worth: 1}},
		then: []courtPlay{{move: "hit it down the wall", said: "tight down the side wall", guard: "cover the side", strong: true, worth: 1},
			{move: "play it soft at the front", said: "a soft one that dies at the front", guard: "move up the court", need: 1, worth: 1}}},
	{name: "netball", words: "ring", to: 7, clear: 1, most: 7,
		first: []courtPlay{{move: "step in and shoot", said: "a step in and a shot", guard: "stand tall under the ring", worth: 1},
			{move: "lean back and shoot", said: "a high shot, leaning back", guard: "reach over the shot", need: 1, worth: 1}}},
}

// CourtPlay is where a point has got to.
type CourtPlay struct {
	Side  int `json:",omitempty"` // Who has the ball.
	Shots int `json:",omitempty"` // How often it's come back.
}

var courtIDs = []string{"sport-tennis", "sport-badminton", "sport-basketball", "sport-volleyball", "sport-squash", "sport-netball", "words-court_point", "words-court_fault", "words-court_back",
	"words-hoop_score", "words-hoop_miss", "words-hoop_stop",
	"words-wall_point", "words-wall_fault", "words-wall_back", "words-ring_score", "words-ring_miss", "words-ring_stop", "court-score"}

func courtSportOf(name string) (courtSport, bool) {
	i := slices.IndexFunc(courtSports, func(s courtSport) bool { return s.name == name })
	if i < 0 {
		return courtSport{}, false
	}
	return courtSports[i], true
}

func (s courtSport) plays(shots int) []courtPlay {
	if shots > 0 && len(s.then) > 0 {
		return s.then
	}
	return s.first
}

// courtChoices are the player's, who's side 0.
func (g Contest) courtChoices(side int) []string {
	s, _ := courtSportOf(g.Name)
	var out []string
	for _, p := range s.plays(g.Court.Shots) {
		if g.Court.Side == side {
			out = append(out, p.move)
		} else {
			out = append(out, p.guard)
		}
	}
	return append(out, "leave game")
}

func (s courtSport) won(score [2]int) bool {
	most, least := max(score[0], score[1]), min(score[0], score[1])
	return most >= s.to && most-least >= s.clear || most >= s.most
}

func (g Contest) validCourt() bool {
	s, ok := courtSportOf(g.Name)
	return ok && g.Turn == 0 && g.Goal == s.to && g.Court.Side >= 0 && g.Court.Side <= 1 && g.Court.Shots >= 0 && g.Court.Shots <= g.Round && (s.rally || g.Court.Shots == 0) &&
		g.Score[0] >= 0 && g.Score[1] >= 0 && !s.won(g.Score) && (g.Score[0]+g.Score[1]+1)/2 <= g.Round && g.Players[1] != ""
}

// courtTurn is one play and how it's met.
func (b *Town) courtTurn(g *Contest, move string, salt uint64) string {
	s, _ := courtSportOf(g.Name)
	side, plays := g.Court.Side, s.plays(g.Court.Shots)
	id, other := g.Players[side], g.Players[1-side]
	picks := func(who string, seat int, lean int) int {
		if who == b.playerID() && move != "" {
			return max(0, slices.Index(g.courtChoices(seat), move))
		}
		if b.check(g.Name+"/pick/"+who, salt, 11, lean) {
			return 1
		}
		return 0
	}
	them, foe := b.Entities[id], b.Entities[other]
	at := picks(id, side, modifier(them.Careful)-modifier(them.Strength))
	met := picks(other, 1-side, b.eye(other)*(2*at-1)) // A sharp eye leans the right way.
	play := plays[at]
	stat := modifier(them.Coordination)
	if play.strong {
		stat = (stat + modifier(them.Strength) + 1) / 2
	}
	makes := b.check(g.Name+"/play/"+id, salt, b.number(seededNumber{"court/play", 6, 8})+play.need, stat, b.courtEdge(g.Name, id))
	reads := -b.number(seededNumber{"court/wrong", 2, 4})
	if met == at {
		reads = b.number(seededNumber{"court/right", 3, 5})
	}
	stops := makes && b.check(g.Name+"/meet/"+other, salt, b.number(seededNumber{"court/meet", 10, 12}), modifier(foe.Coordination), b.eye(other), b.courtEdge(g.Name, other), reads)

	list, scorer, points := "", -1, 0
	switch {
	case s.rally && !makes:
		list, scorer, points = s.words+"_fault", 1-side, 1
	case s.rally && stops:
		list = s.words + "_back"
	case s.rally:
		list, scorer, points = s.words+"_point", side, play.worth
	case !makes:
		list = s.words + "_miss"
	case stops:
		list = s.words + "_stop"
	default:
		list, scorer, points = s.words+"_score", side, play.worth
	}
	vars := map[string]string{"Who": capitalized(b.sportName(id)), "play": play.said, "other": b.sportName(other)}
	said := b.pickWord(list, fmt.Sprint(g.Name, "/", g.Started, "/", g.Round))
	text := strings.TrimSpace(fillVars(said, vars))
	switch {
	case scorer >= 0:
		g.Score[scorer] += points
		g.Court.Shots = 0
		switch total := g.Score[0] + g.Score[1]; {
		case !s.rally:
			g.Court.Side = 1 - side
		case s.wins:
			g.Court.Side = scorer
		default:
			g.Court.Side = (total + 1) / 2 % 2 // One serve, and then two each by turns.
		}
		score := map[string]string{"left": fmt.Sprint(g.Score[0]), "right": fmt.Sprint(g.Score[1])}
		text += " " + b.fillPhrase("court-score", "{left} to {right}.", score)
	case s.rally:
		g.Court.Side, g.Court.Shots = 1-side, g.Court.Shots+1
	default:
		g.Court.Side = 1 - side
	}
	if g.Done = s.won(g.Score); !g.Done {
		return text
	}
	winner := 0
	if g.Score[1] > g.Score[0] {
		winner = 1
	}
	return text + " " + b.lineAt("field-winner", "", map[string]string{"winner": b.sportName(g.Players[winner]), "left": fmt.Sprint(g.Score[0]), "right": fmt.Sprint(g.Score[1])},
		wordMoment{person: id, key: fmt.Sprint(g.Started, "/", g.Round), tick: b.now})
}

// courtEdge is what practice adds to one play. A game is many plays, so half
// of it is plenty: a little more practice wins more often, not always.
func (b *Town) courtEdge(name, id string) int { return (b.sportEdge(name, id) + 1) / 2 }

// courtRows draws it: the two sides, the net or the hoop, and the ball.
func (g Contest) courtRows(marks [2]string) []string {
	ball := func(side int) string {
		if g.Court.Side == side {
			return markBall
		}
		return "."
	}
	if s, _ := courtSportOf(g.Name); !s.rally {
		has, guards := marks[g.Court.Side], marks[1-g.Court.Side]
		return []string{". . . ( ) . . .", ". . . " + guards + " . . . .", ". . . . . . . .", ". . . " + has + " " + markBall + " . . ."}
	}
	if s, _ := courtSportOf(g.Name); s.words == "wall" { // Both face the same wall.
		return []string{"= = = = = = = = =", "| . . . . . . . |", "| . " + marks[0] + " " + ball(0) + " . " + ball(1) + " " + marks[1] + " . |", "| . . . . . . . |", "| . . . . . . . |"}
	}
	near, far := 0, 1
	if marks[1] == markYou {
		near, far = 1, 0
	}
	return []string{"| . . . " + marks[far] + " . . . |", "| . . . " + ball(far) + " . . . |", "= = = = = = = = =", "| . . . " + ball(near) + " . . . |", "| . . . " + marks[near] + " . . . |"}
}
