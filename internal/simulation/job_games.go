// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The jobs' mini-games (docs/plans/workplaces-and-economy.md, "The jobs'
// mini-games", owner, 24 December 2026). One per task kind, worded by the
// job; serving stays talk. Each is turn-based: a move is a town minute, as
// at the card table, and the town goes on meanwhile. "work game" starts one
// at the station, "work N", "work more" and the rest are its moves, and "let
// my character do it" hands it back to the roll.
//
// How it ends stands in for the die in the work's check, so a perfect game
// is a natural 20 and never better than the best roll, and the character's
// stats and skill still count. Difficulty sets the size; easy gives a hint
// and "work undo"; from hard, mistakes cost. Townsfolk never open a game:
// their work is the roll.

// TaskGame is a job's mini-game in progress. Everything on the board comes
// from the seed and the minute it began, so only the moves are kept.
type TaskGame struct {
	Kind   string    // The task kind: keeping, carrying, making, tending or watching.
	Size   int       // How many moves make the game: items, stops or rounds.
	Spots  int       // Pigeonholes, stops or places to look.
	Tier   int       // 0 easy, 1 medium, 2 hard and up, as it began.
	Step   int       // Moves made.
	Level  int       // Making: how full; tending: where the level stands.
	Got    int       // Right moves, less costly mistakes.
	Places []int     `json:",omitempty"` // Carrying: the stops, in the order walked.
	Stops  []string  `json:",omitempty"` // Carrying at the post office: the round's real addresses (post_walk.go).
	Spilt  bool      `json:",omitempty"` // A costly mistake that spoils the work.
	Prev   *TaskGame `json:",omitempty"` // Easy only: the game before the last move, for "work undo".
}

// jobGameKinds are the task kinds with a game.
var jobGameKinds = []string{"keeping", "carrying", "making", "tending", "watching"}

// jobGameMoves are the words a move can be, after "work".
var jobGameMoves = []string{"game", "more", "stop", "up", "down", "hold", "undo", "1", "2", "3", "4", "5"}

// The fixed shapes of the games, in docs/plans/fixed-numbers.md.
const (
	jobLine      = 20 // Making: the line to fill to.
	jobPourLeast = 2  // Making: the least a go adds.
	jobPourMost  = 4  // Making: the most a go adds.
	jobNudge     = 3  // Tending: how far up or down a move sets it.
	jobGridWide  = 7  // Carrying: the map's width.
	jobGridHigh  = 5  // Carrying: the map's height.
)

func (b *Town) jobGameTier() int {
	if b.practiceTier > 0 {
		return b.practiceTier - 1 // Chosen in the job arcade (job_arcade.go).
	}
	t := slices.Index(Difficulties, b.difficulty())
	if t < 0 {
		return 1
	}
	return min(t, 2)
}

func jobGameKey(id string, q TaskChoice) string {
	return fmt.Sprintf("jobgame/%s/%s/%d", id, q.Task, q.Began)
}

