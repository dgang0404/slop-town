// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A seeker looks where someone is likely to be: at work on their shift,
// at home early, late or in mourning, otherwise at the bakery. Someone
// found there is walked up to; someone who isn't there is missed.
func TestSeekingLooksWhereSomeoneIsLikely(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	var worker, idle string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if _, _, _, _, ok := b.workShiftOf(id); ok && worker == "" {
			worker = id
		} else if !ok && idle == "" {
			idle = id
		}
	}
	if worker == "" || idle == "" {
		t.Fatal("no worker or no idle townsperson", worker, idle)
	}
	place, _, start, _, _ := b.workShiftOf(worker)
	if got := b.likelyPlace(worker, tickAt(1, start+30)); got != place {
		t.Fatal("a worker on shift is looked for at", got, "not", place)
	}
	if got := b.likelyPlace(idle, tickAt(1, 7*60)); got != b.homeOf(idle).FloorID {
		t.Fatal("early in the morning, someone is looked for at", got)
	}
	if got := b.likelyPlace(idle, tickAt(1, 12*60)); got != b.InteriorID {
		t.Fatal("at noon, someone is looked for at", got)
	}

	// In the bakery at noon, looking for someone who's at home: missed.
	b.now = tickAt(1, 12*60)
	seeker := b.TownsfolkID(1)
	if seeker == idle {
		seeker = b.TownsfolkID(2)
	}
	inside := b.Entities[b.WorldID+"/door"].Placement.Cell
	for y, row := range b.grid(b.FloorID) {
		for x := range row {
			cell := CellPosition{FloorID: b.FloorID, X: x, Y: y}
			if b.isFloorCell(cell) && b.inPlace(cell, b.InteriorID) {
				inside = cell
			}
		}
	}
	moveTo(b, seeker, Placement{Cell: inside})
	moveTo(b, idle, Placement{Cell: b.homeOf(idle).Entry})
	act := func(p Proposal) spatialEffect {
		p.Scope = c.scope
		e, _ := b.resolveSpatial(seeker, p)
		return e
	}
	if _, state := b.seekStep(c.scope, seeker, idle, b.now, act); state != seekMissed {
		t.Fatal("found someone who's at home, looking in the bakery", state)
	}
	// Beside them, in sight: found.
	beside := inside
	beside.X--
	if !b.isFloorCell(beside) {
		beside.X += 2
	}
	moveTo(b, idle, Placement{Cell: beside})
	if _, state := b.seekStep(c.scope, seeker, idle, b.now, act); state != seekFound {
		t.Fatal("didn't find someone right beside them", state)
	}
}

// Someone who likes the player seeks them out: their walking up doesn't
// stop the player's wait, their words do, and they say why they came.
func TestSomeoneComesToSeeThePlayer(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	var seeker string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if !b.worksShifts(id) && b.Entities[id].Partner == "" && b.outingStart(id, 1) >= 9*60+30 {
			seeker = id
			break
		}
	}
	if seeker == "" {
		t.Fatal("nobody free to come")
	}
	e := b.Entities[seeker]
	e.Outing, e.OutingDay = seekPrefix+player, 1
	b.Entities[seeker] = e
	name := e.Name
	n := 0
	submit := func(args ActionArgs) Result {
		n++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("w-", n), ActionWait, args))
	}
	var came Result
	for came.TalkWith == "" && n < 12*60 {
		r := submit(ActionArgs{Until: "evening"})
		for r.ContinueWalk {
			r = submit(ActionArgs{Until: "evening"})
		}
		if strings.Contains(r.Message, name+" passes close by") {
			t.Fatal("their walking up stopped the wait:", r.Message)
		}
		if r.TalkWith != "" {
			came = r
		}
		if c.town.timeOfDay(c.clock.Tick()) == "evening" {
			break
		}
	}
	if came.TalkWith != seeker || !strings.Contains(came.Message, name+" comes up to you. “") || came.ContinueWalk {
		t.Fatal("nobody came, or the wait went on:", came.TalkWith, came.Message)
	}
	if v := c.town.Entities[seeker]; v.VisitedDay != 1 || v.VisitUntil <= c.clock.Tick() {
		t.Fatal("they didn't stay a while", v.VisitedDay, v.VisitUntil)
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// Someone who comes to see you says why: a favour they haven't asked you
// yet, news if they have any, or else just to see how you are. Each reason
// puts its own answer first.
func TestCameToSeeSaysWhy(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	var seeker string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.warm(id) && !b.hasNewsFor(c.scope, id, player) {
			if _, ok := b.openRequest(id); !ok {
				seeker = id
				break
			}
		}
	}
	if seeker == "" {
		t.Fatal("nobody without news, warmth or a request")
	}
	words, why := b.cameToSeeWords(c.scope, seeker, player)
	if why != seekForChat || !strings.Contains(words, b.Entities[seeker].Name+" comes up to you. “") || cameAbout(why) != greetingLine {
		t.Fatal("with nothing to tell or ask, they didn't come to chat:", why, words)
	}
	b.Quests = append(b.Quests, Quest{ID: "test-favour", Giver: seeker, Want: "x"})
	if words, why = b.cameToSeeWords(c.scope, seeker, player); why != seekForFavour || !strings.Contains(words, "favour") || cameAbout(why) != HelpLine {
		t.Fatal("with a favour to ask, they didn't ask it:", why, words)
	}
	b.Quests[len(b.Quests)-1].Told = []string{player}
	if _, why = b.cameToSeeWords(c.scope, seeker, player); why == seekForFavour {
		t.Fatal("asked again for a favour the player has heard")
	}
}
