// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Feelings worded by where they come from (docs/plans/narration-engine.md,
// owner request, 15 December 2026). Mood works as before (mood.go); only the
// words change. A shown mood reads as an emotional state, from what is
// already in the person's head, with nothing new saved: low after
// embarrassment reads ashamed, after being talked over frustrated, and so on.
// Each state is a bucket of lines in the catalog. Which line shows is a seeded
// pick for the person and the day, from the deeper lines at -3 or +3, leaning
// on their nature: blunter for the prickly, softer for the warm.

// moodLine is one line in a state's bucket.
type moodLine struct {
	id   string // The scene's phrase; the journal's is "journal-" + id.
	you  string // The scene's words, in the second person.
	me   string // The journal's, in the first person and the past.
	deep bool   // For a mood at its deepest, -3 or +3.
	tone string // "blunt", "soft", or "" for anyone.
}

// moodStates are the low and good states, in the order they're checked.
var moodStates = map[PerceptionKind][]string{
	FeelingLow:  {"grieving", "ashamed", "frustrated", "weary", "lonely", "anxious", "sad", "flat"},
	GoodSpirits: {"warm", "at-ease", "cheerful", "content", "buoyant"},
}

var moodLines = map[string][]moodLine{
	"grieving": {
		{"mood-grieving-1", "The loss sits with you, quiet and heavy.", "The loss sat with me, quiet and heavy.", false, ""},
		{"mood-grieving-2", "You keep forgetting, and then remembering.", "I kept forgetting, and then remembering.", false, "soft"},
		{"mood-grieving-3", "Grief comes over you in a slow wave.", "Grief came over me in a slow wave.", true, ""},
		{"mood-grieving-4", "Everything seems to have a hole in it.", "Everything seemed to have a hole in it.", true, "blunt"},
	},
	"ashamed": {
		{"mood-ashamed-1", "Your face still burns a little when you think of it.", "My face still burned a little when I thought of it.", false, "soft"},
		{"mood-ashamed-2", "You wish you could take that moment back.", "I wished I could take that moment back.", false, ""},
		{"mood-ashamed-3", "You'd rather nobody looked at you just now.", "I'd rather nobody had looked at me.", true, ""},
		{"mood-ashamed-4", "You feel like a fool.", "I felt like a fool.", true, "blunt"},
	},
	"frustrated": {
		{"mood-frustrated-1", "You're out of sorts, and short with yourself.", "I was out of sorts, and short with myself.", false, ""},
		{"mood-frustrated-2", "Something has you clenching your jaw.", "Something had me clenching my jaw.", false, "blunt"},
		{"mood-frustrated-3", "You'd like very much to be listened to, for once.", "I'd have liked very much to be listened to, for once.", true, "soft"},
		{"mood-frustrated-4", "Your patience has worn right through.", "My patience had worn right through.", true, ""},
	},
	"weary": {
		{"mood-weary-1", "You feel worn thin.", "I felt worn thin.", false, ""},
		{"mood-weary-2", "Everything seems to take a little more out of you.", "Everything seemed to take a little more out of me.", false, "soft"},
		{"mood-weary-3", "You're tired in a way sleep won't mend.", "I was tired in a way sleep wouldn't mend.", true, ""},
		{"mood-weary-4", "All you want is a quiet corner.", "All I wanted was a quiet corner.", true, "blunt"},
	},
	"lonely": {
		{"mood-lonely-1", "You feel a little lonely.", "I felt a little lonely.", false, ""},
		{"mood-lonely-2", "You catch yourself listening for a familiar voice.", "I caught myself listening for a familiar voice.", false, "soft"},
		{"mood-lonely-3", "The town feels very big and very empty.", "The town felt very big and very empty.", true, ""},
		{"mood-lonely-4", "You'd give a lot for someone to talk to.", "I'd have given a lot for someone to talk to.", true, ""},
	},
	"anxious": {
		{"mood-anxious-1", "There's a knot in your stomach that won't loosen.", "There was a knot in my stomach that wouldn't loosen.", false, ""},
		{"mood-anxious-2", "You can't settle.", "I couldn't settle.", false, "blunt"},
		{"mood-anxious-3", "Your thoughts keep circling back to what might go wrong.", "My thoughts kept circling back to what might go wrong.", true, ""},
		{"mood-anxious-4", "Your heart won't stop hurrying.", "My heart wouldn't stop hurrying.", true, "soft"},
	},
	"sad": {
		{"mood-sad-1", "You feel low.", "I felt low.", false, ""},
		{"mood-sad-2", "A sadness has settled over you.", "A sadness had settled over me.", false, "soft"},
		{"mood-sad-3", "Your heart feels heavy.", "My heart felt heavy.", true, ""},
		{"mood-sad-4", "You could cry, if you let yourself.", "I could have cried, if I'd let myself.", true, "soft"},
	},
	"flat": {
		{"mood-flat-1", "You feel flat.", "I felt flat.", false, ""},
		{"mood-flat-2", "Nothing much seems worth the bother.", "Nothing much seemed worth the bother.", false, "blunt"},
		{"mood-flat-3", "The colour seems to have gone out of things.", "The colour seemed to have gone out of things.", true, ""},
		{"mood-flat-4", "You can't find the will for much of anything.", "I couldn't find the will for much of anything.", true, "blunt"},
	},
	"warm": {
		{"mood-warm-1", "Someone's kindness is still with you.", "Someone's kindness was still with me.", false, "soft"},
		{"mood-warm-2", "You're glad of the people around you.", "I was glad of the people around me.", false, ""},
		{"mood-warm-3", "You feel fond of the whole town just now.", "I felt fond of the whole town.", true, ""},
		{"mood-warm-4", "A warmth sits in your chest and stays.", "A warmth sat in my chest and stayed.", true, "soft"},
	},
	"at-ease": {
		{"mood-at-ease-1", "You feel at ease.", "I felt at ease.", false, ""},
		{"mood-at-ease-2", "Your shoulders have come down from around your ears.", "My shoulders had come down from around my ears.", false, "soft"},
		{"mood-at-ease-3", "You feel lighter than you have in days.", "I felt lighter than I had in days.", true, ""},
		{"mood-at-ease-4", "Everything seems to have come right.", "Everything seemed to have come right.", true, ""},
	},
	"cheerful": {
		{"mood-cheerful-1", "You're in good spirits.", "I was in good spirits.", false, ""},
		{"mood-cheerful-2", "You're in a chatty mood.", "I was in a chatty mood.", false, ""},
		{"mood-cheerful-3", "You could talk all day.", "I could have talked all day.", true, ""},
		{"mood-cheerful-4", "You keep finding things to smile about.", "I kept finding things to smile about.", true, "soft"},
	},
	"content": {
		{"mood-content-1", "You feel content.", "I felt content.", false, ""},
		{"mood-content-2", "Things are going well enough.", "Things were going well enough.", false, ""},
		{"mood-content-3", "You've no complaints.", "I'd no complaints.", false, "blunt"},
	},
	"buoyant": {
		{"mood-buoyant-1", "You feel buoyant, as if you might float off.", "I felt buoyant, as if I might float off.", true, ""},
		{"mood-buoyant-2", "Everything seems possible today.", "Everything seemed possible.", true, "soft"},
		{"mood-buoyant-3", "You're in fine form.", "I was in fine form.", true, "blunt"},
	},
}

