// SPDX-License-Identifier: GPL-3.0-or-later
// Code generated from cmd/sloptown/journal.en.json; do not edit by hand.
package simulation

import "strings"

var journalRecapPhraseIDs = []string{
	"remember-help",
	"remember-drawn-in",
	"remember-lie",
	"remember-death",
	"remember-quarrel",
	"remember-wedding",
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
	// Variants (variant.go): the same feeling, worded another way.
	"remember-help":             "You remember the day {who} brought you what you'd asked for.",
	"remember-drawn-in":         "You remember the day {who} drew you into the talk.",
	"remember-lie":              "You remember the story {who} told you that wasn't true.",
	"remember-death":            "You think of {who}, and that they're gone.",
	"remember-quarrel":          "You remember your falling-out with {who}.",
	"remember-wedding":          "You remember the day you married {who}.",
	"narr-walk-arrival":         "You reach the {object}.",
	"journal-people-title":      "People I’ve met",
	"journal-people-no-intro":   "I haven’t exchanged introductions with anyone yet.",
	"journal-people-no-match":   "I haven’t met anyone by that name.",
	"journal-people-known":      "I’ve known them from around town for a while.",
	"journal-people-host":       "They’re putting me up in their basement.",
	"journal-people-intro-self": "I introduced myself",
	"journal-people-heading":    "The {name}",
	"journal-people-noticed":    "I noticed {detail}.",
	"journal-people-quoted":     "They said, “{words}”",
	"journal-people-address":    "Mailing address: {address}. Shared on {date}.",
	"journal-people-phone":      "Telephone: {number}. Shared on {date}.",
	"journal-people-meeting-on": " on {date}.",
}

func (b *Town) recapPhrase(id string) string {
	if b == nil {
		b = &Town{}
	}
	fallback := journalRecapFallback[id]
	return b.phrase(id, fallback)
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
