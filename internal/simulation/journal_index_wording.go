// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var journalIndexPhraseIDs = []string{
	"journal-book-title", "journal-chapter-heading", "journal-walk-arrival",
	"journal-index-first-title", "journal-index-first-empty", "journal-index-first-nomatch",
	"journal-index-last-title", "journal-index-last-empty", "journal-index-last-nomatch",
	"journal-leads-title", "journal-leads-empty", "journal-leads-question",
	"journal-accounts-title", "journal-accounts-empty",
	"journal-accounts-telling-witness", "journal-accounts-telling-own", "journal-accounts-telling-hearsay",
	"journal-accounts-awaiting",
	"journal-sense-see", "journal-sense-hear", "journal-verb-saw", "journal-verb-heard",
	"journal-first-saw-unspecified", "journal-first-saw-landmark", "journal-first-saw-here",
	"journal-first-saw-bearing", "journal-first-saw-container", "journal-first-saw-inventory",
	"journal-last-saw-unspecified", "journal-last-saw-landmark", "journal-last-saw-here",
	"journal-last-saw-bearing", "journal-last-saw-container", "journal-last-saw-inventory",
	"journal-perception-in_hosted_basement", "journal-perception-in_workroom", "journal-perception-on_street",
	"journal-perception-in_bakery_doorway", "journal-perception-in_bakery", "journal-perception-sitting_down",
	"journal-perception-tired_legs", "journal-perception-feeling_relieved", "journal-perception-lingering_relief",
	"journal-perception-door_creak", "journal-perception-footsteps", "journal-perception-clatter",
	"journal-perception-knock", "journal-perception-shout_for_help", "journal-perception-scuffle", "journal-perception-dim_light",
}

var journalFirstSawFallback = map[DiscoveryLocation]string{
	LocationUnspecified: "I saw the {object}.",
	LocationLandmark:    "I saw the {object} {landmark}.",
	LocationHere:        "I saw the {object} here.",
	LocationBearing:     "I saw the {object} to the {bearing}.",
	LocationContainer:   "I saw the {object} in the {container}.",
	LocationInventory:   "I carried the {object}.",
}

var journalLastSawFallback = map[DiscoveryLocation]string{
	LocationUnspecified: "I last saw the {object}.",
	LocationLandmark:    "I last saw the {object} {landmark}.",
	LocationHere:        "I last saw the {object} right beside me.",
	LocationBearing:     "I last saw the {object} to the {bearing}.",
	LocationContainer:   "I last saw the {object} in the {container}.",
	LocationInventory:   "I was carrying the {object}.",
}

var journalPerceptionFallback = map[PerceptionKind]string{
	InHostedBasement:   "I was in the basement.",
	InWorkroom:         "I was in the bakery workroom.",
	OnStreet:           "I was on the street.",
	InWorkplaceDoorway: "I was in the bakery doorway.",
	InWorkplace:        "I was in the bakery.",
	SittingDown:        "I was sitting down.",
	TiredLegs:          "My legs felt tired.",
	FeelingRelieved:    "I felt relieved.",
	LingeringRelief:    "A little of that relief lingered.",
	DoorCreak:          "I heard a door creak.",
	Music:              "I heard music.",
	Footsteps:          "I heard footsteps.",
	Clatter:            "I heard a clatter.",
	Knock:              "I heard a knock.",
	ShoutForHelp:       "I heard someone shout for help.",
	Scuffle:            "I heard a scuffle.",
	DimLight:           "The light was dim.",
}

// journalFeelingFallback puts how the player felt in their own words: the
// journal said “You'd like some company.” among its “I” lines (found reading
// a large town's first day, version 261).
var journalFeelingFallback = map[PerceptionKind]string{
	GoodSpirits:       "I was in good spirits.",
	FeelingLow:        "I felt low.",
	HadEnoughOfPeople: "I'd had enough of people for a while.",
	WantCompany:       "I wanted some company.",
	WantSolitude:      "I wanted some time to myself.",
	Hungry:            "I was hungry.",
	Irritable:         "I was irritable.",
	Groggy:            "I was groggy.",
	Exhausted:         "I was exhausted.",
	WantAir:           "I felt cooped up.",
	WantFamily:        "I missed my family.",
	WantEase:          "I could have done with a sit-down.",
	WantWork:          "I felt at a loose end.",
}

func journalSightingPrefix(lastSeen bool) string {
	if lastSeen {
		return "journal-last-saw-"
	}
	return "journal-first-saw-"
}

func journalSightingFallback(lastSeen bool, loc DiscoveryLocation) string {
	if lastSeen {
		return journalLastSawFallback[loc]
	}
	return journalFirstSawFallback[loc]
}

// JournalBookTitle is the heading for the exported journal book.
func JournalBookTitle(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.phrase("journal-book-title", "My journal")
}

func JournalChapterHeading(b *Town, number int, title string) string {
	if b == nil {
		b = &Town{}
	}
	vars := map[string]string{"number": itoa(number), "title": title}
	return b.fillPhrase("journal-chapter-heading", "Chapter "+itoa(number)+" — "+title, vars)
}

func JournalWalkArrival(b *Town, name string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-walk-arrival", "I reached the "+name+".", map[string]string{"object": name})
}

