// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// observatoryTown is a big town, its observatory, and a tick on a clear dark
// evening while it's open.
func observatoryTown(t *testing.T, seed int64) (*Coordinator, *Business, int64) {
	t.Helper()
	c := townWith(t, seed, TownLarge, 0, -1, nil)
	b := c.town
	var place *Business
	for i := range b.Businesses {
		if b.Businesses[i].Kind == observatoryKind {
			place = &b.Businesses[i]
		}
	}
	if place == nil {
		t.Fatal("a big town with no observatory")
	}
	for day := int64(2); day < 60; day++ {
		tick := tickAt(day, 21*60+5)
		if dark, clear := b.starsOut(tick); dark && clear && b.weatherAt(tick+20) == "clear" && b.shopOpen(place, tick) {
			return c, place, tick
		}
	}
	t.Fatal("no clear evening in two months")
	return nil, nil, 0
}

// Everything in the sky has its words, every season has something common to
// find, and the rare things come up least.
func TestWhatsInTheSky(t *testing.T) {
	t.Parallel()
	c, _, tick := observatoryTown(t, 7)
	b := c.town
	for _, s := range skySights {
		if words := b.wordList("sky_" + s.key); len(words) < 2 || rarityWeight[s.rarity] == 0 {
			t.Error(s.key, len(words), s.rarity)
		}
	}
	for season, hour := range darkFrom {
		if hour*60 >= int64(b.kindOf(&Business{Kind: observatoryKind}).Closes*60) {
			t.Error("never dark while it's open:", season)
		}
		if !slices.ContainsFunc(skySights, func(s skySight) bool { return s.rarity == rarityCommon && slices.Contains(s.seasons, season) }) {
			t.Error("nothing of its own to see in", season)
		}
	}
	found := map[string]int{}
	date := calendarDay(func() int64 { d, _ := minuteClockDay(tick); return d }())
	for n := range int64(3000) {
		b.now = tick + n // Only the draw changes: the season's asked of the same evening below.
		if d, _ := minuteClockDay(b.now); calendarDay(d).Season != date.Season {
			break
		}
		s := b.skyFind(b.playerID())
		if len(s.seasons) > 0 && !slices.Contains(s.seasons, date.Season) {
			t.Fatal(s.name, "in", date.Season)
		}
		found[s.rarity]++
	}
	t.Log(date.Season, found)
	if found[rarityCommon] <= found[rarityUncommon] || found[rarityUncommon] <= found[rarityRare] {
		t.Error("the rare things aren't rare:", found)
	}
}

// Anyone at the telescope on a clear night can look; not by day, nor when
// it's cloudy, nor from the street. What they find they keep, once each.
func TestStargazing(t *testing.T) {
	t.Parallel()
	c, place, tick := observatoryTown(t, 7)
	b := c.town
	me := b.playerID()
	free := func(id string) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil = false, 0, 0, "", 0
		})
	}
	b.now = tick
	free(me)
	if b.canStargaze(me) {
		t.Error("from outside")
	}
	moveTo(b, me, Placement{Cell: place.Entry})
	if !b.canStargaze(me) {
		t.Fatal("can't look on a clear night")
	}
	look := func(id, other string) spatialEffect {
		effect, no := b.planStargaze(id, b.Entities[id], other, "")
		if no != nil {
			t.Fatal(no.message)
		}
		if effect.message == "" || strings.ContainsAny(effect.message, "{}|") {
			t.Error(effect.message)
		}
		b.Entities[id] = effect.entity
		b.stargazed(Event{Kind: stargazedKind, ActorID: id, Tick: b.now, Payload: effect.payload})
		return effect
	}
	looks, blanks := 0, 0
	for b.now = tick; b.now < tick+30; b.now++ {
		free(me)
		if effect := look(me, ""); effect.payload.Verdict == nothingFound {
			blanks++
		} else if !slices.Contains(b.Entities[me].Skies, effect.payload.Verdict) {
			t.Error("found and forgotten:", effect.payload.Verdict)
		} else if looks == 0 {
			t.Log(effect.message)
		}
		looks++
	}
	t.Log(looks, "looks,", blanks, "blank; seen", b.Entities[me].Skies, "skill", b.skillOf(me, starsSkill))
	if blanks == looks || b.skillOf(me, starsSkill) != 0 {
		t.Error("nothing found, or it was all learned in half an hour")
	}
	for day := range int64(5) { // Practice counts an evening at a time.
		b.stargazed(Event{Kind: stargazedKind, ActorID: me, Tick: tick + (day+1)*minutesPerDay, Payload: EventPayload{Verdict: nothingFound}})
	}
	if b.skillOf(me, starsSkill) == 0 {
		t.Error("five evenings, and nothing learned")
	}
	list := b.starsSoFar(me, b.Entities[me]).message
	if !strings.Contains(list, "you've seen") || strings.ContainsAny(list, "{}") {
		t.Error(list)
	}
	t.Log(list)
	// With company: some say yes and some say no, and a yes is once an evening.
	b.now = tick
	yes, no := 0, 0
	for _, id := range b.sortedActors() {
		if yes+no == 20 || id == me || b.isChild(id) || worksAt(place, id) || !b.isTownsfolk(id) {
			continue
		}
		free(me)
		free(id)
		withTraits(b, me, func(e *SpatialEntity) { e.SkySharedDay = 0 })
		moveTo(b, id, Placement{Cell: place.Entry})
		if !b.canStargazeWith(me, id) {
			continue
		}
		if look(me, id).payload.Verdict == saidNo {
			no++
			continue
		}
		yes++
		if b.Entities[id].SkyDay != townDay(tick) || b.Entities[id].BusyWith != ActionStargaze || b.canStargazeWith(me, id) {
			t.Error("they didn't look too, or could again")
		}
	}
	t.Log("asked to look too: yes", yes, "no", no)
	if yes == 0 {
		t.Error("nobody would look")
	}
	free(me)
	b.now = tickAt(townDay(tick), 17*60+5)
	if dark, _ := b.starsOut(b.now); dark != (calendarDay(townDay(tick)).Season == "winter") && dark {
		t.Error("dark at five")
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}

// Star-gazers go there by themselves on a clear night.
func TestTownsfolkGoStargazing(t *testing.T) {
	t.Parallel()
	c, _, tick := observatoryTown(t, 42)
	b := c.town
	b.now, c.clock.tick = tick-5, tick-5
	gazers := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.starGazer(id) {
			gazers++
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt = false, 0
				e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
			})
		}
	}
	for n := range 40 {
		if r := c.Submit(player, spatialProposal(c, "wait-"+string(rune('0'+n)), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(n, r)
		}
	}
	looked := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if c.town.Entities[b.TownsfolkID(n)].SkyDay == townDay(tick) {
			looked++
		}
	}
	t.Log("star-gazers", gazers, "looked", looked)
	if gazers == 0 || looked == 0 {
		t.Error("nobody looked")
	}
	if err := c.town.Validate(); err != nil {
		t.Error(err)
	}
}
