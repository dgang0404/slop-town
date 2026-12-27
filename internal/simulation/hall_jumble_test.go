// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// One morning a week the hall's tables are full and cheap, a different lot
// each time, and by the afternoon they're bare. Something of your own can go
// on them, and somebody else can buy it.
func TestTheJumbleSale(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	at := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == villageHallKind })
	if at < 0 {
		t.Fatal("no village hall")
	}
	hall := &b.Businesses[at]
	opens := int64(b.kindOf(hall).Opens * 60)
	if slices.ContainsFunc(b.CatalogWares, func(w catalog.Ware) bool { return w.Kind == villageHallKind && bugTool(w.Name) }) {
		t.Error("a hobby's tools are only sold at the hall")
	}
	var lots []string
	day := int64(0)
	for d := int64(2); d < 30; d++ {
		b.now = tickAt(d, opens)
		b.shopRounds(b.now)
		stock := b.stockOf(hall)
		if on := (d-1)%7 == b.jumbleWeekday(); on != (len(stock) > 0) {
			t.Fatal("day", d, "sale", on, "lots", len(stock))
		} else if on {
			day = d
			lots = append(lots, b.forSaleWords(b.counterOf(hall), b.now))
			for name := range stock {
				if p := b.priceOf(hall, name, d); p < 1 {
					t.Error(name, "costs", p)
				}
			}
			b.now = tickAt(d, jumbleTill)
			b.shopRounds(b.now)
			if left := b.stockOf(hall); len(left) > 0 || b.forSaleWords(b.counterOf(hall), b.now) != "" {
				t.Error("left on the tables", len(left))
			}
		}
	}
	if len(lots) < 3 || lots[0] == lots[1] && lots[1] == lots[2] {
		t.Error("the same lot every week:", lots)
	}
	t.Log(lots[0])

	// Handing something in, with the keeper there.
	b.now = tickAt(day, opens+10)
	me, keeper := b.playerID(), hall.Worker
	for _, id := range []string{me, keeper} {
		e := b.Entities[id]
		e.Placement, e.Seated, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt = Placement{Cell: b.counterOf(hall)}, false, "", 0, false, 0
		b.Entities[id] = e
	}
	mug := b.WorldID + "/test-mug"
	b.Entities[mug] = SpatialEntity{Name: "glazed mug", Kind: Item, Portable: true, Placement: Placement{HolderID: me}}
	if !b.canDonate(me, mug) {
		t.Fatal("can't hand it in: sale", b.jumbleOn(hall, b.now), "keeper", b.staffedNow(hall))
	}
	effect, no := b.planDonate(me, mug)
	if no != nil || strings.ContainsAny(effect.message, "{}|") {
		t.Fatal(no, effect.message)
	}
	t.Log(effect.message)
	liked := b.Entities[keeper].Affection[me]
	b.Entities[mug] = effect.entity
	b.donated(Event{Kind: donatedKind, ActorID: me, Tick: b.now, Payload: effect.payload})
	if words := b.forSaleWords(b.counterOf(hall), b.now); !strings.Contains(words, "glazed mug") || b.Entities[keeper].Affection[me] < liked {
		t.Error("not on the tables:", words)
	}
	if _, no := b.planDonate(me, mug); no == nil {
		t.Error("handed in twice")
	}
	b.now = tickAt(day, jumbleTill)
	if b.canDonate(me, mug) {
		t.Error("handing things in after it's packed up")
	}
	notice := b.hallNotice(hall)
	t.Log(notice)
	if !strings.Contains(notice, "in seven days") || strings.ContainsAny(notice, "{}") {
		t.Error("the notice, just after the sale:", notice)
	}
}