func JournalIndexTitle(b *Town, lastSeen bool) string {
	if b == nil {
		b = &Town{}
	}
	if lastSeen {
		return b.phrase("journal-index-last-title", "My last recorded sightings")
	}
	return b.phrase("journal-index-first-title", "My first sightings")
}

func JournalIndexEmpty(b *Town, lastSeen, noMatch bool) string {
	if b == nil {
		b = &Town{}
	}
	if noMatch {
		if lastSeen {
			return b.phrase("journal-index-last-nomatch", "I haven\u2019t recorded a sighting by that name.")
		}
		return b.phrase("journal-index-first-nomatch", "I haven\u2019t recorded a first sighting by that name.")
	}
	if lastSeen {
		return b.phrase("journal-index-last-empty", "I haven\u2019t recorded any sightings yet.")
	}
	return b.phrase("journal-index-first-empty", "I haven\u2019t recorded any first sightings yet.")
}

func JournalLeadsTitle(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.phrase("journal-leads-title", "Open leads")
}

func JournalLeadsEmpty(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.phrase("journal-leads-empty", "I have no accounts to follow up.")
}

func JournalLeadQuestion(b *Town, witness, act, teller string, heardSound bool) string {
	if b == nil {
		b = &Town{}
	}
	sense := b.phrase("journal-sense-see", "see")
	if heardSound {
		sense = b.phrase("journal-sense-hear", "hear")
	}
	vars := map[string]string{"witness": witness, "sense": sense, "act": act, "teller": teller}
	return b.fillPhrase("journal-leads-question", "Did the {witness} {sense} {act}, as the {teller} said?", vars)
}

func JournalAccountsTitle(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.phrase("journal-accounts-title", "Accounts I've heard")
}

func JournalAccountsEmpty(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.phrase("journal-accounts-empty", "I haven\u2019t heard any accounts yet.")
}

func journalAccountVerb(b *Town, heardSound bool) string {
	if heardSound {
		return b.phrase("journal-verb-heard", "heard")
	}
	return b.phrase("journal-verb-saw", "saw")
}

func JournalAccountTelling(b *Town, dateLine, teller, act string, note AccountTelling, account HeardAccount) string {
	if b == nil {
		b = &Town{}
	}
	verb := journalAccountVerb(b, account.Sound != "")
	vars := map[string]string{"date": dateLine, "teller": teller, "verb": verb, "act": act, "witness": account.Witness}
	switch {
	case note.FromWitness:
		return b.fillPhrase("journal-accounts-telling-witness", dateLine+" — The "+teller+" told me they "+verb+" "+act+".", vars)
	case account.OwnSighting:
		return b.fillPhrase("journal-accounts-telling-own", dateLine+" — The "+teller+" said I\u2019d told them I "+verb+" "+act+".", vars)
	default:
		return b.fillPhrase("journal-accounts-telling-hearsay", dateLine+" — The "+teller+" said the "+account.Witness+" "+verb+" "+act+".", vars)
	}
}

func JournalAccountAwaiting(b *Town, witness string) string {
	if b == nil {
		b = &Town{}
	}
	return b.fillPhrase("journal-accounts-awaiting", "I haven\u2019t heard it from the "+witness+" yet.", map[string]string{"witness": witness})
}

// JournalSightingLine is how a first or last sighting reads in the journal and its indexes.
func JournalSightingLine(b *Town, sight Discovery, lastSeen bool) string {
	if b == nil {
		b = &Town{}
	}
	loc := sight.Location
	id := journalSightingPrefix(lastSeen) + string(loc)
	template := b.phrase(id, journalSightingFallback(lastSeen, loc))
	if template == "" || (loc == LocationUnspecified && sight.Text != "") {
		return JournalRemembered(b, sight.Text)
	}
	if b.isTownsfolk(sight.Target.Ref) {
		template = strings.ReplaceAll(template, "the {object}", "{object}")
	}
	if loc == LocationContainer && sight.Landmark != "" {
		template = strings.TrimSuffix(template, ".") + " {landmark}."
	}
	line := strings.NewReplacer(
		"{landmark}", sight.Landmark, "{object}", sight.Label,
		"{bearing}", sight.Bearing, "{container}", sight.Container,
	).Replace(template)
	if !lastSeen && (sight.First || b.journalFirstSight(sight)) {
		line = strings.Replace(line, "the "+sight.Label, indefinite(sight.Label)+" "+sight.Label, 1) // first_sight.go
	}
	return journalOwnHome.Replace(line)
}

// JournalObservationPhrase is a journal line for a remembered place or sensation.
func JournalObservationPhrase(b *Town, kind PerceptionKind, youForm string) string {
	if b == nil {
		b = &Town{}
	}
	if body, ok := journalPerceptionFallback[kind]; ok {
		return b.phrase("journal-perception-"+string(kind), body)
	}
	if l, _, ok := b.moodLineFor(youForm); ok {
		return b.phrase("journal-"+l.id, l.me) // mood_words.go
	}
	if body, ok := journalFeelingFallback[kind]; ok {
		return b.phrase("journal-perception-"+string(kind), body)
	}
	return JournalRemembered(b, youForm)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
