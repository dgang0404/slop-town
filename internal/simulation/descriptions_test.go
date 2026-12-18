// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestRoomWordsStayWithPlaces(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	cells := []CellPosition{b.Entities[b.playerID()].Placement.Cell}
	for _, bz := range b.Businesses {
		if !b.isGraveyard(&bz) {
			cells = append(cells, bz.Entry)
		}
	}
	seen := map[string]bool{}
	for _, at := range cells {
		s := b.roomWords(at, false)
		b.now += minutesPerDay
		if s == "" || strings.Contains(s, "{") || b.roomWords(at, false) != s {
			t.Fatal(at, s)
		}
		seen[s] = true
	}
	if len(seen) < 2 {
		t.Fatal(seen)
	}
}

func TestHistorySurvivesMovingAnItem(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	ref := b.startingUtensilID()
	line := b.objectHistory(ref)
	if line == "" || strings.Contains(line, "{") {
		t.Fatal(line)
	}
	e := b.Entities[ref]
	e.Placement = Placement{HolderID: b.playerID()}
	b.Entities[ref] = e
	b.now += minutesPerDay
	if b.objectHistory(ref) != line {
		t.Fatal("history changed hands")
	}
	e.Food = true
	b.Entities[ref] = e
	if b.objectHistory(ref) != "" {
		t.Fatal("a maker's mark on food")
	}
}

func TestAppearanceTodayFollowsActivity(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	e.Asleep = false
	e.ReadingFrom, e.BusyWith = 1, ActionStudy
	b.Entities[id] = e
	if line := b.appearanceToday(id); !strings.Contains(line, "reading") || strings.Contains(line, "{") {
		t.Fatal(line)
	}
	e.ReadingFrom, e.BusyWith = 0, ""
	b.Entities[id] = e
	if strings.Contains(b.appearanceToday(id), "reading, one finger") {
		t.Fatal("kept reading")
	}
}

func TestRoomWordsBelongToTrade(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, place := range b.businessList() {
		seen := map[string]bool{}
		for _, w := range b.Words["{phrase:keepsake}"] {
			if w.Tags["place"] == place.ID {
				seen[w.Word] = true
			}
		}
		if len(seen) < 2 {
			t.Fatal(place.ID)
		}
		m := wordMoment{stable: true, key: place.ID, place: place.ID}
		if !seen[b.wordsAt("{phrase:keepsake}", "corner", nil, m)] {
			t.Fatal("wrong room", place.ID)
		}
	}
}