// jobGameTurn plays a job's mini-game, if one is started or going on here.
// It gives the die the game stands for once it ends, what to ask next while
// it goes on, and what the last move came to.
func (b *Town) jobGameTurn(id string, e *SpatialEntity, d catalog.Duty, m catalog.TaskWords, mode string) (die int, prompt, said string, playing bool) {
	q := e.Choice
	live := q.Game != nil && q.Cell == e.Placement.Cell && q.Task == d.Action
	if !live && mode != "game" {
		return 0, "", "", false
	}
	if !live {
		if !slices.Contains(jobGameKinds, d.Kind) {
			e.Choice = TaskChoice{}
			return 0, b.lineAt("job-game-none", "There's no game to this work: it goes as it goes.", nil, wordMoment{person: id, key: "none", tick: b.now}), "", true
		}
		tier := b.jobGameTier()
		g := &TaskGame{Kind: d.Kind, Tier: tier, Spots: 3 + tier, Size: 3 + tier}
		switch d.Kind {
		case "keeping":
			g.Size = 4 + tier
		case "carrying":
			if r, ok := b.missedRound(id, b.now); ok && len(b.roundStops(id, b.now)) == 0 {
				b.takeRound(id, r, b.now) // Taking a missed round out late (missed_round.go).
			}
			if stops := b.roundStops(id, b.now); len(stops) > 0 {
				g.Stops, g.Spots = stops, len(stops) // The day's real letters (post_walk.go).
			}
			g.Size = g.Spots
		case "making":
			g.Size = jobLine // At most; it ends when they stop.
		case "tending":
			g.Level = jobLine / 2
		}
		b.playedAtWork(e) // shift_list.go
		q = TaskChoice{Cell: e.Placement.Cell, Task: d.Action, Mode: "game", Began: b.now, Game: g}
		e.Choice = q
		start := b.lineAt("job-game-start-"+d.Kind, jobGameStarts[d.Kind], b.jobGameVars(id, q, m), wordMoment{person: id, key: "start", tick: b.now})
		return 0, start + " " + b.jobGameAsk(id, q, m) + " " + b.jobLine(id, "auto", nil), "", true
	}
	if mode == "auto" {
		e.Choice = TaskChoice{}
		return 0, "", "", false
	}
	if mode == "undo" {
		if q.Game.Prev == nil {
			return 0, b.lineAt("job-game-no-undo", "There's no taking that back.", nil, wordMoment{person: id, key: "undo", tick: b.now}) + " " + b.jobGameAsk(id, q, m), "", true
		}
		q.Game = q.Game.Prev
		e.Choice = q
		return 0, b.lineAt("job-game-undo", "You take the last one back.", nil, wordMoment{person: id, key: "undo", tick: b.now}) + " " + b.jobGameAsk(id, q, m), "", true
	}
	before := *q.Game
	before.Prev = nil
	g := before
	told, ok := b.jobGameMove(id, &g, q, m, mode)
	if !ok {
		return 0, b.jobGameAsk(id, q, m), "", true
	}
	if g.Tier == 0 {
		g.Prev = &before
	}
	q.Game = &g
	if g.over() {
		e.Choice = TaskChoice{}
		end := b.jobGameEnd(id, q, m)
		return jobGameDie(g, b.jobGameScore(id, q)), "", strings.TrimSpace(told + " " + end), true
	}
	e.Choice = q
	return 0, told + " " + b.jobGameAsk(id, q, m), "", true
}

func (g TaskGame) over() bool {
	switch {
	case g.Spilt:
		return true
	case g.Kind == "making":
		return g.Step < 0 // Set when they stop or it goes over.
	case g.Kind == "carrying":
		return len(g.Places) == g.Spots
	}
	return g.Step >= g.Size
}

// jobGameDie is the die a finished game stands for: a perfect game is a
// natural 20, a costly mistake a natural 1.
func jobGameDie(g TaskGame, score float64) int {
	if g.Spilt {
		return 1
	}
	return max(1, min(20, 1+int(math.Round(19*score))))
}

// jobGameScore is how well a finished game went, from 0 to 1.
func (b *Town) jobGameScore(id string, q TaskChoice) float64 {
	g := q.Game
	switch g.Kind {
	case "carrying":
		walked, best := b.jobRoute(id, q, g.Places), b.jobBestRoute(id, q)
		if walked == 0 {
			return 0
		}
		return float64(best) / float64(walked)
	case "making":
		low := jobLine - jobBand(g.Tier)
		switch {
		case g.Level > jobLine && g.Tier == 0:
			return 0.15
		case g.Level > jobLine:
			return 0
		case g.Level >= low:
			return 0.85 + 0.15*float64(g.Level-low)/float64(max(1, jobLine-low))
		}
		return 0.6 * float64(g.Level) / float64(jobLine)
	}
	return float64(max(0, g.Got)) / float64(g.Size)
}

func jobBand(tier int) int { return 5 - tier } // Making's band below the line, and half tending's band: wider on easy.

