// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// meetingEvening is a town at half past five on its first meeting day.
func meetingEvening(t *testing.T, seed int64) (*Coordinator, int64) {
	t.Helper()
	return meetingEveningIn(t, seed, TownTown)
}

// meetingEveningIn is the same in a town of this size.
func meetingEveningIn(t *testing.T, seed int64, size string) (*Coordinator, int64) {
	t.Helper()
	c := townWith(t, seed, size, 0, -1, nil)
	b := c.town
	for day := int64(1); day <= 14; day++ {
		if b.meetingDay(day) {
			c.clock.tick = tickAt(day, 17*60+30)
			b.now = c.clock.tick
			return c, day
		}
	}
	t.Fatal(seed, "no meeting in a fortnight")
	return nil, 0
}

// A meeting opens at its hour, takes up its matters, hears voices, the
// player's among them, votes by a show of hands, keeps what it decided and
// closes; members walk there of their own accord.
func TestACouncilMeeting(t *testing.T) {
	t.Parallel()
	c, day := meetingEvening(t, 42)
	b := c.town
	me := b.playerID()
	hall := b.hall()
	moveTo(b, me, Placement{Cell: hall.Entry})
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	var heard []string
	spoke, came := false, map[string]bool{}
	for minute := 0; minute < 4*60; minute++ {
		args := ActionArgs{}
		action := ActionWait
		b.now = c.clock.Tick()
		for _, ch := range b.councilChoices(me) {
			if !spoke && ch.Token == "for" {
				action, args, spoke = ActionCouncil, ActionArgs{Body: "for"}, true
			}
		}
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("m-", minute), action, args))
		if r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		heard = append(heard, r.Message)
		for _, s := range b.Council.Seats {
			if b.atHall(s.ID) {
				came[s.ID] = true
			}
		}
	}
	all := strings.Join(heard, "\n")
	for _, want := range []string{"opens the meeting of " + b.Council.Name, "to the meeting", "Hands go up", "The meeting is closed"} {
		if !strings.Contains(all, want) {
			t.Fatal("never heard", want)
		}
	}
	if !spoke || !strings.Contains(all, "You stand and speak for it") {
		t.Fatal("the player had no chance to speak")
	}
	if len(came) < 2 {
		t.Fatal("members didn't come", came)
	}
	g := b.Meeting
	if g == nil || !g.Over || g.Day != day || g.At != len(g.Matters) {
		t.Fatal("the meeting didn't finish", g)
	}
	for _, x := range g.Matters {
		if x.Passed && !slices.ContainsFunc(b.Council.Decided, func(d CouncilMatter) bool { return d.Kind == x.Kind }) {
			t.Fatal("a decision wasn't kept", x)
		}
		if x.Passed && x.Kind == "wages" && b.Council.WageStep == 0 {
			t.Fatal("wages didn't change")
		}
	}
	if !restores(t, b, c) {
		t.Fatal("the council's decisions aren't kept")
	}
}

// A voice moves the members who trust and like the speaker, for or against.
func TestAVoiceSwaysTheTrusting(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	member, speaker := b.Council.Seats[0].ID, b.playerID()
	for range 2 * maxAffection {
		b.warmTo(member, speaker)
		b.trustMore(member, speaker)
	}
	g := &CouncilMeeting{Day: 3, Matters: []CouncilMatter{{Kind: "wages", Up: true}}}
	plain := b.matterLean(member, g.Matters[0], g.Day)
	g.Voices = []CouncilVoice{{ID: speaker, For: true}}
	if !b.votesFor(member, g) && plain+b.sways(member, speaker) > 0 {
		t.Fatal("a trusted voice for it didn't count")
	}
	g.Voices[0].For = false
	if b.votesFor(member, g) && plain-b.sways(member, speaker) <= 0 {
		t.Fatal("a trusted voice against it didn't count")
	}
	if b.sways(member, speaker) < 3 {
		t.Fatal("trust and liking barely sway", b.sways(member, speaker))
	}
}

// Wages follow the council's steps, and its carriers steady a chain.
func TestTheCouncilChangesTheTown(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	if b.councilWage(100) != 100 {
		t.Fatal("wages moved on their own")
	}
	b.Council.WageStep = 1
	if b.councilWage(100) != 110 {
		t.Fatal("a step up isn't a tenth more", b.councilWage(100))
	}
	b.Council.WageStep = -2
	if b.councilWage(100) != 80 {
		t.Fatal("two steps down aren't a fifth less", b.councilWage(100))
	}
	bz := &b.Businesses[0]
	if b.councilSteadies(bz) != 0 {
		t.Fatal("steadier with no carrier")
	}
	b.Council.Carriers = map[string]int{bz.FloorID: 2}
	if b.councilSteadies(bz) < 6 {
		t.Fatal("carriers barely help", b.councilSteadies(bz))
	}
	if err := b.validMeeting(); err != nil {
		t.Fatal(err)
	}
	b.Council.WageStep = 5
	if b.validMeeting() == nil {
		t.Fatal("took wages past the council's reach")
	}
}
