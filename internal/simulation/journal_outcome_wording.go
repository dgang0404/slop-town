// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var journalOwnHome = strings.NewReplacer(
	" in your living room", " in my living room", " in your bedroom", " in my bedroom",
	" in your house", " in my house", " in your apartment", " in my apartment", " in your van", " in my van",
)

var journalOutcomePhraseIDs = []string{
	"journal-outcome-pause-walk", "journal-outcome-destination-moved", "journal-outcome-lose-destination",
	"journal-outcome-rest-turn", "journal-outcome-rest-sit", "journal-outcome-head-apartment",
	"journal-outcome-go-street", "journal-outcome-in-apartment", "journal-outcome-into-van",
	"journal-outcome-out-van", "journal-outcome-in-van", "journal-outcome-good-spirits",
	"journal-outcome-feel-low", "journal-outcome-enough-people", "journal-outcome-sleep",
	"journal-outcome-head-house", "journal-outcome-in-house", "journal-outcome-in-living-room",
	"journal-outcome-in-bedroom", "journal-outcome-down-basement", "journal-outcome-stairs-workplace",
	"journal-outcome-in-basement", "journal-outcome-in-workplace-basement", "journal-outcome-hosted-basement",
	"journal-outcome-up-street",
}

var journalOutcomeFallback = map[string]string{
	"journal-outcome-pause-walk":            "I paused my walk.",
	"journal-outcome-destination-moved":     "My destination moved, so I paused.",
	"journal-outcome-lose-destination":      "I lost sight of my destination.",
	"journal-outcome-rest-turn":             "I rested.",
	"journal-outcome-rest-sit":              "I sat down to rest.",
	"journal-outcome-head-apartment":        "I headed home to my apartment.",
	"journal-outcome-go-street":             "I went out onto the street.",
	"journal-outcome-in-apartment":          "I was in my apartment.",
	"journal-outcome-into-van":              "I climbed into my van.",
	"journal-outcome-out-van":               "I climbed out onto the street.",
	"journal-outcome-in-van":                "I was in my van.",
	"journal-outcome-good-spirits":          "I was in good spirits.",
	"journal-outcome-feel-low":              "I felt low.",
	"journal-outcome-enough-people":         "I'd had enough of people for now.",
	"journal-outcome-sleep":                 "I lay down and went to sleep.",
	"journal-outcome-head-house":            "I headed home to my house.",
	"journal-outcome-in-house":              "I was in my house.",
	"journal-outcome-in-living-room":        "I was in my living room.",
	"journal-outcome-in-bedroom":            "I was in my bedroom.",
	"journal-outcome-down-basement":         "I went down to the basement.",
	"journal-outcome-stairs-workplace":      "I climbed the stairs into the {workplace}.",
	"journal-outcome-in-basement":           "I was in the basement.",
	"journal-outcome-in-workplace-basement": "I was in the basement under the {workplace}.",
	"journal-outcome-hosted-basement":       "I went down to {host}'s basement.",
	"journal-outcome-up-street":             "I climbed up to the street.",
}

var journalOutcomeByYou = map[string]string{
	"You pause your walk.":                           "journal-outcome-pause-walk",
	"Your destination moved. You pause.":             "journal-outcome-destination-moved",
	"You lose sight of your destination.":            "journal-outcome-lose-destination",
	"You head home to your apartment.":               "journal-outcome-head-apartment",
	"You go out onto the street.":                    "journal-outcome-go-street",
	"You are in your apartment.":                     "journal-outcome-in-apartment",
	"You are in your van.":                           "journal-outcome-in-van",
	"You're in good spirits.":                        "journal-outcome-good-spirits",
	"You feel low.":                                  "journal-outcome-feel-low",
	"You've had enough of people for now.":           "journal-outcome-enough-people",
	"You lie down and go to sleep.":                  "journal-outcome-sleep",
	"You head home to your house.":                   "journal-outcome-head-house",
	"You are in your house.":                         "journal-outcome-in-house",
	"You are in your living room.":                   "journal-outcome-in-living-room",
	"You are in your bedroom.":                       "journal-outcome-in-bedroom",
	"You rest for a turn.":                           "journal-outcome-rest-turn",
	"You sit down to rest.":                          "journal-outcome-rest-sit",
	"You climb into your van.":                       "journal-outcome-into-van",
	"You climb out onto the street.":                 "journal-outcome-out-van",
	"You go down to the basement.":                   "journal-outcome-down-basement",
	"You climb up to the street.":                    "journal-outcome-up-street",
	"You climb the stairs into the {workplace}.":     "journal-outcome-stairs-workplace",
	"You are in the basement.":                       "journal-outcome-in-basement",
	"You are in the basement under the {workplace}.": "journal-outcome-in-workplace-basement",
}