func (b *Town) jobGameVars(id string, q TaskChoice, m catalog.TaskWords) map[string]string {
	g := q.Game
	vars := map[string]string{"thing": m.Thing, "verb": m.Verb, "total": fmt.Sprint(g.Size), "step": fmt.Sprint(g.Step + 1), "spots": fmt.Sprint(g.Spots)}
	switch g.Kind {
	case "making":
		vars["line"], vars["least"], vars["most"] = fmt.Sprint(jobLine), fmt.Sprint(jobPourLeast), fmt.Sprint(jobPourMost)
		vars["level"], vars["low"] = fmt.Sprint(g.Level), fmt.Sprint(jobLine-jobBand(g.Tier))
	case "tending":
		low, high := jobSteady(g.Tier)
		vars["low"], vars["high"], vars["level"] = fmt.Sprint(low), fmt.Sprint(high), fmt.Sprint(g.Level)
	}
	return vars
}

var jobGameStarts = map[string]string{
	"keeping":  "You sort {thing} into pigeonholes by number.",
	"carrying": "You plan the round for {thing}: {spots} stops, and the shortest way round is best.",
	"making":   "You {verb} {thing} bit by bit, up to the line at {line}. Each go adds {least} to {most}; stop at the line, not past it.",
	"tending":  "You {verb} {thing}, keeping it just so: anywhere from {low} to {high} is right.",
	"watching": "You keep watch: {total} things to catch, and only one of you.",
}

// jobGameAsk is the question the game puts now, with a hint on easy.
func (b *Town) jobGameAsk(id string, q TaskChoice, m catalog.TaskWords) string {
	g := q.Game
	vars := b.jobGameVars(id, q, m)
	key := jobGameKey(id, q)
	hint, hintLine := "", ""
	var line, fallback string
	switch g.Kind {
	case "keeping":
		n := b.jobItem(key, g.Step)
		vars["number"] = fmt.Sprint(n)
		line, fallback = "job-game-ask-keeping", "This one is numbered {number}. Which pigeonhole? ({step} of {total})"
		right := b.jobRightHole(key, *g, n)
		other := right + 1
		if other > g.Spots || b.rangeFor(fmt.Sprintf("%s/hint/%d", key, g.Step), 0, 1) == 0 && right > 1 {
			other = right - 1
		}
		vars["one"], vars["two"] = fmt.Sprint(min(right, other)), fmt.Sprint(max(right, other))
		hintLine, hint = "job-game-hint-keeping", "It's in {one} or {two}."
	case "carrying":
		vars["step"] = fmt.Sprint(len(g.Places) + 1)
		vars["where"] = "at the start"
		if n := len(g.Places); n > 0 {
			vars["where"] = fmt.Sprintf("at stop %d", g.Places[n-1]+1)
			if len(g.Stops) > 0 {
				vars["where"] = "at " + g.Stops[g.Places[n-1]]
			}
		}
		line, fallback = "job-game-ask-carrying", "You're {where}. Which stop next? ({step} of {total})"
		vars["near"] = fmt.Sprint(b.jobNearest(id, q) + 1)
		hintLine, hint = "job-game-hint-carrying", "Stop {near} is the nearest."
		if q.Task == roundTask { // A ward round goes bed to bed (ward_round.go).
			vars["where"] = "at the ward door"
			if n := len(g.Places); n > 0 {
				vars["where"] = fmt.Sprintf("at bed %d", g.Places[n-1]+1)
			}
			line, fallback = "round-game-ask", "You're {where}. Which bed next? ({step} of {total})"
			hintLine, hint = "round-game-hint", "Bed {near} is the nearest."
		}
	case "making":
		line, fallback = "job-game-ask-making", "It's at {level} of {line}. More, or stop?"
		vars["next"] = fmt.Sprint(b.jobPour(key, g.Step))
		hintLine, hint = "job-game-hint-making", "The next go adds {next}."
	case "tending":
		drift := b.jobDrift(key, g.Step)
		vars["drift"] = b.lineAt("job-game-drift-"+jobDriftWord(drift), jobDriftWords[jobDriftWord(drift)], nil, wordMoment{person: id, key: "drift", tick: b.now})
		line, fallback = "job-game-ask-tending", "It's at {level}, and {drift}. Up, down or hold? ({step} of {total})"
		vars["exact"] = fmt.Sprint(drift)
		if drift > 0 {
			vars["exact"] = "+" + vars["exact"]
		}
		hintLine, hint = "job-game-hint-tending", "On its own it'll move {exact}."
	case "watching":
		spots := b.jobSpots(key, g.Spots)
		t := b.rangeFor(fmt.Sprintf("%s/watch/%d", key, g.Step), 0, g.Spots-1)
		vars["noise"] = jobNoises[b.rangeFor(fmt.Sprintf("%s/noise/%d", key, g.Step), 0, len(jobNoises)-1)]
		vars["where"] = jobClue(spots, t, g.Tier == 0)
		vars["spot"] = spots[t].name
		line, fallback = "job-game-ask-watching", "{noise}, {where}. Where do you look? ({step} of {total})"
		hintLine, hint = "job-game-hint-watching", "Try {spot}."
	}
	ask := capitalFirst(b.lineAt(line, fallback, vars, wordMoment{person: id, key: "ask", tick: b.now}))
	if g.Tier == 0 && hintLine != "" {
		ask += " " + b.lineAt(hintLine, hint, vars, wordMoment{person: id, key: "hint", tick: b.now})
	}
	return ask
}

