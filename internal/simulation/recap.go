// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// The day in a few lines (docs/plans/narration-engine.md, step 3). A
// character's day, told short: the beats that mattered (story.go), the most
// weighty six if there were more, and the quiet stretches between, in order.
// The simulation picks the lines and names who and where; the terminal words
// them from its phrase file, in the first person:
//   - in the journal, at the end of each day that has ended;
//   - when the player goes to sleep, for the day they're leaving;
//   - with the `story` command, for the day so far.
//
// Only in a town with a narrator and a minute clock, so older journals read
// as they did. Nothing in a recap is a number: weights stay hidden.
const recapBeats = 6 // The most beats a day's recap tells: enough for a busy day, as an investigation is.

// RecapLine is one line of a day's recap, for the terminal to word.
type RecapLine struct {
	Kind       string // A beat's kind (beats.go), or "quiet".
	Who        string // Who it was with or about, as the character would name them.
	Subject    string // That person's subject pronoun. Empty keeps they.
	Possessive string // That person's possessive. Empty keeps their.
	Where      string // For a first visit: the place. For a quiet stretch: where they spent it, “at the workplace”, “on the street”, “at home”.
	Feeling    string // The feeling kept about it, if any.
	Part       string // For a quiet stretch: the part of the day.
	Pick       uint64 // Seeded for the person, the day and the line: which of a phrase's variants words it (variant.go).
}

// RecapQuiet is the kind of a quiet stretch's line.
const RecapQuiet = "quiet"

func (b *Town) recaps() bool { return b.MinuteClock }

// whereWords says where someone spent a stretch: “at home”, “on the street”,
// “on Back Lane”, “at the workplace”.
func (b *Town) whereWords(actor, place string) string {
	switch {
	case place == "":
		return ""
	case place == b.StreetID:
		return "on the street"
	case b.sideStreetOn(place) != nil:
		return "on " + b.streetNameOnFloor(place)
	case b.homeOf(actor) != nil && b.homeOf(actor).FloorID == place:
		return "at home"
	}
	return "at " + b.beatPlaceName(place)
}
