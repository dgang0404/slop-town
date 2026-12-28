// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Music in the street has people dance, join in, grumble and tip, each once a set;
// a bad job of it, late, mostly gets grumbles, and at home nobody pays.
func TestPlayingInTheStreet(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Songs: someSongs(40), Self: &Self{Instrument: "violin", Hobbies: []string{"music"}}}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	out := b.homeOf(player).Outside
	song := b.Entities[player].Sheets[0].Song
	crowd := 0
	for _, id := range b.sortedActors() { // Everyone, on the street.
		e := b.Entities[id]
		e.Asleep, e.Seated, e.Placement = false, false, Placement{Cell: out}
		e.Money = max(e.Money, b.coins(500))
		b.Entities[id] = e
		if id != player {
			crowd++
		}
	}
	play := func(from, slips int64) (counts map[string]int, p Performance) {
		counts = map[string]int{}
		me := b.Entities[player]
		me.Playing = &Performance{Song: song, On: "violin", At: out, From: from, Until: from + 3, Slips: int(slips)}
		me.BusyWith = ActionPlayPiece
		b.Entities[player] = me
		b.notes = nil
		had := b.Entities[player].Money
		for tick := from; tick <= from+4; tick++ {
			b.now = tick
			b.buskRounds(tick)
		}
		p = *b.Entities[player].Playing
		for _, n := range b.notes {
			counts[n.kind+n.payload.Verdict]++
			line := b.buskLine(player, Event{ActorID: n.actor, Kind: n.kind, Payload: n.payload}, true)
			if line == "" || strings.ContainsAny(line, "{}") {
				t.Error(n, line)
			}
			if counts[n.kind+n.payload.Verdict] == 1 {
				t.Log(line)
			}
		}
		if b.Entities[player].Money-had != p.Taken || !p.Counted {
			t.Error("the takings", b.Entities[player].Money-had, p.Taken, p.Counted)
		}
		return counts, p
	}
	noon := int64(0)
	for b.ClockMinute(noon) != 14*60 {
		noon++
	}
	well, p := play(noon, 0)
	t.Log(crowd, "hear it:", well, p.Taken)
	if len(p.Heard) == 0 || p.Taken == 0 || well[buskMoment+buskDance]+well[buskMoment+buskJoin] == 0 || well[buskOver] != 1 || well[buskMoment+buskTip] != 1 {
		t.Error("played well", well, p.Taken)
	}
	b.buskRounds(noon + 5)
	if again := b.Entities[player].Playing; len(again.Heard) != len(p.Heard) || again.Taken != p.Taken {
		t.Error("counted twice")
	}
	now := &Performance{Song: song, On: "violin", At: out, From: p.Until + 2, Until: p.Until + 4}
	if b.carryOnSet(player, &p, now); now.Set != 1 || len(now.Heard) != len(p.Heard) {
		t.Error("the set", now)
	}
	late := noon + 9*60
	badly, _ := play(late, 80)
	t.Log("late and badly:", badly)
	if badly[buskMoment+buskGrumble] <= well[buskMoment+buskGrumble] || badly[buskMoment+buskDance]+badly[buskMoment+buskJoin] != 0 {
		t.Error("late and badly", badly)
	}
	if home := b.homeOf(player); b.buskable(home.Entry) {
		t.Error("busking at home")
	}
	buskers := 0
	for _, id := range b.sortedActors() {
		if thing := b.Entities[instrumentID(id)]; thing.Placement.HolderID == id && id != player {
			buskers++
		}
	}
	t.Log(buskers, "take theirs about")
	if err := b.validMusician(player, b.Entities[player]); err != nil {
		t.Error(err)
	}
}