// jobGameMove makes one move, and says how it went. A word that isn't a
// move here changes nothing.
func (b *Town) jobGameMove(id string, g *TaskGame, q TaskChoice, m catalog.TaskWords, mode string) (string, bool) {
	key := jobGameKey(id, q)
	n, err := strconv.Atoi(mode)
	pick := err == nil && n >= 1 && n <= g.Spots
	told := func(line, fallback string, vars map[string]string) string {
		return b.lineAt(line, fallback, vars, wordMoment{person: id, key: line, tick: b.now + int64(g.Step)})
	}
	switch g.Kind {
	case "keeping":
		if !pick {
			return "", false
		}
		right := b.jobRightHole(key, *g, b.jobItem(key, g.Step)) == n
		g.Step++
		switch {
		case right:
			g.Got++
			return told("job-game-keeping-right", "In it goes.", nil), true
		case g.Tier >= 2:
			g.Got--
			return told("job-game-keeping-cost", "Wrong pigeonhole, and it'll be a while before anyone finds it.", nil), true
		}
		return told("job-game-keeping-wrong", "That's the wrong pigeonhole.", nil), true
	case "carrying":
		if !pick || slices.Contains(g.Places, n-1) {
			return "", false
		}
		g.Places = append(slices.Clone(g.Places), n-1)
		g.Step++
		if len(g.Places) == g.Spots {
			walked, best := b.jobRoute(id, q, g.Places), b.jobBestRoute(id, q)
			if g.Tier >= 2 && walked*2 >= best*3 {
				g.Spilt = true // So late it's spoilt by the time it comes.
			}
			return "", true
		}
		if q.Task == roundTask {
			return told("round-game-on", "Bed {n} seen to.", map[string]string{"n": fmt.Sprint(n)}), true
		}
		return told("job-game-carrying-on", "Stop {n} done.", map[string]string{"n": fmt.Sprint(n)}), true
	case "making":
		switch mode {
		case "more":
			g.Level += b.jobPour(key, g.Step)
			g.Step++
			if g.Level > jobLine {
				g.Spilt = g.Tier >= 2
				g.Step = -1
				if g.Spilt {
					return told("job-game-making-spoilt", "Too far, past the line, and it's spoilt.", nil), true
				}
				return told("job-game-making-over", "Too far: past the line.", nil), true
			}
			return told("job-game-making-more", "A little more.", nil), true
		case "stop":
			level := g.Level
			g.Step = -1
			return told("job-game-making-stop", "You stop at {level} of {line}.", map[string]string{"level": fmt.Sprint(level), "line": fmt.Sprint(jobLine)}), true
		}
		return "", false
	case "tending":
		nudge := map[string]int{"up": jobNudge, "down": -jobNudge, "hold": 0}
		v, ok := nudge[mode]
		if !ok {
			return "", false
		}
		g.Level = max(0, min(jobLine, g.Level+v+b.jobDrift(key, g.Step)))
		g.Step++
		low, high := jobSteady(g.Tier)
		vars := map[string]string{"level": fmt.Sprint(g.Level)}
		switch {
		case g.Level >= low && g.Level <= high:
			g.Got++
			return told("job-game-tending-steady", "Steady, at {level}.", vars), true
		case g.Tier >= 2 && (g.Level < low-jobNudge || g.Level > high+jobNudge):
			g.Spilt = true
			return told("job-game-tending-lost", "It's got away from you, at {level}.", vars), true
		}
		return told("job-game-tending-drift", "It's drifted to {level}.", vars), true
	case "watching":
		if !pick {
			return "", false
		}
		spots := b.jobSpots(key, g.Spots)
		t := b.rangeFor(fmt.Sprintf("%s/watch/%d", key, g.Step), 0, g.Spots-1)
		g.Step++
		vars := map[string]string{"spot": spots[t].name}
		switch {
		case n-1 == t:
			g.Got++
			return told("job-game-watching-right", "There it is, at {spot}: you were right to look.", vars), true
		case g.Tier >= 2:
			g.Got--
			return told("job-game-watching-cost", "Nothing there: it was {spot}, and by the time you turn it's gone.", vars), true
		}
		return told("job-game-watching-wrong", "Nothing there: it was {spot}.", vars), true
	}
	return "", false
}

