// SPDX-License-Identifier: GPL-3.0-or-later
// Code generated from cmd/sloptown/journal.en.json; do not edit by hand.
package simulation

import "strings"

var journalRecapPhraseIDs = []string{
	"recap-frame-journal",
	"recap-frame-sleep",
	"recap-frame-story",
	"recap-empty",
	"recap-beat-met",
	"recap-beat-place",
	"recap-beat-let-in",
	"recap-beat-rumor",
	"recap-beat-lie-found",
	"recap-beat-slip",
	"recap-beat-death",
	"recap-beat-found-dead",
	"recap-beat-confronted",
	"recap-beat-confession",
	"recap-beat-called-out",
	"recap-beat-goal",
	"recap-beat-accused",
	"recap-beat-accused-by",
	"recap-beat-hope",
	"recap-beat-solved",
	"recap-beat-escaped",
	"recap-beat-helped",
	"recap-beat-helped-by",
	"recap-beat-saw-fall",
	"recap-beat-taken",
	"recap-beat-saw-taken",
	"recap-beat-saw-carried",
	"recap-beat-saw-buried",
	"recap-beat-weapon",
	"recap-beat-confided",
	"recap-beat-overheard",
	"recap-beat-caught",
	"recap-beat-condoled",
	"recap-beat-condoled-by",
	"recap-beat-sympathy-heard",
	"recap-felt-pleased",
	"recap-felt-irritated",
	"recap-felt-low",
	"recap-felt-embarrassed",
	"recap-felt-after-pleased",
	"recap-felt-after-irritated",
	"recap-felt-after-low",
	"recap-felt-after-embarrassed",
	"recap-felt-pleased-2", "recap-felt-pleased-3", "recap-felt-pleased-4",
	"recap-felt-irritated-2", "recap-felt-irritated-3", "recap-felt-irritated-4",
	"recap-felt-low-2", "recap-felt-low-3", "recap-felt-low-4",
	"recap-felt-embarrassed-2", "recap-felt-embarrassed-3", "recap-felt-embarrassed-4",
	"recap-felt-after-pleased-2", "recap-felt-after-pleased-3", "recap-felt-after-pleased-4",
	"recap-felt-after-irritated-2", "recap-felt-after-irritated-3", "recap-felt-after-irritated-4",
	"recap-felt-after-low-2", "recap-felt-after-low-3", "recap-felt-after-low-4",
	"recap-felt-after-embarrassed-2", "recap-felt-after-embarrassed-3", "recap-felt-after-embarrassed-4",
	"recap-quiet-morning",
	"recap-quiet-afternoon",
	"recap-quiet-evening",
	"recap-quiet-night",
	"recap-quiet-day",
	"recap-quiet-days",
	"remember-help",
	"remember-drawn-in",
	"remember-lie",
	"remember-death",
	"remember-quarrel",
	"remember-wedding",
	"narr-walk-arrival",
	"journal-people-title",
	"journal-people-no-intro",
	"journal-people-no-match",
	"journal-people-known",
	"journal-people-host",
	"journal-people-intro-self",
	"journal-people-heading",
	"journal-people-noticed",
	"journal-people-quoted",
	"journal-people-address",
	"journal-people-phone",
	"journal-people-meeting-on",
}

