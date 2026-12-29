// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestMeetWords(t *testing.T) {
	for said, want := range map[string]string{
		"spring tonight at home":             "spring|tonight|home",
		"an air for two tomorrow evening":    "an air for two|tomorrow evening|here",
		"duet no. 3 this afternoon here":     "duet no. 3|this afternoon|here",
		"at home tomorrow afternoon at home": "at home|tomorrow afternoon|home",
		"spring at home":                     "",
		"tonight":                            "",
	} {
		piece, when, place, ok := MeetWords(said)
		got := ""
		if ok {
			got = piece + "|" + when + "|" + place
		}
		if got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

// A time agreed: they fetch their instrument, come to the door, and play.
func TestMeetingToPlay(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	b := c.town
	atHomeAwake(t, c)
	sheets := b.Entities[player].Sheets
	duet := sheets[slices.IndexFunc(sheets, func(s Sheet) bool { return s.Parts != "" })].Song
	now := c.clock.Tick()
	b.now = now
	var friend string
	for _, id := range b.sortedActors() {
		if h := b.homeOf(id); b.isTownsfolk(id) && !b.isChild(id) && h != nil && h != b.Home && len(b.instrumentsOf(id)) == 0 {
			if _, _, _, _, works := b.workShiftOf(id); !works {
				friend = id
				break
			}
		}
	}
	home := b.homeOf(friend)
	withTraits(b, friend, func(e *SpatialEntity) {
		e.Careful, e.Strength = 10, 6
	})
	b.Entities[instrumentID(friend)] = SpatialEntity{Name: "cello", Kind: Item, Portable: true, Weight: 4, Placement: Placement{Cell: home.Entry}}
	was := b.Entities[friend]
	withTraits(b, friend, func(e *SpatialEntity) {
		e.Asleep, e.Placement, e.Affection = false, b.Entities[player].Placement, map[string]int{player: maxAffection}
	})
	view := Observation{ObserverID: player, Targets: []ObservedTarget{{Ref: friend, Name: "them"}}}
	ask := ActionArgs{Target: friend, Body: duet.Title, Until: "tonight", Place: meetHome}
	if b.meetAt("tonight", now) == 0 || b.ClockMinute(b.meetAt("tonight", now)) != eveningPlay {
		t.Fatal("tonight is", b.meetAt("tonight", now), now)
	}
	strong := b.Entities[friend]
	withTraits(b, friend, func(e *SpatialEntity) { e.Strength = 3 })
	if _, failure := b.planMeetPlay(view, b.Entities[player], ask); failure == nil || !strings.Contains(failure.message, "bring a cello") {
		t.Fatal("a cello they can't lift:", failure)
	}
	weak := b.Entities[friend]
	weak.PlayDate = &PlayDate{Host: player, Song: duet.ID, At: b.Home.Entry}
	weak.Placement = Placement{Cell: home.Entry}
	if !b.fetchesInstrument(friend, &weak, duet.ID) || b.Entities[instrumentID(friend)].Placement.HolderID != "" {
		t.Fatal("picked up a cello they can't lift")
	}
	b.Entities[friend] = strong
	yes, no := 0, 0
	for i := range int64(200) {
		b.now = now + i%50
		effect, failure := b.planMeetPlay(view, b.Entities[player], ask)
		if failure != nil {
			t.Fatal(failure)
		}
		if strings.ContainsAny(effect.message, "{}") {
			t.Fatal(effect.message)
		}
		if effect.payload.Verdict == "yes" {
			yes++
		} else {
			no++
		}
		if i < 3 {
			t.Log(effect.message)
		}
	}
	b.now = now
	t.Log("yes", yes, "no", no)
	meet := b.meetAt("tonight", now)
	b.now = 0
	b.Entities[friend] = was
	date := PlayDate{Host: player, Song: duet.ID, Title: duet.Title, Place: meetHome, At: b.Home.Entry, Meet: meet}
	withTraits(b, player, func(e *SpatialEntity) { d := date; e.PlayDate = &d })
	date.Coming = true
	withTraits(b, friend, func(e *SpatialEntity) { d := date; e.PlayDate = &d })
	if !restores(t, b, c) {
		t.Fatal("it doesn't restore")
	}
	reminded, came := false, false
	for i := 0; c.clock.Tick() < meet+30; i++ {
		withTraits(c.town, player, func(e *SpatialEntity) { e.Asleep = false })
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("meet-", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if strings.Contains(r.Message, "to play "+duet.Title) {
			reminded = true
			t.Log(c.clock.Tick()-meet, r.Message)
		}
		if strings.Contains(r.Message, "cello") && !came {
			came = true
			t.Log(c.clock.Tick()-meet, r.Message)
			break
		}
	}
	b = c.town
	if !reminded || !came {
		e := b.Entities[friend]
		t.Fatalf("reminded %v came %v: %+v at %v, asleep %v, cello %v", reminded, came, e.PlayDate, e.Placement, e.Asleep, b.Entities[instrumentID(friend)].Placement)
	}
	r, _ := untilDone(t, c, ActionPlayPiece, ActionArgs{Body: duet.ID})
	t.Log(r.Message)
	if p := c.town.Entities[player].Playing; p == nil || !p.has(friend) {
		t.Fatalf("%+v", p)
	}
}