// jobGameEnd says how the whole game went.
func (b *Town) jobGameEnd(id string, q TaskChoice, m catalog.TaskWords) string {
	g := q.Game
	vars := map[string]string{"got": fmt.Sprint(max(0, g.Got)), "total": fmt.Sprint(g.Size)}
	switch g.Kind {
	case "carrying":
		walked, best := b.jobRoute(id, q, g.Places), b.jobBestRoute(id, q)
		vars["walked"], vars["best"] = fmt.Sprint(walked), fmt.Sprint(best)
		if q.Task == roundTask { // Paces on a ward, not blocks of town (ward_round.go).
			switch {
			case g.Spilt:
				return b.lineAt("round-game-late", "Round done, but {walked} paces for a {best}-pace round: the patients were kept waiting.", vars, wordMoment{person: id, key: "end", tick: b.now})
			case walked == best:
				return b.lineAt("round-game-best", "Round done the shortest way: {walked} paces.", vars, wordMoment{person: id, key: "end", tick: b.now})
			}
			return b.lineAt("round-game-done", "Round done: {walked} paces, where {best} would have done.", vars, wordMoment{person: id, key: "end", tick: b.now})
		}
		switch {
		case g.Spilt:
			return b.lineAt("job-game-carrying-late", "Round done, but {walked} blocks for a {best}-block round: it's late.", vars, wordMoment{person: id, key: "end", tick: b.now})
		case walked == best:
			return b.lineAt("job-game-carrying-best", "Round done the shortest way: {walked} blocks.", vars, wordMoment{person: id, key: "end", tick: b.now})
		}
		return b.lineAt("job-game-carrying-done", "Round done: {walked} blocks, where {best} would have done.", vars, wordMoment{person: id, key: "end", tick: b.now})
	case "making":
		return ""
	}
	return b.lineAt("job-game-done", "{got} of {total} right.", vars, wordMoment{person: id, key: "end", tick: b.now})
}

