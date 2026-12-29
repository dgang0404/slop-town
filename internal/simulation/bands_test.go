// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// People who've played together a few times can start a band; it gets tighter, is
// known by who's heard it, and can be left.
func TestStartingABand(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	atHomeAwake(t, c)
	b := c.town
	b.Bands = BandsTown{}
	var friend string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) {
			friend = id
			break
		}
	}
	was := b.Entities[friend]
	withTraits(b, friend, func(e *SpatialEntity) {
		e.Asleep, e.Placement = false, b.Entities[player].Placement
	})
	do := func(request, stream, target, name string) Result {
		return c.Submit(player, spatialProposal(c, request, ActionBand, ActionArgs{Stream: stream, Target: target, Body: name}))
	}
	if r := do("early", bandStart, friend, "The Test Kettles"); r.Status == "accepted" || !strings.Contains(r.Message, "a few times") {
		t.Fatal("a band with somebody they've never played with", r)
	}
	b.Bands.Together = map[string]int{pairOf(player, friend): 9}
	yes, tick := 0, c.clock.Tick()
	for i := range int64(200) {
		b.now = tick + i
		if b.joinsBand(player, friend) {
			yes++
		}
	}
	b.now = 0
	t.Log("yes", yes, "of 200")
	if yes < 20 || yes > 195 {
		t.Fatal("the answer isn't a roll", yes)
	}
	var offered []ActionOption
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range options {
		if o.Action == ActionBand {
			offered = append(offered, o)
		}
	}
	if len(offered) != bandNamesOffered || strings.ContainsAny(offered[0].Args.Body, "{}") {
		t.Fatal("names to pick from", offered)
	}
	for i := 0; c.town.bandOf(player) < 0; i++ {
		if i > 30 {
			t.Fatal("nobody ever says yes")
		}
		c.town.Bands.Answered = nil
		withTraits(c.town, friend, func(e *SpatialEntity) {
			e.Asleep, e.Placement = false, c.town.Entities[player].Placement
		})
		r := do("start"+string(rune('a'+i)), bandStart, friend, "the Test  Kettles")
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if i == 0 || c.town.bandOf(player) >= 0 {
			t.Log(r.Message)
		}
		if c.town.bandOf(player) < 0 {
			if again := do("again"+string(rune('a'+i)), bandStart, friend, "Another"); again.Status == "accepted" {
				t.Fatal("asked twice", again)
			}
		}
	}
	if c.town.BandName(player) != "the Test Kettles" || c.town.BandName(friend) != "the Test Kettles" {
		t.Fatal(c.town.Bands)
	}
	withTraits(c.town, friend, func(e *SpatialEntity) { e.Asleep, e.Placement = was.Asleep, was.Placement })
	if !restores(t, c.town, c) {
		t.Fatal("it doesn't restore")
	}

	// Together, they're better for having played before, and whoever hears it knows them again.
	b = c.town
	rough := func(plays int) int {
		b.changeBand(0, func(x *Band) { x.Plays = plays })
		p := &Performance{Rough: 40, With: []PlayedPart{{Who: friend}}}
		b.asBand(player, p)
		if p.Band != "the Test Kettles" {
			t.Fatal("not under their name", p)
		}
		return p.Rough
	}
	if fresh, old := rough(0), rough(40); fresh != 40 || old != 40-bandTightest*pieceSlip {
		t.Fatal("practice", fresh, old)
	}
	p := &Performance{Band: "the Test Kettles"}
	if listener := b.TownsfolkID(3); b.bandHeard(listener, p) || !b.bandHeard(listener, p) {
		t.Fatal("known the first time, or not the second")
	}

	if r := do("rename", bandRename, "", "Out of Buttons"); r.Status != "accepted" || c.town.BandName(friend) != "Out of Buttons" {
		t.Fatal(r)
	}
	if r := do("leave", bandLeave, "", ""); r.Status != "accepted" || len(c.town.Bands.List) != 0 {
		t.Fatal("one person is still a band", r, c.town.Bands.List)
	}
	if !restores(t, c.town, c) {
		t.Fatal("it doesn't restore")
	}
}

// A new town has a band or two already, with a part for each of them.
func TestATownsOwnBands(t *testing.T) {
	t.Parallel()
	var b *Town
	for seed := int64(1); seed <= 12 && (b == nil || len(b.Bands.List) == 0); seed++ {
		c, err := fullTown(TownSetup{Town: TownCustom, Population: 80, Songs: duets()}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b = c.town
	}
	if len(b.Bands.List) == 0 {
		t.Fatal("no band in a dozen towns")
	}
	if err := b.validBands(); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, x := range b.Bands.List {
		t.Log(x.Name, len(x.Members), "people,", x.Plays, "pieces")
		if slices.Contains(names, x.Name) || strings.ContainsAny(x.Name, "{}") {
			t.Fatal(x)
		}
		names = append(names, x.Name)
	}
	practised := false
	for day := range int64(20) {
		b.now = day*minutesPerDay + practiceAsked - int64(b.ClockMinute(0))
		if b.now < 0 {
			continue
		}
		b.bandPractices(b.now)
		for _, id := range b.Bands.List[0].Members {
			practised = practised || b.Entities[id].PlayDate != nil
		}
	}
	if !practised {
		t.Fatal("they never practise")
	}
}

// A band of townsfolk meets of an evening and plays, minute by minute, even when they
// live together and both their instruments are in the one house.
func TestABandPractises(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Songs: duets(), Self: &Self{Instrument: "violin"}}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.town.Bands.List) == 0 {
		t.Fatal("no band in town")
	}
	before := c.town.Bands.List[0].Plays
	for i := range 3 * minutesPerDay {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if c.town.Bands.List[0].Plays > before {
			return
		}
	}
	t.Fatal("three days, and never a note")
}

// The bands a town starts with can all meet of an evening, and any with two things to
// carry has a piece to play out.
func TestATownsBandsCanMeet(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 12; seed++ {
		c, err := fullTown(TownSetup{Town: TownCustom, Population: 80, Songs: duets()}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		for _, x := range b.Bands.List {
			carried := 0
			for _, id := range x.Members {
				if b.worksEvenings(id) {
					t.Errorf("seed %d: %s of %s works evenings", seed, id, x.Name)
				}
				if instrumentWeights[b.Entities[instrumentID(id)].Name] > 0 {
					carried++
				}
			}
			if host, _ := b.bandHost(x.Members); host == "" {
				t.Errorf("seed %d: %s have nowhere to practise", seed, x.Name)
			}
			if _, ok := b.gigSong(x.Members[0], x.Members, ""); carried > 1 && !ok {
				t.Errorf("seed %d: %s have nothing to play out", seed, x.Name)
			}
		}
	}
}
