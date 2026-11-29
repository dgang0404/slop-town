// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// From version 38 either person at the second table may open its talk. A
// seeded roll for the turn, weighted by confidence, decides who does, and
// retellings follow whoever actually spoke.
func TestConfidenceDecidesWhoOpensTheTable(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := secondTableTown(t, true)
	if c.bakery.ContentVersion != companyShiftVersion {
		t.Fatal(c.bakery.ContentVersion)
	}
	// From version 41 the roll uses readiness: the two know each other, so
	// each is one step readier than their confidence.
	circle := c.bakery.tableCircle()
	g, k := c.bakery.readinessIn(guest, circle), c.bakery.readinessIn(clerk, circle)
	if g != c.bakery.Entities[guest].Confidence+1 || k != c.bakery.Entities[clerk].Confidence+1 {
		t.Fatal(g, k)
	}
	opened := map[string]int{}
	lastOpener := ""
	for c.clock.Tick() < 120 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	for _, e := range c.History() {
		if e.Kind != "actors_conversed" || e.Payload.Dialogue.Statement.Topic != tableTopic || e.Payload.Dialogue.Statement.Intent != "aside" {
			continue
		}
		want := guest
		if !opensTable(c.bakery.Seed, e.Tick, g, k) {
			want = clerk
		}
		if e.ActorID != want || (e.Payload.Target != guest && e.Payload.Target != clerk) || e.Payload.Target == e.ActorID {
			t.Fatal(e.Tick, e.ActorID, e.Payload.Target, want)
		}
		opened[e.ActorID]++
		lastOpener = e.ActorID
	}
	if opened[guest] == 0 || opened[clerk] == 0 {
		var ticks []int64
		for _, e := range c.History() {
			if e.Kind == "actors_conversed" {
				ticks = append(ticks, e.Tick)
			}
		}
		t.Fatal(opened, ticks)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	// The guest retells the latest talk from their own side of it.
	words := "The clerk asked me whether we should come back after closing."
	if lastOpener == guest {
		words = "I asked the clerk whether we should come back after closing."
	}
	me := c.bakery.Entities[player]
	me.Placement = c.bakery.Entities[guest].Placement
	c.bakery.Entities[player] = me
	recent := SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}
	if r := c.Submit(player, spatialProposal(c, "ask-guest", ActionSpeak, ActionArgs{Target: guest, Speech: recent})); r.Status != "accepted" || !strings.Contains(r.Message, words) {
		t.Fatal(lastOpener, r)
	}
}

func TestOpeningTheTableFollowsConfidence(t *testing.T) {
	bold, shy := 0, 0
	for tick := int64(1); tick <= 2000; tick++ {
		if opensTable(42, tick, 9, 1) {
			bold++
		}
		if opensTable(42, tick, 1, 9) {
			shy++
		}
	}
	// About nine in ten and one in ten.
	if bold < 1700 || shy > 300 {
		t.Fatal(bold, shy)
	}
}

// A version 37 town keeps the guest opening every time.
func TestTheGuestOpensInOlderTowns(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c := secondTableTown(t, true)
	c.bakery.ContentVersion = speakUpChanceVersion
	for c.clock.Tick() < 40 {
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
	}
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Topic == tableTopic && e.ActorID != guest {
			t.Fatal(e)
		}
	}
}
