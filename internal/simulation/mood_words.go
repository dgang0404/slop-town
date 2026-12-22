// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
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
		{"mood-grieving-1", "The loss sits with you, {~quiet} and {~heavy}.", "The loss sat with me, {~quiet} and {~heavy}.", false, ""},
		{"mood-grieving-2", "You keep forgetting, and then {~m_remembering}.", "I kept forgetting, and then {~m_remembering}.", false, "soft"},
		{"mood-grieving-3", "Grief comes over you in a {~slow} wave.", "Grief came over me in a {~slow} wave.", true, ""},
		{"mood-grieving-4", "Everything seems to have a {~hole} in it.", "Everything seemed to have a {~hole} in it.", true, "blunt"},
	},
	"ashamed": {
		{"mood-ashamed-1", "Your face still burns {~a_little} when you think of it.", "My face still burned {~a_little} when I thought of it.", false, "soft"},
		{"mood-ashamed-2", "You wish you could take that {~moment} back.", "I wished I could take that {~moment} back.", false, ""},
		{"mood-ashamed-3", "You'd rather nobody {~m_looked_at} you just now.", "I'd rather nobody had {~m_looked_at} me.", true, ""},
		{"mood-ashamed-4", "You feel like a {~fool}.", "I felt like a {~fool}.", true, "blunt"},
	},
	"frustrated": {
		{"mood-frustrated-1", "You're {~out_of_sorts}, and short with yourself.", "I was {~out_of_sorts}, and short with myself.", false, ""},
		{"mood-frustrated-2", "Something has you clenching your {~jaw}.", "Something had me clenching my {~jaw}.", false, "blunt"},
		{"mood-frustrated-3", "You'd like {~very_much} to be listened to, for once.", "I'd have liked {~very_much} to be listened to, for once.", true, "soft"},
		{"mood-frustrated-4", "Your patience has {~worn} right through.", "My patience had {~worn} right through.", true, ""},
	},
	"weary": {
		{"mood-weary-1", "You feel {~worn_thin}.", "I felt {~worn_thin}.", false, ""},
		{"mood-weary-2", "Everything seems to take {~m_more_out} out of you.", "Everything seemed to take {~m_more_out} out of me.", false, "soft"},
		{"mood-weary-3", "You're tired in a way {~m_sleep_mend} won't mend.", "I was tired in a way {~m_sleep_mend} wouldn't mend.", true, ""},
		{"mood-weary-4", "All you want is a {~corner} somewhere quiet.", "All I wanted was a {~corner} somewhere quiet.", true, "blunt"},
	},
	"lonely": {
		{"mood-lonely-1", "You feel {~a_little} lonely.", "I felt {~a_little} lonely.", false, ""},
		{"mood-lonely-2", "You catch yourself listening for a {~familiar} voice.", "I caught myself listening for a {~familiar} voice.", false, "soft"},
		{"mood-lonely-3", "The town feels very {~big} and very {~empty}.", "The town felt very {~big} and very {~empty}.", true, ""},
		{"mood-lonely-4", "You'd give {~m_a_lot} for someone to {~m_talk_to}.", "I'd have given {~m_a_lot} for someone to {~m_talk_to}.", true, ""},
	},
	"anxious": {
		{"mood-anxious-1", "There's a {~knot} in your stomach that won't loosen.", "There was a {~knot} in my stomach that wouldn't loosen.", false, ""},
		{"mood-anxious-2", "You can't {~m_settle}.", "I couldn't {~m_settle}.", false, "blunt"},
		{"mood-anxious-3", "Your thoughts keep circling back to what might go {~wrong}.", "My thoughts kept circling back to what might go {~wrong}.", true, ""},
		{"mood-anxious-4", "Your heart won't stop {~m_hurrying}.", "My heart wouldn't stop {~m_hurrying}.", true, "soft"},
	},
	"sad": {
		{"mood-sad-1", "You feel {~low}.", "I felt {~low}.", false, ""},
		{"mood-sad-2", "A {~sadness} has settled over you.", "A {~sadness} had settled over me.", false, "soft"},
		{"mood-sad-3", "Your heart feels {~heavy}.", "My heart felt {~heavy}.", true, ""},
		{"mood-sad-4", "You feel close to {~m_tears}.", "I felt close to {~m_tears}.", true, "soft"},
	},
	"flat": {
		{"mood-flat-1", "You feel {~flat}.", "I felt {~flat}.", false, ""},
		{"mood-flat-2", "Nothing much seems worth {~m_the_bother}.", "Nothing much seemed worth {~m_the_bother}.", false, "blunt"},
		{"mood-flat-3", "The {~colour} seems to have gone out of things.", "The {~colour} seemed to have gone out of things.", true, ""},
		{"mood-flat-4", "You can't find the {~m_will} for much of anything.", "I couldn't find the {~m_will} for much of anything.", true, "blunt"},
	},
	"warm": {
		{"mood-warm-1", "Someone's {~kindness} is still with you.", "Someone's {~kindness} was still with me.", false, "soft"},
		{"mood-warm-2", "You're glad of the people {~m_nearby}.", "I was glad of the people {~m_nearby}.", false, ""},
		{"mood-warm-3", "You feel fond of the {~whole} town just now.", "I felt fond of the {~whole} town.", true, ""},
		{"mood-warm-4", "A {~warmth} sits in your chest and stays.", "A {~warmth} sat in my chest and stayed.", true, "soft"},
	},
	"at-ease": {
		{"mood-at-ease-1", "You feel {~at_ease}.", "I felt {~at_ease}.", false, ""},
		{"mood-at-ease-2", "Your shoulders have {~m_come_down} from around your ears.", "My shoulders had {~m_come_down} from around my ears.", false, "soft"},
		{"mood-at-ease-3", "You feel {~lighter} than you have in days.", "I felt {~lighter} than I had in days.", true, ""},
		{"mood-at-ease-4", "Everything seems to have {~m_come_right}.", "Everything seemed to have {~m_come_right}.", true, ""},
	},
	"cheerful": {
		{"mood-cheerful-1", "You're in {~good} spirits.", "I was in {~good} spirits.", false, ""},
		{"mood-cheerful-2", "You're in a {~chatty} mood.", "I was in a {~chatty} mood.", false, ""},
		{"mood-cheerful-3", "You feel like {~m_chatting} all day.", "I felt like {~m_chatting} all day.", true, ""},
		{"mood-cheerful-4", "You keep finding things to {~smile} about.", "I kept finding things to {~smile} about.", true, "soft"},
	},
	"content": {
		{"mood-content-1", "You feel {~content}.", "I felt {~content}.", false, ""},
		{"mood-content-2", "Things are going {~well_enough}.", "Things were going {~well_enough}.", false, ""},
		{"mood-content-3", "You've {~m_no_complaints}.", "I'd {~m_no_complaints}.", false, "blunt"},
	},
	"buoyant": {
		{"mood-buoyant-1", "You feel {~m_buoyant}, as if you might {~m_float_off}.", "I felt {~m_buoyant}, as if I might {~m_float_off}.", true, ""},
		{"mood-buoyant-2", "Everything seems {~m_possible} today.", "Everything seemed {~m_possible}.", true, "soft"},
		{"mood-buoyant-3", "You're in {~fine} form.", "I was in {~fine} form.", true, "blunt"},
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
		if b.chance("mood/plain/"+id, 0, uint64(10), int64(e.Warm)) {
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
// moodSentence is a mood line as someone feels it, its words seeded for them
// and the day.
func (b *Town) moodSentence(l moodLine, who string) string {
	return b.phraseWith(l.id, l.you, map[string]string{"who": who})
}

// moodLineFor finds the mood line whose scene words these are, whatever
// words its slots were given (word_slots.go).
func (b *Town) moodLineFor(text string) (moodLine, PerceptionKind, bool) {
	l, kind, _, ok := b.moodLineSaid(text)
	return l, kind, ok
}

// moodLineSaid is moodLineFor with the words its slots held.
func (b *Town) moodLineSaid(text string) (moodLine, PerceptionKind, []string, bool) {
	for _, kind := range []PerceptionKind{FeelingLow, GoodSpirits} {
		for _, state := range moodStates[kind] {
			for _, l := range moodLines[state] {
				if words, ok := b.slotsSaid(cmp.Or(b.Phrases[l.id], l.you), text); ok {
					return l, kind, words, true
				}
			}
		}
	}
	return moodLine{}, "", nil, false
}

// moodRemembered is the journal's words for a mood line the scene said,
// with the same words in its slots.
func (b *Town) moodRemembered(text string) (string, bool) {
	l, _, words, ok := b.moodLineSaid(text)
	if !ok {
		return "", false
	}
	journal := b.phraseBody("journal-"+l.id, l.me)
	return b.fillSlotsLike(journal, b.slotKey("journal-"+l.id, nil), slotNames(cmp.Or(b.Phrases[l.id], l.you)), words), true
}

// How others show a mood: what can be seen, never a name for the hidden
// feeling (faces.go's rule). Each line is a catalog template with {name},
// and the "The" goes before a role but not a person's own name.
type moodLook struct{ id, look string }

var moodLooks = map[string][]moodLook{
	"grieving": {
		{"look-grieving-1", "The {name}'s eyes are {~red-rimmed}."},
		{"look-grieving-2", "The {name} is {~staring} at nothing in particular."},
		{"look-grieving-3", "The {name} moves {~slowly}, as if everything weighs more today."},
	},
	"ashamed": {
		{"look-ashamed-1", "The {name} won't quite meet anyone's eye."},
		{"look-ashamed-2", "The {name} is keeping to the {~edges}, head down."},
		{"look-ashamed-3", "The {name} has a {~hunted} look, as if waiting to be mentioned."},
	},
	"frustrated": {
		{"look-frustrated-1", "The {name} is drumming {~restless} fingers."},
		{"look-frustrated-2", "The {name} lets out a {~short}, {~sharp} sigh."},
		{"look-frustrated-3", "The {name} gives a small shake of the head at nothing."},
	},
	"weary": {
		{"look-weary-1", "The {name} looks {~worn_thin}."},
		{"look-weary-2", "The {name}'s shoulders {~sag}."},
		{"look-weary-3", "The {name} rubs at {~tired} eyes."},
	},
	"lonely": {
		{"look-lonely-1", "The {name} glances up whenever someone {~passes}."},
		{"look-lonely-2", "The {name} lingers, as if hoping someone will stop."},
		{"look-lonely-3", "The {name} is watching other people {~talk}."},
	},
	"anxious": {
		{"look-anxious-1", "The {name} keeps fidgeting with a {~button}."},
		{"look-anxious-2", "The {name} glances about, {~quick} and {~wary}."},
		{"look-anxious-3", "The {name} can't seem to keep still."},
	},
	"sad": {
		{"look-sad-1", "The {name} looks {~a_little} {~low}."},
		{"look-sad-2", "The {name}'s face has a {~quiet} {~heaviness} to it."},
		{"look-sad-3", "The {name} gives a {~long}, slow sigh."},
	},
	"flat": {
		{"look-flat-1", "The {name} looks {~flat} and far away."},
		{"look-flat-2", "The {name}'s face is {~blank} and {~tired}."},
		{"look-flat-3", "The {name} is going through the motions."},
	},
	"warm": {
		{"look-warm-1", "The {name} has a {~soft} look about the eyes."},
		{"look-warm-2", "The {name} has a kind word ready for anyone."},
		{"look-warm-3", "The {name} seems glad of the {~company}."},
		{"look-warm-4", "The {name} has a {~fond} look for everyone."},
	},
	"at-ease": {
		{"look-at-ease-1", "The {name} looks {~easy} and {~unhurried}."},
		{"look-at-ease-2", "The {name} looks loose and comfortable."},
		{"look-at-ease-3", "The {name} is {~humming} quietly."},
	},
	"cheerful": {
		{"look-cheerful-1", "The {name} looks {~cheerful}."},
		{"look-cheerful-2", "The {name} is quick to {~laugh} today."},
		{"look-cheerful-3", "The {name} has a {~lively} look."},
		{"look-cheerful-4", "The {name} is chatting easily with anyone nearby."},
		{"look-cheerful-5", "The {name} has a {~grin} that keeps coming back."},
	},
	"content": {
		{"look-content-1", "The {name} looks {~content}."},
		{"look-content-2", "The {name} looks settled."},
		{"look-content-3", "The {name} has a {~calm}, pleased air."},
		{"look-content-4", "The {name} goes about things without hurry."},
		{"look-content-5", "The {name} wears a {~small}, easy smile."},
		{"look-content-6", "The {name} seems at home in the day."},
	},
	"buoyant": {
		{"look-buoyant-1", "The {name} looks ready to take on the world."},
		{"look-buoyant-2", "The {name} practically {~glows}."},
		{"look-buoyant-3", "The {name} has a spring in every {~movement}."},
		{"look-buoyant-4", "The {name} looks bright-eyed and full of plans."},
		{"look-buoyant-5", "The {name} is whistling something {~cheerful}."},
	},
}

// Some keep a mood to themselves, by the seed and their nature: in a hundred.
// Seeded: each draws its own (seeded_number.go).
var (
	moodHiddenCareful = seededNumber{"mood hidden careful", 45, 65} // Careful, 8 to 10: they keep more of it in.
	moodHidden        = seededNumber{"mood hidden", 20, 40}
)

func moodLookIDs() []string {
	var ids []string
	for _, kind := range []PerceptionKind{FeelingLow, GoodSpirits} {
		for _, state := range moodStates[kind] {
			for _, l := range moodLooks[state] {
				ids = append(ids, l.id)
			}
		}
	}
	return ids
}

// moodShown is whether someone else's mood shows, low or good, and how.
func (b *Town) moodShown(id string, tick int64) (PerceptionKind, string) {
	look := b.moodLookOf(id, tick)
	if look == "" {
		return "", ""
	}
	if b.Entities[id].Mood < 0 {
		return FeelingLow, look
	}
	return GoodSpirits, look
}

// moodLookOf is how someone else's mood shows today, or "" if no mood shows
// or they keep it in. Which look is seeded for the person, state and day.
func (b *Town) moodLookOf(id string, tick int64) string {
	state := b.moodState(id)
	looks := moodLooks[state]
	if len(looks) == 0 {
		return ""
	}
	hides := uint64(b.numberOf(id, moodHidden))
	if b.startingTrait(id, "careful") >= focusedLevel {
		hides = uint64(b.numberOf(id, moodHiddenCareful))
	}
	if b.chance("mood/hidden/"+id+"/"+state, 0, uint64(100), int64(hides)) {
		return ""
	}
	day := townDay(tick)
	l := looks[seededSample(b.Seed, fmt.Sprintf("mood/look/%s/%s/%d", id, state, day), 0)%uint64(len(looks))]
	return b.fillPhrase(l.id, l.look, map[string]string{"name": b.Entities[id].Name})
}