// Keeping: the pigeonholes' ranges, cut by the seed, shown in order until
// hard, when they're shown mixed up and have to be read.
func (b *Town) jobHoles(key string, g TaskGame) (low, high, order []int) {
	width := 99 / g.Spots
	cuts := []int{0}
	for i := 1; i < g.Spots; i++ {
		cuts = append(cuts, i*width+b.rangeFor(fmt.Sprintf("%s/cut/%d", key, i), -width/4, width/4))
	}
	cuts = append(cuts, 99)
	for i := 0; i < g.Spots; i++ {
		low, high, order = append(low, cuts[i]+1), append(high, cuts[i+1]), append(order, i)
	}
	if g.Tier >= 2 {
		shuffle(b.Seed, key+"/order", order)
	}
	return low, high, order
}

func (b *Town) jobItem(key string, step int) int {
	return b.rangeFor(fmt.Sprintf("%s/item/%d", key, step), 1, 99)
}

// jobRightHole is the number shown on the pigeonhole a number goes in.
func (b *Town) jobRightHole(key string, g TaskGame, n int) int {
	low, high, order := b.jobHoles(key, g)
	for shown, i := range order {
		if n >= low[i] && n <= high[i] {
			return shown + 1
		}
	}
	return 1
}

// Carrying: the stops on a small map, the start at its top left.
type jobPoint struct{ x, y int }

func (b *Town) jobStops(id string, q TaskChoice) []jobPoint {
	key := jobGameKey(id, q)
	taken := map[jobPoint]bool{{0, 0}: true}
	var stops []jobPoint
	for _, address := range q.Game.Stops { // Each address in its own place on the map, every round.
		for i := 0; ; i++ {
			p := jobPoint{b.rangeFor(fmt.Sprintf("post/map/%s/x/%d", address, i), 0, jobGridWide-1), b.rangeFor(fmt.Sprintf("post/map/%s/y/%d", address, i), 0, jobGridHigh-1)}
			if !taken[p] {
				taken[p] = true
				stops = append(stops, p)
				break
			}
		}
	}
	for i := 0; len(stops) < q.Game.Spots; i++ {
		p := jobPoint{b.rangeFor(fmt.Sprintf("%s/x/%d", key, i), 0, jobGridWide-1), b.rangeFor(fmt.Sprintf("%s/y/%d", key, i), 0, jobGridHigh-1)}
		if !taken[p] {
			taken[p] = true
			stops = append(stops, p)
		}
	}
	return stops
}

func jobDistance(a, c jobPoint) int { return abs(a.x-c.x) + abs(a.y-c.y) }

func (b *Town) jobRoute(id string, q TaskChoice, order []int) int {
	stops := b.jobStops(id, q)
	at, walked := jobPoint{}, 0
	for _, i := range order {
		walked += jobDistance(at, stops[i])
		at = stops[i]
	}
	return walked
}

// jobBestRoute is the shortest way round every stop, tried every way (five
// stops at most, so 120 ways).
func (b *Town) jobBestRoute(id string, q TaskChoice) int {
	best := math.MaxInt
	var try func(order []int, left []int)
	try = func(order, left []int) {
		if len(left) == 0 {
			best = min(best, b.jobRoute(id, q, order))
			return
		}
		for i, s := range left {
			rest := append(slices.Clone(left[:i]), left[i+1:]...)
			try(append(slices.Clone(order), s), rest)
		}
	}
	var all []int
	for i := 0; i < q.Game.Spots; i++ {
		all = append(all, i)
	}
	try(nil, all)
	return best
}

// jobNearest is the nearest stop not yet walked to, for easy's hint.
func (b *Town) jobNearest(id string, q TaskChoice) int {
	stops := b.jobStops(id, q)
	at := jobPoint{}
	if n := len(q.Game.Places); n > 0 {
		at = stops[q.Game.Places[n-1]]
	}
	near, best := 0, math.MaxInt
	for i, s := range stops {
		if !slices.Contains(q.Game.Places, i) && jobDistance(at, s) < best {
			near, best = i, jobDistance(at, s)
		}
	}
	return near
}

// Making: what each go adds.
func (b *Town) jobPour(key string, step int) int {
	return b.rangeFor(fmt.Sprintf("%s/pour/%d", key, step), jobPourLeast, jobPourMost)
}

