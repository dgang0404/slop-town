// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

type journalChapter struct {
	Number   int
	Title    string
	Passages []journalPassage
}

type journalPassage struct {
	Text string
	Grid string
}

// Both indexes use the date and setting of the character's own saved view.
func writeSightingIndex(dst io.Writer, entries []simulation.JournalEntry, name string, latest bool, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	index, phrases := journalPhrases.DiscoveryIndex, journalPhrases.Discoveries
	if latest {
		index, phrases = journalPhrases.LastSeenIndex, journalPhrases.LastSeen
	}
	fmt.Fprintln(out, index.Title)
	var date simulation.TownDate
	var place simulation.JournalObservation
	printed := false
	for _, entry := range entries {
		sightings := entry.FirstSeen
		if latest {
			sightings = entry.LastSeen
		}
		for _, sight := range sightings {
			if name != "" && !strings.Contains(" "+strings.ToLower(sight.Target.Name)+" ", " "+name+" ") {
				continue
			}
			if !printed || entry.Date != date {
				fmt.Fprintln(out)
				fmt.Fprintln(out, formatTownDate(entry.Date))
				date, place = entry.Date, simulation.JournalObservation{}
			}
			if entry.Place.Text != "" && !entry.Place.SameAs(place) {
				fmt.Fprint(out, rememberedObservation(entry.Place, town), " ")
			}
			fmt.Fprintln(out, rememberedSighting(sight, phrases, town))
			printed, place = true, entry.Place
		}
	}
	if !printed {
		message := index.Empty
		if name != "" {
			message = index.NoMatch
		}
		fmt.Fprintln(out, message)
	}
	return out.Flush()
}

func writeLeads(dst io.Writer, accounts []simulation.HeardAccount) error {
	out := bufio.NewWriter(dst)
	phrases := journalPhrases.Leads
	fmt.Fprintln(out, phrases.Title)
	var date simulation.TownDate
	printed := false
	for _, account := range accounts {
		if !account.AwaitingWitness() {
			continue
		}
		first := account.Tellings[0]
		if !printed || date != first.Date {
			fmt.Fprintln(out)
			fmt.Fprintln(out, formatTownDate(first.Date))
			date = first.Date
		}
		sense := "see"
		if account.Sound != "" {
			sense = "hear"
		}
		question := strings.NewReplacer("{witness}", account.Witness, "{sense}", sense, "{act}", account.Act, "{teller}", first.Teller).Replace(phrases.Question)
		fmt.Fprintln(out, question)
		printed = true
	}
	if !printed {
		fmt.Fprintln(out, phrases.Empty)
	}
	return out.Flush()
}

func writeAccounts(dst io.Writer, accounts []simulation.HeardAccount) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, "Accounts I've heard")
	if len(accounts) == 0 {
		fmt.Fprintln(out, "I haven't heard any accounts yet.")
	}
	for _, account := range accounts {
		fmt.Fprintln(out)
		verb := "saw"
		if account.Sound != "" {
			verb = "heard"
		}
		for _, note := range account.Tellings {
			fmt.Fprintf(out, "%s — The %s ", formatTownDate(note.Date), note.Teller)
			switch {
			case note.FromWitness:
				fmt.Fprintf(out, "told me they %s %s.\n", verb, account.Act)
			case account.OwnSighting:
				fmt.Fprintf(out, "said I'd told them I %s %s.\n", verb, account.Act)
			default:
				fmt.Fprintf(out, "said the %s %s %s.\n", account.Witness, verb, account.Act)
			}
		}
		if account.AwaitingWitness() {
			fmt.Fprintf(out, "I haven't heard it from the %s yet.\n", account.Witness)
		}
	}
	return out.Flush()
}

func writeJournal(dst io.Writer, entries []simulation.JournalEntry, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, "My journal")
	if len(entries) == 0 {
		fmt.Fprintln(out, simulation.JournalEmptyLine(town))
	}
	for _, chapter := range composeJournal(entries, town) {
		fmt.Fprintf(out, "\nChapter %d — %s\n\n", chapter.Number, chapter.Title)
		for _, passage := range chapter.Passages {
			fmt.Fprintln(out, passage.Text)
		}
	}
	return out.Flush()
}

