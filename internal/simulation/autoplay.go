// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Letting the character play (docs/plans/pastimes.md, "Playing any game as
// a roll"). At any of their turns in a card game, the player can choose
// "Let my character play": the character's turns are then chosen by the
// same rules the townsfolk play by, from their intellect, their cards
// skill and the seed, to the end of the hand. It's told in a line or two.
// Practice counts the same, so neither way earns more.

// autoToken is the choice, typed as "poker auto", "cards auto" or
// "bridge auto", or picked from the numbered lines.
const autoToken = "auto"

var autoplayPhraseIDs = []string{"game-auto-choice", "game-auto-1", "game-auto-2", "game-auto-3"}

// withAuto adds the choice to a player's numbered lines. It goes last, so
// the numbers of the others don't change.
func (b *Town) withAuto(choices []euchreChoice) []euchreChoice {
	if len(choices) == 0 {
		return choices
	}
	return append(choices[:len(choices):len(choices)], euchreChoice{autoToken, b.phrase("game-auto-choice", "Let my character play.")})
}

// isAuto reports whether a typed choice is the auto choice: its word, its
// line, or its number after the game's own lines.
func (b *Town) isAuto(choices []euchreChoice, body string) bool {
	c, ok := matchEuchre(b.withAuto(choices), body)
	return ok && c.Token == autoToken
}

// autoLead is the line that starts a hand the character plays, seeded.
func (b *Town) autoLead(id string) string {
	fallbacks := []string{"You play on instinct.", "You stop thinking it over and let your hands play.", "You play the way you always do, by feel."}
	n := seededSample(b.Seed, "game/auto/"+id, uint64(max(b.now, 1))) % uint64(len(fallbacks))
	return b.phrase(autoplayPhraseIDs[1+n], fallbacks[n])
}

// autoTold keeps a played-out hand short: the lead, then how it ended.
func autoTold(lead string, log []string, ending string) []string {
	lines := []string{lead}
	if ending != "" {
		return append(lines, ending)
	}
	if n := len(log); n > 0 {
		lines = append(lines, log[max(0, n-2):]...)
	}
	return lines
}
