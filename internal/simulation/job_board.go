// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// A job's mini-game as pieces to draw (owner, 27 December 2026: "there needs
// to be some visuals to help"): pigeonholes to press, a street map with its
// stops, a gauge filling, places to look. GameBoard.Rows says the same in
// words for the terminal. It holds only what the game has told the player:
// the clue, never the answer.

// JobBoard is a job's mini-game as it stands. Only its own kind's part is
// filled in.
type JobBoard struct {
	How  string `json:"how"`  // How the game's played, in a sentence or two.
	Ask  string `json:"ask"`  // What it asks now, with easy's hint.
	Step int    `json:"step"` // Which go this is, from 1.
	Size int    `json:"size"` // How many goes there are; 0 where there's no set number.

	InHand int       `json:"in_hand,omitempty"` // Keeping: the number to put away.
	Holes  []JobHole `json:"holes,omitempty"`

	Wide  int       `json:"wide,omitempty"` // Carrying: the map's size, in squares.
	High  int       `json:"high,omitempty"`
	X     int       `json:"x"` // Where the player stands on it.
	Y     int       `json:"y"`
	Stops []JobStop `json:"stops,omitempty"`
	Order []int     `json:"order,omitempty"` // The stops walked to so far, in order, from 1.

	Level int    `json:"level"` // Making and tending: the gauge, up to Line, right from From to To.
	From  int    `json:"from,omitempty"`
	To    int    `json:"to,omitempty"`
	Line  int    `json:"line,omitempty"`
	Nudge int    `json:"nudge,omitempty"` // Tending: how far up or down moves it.
	Trend string `json:"trend,omitempty"` // Tending: how it's moving, "rising-fast".
	Next  int    `json:"next,omitempty"`  // On easy, how far it'll move next, as the hint says.

	Spots []JobSpot `json:"spots,omitempty"` // Watching: the places to look.
	Got   int       `json:"got,omitempty"`
}

// JobHole is a pigeonhole and the numbers it takes. Move is what choosing it
// is, as in "work 2".
type JobHole struct {
	Move string `json:"move"`
	Low  int    `json:"low"`
	High int    `json:"high"`
}

// JobStop is a stop on the round.
type JobStop struct {
	Move string `json:"move"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Name string `json:"name,omitempty"` // Its address, on a post round.
	Done bool   `json:"done,omitempty"`
}

// JobSpot is a place to look.
type JobSpot struct {
	Move  string   `json:"move"`
	Name  string   `json:"name"`
	Where []string `json:"where"` // "near you", "up high", "in the light".
}

var jobGameHows = map[string]string{
	"keeping":  "Each pigeonhole takes the numbers written on it. Put the one in your hand where its number belongs: 40 goes in the one marked 31 to 60.",
	"carrying": "Visit every stop once, walking as little as you can. You start at S and finish at the last stop.",
	"making":   "Keep adding a little until you're in the marked part, then stop. Go past the end and it's too much.",
	"tending":  "It moves by itself each turn. Push it up or down, or hold, so it ends the turn inside the marked part.",
	"watching": "Each time, you get a clue about where something is: near or far, high or low, in light or shadow. Pick the place that fits.",
}

// jobBoard is the pieces of the mini-game someone is playing.
func (b *Town) jobBoard(viewer string) *JobBoard {
	q := b.Entities[viewer].Choice
	g := q.Game
	key := jobGameKey(viewer, q)
	board := &JobBoard{Step: min(g.Step+1, g.Size), Size: g.Size, Got: max(0, g.Got),
		How: b.lineAt("job-game-how-"+g.Kind, jobGameHows[g.Kind], nil, wordMoment{person: viewer, key: "how"}),
		Ask: b.jobGameAsk(viewer, q, b.practiceWords(g.Kind))}
	move := func(i int) string { return strconv.Itoa(i + 1) }
	switch g.Kind {
	case "keeping":
		low, high, order := b.jobHoles(key, *g)
		for shown, i := range order {
			board.Holes = append(board.Holes, JobHole{move(shown), low[i], high[i]})
		}
		board.InHand = b.jobItem(key, g.Step)
	case "carrying":
		board.Wide, board.High = jobGridWide, jobGridHigh
		for i, p := range b.jobStops(viewer, q) {
			stop := JobStop{Move: move(i), X: p.x, Y: p.y, Done: slices.Contains(g.Places, i)}
			if i < len(g.Stops) {
				stop.Name = g.Stops[i]
			}
			board.Stops = append(board.Stops, stop)
		}
		for _, i := range g.Places {
			board.Order = append(board.Order, i+1)
			board.X, board.Y = board.Stops[i].X, board.Stops[i].Y
		}
	case "making":
		board.Step, board.Size = g.Step+1, 0 // As many goes as it takes.
		board.Level, board.From, board.To, board.Line = g.Level, jobLine-jobBand(g.Tier), jobLine, jobLine
		if g.Tier == 0 {
			board.Next = b.jobPour(key, g.Step)
		}
	case "tending":
		low, high := jobSteady(g.Tier)
		board.Level, board.From, board.To, board.Line = g.Level, low, high, jobLine
		drift := b.jobDrift(key, g.Step)
		board.Nudge, board.Trend = jobNudge, jobDriftWord(drift)
		if g.Tier == 0 {
			board.Next = drift
		}
	case "watching":
		for i, s := range b.jobSpots(key, g.Spots) {
			board.Spots = append(board.Spots, JobSpot{move(i), s.name, s.words()})
		}
	}
	return board
}