// Nature leans for the lines (Warm, 1 to 10).
const (
	moodBluntBelow = 4 // Prickly, 1 to 3: no soft lines.
	moodSoftFrom   = 8 // Warm, 8 to 10: no blunt lines.
	moodAnxiousAt  = 8 // Focused nerves, 8 to 10: a low with no cause reads anxious.
)

func moodPhraseIDs() []string {
	var ids []string
	for _, kind := range []PerceptionKind{FeelingLow, GoodSpirits} {
		for _, state := range moodStates[kind] {
			for _, l := range moodLines[state] {
				ids = append(ids, l.id, "journal-"+l.id)
			}
		}
	}
	return ids
}

// moodState is the emotional state a shown mood reads as, from what the
// person is feeling now. It's "" when no mood shows.
func (b *Town) moodState(id string) string {
	e := b.Entities[id]
	switch b.moodShift(e) {
	case -1:
		switch {
		case b.mourns(id) != "":
			return "grieving"
		case e.Embarrassed > 0:
			return "ashamed"
		case e.Irritated > 0:
			return "frustrated"
		case b.wornOut(e):
			return "weary"
		case e.NeedFelt == WantCompany || e.NeedFelt == WantFamily:
			return "lonely"
		case e.Nerves >= moodAnxiousAt:
			return "anxious"
		}
		// Nothing in particular: the warmer feel it as sadness, the prickly as
		// flatness, by the seed.
		if int(seededSample(b.Seed, "mood/plain/"+id, 0)%10) < e.Warm {
			return "sad"
		}
		return "flat"
	case 1:
		switch {
		case e.Pleased > 0:
			return "warm"
		case e.ReliefTurns > 0:
			return "at-ease"
		case len(b.circleOf(id)) > 1:
			return "cheerful" // In company (table_seats.go).
		case e.Mood >= maxMood:
			return "buoyant"
		}
		return "content"
	}
	return ""
}

