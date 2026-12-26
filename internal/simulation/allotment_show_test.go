// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// TestTheAllotmentShow: a town has one in summer and one in autumn, told of
// on the shed; a townsperson with something in the larder goes along, the
// player enters what they grew, and the best has the rosette.
func TestTheAllotmentShow(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 2} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b, id := c.town, c.town.playerID()
		var days []int64
		for day := int64(1); day <= 4*daysPerSeason; day++ {
			if b.showDay(day) {
				days = append(days, day)
			}
		}
		if len(days) != 2 {
			t.Fatal(seed, "show days", days)
		}
		opens := b.showOpensAt()
		b.now = tickAt(days[0]-1, opens)
		if card := b.showCard(days[0] - 1); !strings.Contains(card, "tomorrow") || strings.ContainsAny(card, "{}") {
			t.Error(seed, card)
		}
		b.now = tickAt(days[0], opens)
		crop := b.plotCrops()[0]
		hold := func(who string, n int) {
			b.Entities[fmt.Sprintf("%splot-%s-1-%d", b.worldPrefix(), url.PathEscape(who), n)] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: b.plotBag(crop), Placement: Placement{HolderID: who}}
		}
		who := []string{id}
		for _, w := range b.townsfolkIDs() {
			if len(who) < 3 && !b.isChild(w) {
				who = append(who, w)
			}
		}
		for _, w := range who {
			moveTo(b, w, Placement{Cell: b.ownPlotPlace(false).Entry})
			if len(b.showOptions(w)) != 0 {
				t.Error(seed, "enters with nothing grown")
			}
			hold(w, 1)
			effect, fail := b.plotAction(w, "enter "+b.plotBag(crop))
			if fail != nil || strings.ContainsAny(effect.message, "{}") {
				t.Fatal(seed, fail, effect.message)
			}
			if err := b.applySpatial(&Event{Scope: Scope{"town", "main"}, Tick: b.now, Kind: effect.kind, ActorID: w, Payload: effect.payload}, effect, c.clock); err != nil {
				t.Fatal(err)
			}
			hold(w, 2)
			if len(b.showOptions(w)) != 0 {
				t.Error(seed, "enters twice")
			}
		}
		b.judgeShow(b.now)
		if b.PlotShow.Judged {
			t.Error(seed, "judged while entries are open")
		}
		b.now += int64(b.number(showLasts))
		b.judgeShow(b.now)
		said := b.showWitness(id, Event{Kind: "show_judged"})
		if !b.PlotShow.Judged || !strings.Contains(said, "rosette goes to") || !strings.Contains(said, "you") || strings.ContainsAny(said, "{}") {
			t.Error(seed, b.PlotShow, said)
		}
		first := b.PlotShow.Entries[0]
		if r := b.Entities[fmt.Sprintf("%srosette-%d", b.worldPrefix(), days[0])]; r.Name == "" || first.Score < b.PlotShow.Entries[1].Score {
			t.Error(seed, "no rosette for", first)
		}
		if err := b.validShow(); err != nil {
			t.Error(err)
		}
		if seed == 1 {
			t.Log(b.showCard(days[0]-1), "|", said)
		}
	}
}

// TestTownsfolkGoToTheShow: someone at home with something they grew walks
// to the show by themselves and puts it on the table.
func TestTownsfolkGoToTheShow(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownLarge, 0, -1, nil)
	b := c.town
	b.now = c.clock.Tick()
	crop, given := b.plotCrops()[0], 0
	day := int64(1)
	for !b.showDay(day) {
		day++
	}
	c.clock.tick = tickAt(day, b.showOpensAt()-30)
	for _, id := range b.townsfolkIDs() {
		home := b.homeOf(id)
		if b.isChild(id) || home == nil || b.larderOn(home.FloorID) == "" || b.worksShifts(id) && !b.offWork(id, day) {
			continue
		}
		b.Entities[fmt.Sprintf("%splot-%s-1-1", b.worldPrefix(), url.PathEscape(id))] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: b.plotBag(crop), Placement: Placement{HolderID: b.larderOn(home.FloorID)}}
		given++
	}
	for i := 0; i < 30+b.number(showLasts)+2; i++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	s := c.town.PlotShow
	if s == nil || !s.Judged {
		t.Fatal("nobody went, of", given, s)
	}
	t.Log(given, "had something;", len(s.Entries), "entered")
	if !restores(t, c.town, c) {
		t.Error("doesn't restore:", c.town.Validate())
	}
}
