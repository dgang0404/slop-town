// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func dentistDay(t *testing.T) (*Coordinator, *Town, *Business) {
	t.Helper()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	bz := b.dentist()
	if bz == nil {
		t.Fatal("no dentist in a big town")
	}
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	for _, id := range []string{b.playerID(), bz.Worker} {
		freeAt(b, id, b.counterOf(bz))
	}
	return c, b, bz
}

func freeAt(b *Town, id string, at CellPosition) {
	e := b.Entities[id]
	e.Placement, e.Seated, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt, e.WalkWith, e.OutTogether = Placement{Cell: at}, false, "", 0, false, 0, nil, nil
	e.Pause.Until = 0
	b.Entities[id] = e
}

// A toothache spoils meals until the dentist sees to it, for nothing. A
// check-up costs a little, and one's enough for a while.
func TestTheDentist(t *testing.T) {
	t.Parallel()
	c, b, _ := dentistDay(t)
	me := b.playerID()
	e := b.Entities[me]
	e.Money, e.ToothSince, e.TeethDay, e.Mood, e.MoodFade = 10, 1, 0, 0, 0
	b.Entities[me] = e
	b.chewed(me, &e, b.now)
	b.chewed(me, &e, b.now+1)
	if e.Mood != -1 || b.validMood(me, e) != nil {
		t.Error("mood after two meals with it", e.Mood)
	}
	t.Log(b.toothLines(me, b.now), b.chewLine(me))
	total := b.moneyTotal()
	r := c.Submit("town/player", spatialProposal(c, "ache", ActionDentist, ActionArgs{}))
	e = c.town.Entities[me]
	if r.Status != "accepted" || e.toothache() || e.Money != 10 || strings.ContainsAny(r.Message, "{}") {
		t.Fatal(r.Status, r.Message, e.ToothSince, e.Money)
	}
	t.Log(r.Message)
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
	b = c.town
	if b.canSeeDentist(me) {
		t.Error("a check-up straight after")
	}
	freeAt(b, b.dentist().Worker, b.counterOf(b.dentist())) // They'd stepped out.
	e.TeethDay, e.BusyWith, e.BusyUntil = 0, "", 0
	b.Entities[me] = e
	effect, no := b.planDentist(me, e)
	if no != nil {
		t.Fatal(no)
	}
	after := effect.entity
	b.sawDentist(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload}, &after)
	b.Entities[me] = after
	t.Log(effect.message)
	if after.Money != 10-b.checkUpPrice() || b.moneyTotal() != total {
		t.Error("money", after.Money, b.moneyTotal(), total)
	}
}

// Somebody scared goes when a friend goes with them, and it brings the two
// closer.
func TestGoingAlongToTheDentist(t *testing.T) {
	t.Parallel()
	_, b, bz := dentistDay(t)
	me, scared := b.playerID(), ""
	n := 0
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && b.scaredOfDentist(id) {
			n++
			if scared == "" && !b.dueAtWork(id, b.now) && !b.onShift(id) {
				scared = id
			}
		}
	}
	t.Log(n, "scared")
	if scared == "" || n > 80 {
		t.Fatal("scared", n)
	}
	freeAt(b, me, bz.Outside)
	freeAt(b, scared, bz.Outside)
	e := b.Entities[scared]
	e.ToothSince, e.ToothAsked = 1, 0
	b.Entities[scared] = e
	m := b.Entities[me]
	b.Entities[me] = m
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[me] = append(b.Notebooks[me], NotebookEntry{Tick: b.now, Action: ActionIntroduce, Subject: scared})
	if b.dentistDue(scared, e, 3) {
		t.Error("goes by themselves at once")
	}
	if !b.canGoAlong(me, scared) {
		t.Fatal("can't offer", b.knowsForTalk(me, scared), b.freeForTrip(me), b.freeForTrip(scared), b.shopOpen(bz, b.now))
	}
	t.Log(b.toothLook(scared))
	yes := 0
	for day := int64(3); day < 43; day++ { // Some say no.
		b.now = tickAt(day, 11*60)
		if b.letsAlong(me, scared) {
			yes++
		}
	}
	b.now = tickAt(3, 11*60)
	t.Log("yes", yes, "of 40")
	if yes < 10 || yes > 38 {
		t.Error("yes", yes)
	}
	b.wentAlong(Event{Kind: dentistTogether, ActorID: me, Tick: b.now, Payload: EventPayload{Target: scared}}, &m)
	b.Entities[me] = m
	if b.canGoAlong(me, scared) {
		t.Error("asked twice in a day")
	}
	if err := b.validSocial(scared, b.Entities[scared]); err != nil {
		t.Fatal(err)
	}
	before := b.Entities[scared].Affection[me]
	did := []string{}
	act := func(p Proposal) spatialEffect {
		did = append(did, string(p.Action))
		who := b.Entities[scared]
		switch p.Action {
		case ActionGoInto:
			who.Placement = Placement{Cell: b.counterOf(bz)}
			b.Entities[scared] = who
		case ActionDentist:
			effect, no := b.planDentist(scared, who)
			if no != nil {
				t.Fatal(no)
			}
			after := effect.entity
			b.sawDentist(Event{Kind: effect.kind, ActorID: scared, Tick: b.now, Payload: effect.payload}, &after)
			b.Entities[scared] = after
			return effect
		}
		return spatialEffect{}
	}
	b.sharedTripTurn(scared, b.Entities[scared], b.now, act)
	b.sharedTripTurn(scared, b.Entities[scared], b.now, act) // Inside, and waiting for company.
	if len(did) != 1 {
		t.Error("went in alone:", did)
	}
	was := *b
	was.Entities = map[string]SpatialEntity{me: b.Entities[me], scared: b.Entities[scared]}
	m = b.Entities[me]
	m.Placement = Placement{Cell: b.counterOf(bz)}
	b.Entities[me] = m
	b.sharedTripTurn(scared, b.Entities[scared], b.now, act)
	got := b.Entities[scared]
	line := b.toothTold(&was, me)
	t.Log(did, line)
	if got.toothache() || got.Affection[me] <= before || got.OutTogether != nil || b.Entities[me].OutTogether != nil || line == "" {
		t.Error("ache", got.toothache(), "fond", before, got.Affection[me], got.OutTogether, b.Entities[me].OutTogether, line)
	}
}