// moodWords is the line a shown mood reads as for this person today, or ""
// with no mood showing.
func (b *Town) moodWords(id string, tick int64) (moodLine, bool) {
	state := b.moodState(id)
	if state == "" {
		return moodLine{}, false
	}
	e := b.Entities[id]
	deep := e.Mood <= -maxMood || e.Mood >= maxMood
	lines := b.moodFits(moodLines[state], deep, e.Warm)
	// Today's line is never yesterday's: days alternate between the bucket's
	// even and odd lines, so two days running can't land on the same one.
	day := townDay(tick)
	if !b.MinuteClock {
		day = tick / int64(b.moodStep())
	}
	half := (len(lines) + 1 - int(day%2)) / 2
	if half == 0 {
		return lines[0], true
	}
	pick := 2*int(seededSample(b.Seed, fmt.Sprintf("mood/words/%s/%s/%d", id, state, day), 0)%uint64(half)) + int(day%2)
	return lines[min(pick, len(lines)-1)], true
}

// moodFits narrows a bucket to the lines for this depth and nature, keeping
// the whole bucket where nothing fits.
func (b *Town) moodFits(lines []moodLine, deep bool, warm int) []moodLine {
	byDepth := slices.DeleteFunc(slices.Clone(lines), func(l moodLine) bool { return l.deep != deep })
	if len(byDepth) == 0 {
		byDepth = slices.Clone(lines)
	}
	byNature := slices.DeleteFunc(slices.Clone(byDepth), func(l moodLine) bool {
		return (warm > 0 && warm < moodBluntBelow && l.tone == "soft") || (warm >= moodSoftFrom && l.tone == "blunt")
	})
	if len(byNature) == 0 {
		return byDepth
	}
	return byNature
}

// moodSentence is the scene's words for a mood line, from the catalog.
func (b *Town) moodSentence(l moodLine) string { return b.phrase(l.id, l.you) }

// moodLineFor finds the mood line whose scene words these are.
func (b *Town) moodLineFor(text string) (moodLine, PerceptionKind, bool) {
	for _, kind := range []PerceptionKind{FeelingLow, GoodSpirits} {
		for _, state := range moodStates[kind] {
			for _, l := range moodLines[state] {
				if text == b.moodSentence(l) || text == l.you {
					return l, kind, true
				}
			}
		}
	}
	return moodLine{}, "", false
}
