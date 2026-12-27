// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// American football, one against one on the sports field (owner, 24 December
// 2026). Each has the ball by turns, fifty yards from the line, with four
// downs to make every ten. Whoever has it picks a play and the other picks
// what to be ready for, neither knowing the other's; being ready for the
// right one helps a good deal. Over the line is six, and one more for the
// kick after. A kick from further out is three.
const (
	downsMost   = 4
	downYards   = 10
	driveFrom   = 50
	fieldYards  = 100
	touchdown   = 6
	fieldGoal   = 3
	kickBehind  = 17 // Yards behind the line of play a kick at goal is taken from.
	kickWorth   = 38 // From this near, a townsperson out of downs would sooner kick.
	kickAsAPlay = 3  // Its place among the plays.
)

// gridPlay is a play, what's ready for it, and what it makes.
type gridPlay struct {
	move, said, ready string
	strong            bool // Goes by strength too.
	need              int  // Harder by this much.
	least, most       int  // Yards when it works,
	short             int  // and at most when it doesn't.
	thrown            bool // May be caught by the other side.
}

var gridPlays = []gridPlay{
	{move: "run up the middle", said: "a run up the middle", ready: "crowd the line", strong: true, least: 3, most: 9, short: 2},
	{move: "throw it short", said: "a short throw", ready: "cover the short throw", need: 1, least: 5, most: 13, thrown: true},
	{move: "throw it long", said: "a long throw", ready: "hang back for the long one", need: 5, least: 18, most: 40, thrown: true},
	{move: "kick for goal"},
}

// Drive is how a turn with the ball stands.
type Drive struct {
	Done   int `json:",omitempty"` // Turns with the ball finished, by both.
	Down   int `json:",omitempty"` // From nought.
	Made   int `json:",omitempty"` // Yards of the ten; below nought if they've gone back.
	Gained int `json:",omitempty"` // Yards from where they started.
}

var gridironIDs = []string{"sport-american-football", "words-grid_gain", "words-grid_none", "words-grid_loss", "words-grid_dropped", "words-grid_taken", "words-grid_over",
	"words-grid_kick_good", "words-grid_kick_wide", "grid-extra", "grid-extra-missed", "grid-first", "grid-downs", "grid-where", "grid-change"}

const gridironName = "american-football"

func (d Drive) toLine() int { return driveFrom - d.Gained }

func (g Contest) gridironChoices(side int) []string {
	var out []string
	for i, p := range gridPlays {
		if g.Drive.Done%2 == side {
			out = append(out, p.move)
		} else if i != kickAsAPlay {
			out = append(out, p.ready)
		}
	}
	return append(out, "leave game")
}

func (g Contest) validGridiron() bool {
	d := g.Drive
	if g.Turn != 0 || g.Players[1] == "" || g.Goal < 1 || d.Done < 0 || d.Done >= 2*g.Goal || d.Down < 0 || d.Down >= downsMost || d.Made >= downYards || d.toLine() < 1 || d.toLine() >= fieldYards || g.Round < d.Done+d.Down {
		return false
	}
	for i, n := range g.Score {
		if n < 0 || n > (touchdown+1)*((d.Done+1-i)/2) {
			return false
		}
	}
	return true
}