// Tending: the steady band, and how it moves on its own each round.
func jobSteady(tier int) (int, int) {
	half := jobBand(tier) - 2
	return jobLine/2 - half, jobLine/2 + half
}

func (b *Town) jobDrift(key string, step int) int {
	d := b.rangeFor(fmt.Sprintf("%s/drift/%d", key, step), 1, 4)
	if b.rangeFor(fmt.Sprintf("%s/sign/%d", key, step), 0, 1) == 0 {
		return -d
	}
	return d
}

func jobDriftWord(d int) string {
	switch {
	case d <= -3:
		return "falling-fast"
	case d < 0:
		return "falling"
	case d >= 3:
		return "rising-fast"
	}
	return "rising"
}

var jobDriftWords = map[string]string{"falling-fast": "falling fast", "falling": "falling a little", "rising-fast": "rising fast", "rising": "rising a little"}

// Watching: the places to look, each near or far, high or low, in the light
// or in shadow, no two alike.
type jobSpot struct {
	name            string
	near, high, lit bool
}

var jobSpotNames = []string{"the door", "the window", "the far corner", "the back", "the stairs", "the counter", "the cupboard"}

var jobNoises = []string{"a scrape", "a thud", "a light moving", "a shadow passing", "a creak", "a voice"}

func (b *Town) jobSpots(key string, n int) []jobSpot {
	names := slices.Clone(jobSpotNames)
	shuffle(b.Seed, key+"/spots", names)
	kinds := []int{0, 1, 2, 3, 4, 5, 6, 7}
	shuffle(b.Seed, key+"/kinds", kinds)
	var spots []jobSpot
	for i := 0; i < n; i++ {
		k := kinds[i]
		spots = append(spots, jobSpot{name: names[i], near: k&1 != 0, high: k&2 != 0, lit: k&4 != 0})
	}
	return spots
}

func (s jobSpot) words() []string {
	w := []string{"farther off", "down low", "in shadow"}
	if s.near {
		w[0] = "near you"
	}
	if s.high {
		w[1] = "up high"
	}
	if s.lit {
		w[2] = "in the light"
	}
	return w
}

// jobClue tells where the trouble is: everything about the place on easy,
// otherwise only as much as singles it out.
func jobClue(spots []jobSpot, t int, full bool) string {
	words := spots[t].words()
	if full {
		return strings.Join(words, ", ")
	}
	for _, set := range [][]int{{0}, {1}, {2}, {0, 1}, {0, 2}, {1, 2}, {0, 1, 2}} {
		alike := 0
		for _, s := range spots {
			same := true
			for _, f := range set {
				if s.words()[f] != words[f] {
					same = false
				}
			}
			if same {
				alike++
			}
		}
		if alike == 1 {
			var say []string
			for _, f := range set {
				say = append(say, words[f])
			}
			return strings.Join(say, " and ")
		}
	}
	return strings.Join(words, ", ")
}

