// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The job arcade (owner, 25 December 2026: "a job mini game arcade … where u
// can play all the jobs mini games that are in the mini game window … so
// they can play them all and i can test them all"). Every job mini-game that
// uses the game window, chosen from a list and played at a chosen
// difficulty. Practice is played on a copy of the town in which only the
// player's game moves: nothing it does is kept, paid, learnt or saved.

var jobArcadeIDs = []string{"job-arcade-no-move"}

// JobArcadeGame is one game on the arcade's list.
type JobArcadeGame struct {
	Key   string // What to type to pick it.
	Title string // Its name, as on the list.
}

// jobArcadeEntry is a game and how it's set up: the job's own task, a
// variant's task, and the variant's own opening line.
type jobArcadeEntry struct {
	key, title, kind, task string
	verb, thing            string
	startID, start         string
	post                   bool
}

var jobArcadeEntries = []jobArcadeEntry{
	{key: "pigeonholes", title: "The pigeonholes (keeping)", kind: "keeping"},
	{key: "round", title: "The round (carrying)", kind: "carrying"},
	{key: "line", title: "The line (making)", kind: "making"},
	{key: "steady", title: "Keeping it steady (tending)", kind: "tending"},
	{key: "watch", title: "The watch (watching)", kind: "watching"},
	{key: "post", title: "The post round, on letters", kind: "carrying", post: true},
	{key: "ward", title: "The ward round", kind: "carrying", task: roundTask, verb: "do", thing: "the ward", startID: "round-game-start", start: "You plan your round of the ward: {spots} beds, and the shortest way round is best."},
	{key: "papers", title: "The funeral papers", kind: "keeping", task: papersTask, verb: "file", thing: "the funeral papers"},
	{key: "patient", title: "Looking after a patient", kind: "tending", task: "treat:practice", verb: "look after", thing: "the patient in bed 1", startID: "treat-game-start", start: "You look after {thing}: their comfort has to stay between {low} and {high}."},
}

// JobArcadeGames are the games on the arcade's list, in its order.
func (b *Town) JobArcadeGames() []JobArcadeGame {
	var out []JobArcadeGame
	for _, g := range jobArcadeEntries {
		out = append(out, JobArcadeGame{Key: g.key, Title: g.title})
	}
	return out
}

// JobPractice is one practice game in progress.
type JobPractice struct {
	town   *Town
	entry  jobArcadeEntry
	duty   catalog.Duty
	words  catalog.TaskWords
	Over   bool     // Finished, or left.
	Die    int      // What the finished game stands for, 1 to 20.
	Played []string // The moves played, in order (job_cabinet.go replays them for a score).
}

// PracticeJobGame starts a practice game by its key at a difficulty (0
// easy, 1 medium, 2 hard), the round-th of the session so each board is
// new, and gives its opening.
func (b *Town) PracticeJobGame(key string, tier, round int) (*JobPractice, string, error) {
	return b.practiceAt(key, tier, b.now+int64(round)*minutesPerDay*7) // A fresh board each round.
}