// gridironTurn is one play.
func (b *Town) gridironTurn(g *Contest, move string, salt uint64) string {
	d := &g.Drive
	side := d.Done % 2
	id, other := g.Players[side], g.Players[1-side]
	them, foe := b.Entities[id], b.Entities[other]
	edge := func(who string) int { return b.courtEdge(g.Name, who) }
	draw := func(key string, least, most int) int {
		return least + int(seededSample(b.Seed, "gridiron/"+key+"/"+id, salt)%uint64(most-least+1))
	}

	at := draw("play", 0, 1)
	if need := downYards - d.Made; need > 6 && b.check("gridiron/long/"+id, salt, b.rangeFor("long/"+id, 11, 15), modifier(them.Outgoing), -modifier(them.Careful)) {
		at = 2
	} else if d.Down == downsMost-1 && need > 2 && d.toLine() <= kickWorth {
		at = kickAsAPlay
	}
	if id == b.playerID() && move != "" {
		at = max(0, slices.Index(g.gridironChoices(side), move))
	}
	ready := int(seededSample(b.Seed, "gridiron/ready/"+other, salt) % 3)
	if d.Made >= downYards-3 && b.check("gridiron/guess/"+other, salt, 10, b.eye(other)) {
		ready = 0 // Only a little to go: a run, most likely.
	}
	if other == b.playerID() && move != "" {
		ready = max(0, slices.Index(g.gridironChoices(1-side), move))
	}

	play := gridPlays[at]
	vars := map[string]string{"Who": capitalized(b.sportName(id)), "other": b.sportName(other), "play": play.said}
	say := func(list string) string {
		return strings.TrimSpace(fillVars(b.pickWord(list, fmt.Sprint(g.Started, "/", g.Round)), vars))
	}
	var text []string
	over := false // This turn with the ball.
	if at == kickAsAPlay {
		over = true
		vars["yards"] = fmt.Sprint(d.toLine() + kickBehind)
		if b.check("gridiron/kick/"+id, salt, (d.toLine()+kickBehind)/3, modifier(them.Strength), modifier(them.Coordination), edge(id)) {
			g.Score[side] += fieldGoal
			text = append(text, say("grid_kick_good"))
		} else {
			text = append(text, say("grid_kick_wide"))
		}
	} else {
		stat := modifier(them.Coordination)
		if play.strong {
			stat = (stat + modifier(them.Strength) + 1) / 2
		}
		reads := b.number(seededNumber{"gridiron/open", 1, 3})
		if ready == at {
			reads = -b.number(seededNumber{"gridiron/read", 4, 6})
		}
		works := b.check("gridiron/works/"+id, salt, b.number(seededNumber{"gridiron/works", 8, 10})+play.need, stat, edge(id), -modifier(foe.Coordination), -edge(other), reads)
		switch {
		case works:
			yards := min(d.toLine(), draw("yards", play.least, play.most))
			vars["yards"] = fmt.Sprint(yards)
			d.Gained, d.Made = d.Gained+yards, d.Made+yards
			if d.toLine() > 0 {
				text = append(text, say("grid_gain"))
				break
			}
			over = true
			g.Score[side] += touchdown
			text = append(text, say("grid_over"))
			if b.check("gridiron/extra/"+id, salt, 6, modifier(them.Coordination), edge(id)) {
				g.Score[side]++
				text = append(text, b.phrase("grid-extra", "The kick after goes over for one more."))
			} else {
				text = append(text, b.phrase("grid-extra-missed", "The kick after goes wide."))
			}
		case play.thrown && ready == at && b.check("gridiron/taken/"+other, salt, b.number(seededNumber{"gridiron/taken", 13, 15}), b.eye(other), modifier(foe.Coordination), edge(other)):
			over = true
			text = append(text, say("grid_taken"))
		case play.thrown:
			text = append(text, say("grid_dropped"))
		default:
			yards := min(draw("short", -2, play.short), d.toLine()-1) // Stopped short of the line.
			d.Gained, d.Made = d.Gained+yards, d.Made+yards
			vars["yards"] = fmt.Sprint(max(yards, -yards))
			text = append(text, say([]string{"grid_loss", "grid_none", "grid_gain"}[1+min(1, max(-1, yards))]))
		}
	}
	if !over {
		if d.Down++; d.Made >= downYards {
			d.Down, d.Made = 0, 0
			text = append(text, b.phrase("grid-first", "That's the ten: four more downs."))
		}
		if over = d.Down == downsMost; over {
			text = append(text, b.phrase("grid-downs", "Out of downs."))
		} else {
			text = append(text, b.fillPhrase("grid-where", "Down {down}, {need} to make, {line} to the line.", map[string]string{"down": fmt.Sprint(d.Down + 1), "need": fmt.Sprint(min(downYards-d.Made, d.toLine())), "line": fmt.Sprint(d.toLine())}))
		}
	}
	if over {
		*d = Drive{Done: d.Done + 1}
	}
	score := map[string]string{"left": fmt.Sprint(g.Score[0]), "right": fmt.Sprint(g.Score[1])}
	if g.Done = d.Done == 2*g.Goal; !g.Done {
		if over {
			text = append(text, b.fillPhrase("grid-change", "The ball changes hands. {left} to {right}.", score))
		}
		return strings.Join(text, " ")
	}
	ending := "field-winner"
	switch {
	case g.Score[0] == g.Score[1]:
		ending = "field-level"
	case g.Score[0] > g.Score[1]:
		score["winner"] = b.sportName(g.Players[0])
	default:
		score["winner"] = b.sportName(g.Players[1])
	}
	return strings.Join(text, " ") + " " + b.lineAt(ending, "", score, wordMoment{person: id, key: fmt.Sprint(g.Started, "/", g.Round), tick: b.now})
}

// gridironRows draws the field from the ball to the line, five yards a mark.
func (g Contest) gridironRows(marks [2]string) []string {
	d := g.Drive
	side := d.Done % 2
	const across = 11
	at := min(across-1, max(0, d.Gained/5))
	row := make([]string, across+1)
	for i := range row {
		row[i] = "."
	}
	row[at], row[at+1] = marks[side]+markBall, marks[1-side]
	has := "Your ball"
	if marks[side] != markYou {
		has = "Their ball"
	}
	edge := strings.TrimSpace(strings.Repeat(". ", across+1)) + " |"
	return []string{edge, strings.Join(row, " ") + " | line", edge,
		fmt.Sprintf("%s · turn %d of %d", has, d.Done+1, 2*g.Goal),
		fmt.Sprintf("Down %d of %d · %d to make · %d to the line", d.Down+1, downsMost, min(downYards-d.Made, d.toLine()), d.toLine())}
}