var journalRecapFallback = map[string]string{
	"recap-frame-journal":          "Looking back on the day: {lines}",
	"recap-frame-sleep":            "Looking back on the day: {lines}",
	"recap-frame-story":            "The day so far: {lines}",
	"recap-empty":                  "Nothing much has happened today.",
	"recap-beat-met":               "I met {who}.",
	"recap-beat-place":             "I went to {where} for the first time.",
	"recap-beat-let-in":            "{Who} let me into {possessive} home.",
	"recap-beat-rumor":             "{Who} told me something about someone else.",
	"recap-beat-lie-found":         "I found out that what {who} told me wasn't true.",
	"recap-beat-slip":              "{Who}'s eyes slipped away from mine as {subject} told me.",
	"recap-beat-death":             "Word came that {who} had died.",
	"recap-beat-found-dead":        "I found {who} lying still, and {subject} {werent} breathing.",
	"recap-beat-confronted":        "I told {who} {possessive} story didn't hold up.",
	"recap-beat-confession":        "{Who} confessed to me.",
	"recap-beat-called-out":        "{Who} told me my story didn't hold up.",
	"recap-beat-goal":              "Something I'd long hoped for came true.",
	"recap-beat-accused":           "I accused {who}.",
	"recap-beat-accused-by":        "{Who} accused me.",
	"recap-beat-hope":              "I found myself thinking about what I hope for.",
	"recap-beat-solved":            "I named {who} as the one who did it, and it all came out.",
	"recap-beat-escaped":           "The trail went cold. {Who} got away with it.",
	"recap-beat-helped":            "I brought {who} what {theyd} asked for.",
	"recap-beat-helped-by":         "{Who} brought me what I'd asked for.",
	"recap-beat-saw-fall":          "I saw {who} fall.",
	"recap-beat-taken":             "{Who} took me away to the cell.",
	"recap-beat-saw-taken":         "I saw {who} taken away.",
	"recap-beat-saw-carried":       "I saw {who} carried home.",
	"recap-beat-saw-buried":        "I saw {who} laid to rest.",
	"recap-beat-weapon":            "I found {who}, and it bore the mark of what had been done.",
	"recap-beat-confided":          "{Who} told me {subject} did it.",
	"recap-beat-overheard":         "I overheard {who} say {subject} did it.",
	"recap-beat-caught":            "I caught someone saying they'd done it, but not who.",
	"recap-beat-condoled":          "I told {who} I was sorry for {possessive} loss.",
	"recap-beat-condoled-by":       "{Who} came to say {subject} {were} sorry for my loss.",
	"recap-beat-sympathy-heard":    "I heard {who} offer sympathy.",
	"recap-felt-pleased":           "{Who} made me glad.",
	"recap-felt-irritated":         "{Who} got on my nerves.",
	"recap-felt-low":               "I felt low about {who}.",
	"recap-felt-embarrassed":       "I felt foolish in front of {who}.",
	"recap-felt-after-pleased":     "It gladdened me.",
	"recap-felt-after-irritated":   "It rankled.",
	"recap-felt-after-low":         "It weighed on me.",
	"recap-felt-after-embarrassed": "I felt foolish.",
	// Variants (variant.go): the same feeling, worded another way.
	"recap-felt-pleased-2":           "{Who} brightened my day.",
	"recap-felt-pleased-3":           "I was glad of {who}.",
	"recap-felt-pleased-4":           "{Who} put me in a good humour.",
	"recap-felt-irritated-2":         "{Who} tried my patience.",
	"recap-felt-irritated-3":         "{Who} set my teeth on edge.",
	"recap-felt-irritated-4":         "{Who} rubbed me up the wrong way.",
	"recap-felt-low-2":               "{Who} left me feeling low.",
	"recap-felt-low-3":               "Thinking of {who} brought me down.",
	"recap-felt-low-4":               "I came away from {who} heavy-hearted.",
	"recap-felt-embarrassed-2":       "I made a fool of myself in front of {who}.",
	"recap-felt-embarrassed-3":       "My face burned in front of {who}.",
	"recap-felt-embarrassed-4":       "I wished {who} hadn't seen that.",
	"recap-felt-after-pleased-2":     "It lifted me.",
	"recap-felt-after-pleased-3":     "I was glad of it.",
	"recap-felt-after-pleased-4":     "It put a smile on my face.",
	"recap-felt-after-irritated-2":   "It got under my skin.",
	"recap-felt-after-irritated-3":   "I'm still cross about it.",
	"recap-felt-after-irritated-4":   "It needled me.",
	"recap-felt-after-low-2":         "It stayed with me.",
	"recap-felt-after-low-3":         "It brought me down.",
	"recap-felt-after-low-4":         "I couldn't shake it.",
	"recap-felt-after-embarrassed-2": "I still wince at it.",
	"recap-felt-after-embarrassed-3": "I'd rather forget it.",
	"recap-felt-after-embarrassed-4": "My face burns to think of it.",
	"recap-quiet-morning":            "The morning passed quietly {where}.",
	"recap-quiet-afternoon":          "The afternoon passed quietly {where}.",
	"recap-quiet-evening":            "The evening passed quietly {where}.",
	"recap-quiet-night":              "The night passed quietly {where}.",
	"recap-quiet-day":                "The day passed quietly {where}.",
	"recap-quiet-days":               "The days passed quietly {where}.",
	"remember-help":                  "You remember the day {who} brought you what you'd asked for.",
	"remember-drawn-in":              "You remember the day {who} drew you into the talk.",
	"remember-lie":                   "You remember the story {who} told you that wasn't true.",
	"remember-death":                 "You think of {who}, and that they're gone.",
	"remember-quarrel":               "You remember your falling-out with {who}.",
	"remember-wedding":               "You remember the day you married {who}.",
	"narr-walk-arrival":              "You reach the {object}.",
	"journal-people-title":           "People I’ve met",
	"journal-people-no-intro":        "I haven’t exchanged introductions with anyone yet.",
	"journal-people-no-match":        "I haven’t met anyone by that name.",
	"journal-people-known":           "I’ve known them from around town for a while.",
	"journal-people-host":            "They’re putting me up in their basement.",
	"journal-people-intro-self":      "I introduced myself",
	"journal-people-heading":         "The {name}",
	"journal-people-noticed":         "I noticed {detail}.",
	"journal-people-quoted":          "They said, “{words}”",
	"journal-people-address":         "Mailing address: {address}. Shared on {date}.",
	"journal-people-phone":           "Telephone: {number}. Shared on {date}.",
	"journal-people-meeting-on":      " on {date}.",
}

