// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Familiar company makes someone readier to speak, and strangers beyond the
// first make them less ready. The guest and the clerk know each other.
func TestCompanyShiftFromFamiliarity(t *testing.T) {
	t.Parallel()
	const player, guest, clerk, porter = "town/player", "town/guest", "town/clerk", "town/porter"
	c := feelingsTown(t, 42)
	b := c.town
	if b.ContentVersion != latestTableVersion {
		t.Fatal(b.ContentVersion)
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	introduce := func(who, to string) {
		b.Notebooks[to] = append(b.Notebooks[to], NotebookEntry{Action: ActionIntroduce, Subject: who, Target: to})
	}
	for _, tc := range []struct {
		circle []string
		want   int
	}{
		{[]string{guest}, 0},                         // Alone.
		{[]string{guest, clerk}, 1},                  // One familiar companion.
		{[]string{guest, clerk, player}, 0},          // Half familiar, one stranger.
		{[]string{guest, clerk, player, porter}, -1}, // Two strangers.
	} {
		if got := b.companyShift(guest, tc.circle); got != tc.want {
			t.Fatal(tc.circle, got)
		}
	}
	introduce(player, guest)
	if got := b.companyShift(guest, []string{guest, clerk, player}); got != 1 {
		t.Fatal("an introduced player still counted as a stranger", got)
	}
	// Two of three familiar is most, and one stranger costs nothing.
	if got := b.companyShift(guest, []string{guest, clerk, player, porter}); got != 1 {
		t.Fatal(got)
	}
	// Familiarity is one-way: the guest knowing the player doesn't make the
	// player familiar to the clerk.
	if got := b.companyShift(clerk, []string{guest, clerk, player, porter}); got != -1 {
		t.Fatal(got)
	}
	// Five strangers still only cost two steps.
	if got := b.companyShift(player, []string{player, guest, clerk, porter, "town/baker"}); got != -2 {
		t.Fatal(got)
	}

	// The same introverted member answers for the table among familiar people but not
	// among strangers.
	introvert := b.Entities[clerk]
	introvert.Outgoing = 4
	b.Entities[clerk] = introvert
	speaks := func(circle []string) (n int) {
		for tick := int64(1); tick <= 200; tick++ {
			b.now = tick
			if b.speaksUp(clerk, circle) {
				n++
			}
		}
		return n
	}
	strangers := []string{guest, clerk, player, porter}
	if b.readinessIn(clerk, strangers) != 3 || speaks(strangers) != 0 {
		t.Fatal(b.readinessIn(clerk, strangers), speaks(strangers))
	}
	introduce(player, clerk)
	introduce(porter, clerk)
	if b.readinessIn(clerk, strangers) != 5 || speaks(strangers) == 0 {
		t.Fatal(b.readinessIn(clerk, strangers), speaks(strangers))
	}
	// An outgoing member speaks up among strangers too, and more readily among friends.
	bold := b.Entities[guest]
	bold.Outgoing = 8
	b.Entities[guest] = bold
	b.Notebooks[guest] = nil
	if b.readinessIn(guest, strangers) != 7 {
		t.Fatal(b.readinessIn(guest, strangers))
	}
	introduce(player, guest)
	introduce(porter, guest)
	if b.readinessIn(guest, strangers) != 9 {
		t.Fatal(b.readinessIn(guest, strangers))
	}
	// Version 40 towns ignore the company.
	b.ContentVersion = groupFeelingsVersion
	if b.readinessIn(clerk, strangers) != 4 {
		t.Fatal(b.readinessIn(clerk, strangers))
	}
}

// An introverted table that knows nothing goes quiet for a stranger. Once the player
// has introduced themselves to both, the clerk says they don't know instead.
func TestIntroducingYourselfDrawsAShyTableOut(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 12)
	b := c.town
	if g, k := b.Entities[guest].Outgoing, b.Entities[clerk].Outgoing; g != 2 || k != 3 {
		t.Fatal(g, k)
	}
	// This seed lays the street out differently, so stand beside the table directly.
	me := b.Entities[player]
	me.Placement = b.Entities[guest].Placement
	b.Entities[player] = me
	sounds := tableQuestions[3].Line
	r := c.Submit(player, spatialProposal(c, "ask", ActionAskTable, ActionArgs{Speech: sounds}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "Nobody at the table answers.") {
		t.Fatal(r)
	}
	for _, who := range []string{guest, clerk} {
		if r := c.Submit(player, spatialProposal(c, "meet-"+who, ActionIntroduce, ActionArgs{Target: who})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	// Let the embarrassment fade so it plays no part.
	waitUntilTick(t, c, c.clock.Tick()+30)
	r = c.Submit(player, spatialProposal(c, "ask-again", ActionAskTable, ActionArgs{Speech: sounds}))
	if r.Status != "accepted" || strings.Contains(r.Message, "Nobody") || !strings.Contains(r.Message, "The clerk replies, “") || strings.Contains(r.Message, "face") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
}
