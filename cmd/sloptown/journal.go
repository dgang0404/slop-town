// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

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

func formatTownDate(date simulation.TownDate) string {
	return fmt.Sprintf("Day %d of %s, year %d", date.Day, date.Season, date.Year)
}