// jobGameBoard is the game as the window draws it.
func (b *Town) jobGameBoard(viewer string) *GameBoard {
	q := b.Entities[viewer].Choice
	g := q.Game
	if g == nil {
		return nil
	}
	key := jobGameKey(viewer, q)
	board := &GameBoard{Game: "job-" + g.Kind, Job: b.jobBoard(viewer), Title: b.lineAt("job-game-title-"+g.Kind, jobGameTitles[g.Kind], nil, wordMoment{person: viewer, key: "title"})}
	switch g.Kind {
	case "keeping":
		low, high, order := b.jobHoles(key, *g)
		for shown, i := range order {
			board.Rows = append(board.Rows, fmt.Sprintf("%d  [%2d–%2d]", shown+1, low[i], high[i]))
		}
		board.Rows = append(board.Rows, fmt.Sprintf("In hand: %d   (%d of %d)", b.jobItem(key, g.Step), g.Step+1, g.Size))
	case "carrying":
		stops := b.jobStops(viewer, q)
		at := jobPoint{}
		if n := len(g.Places); n > 0 {
			at = stops[g.Places[n-1]]
		}
		for y := 0; y < jobGridHigh; y++ {
			var cells []string
			for x := 0; x < jobGridWide; x++ {
				c := "."
				p := jobPoint{x, y}
				if p == (jobPoint{}) {
					c = "S"
				}
				for i, s := range stops {
					if s == p {
						c = fmt.Sprint(i + 1)
						if slices.Contains(g.Places, i) {
							c = "·"
						}
					}
				}
				if p == at {
					c = "@"
				}
				cells = append(cells, c)
			}
			board.Rows = append(board.Rows, strings.Join(cells, " "))
		}
		board.Rows = append(board.Rows, fmt.Sprintf("@ you, S the start. Walked %d blocks.", b.jobRoute(viewer, q, g.Places)))
		for i, address := range g.Stops {
			board.Rows = append(board.Rows, fmt.Sprintf("%d · %s", i+1, address)) // The letters in the bag.
		}
	case "making":
		low := jobLine - jobBand(g.Tier)
		bar := ""
		for i := 1; i <= jobLine; i++ {
			switch {
			case i <= g.Level:
				bar += "█"
			case i >= low:
				bar += "▒"
			default:
				bar += "·"
			}
		}
		board.Rows = append(board.Rows, "["+bar+"]", fmt.Sprintf("At %d. Stop between %d and %d.", g.Level, low, jobLine))
	case "tending":
		low, high := jobSteady(g.Tier)
		bar := ""
		for i := 0; i <= jobLine; i++ {
			switch {
			case i == g.Level:
				bar += "●"
			case i >= low && i <= high:
				bar += "▒"
			default:
				bar += "·"
			}
		}
		board.Rows = append(board.Rows, "0 "+bar+" "+fmt.Sprint(jobLine), fmt.Sprintf("At %d. Keep it from %d to %d. (%d of %d)", g.Level, low, high, min(g.Step+1, g.Size), g.Size))
	case "watching":
		for i, s := range b.jobSpots(key, g.Spots) {
			board.Rows = append(board.Rows, fmt.Sprintf("%d  %s: %s", i+1, s.name, strings.Join(s.words(), ", ")))
		}
		board.Rows = append(board.Rows, fmt.Sprintf("Caught %d.   (%d of %d)", max(0, g.Got), min(g.Step+1, g.Size), g.Size))
	}
	return board
}

var jobGameTitles = map[string]string{"keeping": "The pigeonholes", "carrying": "The round", "making": "The line", "tending": "Keeping it steady", "watching": "The watch"}

// jobGameOptions are the moves on offer, for the menu.
func (b *Town) jobGameOptions(id string) []TaskOption {
	q := b.Entities[id].Choice
	g := q.Game
	var out []TaskOption
	key := jobGameKey(id, q)
	switch g.Kind {
	case "keeping":
		low, high, order := b.jobHoles(key, *g)
		for shown, i := range order {
			out = append(out, TaskOption{fmt.Sprintf("%d. pigeonhole %d–%d", shown+1, low[i], high[i]), fmt.Sprintf("work %d", shown+1)})
		}
	case "carrying":
		for i := 0; i < g.Spots; i++ {
			if !slices.Contains(g.Places, i) {
				out = append(out, TaskOption{fmt.Sprintf("%d. stop %d", i+1, i+1), fmt.Sprintf("work %d", i+1)})
			}
		}
	case "making":
		out = append(out, TaskOption{"work more", "work more"}, TaskOption{"work stop", "work stop"})
	case "tending":
		out = append(out, TaskOption{"work up", "work up"}, TaskOption{"work down", "work down"}, TaskOption{"work hold", "work hold"})
	case "watching":
		for i, s := range b.jobSpots(key, g.Spots) {
			out = append(out, TaskOption{fmt.Sprintf("%d. %s", i+1, s.name), fmt.Sprintf("work %d", i+1)})
		}
	}
	if g.Prev != nil {
		out = append(out, TaskOption{"work undo", "work undo"})
	}
	return append(out, TaskOption{"let my character do it", "let my character do it"})
}
