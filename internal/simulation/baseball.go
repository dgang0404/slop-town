// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Baseball, one against one on the sports field (owner, 24 December 2026:
// sports are turn-based, "swing or hold"). One pitches and the other bats,
// with the runners told and not people. Three strikes and you're out, four
// balls and you walk, three out and the sides change. Each picks without
// knowing what the other has picked: a throw off the plate beats a swing, and
// letting it go beats that. Everything's a check on the two of them.
const (
	strikesOut = 3
	ballsWalk  = 4
	outsChange = 3
)

const (
	throwHard = iota
	throwCurve
	throwWide
)

const (
	swingFence = iota
	swingMeet
	swingHold
)

var (
	pitchMoves = []string{"throw hard", "throw a curve", "throw off the plate"}
	batMoves   = []string{"swing for the fence", "meet the ball", "let it go"}
)

// Diamond is how an inning stands.
type Diamond struct {
	Half    int     `json:",omitempty"` // Turns at bat finished, by both.
	Outs    int     `json:",omitempty"`
	Strikes int     `json:",omitempty"`
	Balls   int     `json:",omitempty"`
	On      [3]bool `json:",omitzero"` // Runners on first, second and third.
}

var baseballIDs = []string{"sport-baseball", "words-bat_looked", "words-bat_missed", "words-bat_ball", "words-bat_struck_out", "words-bat_walk", "words-bat_caught", "words-bat_grounded",
	"words-bat_single", "words-bat_double", "words-bat_homer", "bat-run", "bat-runs", "bat-change", "bat-count"}

// batting is the side at bat.
func (g Contest) batting() int { return g.Diamond.Half % 2 }

func (g Contest) baseballChoices(side int) []string {
	moves := pitchMoves
	if g.batting() == side {
		moves = batMoves
	}
	return append(slices.Clone(moves), "leave game")
}

// baseballOver is after the last inning, or when whoever bats last needn't.
func (g Contest) baseballOver() bool {
	return g.Diamond.Half >= 2*g.Goal || g.Diamond.Half == 2*g.Goal-1 && g.Score[1] > g.Score[0]
}

func (g Contest) validBaseball() bool {
	d := g.Diamond
	return g.Turn == 0 && g.Players[1] != "" && g.Goal >= 1 && d.Half >= 0 && !g.baseballOver() && d.Outs >= 0 && d.Outs < outsChange && d.Strikes >= 0 && d.Strikes < strikesOut &&
		d.Balls >= 0 && d.Balls < ballsWalk && g.Score[0] >= 0 && g.Score[1] >= 0 && g.Score[0]+g.Score[1] <= g.Round && (d.Half > 0 || g.Score[1] == 0) && g.Round >= outsChange*d.Half+d.Outs
}

// advance moves everyone on by a hit's bases, and is how many come home.
func (d *Diamond) advance(bases int) int {
	runs, next := 0, [3]bool{}
	for from := -1; from < len(d.On); from++ { // The batter starts one short of first.
		if from >= 0 && !d.On[from] {
			continue
		}
		if to := from + bases; to >= len(d.On) {
			runs++
		} else {
			next[to] = true
		}
	}
	d.On = next
	return runs
}

// walk puts the batter on first, and moves only those who have to make room.
func (d *Diamond) walk() int {
	for i := range d.On {
		if !d.On[i] {
			d.On[i] = true
			return 0
		}
	}
	return 1
}