// practiceAt starts a game whose board is the one for this minute.
func (b *Town) practiceAt(key string, tier int, now int64) (*JobPractice, string, error) {
	i := slices.IndexFunc(jobArcadeEntries, func(g jobArcadeEntry) bool { return g.key == key })
	if i < 0 {
		return nil, "", fmt.Errorf("no job game called %q", key)
	}
	g := jobArcadeEntries[i]
	practice := *b // A copy: only the player's game changes, in its own copy of the people.
	practice.Entities = maps.Clone(b.Entities)
	practice.practiceTier = min(max(tier, 0), 2) + 1
	practice.now = now
	p := &JobPractice{town: &practice, entry: g}
	p.duty = catalog.Duty{Action: g.task, Kind: g.kind}
	p.words = catalog.TaskWords{Verb: g.verb, Thing: g.thing}
	if g.task == "" {
		p.duty.Action = "practice-" + g.kind
		p.words = b.practiceWords(g.kind)
	}
	id := practice.playerID()
	e := practice.Entities[id]
	e.Choice = TaskChoice{}
	_, prompt, _, playing := practice.jobGameTurn(id, &e, p.duty, p.words, "game")
	if !playing || e.Choice.Game == nil {
		return nil, "", fmt.Errorf("the %s game didn't start", key)
	}
	if g.post {
		var stops []string
		for _, other := range practice.sortedActors() {
			if a := practice.homeAddress(other); a != "" && !slices.Contains(stops, a) && len(stops) < e.Choice.Game.Spots {
				stops = append(stops, a)
			}
		}
		if len(stops) > 1 {
			e.Choice.Game.Stops, e.Choice.Game.Spots, e.Choice.Game.Size = stops, len(stops), len(stops)
		}
	}
	practice.Entities[id] = e
	if g.post || g.start != "" {
		vars := practice.jobGameVars(id, e.Choice, p.words)
		start := practice.lineAt("job-game-start-"+g.kind, jobGameStarts[g.kind], vars, wordMoment{person: id, key: "start", tick: practice.now})
		if g.start != "" {
			start = practice.lineAt(g.startID, g.start, vars, wordMoment{person: id, key: "start", tick: practice.now})
		}
		prompt = start + " " + practice.jobGameAsk(id, e.Choice, p.words)
	}
	return p, practice.jobGameStrip(prompt), nil
}

// practiceWords are a real task's words for a kind of work, from the first
// place in town that has one, or plain ones.
func (b *Town) practiceWords(kind string) catalog.TaskWords {
	for _, k := range slices.Sorted(maps.Keys(b.PlaceWork)) {
		for _, t := range b.PlaceWork[k] {
			if t.Duty.Kind == kind && t.Words.Thing != "" {
				return t.Words
			}
		}
	}
	return catalog.TaskWords{Verb: "do", Thing: "the work"}
}

// jobGameStrip drops the line about leaving it to the character, which the
// arcade has no use for.
func (b *Town) jobGameStrip(text string) string {
	if auto := b.jobLine(b.playerID(), "auto", nil); auto != "" {
		text = strings.ReplaceAll(text, " "+auto, "")
	}
	return strings.TrimSpace(text)
}

// Board is the practice game as the game window draws it.
func (p *JobPractice) Board() *GameBoard {
	board := p.town.jobGameBoard(p.town.playerID())
	if board != nil && p.entry.post {
		board.Title = "The post round"
	}
	return board
}

// Moves are what can be typed next: the game's own moves, and undo on easy.
func (p *JobPractice) Moves() []string {
	if p.Over {
		return nil
	}
	var out []string
	for _, o := range p.town.jobGameOptions(p.town.playerID()) {
		if move, ok := strings.CutPrefix(o.Say, "work "); ok {
			out = append(out, move)
		}
	}
	return out
}

// MoveLabels are the moves as the menu shows them ("1. pigeonhole 1–12").
func (p *JobPractice) MoveLabels() []string {
	if p.Over {
		return nil
	}
	var out []string
	for _, o := range p.town.jobGameOptions(p.town.playerID()) {
		if strings.HasPrefix(o.Say, "work ") {
			out = append(out, strings.TrimPrefix(o.Label, "work ")) // "up", not "work up": the arcade isn't work.
		}
	}
	return out
}

// Move plays one move and says what came of it, with the next question or,
// once it's over, how it went.
func (p *JobPractice) Move(move string) string {
	if p.Over {
		return ""
	}
	move = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(move), "work "))
	if !slices.Contains(p.Moves(), move) {
		return p.town.lineAt("job-arcade-no-move", "That's not a move in this game. Try one of the ones listed.", nil, wordMoment{person: p.town.playerID(), key: "no-move", tick: p.town.now})
	}
	id := p.town.playerID()
	e := p.town.Entities[id]
	p.Played = append(p.Played, move)
	die, prompt, said, _ := p.town.jobGameTurn(id, &e, p.duty, p.words, move)
	p.town.Entities[id] = e
	if die > 0 {
		p.Over, p.Die = true, die
	}
	return p.town.jobGameStrip(strings.TrimSpace(said + " " + prompt))
}