// Over two months some teeth ache, fewer after a check-up, and townsfolk find
// friends to go with.
func TestTeethOverTime(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	aches, checked, people, started := 0, 0, 0, 0
	const days = 60
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if b.isChild(id) || e.Dead {
			continue
		}
		people++
		if e.toothache() {
			started++
		}
		for day := int64(2); day < 2+days; day++ {
			for i, dayOf := range []int64{0, day - 1} {
				e.ToothSince, e.TeethDay, e.Asleep = 0, dayOf, false
				b.Entities[id] = e
				tick := tickAt(day, int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), toothMinute)))
				outOf := uint64(b.numberOf(id, toothAcheIn))
				b.now = tick
				if b.checkedLately(id, e, day) {
					outOf *= checkedFactor
				}
				if b.chance("teeth/ache/"+id, uint64(day), outOf, 1) {
					if i == 0 {
						aches++
					} else {
						checked++
					}
				}
			}
		}
	}
	t.Log(people, "people,", started, "putting one off at the start; in", days, "days", aches, "aches, or", checked, "with check-ups")
	if aches < people/2 || aches > people*2 || checked*2 > aches || started == 0 || started > people/8 {
		t.Error("too many or too few")
	}
}

// Left to themselves in a running town, townsfolk with a toothache get to the
// dentist's, and most of those who are scared don't.
func TestTownsfolkGoToTheDentist(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs a town for a day")
	}
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	brave, scared := []string{}, []string{}
	for _, id := range b.sortedActors() {
		if !b.isTownsfolk(id) || b.isChild(id) || b.employedAt(b.dentist(), id) {
			continue
		}
		e := b.Entities[id]
		e.ToothSince, e.TeethDay = 1, 1 // Nobody's here for a check-up.
		b.Entities[id] = e
		if b.scaredOfDentist(id) {
			scared = append(scared, id)
		} else {
			brave = append(brave, id)
		}
	}
	c.clock.tick = tickAt(3, 9*60)
	b.now = c.clock.tick
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; e.Asleep {
			freeAt(b, id, e.Placement.Cell)
		}
	}
	waitUntilTick(t, c, tickAt(3, 16*60))
	b = c.town
	mended := func(ids []string) (n int) {
		for _, id := range ids {
			if b.Entities[id].TeethDay > 1 {
				n++
			}
		}
		return n
	}
	t.Log("brave", mended(brave), "of", len(brave), "scared", mended(scared), "of", len(scared))
	if mended(brave) < len(brave)/12 || mended(scared)*2 > len(scared) { // Most are at work: they go on a day off.
		t.Error("the dentist's goes wrong")
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}
