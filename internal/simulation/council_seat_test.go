// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The player puts their name down at the hall; the next seat that comes up
// goes to the meeting with them standing, they can say their piece, hands
// go up and the seat goes to someone who stood, for a new term.
func TestStandingForASeat(t *testing.T) {
	t.Parallel()
	c, day := meetingEvening(t, 42)
	b := c.town
	me := b.playerID()
	moveTo(b, me, Placement{Cell: b.hall().Entry})
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	b.now = tickAt(day, 7*60+30) // Before the hall opens.
	if b.standOffered(me) {
		t.Fatal("names taken down while the hall's shut")
	}
	b.now = tickAt(day, 12*60)
	if !b.standOffered(me) {
		t.Fatal("can't put a name down at the open hall")
	}
	effect, fail := b.planStand(me)
	if fail != nil || !slices.Contains(effect.payload.Council.Standing, me) {
		t.Fatal(fail, effect.payload.Council)
	}
	b.installCouncil(effect.payload)
	if b.standOffered(me) {
		t.Fatal("put down twice")
	}
	holder := b.Council.Seats[0].ID
	b.Council.Seats[0].Until = day // Its term is up tonight.
	b.now = c.clock.Tick()
	var heard []string
	spoke := false
	for minute := 0; minute < 4*60; minute++ {
		b.now = c.clock.Tick()
		action, args := ActionWait, ActionArgs{}
		for _, ch := range b.councilChoices(me) {
			if !spoke && ch.Token == "for" {
				action, args, spoke = ActionCouncil, ActionArgs{Body: "for"}, true
			}
		}
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("s-", minute), action, args))
		if r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		heard = append(heard, r.Message)
	}
	all := strings.Join(heard, "\n")
	if !strings.Contains(all, "Standing for it: you.") && !strings.Contains(all, " and you.") && !strings.Contains(all, ", you and ") {
		t.Fatal("the player wasn't standing:", all)
	}
	if !spoke || !strings.Contains(all, "say why the seat should be yours") {
		t.Fatal("the player had no say")
	}
	g := b.Meeting
	at := slices.IndexFunc(g.Matters, func(x CouncilMatter) bool { return x.Kind == "seat" })
	if at < 0 || !g.Matters[at].Settled || g.Matters[at].Subject != holder {
		t.Fatal("the seat wasn't taken up", g.Matters)
	}
	x := g.Matters[at]
	if !slices.Contains(x.Candidates, x.Winner) || !b.onCouncil(x.Winner) {
		t.Fatal("the seat went to someone who didn't stand", x)
	}
	s := b.Council.Seats[slices.IndexFunc(b.Council.Seats, func(s CouncilSeat) bool { return s.ID == x.Winner })]
	if s.Since != day || s.Until <= day {
		t.Fatal("no new term", s)
	}
	if x.Winner != holder && b.onCouncil(holder) {
		t.Fatal("the loser kept a seat")
	}
	if slices.Contains(b.Council.Standing, me) != (x.Winner != me) {
		t.Fatal("the player's name stays down only if they lost", b.Council.Standing)
	}
	if !restores(t, b, c) {
		t.Fatal("the seat isn't saved")
	}
}

// A hand goes up for the one someone likes and trusts most; a candidate's
// for themselves; the player's only as they spoke.
func TestHandsForTheTrusted(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	voter, liked, other := b.TownsfolkID(3), b.TownsfolkID(4), b.TownsfolkID(5)
	for range 2 * maxAffection {
		b.warmTo(voter, liked)
		b.trustMore(voter, liked)
	}
	x := CouncilMatter{Kind: "seat", Subject: other, Candidates: []string{other, liked}}
	g := &CouncilMeeting{Day: 9, Matters: []CouncilMatter{x}}
	if got := b.handFor(voter, x, g); got != liked {
		t.Fatal("voted for", got)
	}
	if b.handFor(other, x, g) != other || b.handFor(b.playerID(), x, g) != "" {
		t.Fatal("a candidate's hand, or the player's, went astray")
	}
	b.Council.Standing = []string{other, other}
	if b.validCouncil() == nil {
		t.Fatal("took a name down twice")
	}
}
