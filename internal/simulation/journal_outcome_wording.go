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
	"journal-outcome-in-bedroom", "journal-outcome-down-basement", "journal-outcome-stairs-bakery",
	"journal-outcome-in-basement", "journal-outcome-in-bakery-basement", "journal-outcome-porter-basement",
	"journal-outcome-up-street", "journal-outcome-in-porter-basement",
}

var journalOutcomeFallback = map[string]string{
	"journal-outcome-pause-walk":           "I paused my walk.",
	"journal-outcome-destination-moved":    "My destination moved, so I paused.",
	"journal-outcome-lose-destination":     "I lost sight of my destination.",
	"journal-outcome-rest-turn":            "I rested.",
	"journal-outcome-rest-sit":             "I sat down to rest.",
	"journal-outcome-head-apartment":       "I headed home to my apartment.",
	"journal-outcome-go-street":            "I went out onto the street.",
	"journal-outcome-in-apartment":         "I was in my apartment.",
	"journal-outcome-into-van":             "I climbed into my van.",
	"journal-outcome-out-van":              "I climbed out onto the street.",
	"journal-outcome-in-van":               "I was in my van.",
	"journal-outcome-good-spirits":         "I was in good spirits.",
	"journal-outcome-feel-low":             "I felt low.",
	"journal-outcome-enough-people":        "I'd had enough of people for now.",
	"journal-outcome-sleep":                "I lay down and went to sleep.",
	"journal-outcome-head-house":           "I headed home to my house.",
	"journal-outcome-in-house":             "I was in my house.",
	"journal-outcome-in-living-room":       "I was in my living room.",
	"journal-outcome-in-bedroom":           "I was in my bedroom.",
	"journal-outcome-down-basement":        "I went down to the basement.",
	"journal-outcome-stairs-bakery":        "I climbed the stairs into the bakery.",
	"journal-outcome-in-basement":          "I was in the basement.",
	"journal-outcome-in-bakery-basement":   "I was in the basement under the bakery.",
	"journal-outcome-porter-basement":      "I went down to the porter's basement.",
	"journal-outcome-up-street":            "I climbed up to the street.",
	"journal-outcome-in-porter-basement":   "I was in the porter's basement.",
}

var journalOutcomeByYou = map[string]string{
	"You pause your walk.":                        "journal-outcome-pause-walk",
	"Your destination moved. You pause.":          "journal-outcome-destination-moved",
	"You lose sight of your destination.":       "journal-outcome-lose-destination",
	"You rest for a turn.":                        "journal-outcome-rest-turn",
	"You sit down to rest.":                       "journal-outcome-rest-sit",
	"You head home to your apartment.":            "journal-outcome-head-apartment",
	"You go out onto the street.":                 "journal-outcome-go-street",
	"You are in your apartment.":                  "journal-outcome-in-apartment",
	"You climb into your van.":                    "journal-outcome-into-van",
	"You climb out onto the street.":              "journal-outcome-out-van",
	"You are in your van.":                        "journal-outcome-in-van",
	"You're in good spirits.":                     "journal-outcome-good-spirits",
	"You feel low.":                               "journal-outcome-feel-low",
	"You've had enough of people for now.":        "journal-outcome-enough-people",
	"You lie down and go to sleep.":               "journal-outcome-sleep",
	"You head home to your house.":                "journal-outcome-head-house",
	"You are in your house.":                      "journal-outcome-in-house",
	"You are in your living room.":                "journal-outcome-in-living-room",
	"You are in your bedroom.":                    "journal-outcome-in-bedroom",
	"You go down to the basement.":                "journal-outcome-down-basement",
	"You climb the stairs into the bakery.":       "journal-outcome-stairs-bakery",
	"You are in the basement.":                    "journal-outcome-in-basement",
	"You are in the basement under the bakery.":   "journal-outcome-in-bakery-basement",
	"You go down to the porter's basement.":       "journal-outcome-porter-basement",
	"You climb up to the street.":                 "journal-outcome-up-street",
	"You are in the porter's basement.":             "journal-outcome-in-porter-basement",
}

// JournalRemembered turns a second-person action outcome into first-person journal prose.
func JournalRemembered(b *Town, sentence string) string {
	if b == nil {
		b = &Town{}
	}
	if id, ok := journalOutcomeByYou[sentence]; ok {
		return b.phrase(id, journalOutcomeFallback[id])
	}
	for _, verb := range []struct{ present, past string }{
		{"introduce yourself", "introduced myself"}, {"discreetly take", "discreetly took"}, {"walk", "walked"}, {"move", "moved"},
		{"open", "opened"}, {"close", "closed"}, {"take", "took"}, {"put", "put"}, {"drop", "dropped"},
		{"crouch", "crouched"}, {"go", "went"}, {"head", "headed"}, {"step", "stepped"}, {"make", "made"}, {"arrive", "arrived"}, {"stand", "stood"}, {"knock", "knocked"}, {"find", "found"}, {"water", "watered"}, {"harvest", "harvested"}, {"knead", "kneaded"},
		{"get no answer", "got no answer"}, {"post", "posted"}, {"read", "read"}, {"feel", "felt"}, {"wait", "waited"}, {"are", "was"}, {"see", "saw"}, {"carry", "carried"},
	} {
		if tail, ok := strings.CutPrefix(sentence, "You "+verb.present); ok && (tail == "." || strings.HasPrefix(tail, " ")) {
			return "I " + verb.past + journalOwnHome.Replace(tail)
		}
	}
	return sentence
}