func (b *Town) recapPhrase(id string) string {
	if b == nil {
		b = &Town{}
	}
	fallback := journalRecapFallback[id]
	return b.phrase(id, fallback)
}

func (b *Town) RecapPlainBeat(kind string) string    { return b.recapPhrase("recap-beat-" + kind) }
func (b *Town) RecapPlainFelt(feeling string) string { return b.recapPhrase("recap-felt-" + feeling) }
func (b *Town) RecapPlainFeltAfter(feeling string) string {
	return b.recapPhrase("recap-felt-after-" + feeling)
}

// RecapFelt and RecapFeltAfter word a feeling in the recap, one of the
// phrase's variants by the line's seeded pick (variant.go), so the same
// feeling reads differently from day to day and person to person.
func (b *Town) RecapFelt(feeling string, pick uint64) string {
	return b.recapVariant("recap-felt-"+feeling, pick)
}
func (b *Town) RecapFeltAfter(feeling string, pick uint64) string {
	return b.recapVariant("recap-felt-after-"+feeling, pick)
}

func (b *Town) recapVariant(id string, pick uint64) string {
	if b == nil {
		b = &Town{}
	}
	return b.variant(id, pick, func(id string) string { return journalRecapFallback[id] })
}
func (b *Town) RecapPlainQuiet(part string) string { return b.recapPhrase("recap-quiet-" + part) }

func RecapFrame(b *Town, frame string) string {
	if b == nil {
		b = &Town{}
	}
	id := map[string]string{"journal": "recap-frame-journal", "sleep": "recap-frame-sleep", "story": "recap-frame-story"}[frame]
	if id == "" {
		return ""
	}
	return b.recapPhrase(id)
}

func RecapEmpty(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("recap-empty")
}

func RememberOnMeeting(b *Town, kind, who string) string {
	if b == nil {
		b = &Town{}
	}
	id := "remember-" + kind
	phrase := b.recapPhrase(id)
	if phrase == "" {
		return ""
	}
	return strings.ReplaceAll(phrase, "{who}", who)
}

func NarrWalkArrival(b *Town, object string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("narr-walk-arrival", "You reach the "+object+".", map[string]string{"object": object})
}

func JournalPeopleTitle(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-title")
}
func JournalPeopleNoIntro(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-no-intro")
}
func JournalPeopleNoMatch(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-no-match")
}
func JournalPeopleKnown(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-known")
}
func JournalPeopleHost(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-host")
}
func JournalPeopleIntroSelf(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.recapPhrase("journal-people-intro-self")
}
func JournalPeopleHeading(b *Town, name string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-people-heading", "The "+name, map[string]string{"name": name})
}
func JournalPeopleNoticed(b *Town, detail string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-people-noticed", "I noticed "+detail+".", map[string]string{"detail": detail})
}
func JournalPeopleQuoted(b *Town, words string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-people-quoted", `They said, “`+words+`”`, map[string]string{"words": words})
}
func JournalPeopleAddress(b *Town, address, date string) string {
	if b == nil {
		b = &Town{}
	}
	vars := map[string]string{"address": address, "date": date}
	return b.fillPhrase("journal-people-address", "Mailing address: "+address+". Shared on "+date+".", vars)
}
func JournalPeoplePhone(b *Town, number, date string) string {
	if b == nil {
		b = &Town{}
	}
	vars := map[string]string{"number": number, "date": date}
	return b.fillPhrase("journal-people-phone", "Telephone: "+number+". Shared on "+date+".", vars)
}
func JournalPeopleMeetingOn(b *Town, date string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-people-meeting-on", " on "+date+".", map[string]string{"date": date})
}
