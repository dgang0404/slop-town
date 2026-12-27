// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The parlour's shut in winter and open the rest of the year, people go for
// an ice in summer more than not, they have the one they like best, and
// giving somebody theirs warms them to you once a day.
func TestTheIceCreamParlour(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	var place *Business
	for i := range b.Businesses {
		if b.Businesses[i].Kind == iceParlourKind {
			place = &b.Businesses[i]
		}
	}
	if place == nil {
		t.Fatal("a big town with no parlour")
	}
	b.Climate = climateTemperate
	open, went := map[string]int{}, map[string]int{}
	var people []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !worksAt(place, id) && len(people) < 60 {
			people = append(people, id)
		}
	}
	for day := int64(1); day <= 4*daysPerSeason; day++ {
		tick, season := tickAt(day, 13*60), calendarDay(day-1).Season
		if b.shopOpen(place, tick) {
			open[season]++
		}
		if line := b.iceLine(place, tick); line == "" || (season == "winter") != strings.Contains(line, "back in the spring") {
			t.Error(season, line)
		}
		for _, id := range people {
			if b.iceErrand(id, tick) != "" {
				went[season]++
			}
		}
	}
	t.Log("open", open, "went", went)
	if open["winter"] != 0 || open["summer"] != daysPerSeason || open["spring"] == 0 || open["autumn"] == 0 {
		t.Error("open on the wrong days:", open)
	}
	if went["winter"] != 0 || went["summer"] <= went["spring"] || went["summer"] <= went["autumn"] {
		t.Error("not busiest in summer:", went)
	}
	b.Climate = climateHot
	if b.iceShut(place, tickAt(4*daysPerSeason, 13*60)) {
		t.Error("shut in a town with no winter to speak of")
	}
	b.Climate = climateTemperate

	// They have the one they like best, or another when it's gone.
	tick := tickAt(2, 13*60)
	b.now = tick
	id := people[0]
	best := b.favouriteIce(id)
	put := func(name string) string {
		b.WaresMade++
		item := "town/ice-" + strings.ReplaceAll(name, " ", "-")
		b.Entities[item] = SpatialEntity{Name: name, Kind: Item, Portable: true, Food: true, ForSale: place.FloorID, Placement: Placement{Cell: b.counterOf(place)}}
		return item
	}
	other := iceFlavours[(slices.Index(iceFlavours, best)+1)%len(iceFlavours)]
	stock := map[string][]string{best: {put(best)}, other: {put(other)}}
	withTraits(b, id, func(e *SpatialEntity) { e.Money = 100000 })
	for _, want := range []string{best, other} {
		e := b.Entities[id]
		money := e.Money
		if !b.buyIce(id, &e, place, stock, tick) || len(stock[want]) != 0 || b.Entities[id].Money >= money {
			t.Error("didn't have the", want)
		}
	}
	e := b.Entities[id]
	if b.buyIce(id, &e, place, stock, tick) {
		t.Error("had an ice when they'd sold out")
	}

	// A gift of the right one, twice, and of the wrong one.
	giver := people[1]
	withTraits(b, id, func(e *SpatialEntity) { e.Affection, e.Asleep, e.HeldUntil = nil, false, 0 })
	give := func(name string) string {
		item := put(name)
		it := b.Entities[item]
		it.ForSale, it.Placement = "", Placement{HolderID: id}
		b.Entities[item] = it
		b.iceGiven(Event{Kind: "item_given", ActorID: giver, Tick: tick, Payload: EventPayload{Target: item, HolderID: id}})
		line := b.giveIceLine(giver, id, it)
		if strings.ContainsAny(line, "{}|") {
			t.Error(line)
		}
		return line
	}
	if give(other) != "" || b.Entities[id].Affection[giver] != 0 || b.Entities[id].IceDay != 0 {
		t.Error("any flavour will do")
	}
	if line := give(best); line == "" || b.Entities[id].IceDay != townDay(tick) {
		t.Error("their favourite went unnoticed")
	} else {
		t.Log(line)
	}
	liked := b.Entities[id].Affection[giver]
	give(best)
	if b.Entities[id].Affection[giver] != liked {
		t.Error("a second one the same day counted again")
	}
	flavours := map[string]bool{}
	for _, id := range people {
		flavours[b.favouriteIce(id)] = true
	}
	if len(flavours) != len(iceFlavours) {
		t.Error("everyone likes the same few:", flavours)
	}
}