// baseballTurn is one pitch.
func (b *Town) baseballTurn(g *Contest, move string, salt uint64) string {
	d := &g.Diamond
	side := g.batting()
	batter, pitcher := g.Players[side], g.Players[1-side]
	bat, arm := b.Entities[batter], b.Entities[pitcher]
	edge := func(id string) int { return b.courtEdge(g.Name, id) } // Many pitches to a game, as with the court sports.
	roll := func(key, who string, need int, mods ...int) bool {
		return b.check("baseball/"+key+"/"+who, salt, need, append(mods, edge(who))...)
	}

	throw := int(seededSample(b.Seed, "baseball/throw/"+pitcher, salt) % 2)
	if d.Balls < ballsWalk-1 && b.check("baseball/bait/"+pitcher, salt, b.rangeFor("bait/"+pitcher, 12, 16), modifier(arm.Careful), 2*d.Strikes) {
		throw = throwWide
	}
	if pitcher == b.playerID() && move != "" {
		throw = max(0, slices.Index(pitchMoves, move))
	}
	onPlate := throw != throwWide && roll("aim", pitcher, 6+throw, modifier(arm.Coordination))

	swing := swingMeet
	if b.check("baseball/bold/"+batter, salt, b.rangeFor("bold/"+batter, 11, 15), modifier(bat.Outgoing), modifier(bat.Strength)) {
		swing = swingFence
	}
	// A guess from the count alone, as the player's is: nobody's told what's thrown.
	if b.check("baseball/wait/"+batter, salt, b.rangeFor("wait/"+batter, 12, 15), modifier(bat.Careful), 4*d.Balls-2*d.Strikes) {
		swing = swingHold
	}
	if batter == b.playerID() && move != "" {
		swing = max(0, slices.Index(batMoves, move))
	}

	list, runs, out := "", 0, false
	if swing == swingHold {
		if onPlate {
			list = "bat_looked"
			d.Strikes++
		} else {
			list = "bat_ball"
			d.Balls++
		}
	} else {
		need := b.number(seededNumber{"baseball/contact", 8, 10}) + throw // A curve's harder to meet.
		if swing == swingFence {
			need += 3
		}
		if !onPlate {
			need += 4
		}
		if !roll("contact", batter, need, modifier(bat.Coordination), -modifier(arm.Coordination)) {
			list = "bat_missed"
			d.Strikes++
		} else {
			power := roll("power", batter, b.number(seededNumber{"baseball/power", 10, 12}), modifier(bat.Strength))
			gets := roll("field", pitcher, b.number(seededNumber{"baseball/field", 10, 12}), b.eye(pitcher))
			switch {
			case swing == swingFence && power && !gets:
				list, runs = "bat_homer", d.advance(4)
			case swing == swingFence && power:
				list, runs = "bat_double", d.advance(2)
			case swing == swingFence:
				list, out = "bat_caught", true
			case gets:
				list, out = "bat_grounded", true
			case power:
				list, runs = "bat_double", d.advance(2)
			default:
				list, runs = "bat_single", d.advance(1)
			}
			d.Strikes, d.Balls = 0, 0
		}
	}
	switch {
	case d.Strikes == strikesOut:
		list, out = "bat_struck_out", true
	case d.Balls == ballsWalk:
		list, runs = "bat_walk", d.walk()
		d.Strikes, d.Balls = 0, 0
	}
	vars := map[string]string{"Who": capitalized(b.sportName(batter)), "Other": capitalized(b.sportName(pitcher)), "other": b.sportName(pitcher),
		"pitch": []string{"a fast one", "a curve", "one off the plate"}[throw]}
	text := []string{strings.TrimSpace(fillVars(b.pickWord(list, fmt.Sprint(g.Started, "/", g.Round)), vars))}
	g.Score[side] += runs
	switch {
	case runs == 1:
		text = append(text, b.phrase("bat-run", "One run in."))
	case runs > 1:
		text = append(text, b.fillPhrase("bat-runs", "{n} runs in.", map[string]string{"n": capitalize(numberWord(runs))}))
	}
	if out {
		d.Outs++
		d.Strikes, d.Balls = 0, 0
	}
	if d.Outs == outsChange {
		*d = Diamond{Half: d.Half + 1}
		if !g.baseballOver() {
			text = append(text, b.fillPhrase("bat-change", "Three out, and the sides change. {left} to {right}.", map[string]string{"left": fmt.Sprint(g.Score[0]), "right": fmt.Sprint(g.Score[1])}))
		}
	} else if !g.baseballOver() {
		text = append(text, b.fillPhrase("bat-count", "Strikes {strikes}, balls {balls}, out {outs}.", map[string]string{"strikes": fmt.Sprint(d.Strikes), "balls": fmt.Sprint(d.Balls), "outs": fmt.Sprint(d.Outs)}))
	}
	if g.Done = g.baseballOver(); g.Done {
		ending, winner := "field-winner", 0
		if g.Score[1] > g.Score[0] {
			winner = 1
		} else if g.Score[0] == g.Score[1] {
			ending = "field-level"
		}
		text = append(text, b.lineAt(ending, "", map[string]string{"winner": b.sportName(g.Players[winner]), "left": fmt.Sprint(g.Score[0]), "right": fmt.Sprint(g.Score[1])},
			wordMoment{person: batter, key: fmt.Sprint(g.Started, "/", g.Round), tick: b.now}))
	}
	return strings.Join(text, " ")
}

// baseballRows draws the diamond, a base with somebody on it in brackets.
func (g Contest) baseballRows(marks [2]string) []string {
	base := func(i int) string {
		if g.Diamond.On[i] {
			return "[" + fmt.Sprint(i+1) + "]"
		}
		return fmt.Sprint(i + 1)
	}
	side := g.batting()
	at := "You're batting"
	if marks[side] != markYou {
		at = "You're pitching"
	}
	return []string{". . . " + base(1) + " . . .", ". " + base(2) + " . " + marks[1-side] + " . " + base(0) + " .", ". . . " + markBall + " . . .", ". . . " + marks[side] + " . . .",
		fmt.Sprintf("%s · inning %d of %d", at, g.Diamond.Half/2+1, g.Goal),
		fmt.Sprintf("Strikes %d · balls %d · out %d", g.Diamond.Strikes, g.Diamond.Balls, g.Diamond.Outs)}
}
