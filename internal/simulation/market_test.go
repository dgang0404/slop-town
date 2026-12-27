// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Market day comes once a week: everything's out, there's more of it, and far
// more people go. The town's own crops are sold only while they're being
// picked. People tell their news there who wouldn't in the street, and two
// people can arrange to meet there.
func TestTheMarketHall(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	at := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == marketKind })
	if at < 0 {
		t.Fatal("a big town with no market hall")
	}
	hall := &b.Businesses[at]
	opens := int64(b.kindOf(hall).Opens * 60)
	if slices.ContainsFunc(b.CatalogWares, func(w catalog.Ware) bool { return w.Kind == marketKind && slices.Contains(sundries, w.Name) }) {
		t.Error("a hobby's things are only sold at the market")
	}
	var people []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !worksAt(hall, id) && len(people) < 60 {
			people = append(people, id)
		}
	}
	bags := b.marketWares(hall)
	if len(bags) == 0 {
		t.Fatal("the town grows nothing to sell")
	}
	marketDays, bagsSeen := 0, 0
	things, goes := map[bool]int{}, map[bool]int{}
	for day := int64(1); day <= 4*daysPerSeason; day++ {
		b.now = tickAt(day, opens)
		b.shopRounds(b.now)
		on, stock := b.marketDay(day), b.stockOf(hall)
		if on {
			marketDays++
		}
		for name, ids := range stock {
			things[on] += len(ids)
			if slices.ContainsFunc(bags, func(w catalog.Ware) bool { return w.Name == name }) {
				bagsSeen++
				if !slices.Contains(b.cropsIn(day), name) {
					t.Error(day, name, "sold out of season")
				}
				if p := b.priceOf(hall, name, day); p < marketCropLeast || p > marketCropMost {
					t.Error(name, "costs", p)
				}
			}
		}
		if on && len(stock) < len(b.cropsIn(day))+8 {
			t.Error(day, "stalls empty on market day:", len(stock))
		}
		line := b.marketLine(hall, b.now)
		if strings.Contains(line, "It's market day") != on || strings.ContainsAny(line, "{}") {
			t.Error(day, on, line)
		}
		if day < 9 {
			t.Log(line)
		}
		for _, id := range people {
			if b.marketErrand(id, tickAt(day, opens+60)) != "" {
				goes[on]++
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(day, err)
		}
	}
	others := 4*daysPerSeason - marketDays
	t.Log("market days", marketDays, "of", 4*daysPerSeason, "things out", things, "went", goes, "bags", bagsSeen)
	if marketDays < 4*daysPerSeason/7-1 || marketDays > 4*daysPerSeason/7+1 || bagsSeen == 0 {
		t.Error("wrong number of market days, or nothing fresh")
	}
	if things[true]*int(others) <= things[false]*marketDays || goes[true]*int(others) < 3*goes[false]*marketDays {
		t.Error("market day is no busier")
	}

	// Somebody in the middle says what they've seen here, and not in the street.
	b.now = tickAt(3, opens+60)
	teller, asker := people[0], people[1]
	for _, there := range []bool{true, false} {
		e := b.Entities[teller]
		e.Outgoing, e.Values, e.Placement = marketNewsOutgoing, nil, Placement{Cell: hall.Outside}
		if there {
			e.Placement.Cell = b.counterOf(hall)
		}
		b.Entities[teller] = e
		if b.atMarket(teller, b.now) != there {
			t.Fatal("at the market:", !there)
		}
		if b.Notebooks == nil {
			b.Notebooks = map[string][]NotebookEntry{}
		}
		b.Notebooks[teller] = []NotebookEntry{{SourceSequence: 9, Tick: b.now - 30, Action: SightFall, Subject: people[2]}}
		if _, told := b.outgoingNews(asker, teller); told != there {
			t.Error("told their news", told, "at the market", there)
		}
	}

	// Some pairs meet here.
	met := false
	for i := 0; i+1 < len(people) && !met; i++ {
		for d := int64(1); d < 30 && !met; d++ {
			place, inside := b.meetingPlace(people[i], people[i+1], tickAt(d, opens+120))
			met = inside && place == hall.FloorID
		}
	}
	if !met {
		t.Error("nobody arranges to meet at the market")
	}
}
