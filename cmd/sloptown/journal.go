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
	fmt.Fprintln(out, simulation.JournalIndexTitle(town, latest))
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
			fmt.Fprintln(out, rememberedSighting(sight, latest, town))
			printed, place = true, entry.Place
		}
	}
	if !printed {
		fmt.Fprintln(out, simulation.JournalIndexEmpty(town, latest, name != ""))
	}
	return out.Flush()
}

func writeLeads(dst io.Writer, accounts []simulation.HeardAccount, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, simulation.JournalLeadsTitle(town))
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
		fmt.Fprintln(out, simulation.JournalLeadQuestion(town, account.Witness, account.Act, first.Teller, account.Sound != ""))
		printed = true
	}
	if !printed {
		fmt.Fprintln(out, simulation.JournalLeadsEmpty(town))
	}
	return out.Flush()
}

func writeAccounts(dst io.Writer, accounts []simulation.HeardAccount, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, simulation.JournalAccountsTitle(town))
	if len(accounts) == 0 {
		fmt.Fprintln(out, simulation.JournalAccountsEmpty(town))
	}
	for _, account := range accounts {
		fmt.Fprintln(out)
		for _, note := range account.Tellings {
			dateLine := formatTownDate(note.Date)
			fmt.Fprintln(out, simulation.JournalAccountTelling(town, dateLine, note.Teller, account.Act, note, account))
		}
		if account.AwaitingWitness() {
			fmt.Fprintln(out, simulation.JournalAccountAwaiting(town, account.Witness))
		}
	}
	return out.Flush()
}

func writeJournal(dst io.Writer, entries []simulation.JournalEntry, town *simulation.Town) error {
	out := bufio.NewWriter(dst)
	fmt.Fprintln(out, simulation.JournalBookTitle(town))
	if len(entries) == 0 {
		fmt.Fprintln(out, simulation.JournalEmptyLine(town))
	}
	for _, chapter := range composeJournal(entries, town) {
		fmt.Fprintf(out, "\n%s\n\n", simulation.JournalChapterHeading(town, chapter.Number, chapter.Title))
		for _, passage := range chapter.Passages {
			fmt.Fprintln(out, passage.Text)
		}
	}
	return out.Flush()
}

// Fold incidental faces only in the prose. The first and last sighting
// indexes still read the original entries, including every name and place.
func passingFaces(entries []simulation.JournalEntry, town *simulation.Town) (map[string]bool, map[int]int) {
	folded, counts := map[string]bool{}, map[int]int{}
	if !town.WalksBriefly() {
		return folded, counts
	}
	for start := 0; start < len(entries); {
		keep := map[string]bool{}
		end := start
		for end < len(entries) && entries[end].Date == entries[start].Date {
			e := entries[end]
			for _, id := range []string{e.Conversation.WithRef, e.IntroducedTo.Ref, e.ExaminedRef, e.WalkTarget, e.OutcomeTarget} {
				keep[id] = true
			}
			for _, s := range e.Witnessed {
				keep[s.Actor.Ref] = true
			}
			end++
			if e.Action == simulation.ActionGoHome && !e.ContinueWalk {
				break
			}
		}
		faces := map[string]bool{}
		last := start
		for i := start; i < end; i++ {
			for _, d := range entries[i].FirstSeen {
				if id := d.Target.Ref; town.IsSomeone(id) && !d.First && !keep[id] {
					faces[id] = true
					last = i
				}
			}
		}
		if len(faces) > 1 {
			for id := range faces {
				folded[id] = true
			}
			counts[last] = len(faces)
		}
		start = end
	}
	return folded, counts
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
	var walkingAs simulation.ActionKind
	var place, describedPlace simulation.JournalObservation
	quietWaits := 0
	flushWaits := func() {
		if quietWaits != 0 {
			addPassage(journalTown.JournalWaitLine(quietWaits), "")
		}
		quietWaits = 0
	}
	folded, counts := passingFaces(entries, journalTown)
	for i, entry := range entries {
		newDay := entry.Date != chapters.date
		if entry.Place.Text != "" {
			place = entry.Place
		}
		if newDay && len(book) > 0 {
			// The day that ended, looked back on (recap.go).
			if text := recapText(frameJournal, entry.Recap, town); text != "" {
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
		// In a town of several streets a walk is one line, however many
		// steps it takes, and only people are noted on the way (long_wait.go).
		brief := journalTown.WalksBriefly() && entry.Action != simulation.ActionWait && entry.Action != simulation.ActionRest
		if homeStep(journalTown, entry.Action, entry.ContinueWalk, entry.Outcome) {
			entry.Outcome = ""
		}
		if brief && walkingAs == entry.Action && entry.ContinueWalk {
			continuation = true // The last step still says where the walk ended.
		}
		continuingTo, walkingAs = "", ""
		if entry.ContinueWalk {
			continuingTo, walkingAs = entry.WalkTarget, entry.Action
		}
		hasSight := counts[i] > 0 || slices.ContainsFunc(entry.FirstSeen, func(d simulation.Discovery) bool { return !folded[d.Target.Ref] })
		if entry.Action == simulation.ActionWait && len(entry.Witnessed) == 0 && len(entry.Observations) == 0 && !hasSight && entry.Conversation.With == "" {
			quietWaits++
			continue
		}
		flushWaits()
		var lines []string
		// A routine step or wait can bring news; the news carries the passage.
		if entry.WalkArrival.Ref != "" {
			lines = append(lines, simulation.JournalWalkArrival(journalTown, entry.WalkArrival.Name))
		} else if entry.Outcome != "" && !continuation && entry.Action != simulation.ActionMove && entry.Action != simulation.ActionWait {
			lines = append(lines, simulation.JournalRemembered(journalTown, entry.Outcome))
		} else if continuation && newDay && entry.Outcome != "" {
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
			if brief && entry.ContinueWalk && !journalTown.IsSomeone(discovery.Target.Ref) {
				continue // Passed on the way.
			}
			if entry.OutcomeTarget != discovery.Target.Ref && !folded[discovery.Target.Ref] {
				lines = append(lines, rememberedSighting(discovery, false, journalTown))
			}
		}
		if len(lines) != 0 {
			// Place the next incident, skipping uneventful steps between settings.
			if place.Text != "" && !place.SameAs(describedPlace) {
				lines = append([]string{rememberedObservation(place, journalTown)}, lines...)
				describedPlace = place
			}
			addPassage(strings.Join(countAlike(lines, journalTown), " "), entry.DiscoveryGrid) // counted.go
		}
		// A tally covers the whole outing, not just the last person's location.
		if count := counts[i]; count > 0 {
			addPassage(journalTown.FillPhrase("journal-passers", fmt.Sprintf("I noticed %d people in passing.", count), map[string]string{"count": fmt.Sprint(count)}), "")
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
		title = town.FillPhrase("journal-chapter-workplace", "Inside the {workplace}", nil)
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
