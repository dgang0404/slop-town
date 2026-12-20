// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// WatchedGame is a game of cricket or football going on near someone who
// isn't in it, as they catch it this turn. Line is what the turn's message
// says, ball by ball. Brief is the game in a sentence, for a telling that
// covers a long stretch: how it ended, or who is playing.
type WatchedGame struct {
	Game, Line, Brief string
	Seen, Over        bool
}

// watchedGame is the game behind a line this person caught, or false if
// they're in it or have been asked to join, or it isn't a ball game.
func (b *Town) watchedGame(viewer string, e Event, line string) (WatchedGame, bool) {
	w := WatchedGame{Line: line, Brief: line, Seen: line == e.Payload.Body}
	var players []string
	var asked, score string
	switch {
	case line == "":
		return w, false
	case e.Payload.Cricket != nil:
		g := e.Payload.Cricket
		w.Game, w.Over, players, asked = "cricket", g.Phase == "over", g.players(), g.Asked
		score = b.gameOver(w.Game, g.Sides, g.Runs)
	case e.Payload.Football != nil:
		g := e.Payload.Football
		w.Game, w.Over, players, asked = "football", g.Phase == "over", g.players(), g.Asked
		score = b.gameOver(w.Game, g.Sides, g.Goals)
	default:
		return w, false
	}
	for _, id := range append(players, asked) {
		if id == viewer {
			return w, false
		}
	}
	switch {
	case !w.Seen:
		w.Over = false // Only a noise from here.
	case w.Over:
		w.Brief = score
	case len(players) > 1:
		w.Brief = b.fillPhrase("watched-playing", "{names} are playing {game}.", map[string]string{"names": capitalized(b.cardNames(players)), "game": w.Game})
	}
	return w, true
}

func (b *Town) gameOver(game string, sides [2][]string, score [2]int) string {
	high, low := 0, 1
	if score[1] > score[0] {
		high, low = 1, 0
	}
	vars := map[string]string{"game": game, "who": b.cardNames(sides[high]), "high": scoreWord(score[high]), "low": scoreWord(score[low])}
	if score[0] == score[1] {
		return b.fillPhrase("watched-level", "A game of {game} ends level, {high} each.", vars)
	}
	return b.fillPhrase("watched-over", "A game of {game} ends with {who} ahead, {high} to {low}.", vars)
}

func scoreWord(n int) string {
	if n == 0 {
		return "nought" // CountWord has no word for none.
	}
	return CountWord(n)
}