// JournalRemembered turns a second-person action outcome into first-person journal prose.
// journalOutcomeByScene are the self lines the journal remembers, by the
// room view's line for them.
var journalOutcomeByScene = map[string]string{
	"scene-good-spirits":           "journal-outcome-good-spirits",
	"scene-feeling-low":            "journal-outcome-feel-low",
	"scene-had-enough-of-people":   "journal-outcome-enough-people",
	"spatial-pause-walk":           "journal-outcome-pause-walk",
	"spatial-destination-moved":    "journal-outcome-destination-moved",
	"spatial-lose-destination":     "journal-outcome-lose-destination",
	"spatial-home-enter-apartment": "journal-outcome-head-apartment",
	"spatial-home-enter-house":     "journal-outcome-head-house",
	"rest-turn":                    "journal-outcome-rest-turn",
	"rest-begin":                   "journal-outcome-rest-sit",
	"spatial-home-enter-van":       "journal-outcome-into-van",
	"spatial-home-exit-van":        "journal-outcome-out-van",
	"spatial-home-enter-basement":  "journal-outcome-down-basement",
	"spatial-home-exit-up-street":  "journal-outcome-up-street",
}

func JournalRemembered(b *Town, sentence string) string {
	if b == nil {
		b = &Town{}
	}
	key := sentence
	if strings.Contains(sentence, b.Workplace()) {
		key = strings.Replace(sentence, "the "+b.Workplace()+".", "the {workplace}.", 1)
	}
	if id, ok := journalOutcomeByYou[key]; ok {
		return b.phrase(id, journalOutcomeFallback[id])
	}
	for scene, id := range journalOutcomeByScene { // Their words vary by slot, so they're read by template.
		if b.saidAs(scene, sentence) {
			return b.phrase(id, journalOutcomeFallback[id])
		}
	}
	if host, ok := strings.CutPrefix(sentence, "You go down to "); ok && strings.HasSuffix(host, "'s basement.") {
		return b.fillPhrase("journal-outcome-hosted-basement", journalOutcomeFallback["journal-outcome-hosted-basement"], map[string]string{"host": strings.TrimSuffix(host, "'s basement.")})
	}
	if line, ok := journalRewindLine(b, sentence); ok {
		return line // rewind.go
	}
	if line, ok := journalFightLine(b, sentence); ok {
		return line // fight.go
	}
	if line, ok := journalLawLine(b, sentence); ok {
		return line // alarm.go
	}
	if line, ok := journalAccuseLine(b, sentence); ok {
		return line // accuse.go
	}
	for _, kind := range hobbyKinds {
		if sentence == b.hobbyBegin(kind) {
			return b.fillPhrase("journal-hobby", "I spent a while practising "+kind+".", map[string]string{"hobby": kind})
		}
	}
	if line, ok := journalLessonLine(b, sentence); ok {
		return line // master.go
	}
	if line, ok := journalJoinLine(b, sentence); ok {
		return line // join_law.go
	}
	if line, ok := journalRememberedVerb(b, sentence); ok {
		return line
	}
	return sentence
}