// Both editions tell the same story. The HTML edition includes the saved
// view alongside the passage where the character first saw something.
func composeJournal(entries []simulation.JournalEntry, town *simulation.Town) []journalChapter {
	var book []journalChapter
	addPassage := func(words, grid string) {
		chapter := &book[len(book)-1]
		chapter.Passages = append(chapter.Passages, journalPassage{words, grid})
	}
	chapters := journalChapters{met: make(map[string]bool)}
	journalTown := town
	if journalTown == nil {
		journalTown = &simulation.Town{}
	}
	var continuingTo string
	var place, describedPlace simulation.JournalObservation
	quietWaits := 0
	flushWaits := func() {
		if quietWaits != 0 {
			addPassage(journalTown.JournalWaitLine(quietWaits), "")
		}
		quietWaits = 0
	}
	for _, entry := range entries {
		newDay := entry.Date != chapters.date
		if entry.Place.Text != "" {
			place = entry.Place
		}
		if newDay && len(book) > 0 {
			// The day that ended, looked back on (recap.go).
			if text := recapText(frameJournal, entry.Recap); text != "" {
				flushWaits()
				addPassage(text, "")
			}
		}
		title, namesPlace := chapters.begin(entry, journalTown)
		if title != "" {
			flushWaits()
			book = append(book, journalChapter{Number: chapters.number, Title: title})
			if namesPlace {
				describedPlace = place
			}
			if newDay && entry.Opening != "" {
				addPassage(entry.Opening, "") // A line to open the day (narrator.go).
			}
			if newDay && entry.Pull != "" {
				addPassage(entry.Pull, "") // A pull toward the player's life goal (goals.go).
			}
		}
		continuation := (entry.Action == simulation.ActionApproach || entry.Action == simulation.ActionEnter) && continuingTo != "" && entry.WalkTarget == continuingTo
		continuingTo = ""
		if entry.ContinueWalk {
			continuingTo = entry.WalkTarget
		}
		if entry.Action == simulation.ActionWait && len(entry.Witnessed) == 0 && len(entry.Observations) == 0 && len(entry.FirstSeen) == 0 && entry.Conversation.With == "" {
			quietWaits++
			continue
		}
		flushWaits()
		var lines []string
		// A routine step or wait can bring news; the news carries the passage.
		if entry.WalkArrival.Ref != "" {
			lines = append(lines, strings.ReplaceAll(journalPhrases.WalkArrival.Journal, "{object}", entry.WalkArrival.Name))
		} else if entry.Outcome != "" && !continuation && entry.Action != simulation.ActionMove && entry.Action != simulation.ActionWait {
			lines = append(lines, simulation.JournalRemembered(journalTown, entry.Outcome))
		} else if continuation && newDay {
			lines = append(lines, strings.Replace(simulation.JournalRemembered(journalTown, entry.Outcome), "I walked toward ", "I continued toward ", 1))
		}
		if speech := entry.Conversation; speech.With != "" {
			lines = append(lines, simulation.JournalSpeechLines(town, speech)...)
			if entry.Felt != "" {
				lines = append(lines, entry.Felt)
			}
		}
		for _, sight := range entry.Witnessed {
			if line := simulation.JournalWitnessLine(town, sight); line != "" {
				lines = append(lines, line)
			}
		}
		if entry.WalkEnd != "" {
			lines = append(lines, simulation.JournalRemembered(journalTown, entry.WalkEnd))
		}
		for _, sight := range entry.Observations {
			if (entry.Action == simulation.ActionRest && sight.Kind == simulation.SittingDown) ||
				(entry.Action == simulation.ActionHide && sight.Kind == simulation.Crouching) {
				continue
			}
			lines = append(lines, rememberedObservation(sight, journalTown))
		}
		for _, discovery := range entry.FirstSeen {
			if entry.OutcomeTarget != discovery.Target.Ref {
				lines = append(lines, rememberedSighting(discovery, journalPhrases.Discoveries, journalTown))
			}
		}
		if len(lines) != 0 {
			// Place the next incident, skipping uneventful steps between settings.
			if place.Text != "" && !place.SameAs(describedPlace) {
				lines = append([]string{rememberedObservation(place, journalTown)}, lines...)
				describedPlace = place
			}
			addPassage(strings.Join(lines, " "), entry.DiscoveryGrid)
		}
	}
	flushWaits()
	return book
}

type journalChapters struct {
	number int
	inside bool
	met    map[string]bool
	date   simulation.TownDate
}

func formatTownDate(date simulation.TownDate) string {
	return fmt.Sprintf("Day %d of %s, year %d", date.Day, date.Season, date.Year)
}

// A new date and a milestone on the same recorded turn share one heading.
func (c *journalChapters) begin(entry simulation.JournalEntry, town *simulation.Town) (title string, namesPlace bool) {
	if c.number == 0 {
		title = town.FillPhrase("journal-chapter-begin", "The visit begins", nil)
	}
	if !c.inside && entry.Place.Kind == simulation.InWorkplace {
		c.inside = true
		title = town.FillPhrase("journal-chapter-bakery", "Inside the bakery", nil)
		namesPlace = true
	}
	var names []string
	var sameName bool
	firstIntroduction := func(person simulation.ObservedTarget) {
		if person.Ref != "" && !c.met[person.Ref] {
			c.met[person.Ref] = true
			name := "the " + person.Name
			sameName = sameName || slices.Contains(names, name)
			names = append(names, name)
		}
	}
	firstIntroduction(entry.IntroducedTo)
	for _, sight := range entry.Witnessed {
		if sight.Action == simulation.ActionIntroduce {
			firstIntroduction(sight.Actor)
		}
	}
	if sameName {
		title = town.FillPhrase("journal-chapter-introductions", "Introductions", nil)
		namesPlace = false
	} else if len(names) > 0 {
		list := proseList(names)
		title = town.FillPhrase("journal-chapter-meeting", "Meeting "+list, map[string]string{"list": list})
		namesPlace = false // The meeting heading leaves the arrival to the prose.
	}
	if entry.Stage != "" {
		title = entry.Stage // A stage of the play the story resembles (plays.go).
		namesPlace = false
	}
	if entry.Date != c.date {
		c.date = entry.Date
		if title == "" {
			title = formatTownDate(entry.Date)
		} else {
			title = formatTownDate(entry.Date) + " · " + title
		}
	}
	if title != "" {
		c.number++
	}
	return title, namesPlace
}

