// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func walkTo(t *testing.T, c *Coordinator, dirs ...Direction) {
	t.Helper()
	for i, d := range dirs {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

// tableSide is an open square beside the street's table, for a test that
// only needs the table in sight and in reach, not the walk there.
func tableSide(t *testing.T, b *Town) Placement {
	t.Helper()
	spot, ok := b.tableSpot()
	if !ok {
		t.Fatal("the town has no street table")
	}
	for _, d := range []Direction{East, North, South, West} {
		at, _ := b.stepFrom(spot.Cell, d)
		if _, door := b.doorAt(at); b.isFloorCell(at) && !door && !b.frontDoorway(at) {
			return Placement{Cell: at}
		}
	}
	t.Fatal("no open square beside the table")
	return Placement{}
}

// walkToTable walks the player to a square beside the street's table, a
// step at a time from wherever they are: the player starts on their
// workplace's doorstep, wherever the seed put it (varied layouts, piece 1).
func walkToTable(t *testing.T, c *Coordinator) {
	t.Helper()
	spot, ok := c.town.tableSpot()
	if !ok {
		t.Fatal("the town has no street table")
	}
	beside := func(at CellPosition) bool {
		return at.FloorID == spot.Cell.FloorID && manhattanDistance(at, spot.Cell) == 1
	}
	for i := 0; !beside(c.town.Entities["town/player"].Placement.Cell); i++ {
		_, dir, ok := c.town.routeStep(c.town.Entities["town/player"].Placement.Cell, beside)
		if !ok || i > 400 {
			t.Fatal("no way to the table from", c.town.Entities["town/player"].Placement.Cell)
		}
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("to-table-", i), ActionMove, ActionArgs{Direction: dir})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

func restores(t *testing.T, b *Town, c *Coordinator) bool {
	t.Helper()
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(data, "town", c.clock); err != nil {
		t.Log("restore:", err)
		return false
	}
	return true
}

// Being thanked for what you said pleases you. The feeling announces itself,
// fades a step at a time, grows when it happens again, and goes in the journal.
func TestBeingThankedPleases(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	// Tell the clerk the porter sat down.
	c := fullTownCoordinator(t, 42)
	tellClerk(t, c)
	me := c.town.Entities[player]
	if me.Pleased != 1 || me.PleasedFade != c.town.pleasedStepFor(player) {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	last := pages[len(pages)-1]
	if !isAny(c.town, last.Conversation.Reply, "reply-report-thanks") || last.Felt != "I felt a small glow of pleasure." {
		t.Fatal(last)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected a pleased player")
	}
	// The next turn says nothing more, and the glow is still there.
	if r := c.Submit(player, spatialProposal(c, "after", ActionWait, ActionArgs{})); strings.Contains(r.Message, "pleasure") {
		t.Fatal(r.Message)
	}
	if me := c.town.Entities[player]; me.Pleased != 1 {
		t.Fatal(me.Pleased)
	}

	// On town time each step lasts the person's own while (an hour, longer
	// for the warm, shorter for the prickly), and being thanked again adds one.
	town := fullFeelingsTown(t, 42)
	b := town.town
	step := b.pleasedStepFor(player)
	thanked := func() FeltChange {
		events := []Event{{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Dialogue: Exchange{Reply: b.Phrases["reply-report-thanks"]}}}}
		b.advanceGroupFeelings(events)
		return events[0].Payload.Felt
	}
	if got := thanked(); got != FeltPleased || got.Line() != "You feel a small glow of pleasure." {
		t.Fatal(got)
	}
	if got := thanked(); got != FeltMorePleased || b.Entities[player].Pleased != 2 || b.Entities[player].PleasedFade != step {
		t.Fatal(got, step, b.Entities[player])
	}
	for range step - 1 {
		b.advanceGroupFeelings(nil)
	}
	if me := b.Entities[player]; me.Pleased != 2 || me.PleasedFade != 1 {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	b.advanceGroupFeelings(nil)
	if me := b.Entities[player]; me.Pleased != 1 || me.PleasedFade != step {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	for range step {
		b.advanceGroupFeelings(nil)
	}
	if me := b.Entities[player]; me.Pleased != 0 || me.PleasedFade != 0 {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
}

// Asking a whole table of introverted people something none of them knows gets
// silence, and silence embarrasses the asker. Being thanked later eases it.
func TestASilentTableEmbarrasses(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	// A seed whose table is two introverts with nothing to say to the
	// player's first question.
	var c *Coordinator
	var r Result
	sounds := tableQuestions[3].Line
	for seed := int64(1); c == nil; seed++ {
		if seed > 120 {
			t.Fatal("no silent table of introverts")
		}
		try := fullFeelingsTown(t, seed)
		if g, k := try.town.Entities[guest].Outgoing, try.town.Entities[clerk].Outgoing; g > introvertedLevel || k > introvertedLevel {
			continue
		}
		// An introverted asker only asks one person quietly, so this player is
		// just outgoing enough to address the whole table, until embarrassed.
		withTraits(try.town, player, func(e *SpatialEntity) { // One more among strangers.
			e.Outgoing, e.OutgoingStart = introvertedLevel+2+e.Grown, introvertedLevel+2
		})
		walkToTable(t, try)
		if r = try.Submit(player, spatialProposal(try, "ask", ActionAskTable, ActionArgs{Speech: sounds})); strings.Contains(r.Message, "Nobody at the table answers.") {
			c = try
		}
	}
	if r.Status != "accepted" || !strings.HasSuffix(r.Message, "Your face feels warm.") {
		t.Fatal(r)
	}
	me := c.town.Entities[player]
	step := c.town.embarrassedStepOf(player, me) // About half an hour, by nature.
	if me.Embarrassed != 1 || me.EmbarrassedFade != step {
		t.Fatal(me.Embarrassed, me.EmbarrassedFade, step)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	last := pages[len(pages)-1]
	if !last.Conversation.ToTable || last.Conversation.Reply != "" || last.Felt != "My face felt warm." {
		t.Fatal(last)
	}
	// Embarrassed among strangers, the player is introverted for the moment
	// (version 42), so asking the whole table again isn't on offer.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "again", ActionAskTable, ActionArgs{Speech: sounds})); r.Code != "line_unavailable" {
		t.Fatal(r)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected an embarrassed player")
	}
	// A second silence makes it burn.
	events := []Event{{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Dialogue: Exchange{Statement: SpeechLine{Intent: askTableIntent}}}}}
	c.town.advanceGroupFeelings(events)
	if me := c.town.Entities[player]; events[0].Payload.Felt != FeltMoreEmbarrassed || me.Embarrassed != 2 || events[0].Payload.Felt.Line() != "Your face burns." {
		t.Fatal(events[0].Payload.Felt, me.Embarrassed)
	}
	// Each step fades after its while.
	waitUntilTick(t, c, c.clock.Tick()+int64(step))
	if me := c.town.Entities[player]; me.Embarrassed != 1 {
		t.Fatal(me.Embarrassed)
	}

	// A table with someone ready to speak says it doesn't know instead.
	outgoing := fullFeelingsTown(t, 42)
	walkToTable(t, outgoing)
	if r := outgoing.Submit(player, spatialProposal(outgoing, "ask", ActionAskTable, ActionArgs{Speech: sounds})); strings.Contains(r.Message, "Nobody") || strings.Contains(r.Message, "face") {
		t.Fatal(r)
	}
}

// The two feelings cancel step for step, and both move readiness.
func TestEmbarrassedAndPleasedCancelAndMoveReadiness(t *testing.T) {
	t.Parallel()
	const clerk = "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	e := b.Entities[clerk]
	if got := feel(&e.Embarrassed, &e.EmbarrassedFade, &e.Pleased, &e.PleasedFade, 30, FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed); got != FeltEmbarrassed {
		t.Fatal(got)
	}
	b.Entities[clerk] = e
	if b.readiness(clerk) != e.Outgoing-1 {
		t.Fatal(b.readiness(clerk))
	}
	if got := feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, 60, FeltPleased, FeltMorePleased, FeltEased); got != FeltEased || e.Embarrassed != 0 || e.Pleased != 0 || e.EmbarrassedFade != 0 {
		t.Fatal(got, e)
	}
	for range 4 {
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, 60, FeltPleased, FeltMorePleased, FeltEased)
	}
	b.Entities[clerk] = e
	if e.Pleased != maxFeeling || b.readiness(clerk) != min(e.Outgoing+3, maxOutgoing) {
		t.Fatal(e.Pleased, b.readiness(clerk))
	}
	// Saves are checked: no feeling over 3, no fade longer than a step, and
	// never both at once.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Pleased = 4 },
		func(e *SpatialEntity) { e.PleasedFade = b.mostPleasedStep() + 1 }, // Steps vary by person; none is longer.
		func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 1, 30 },
		func(e *SpatialEntity) { e.PleasedFade = 0 },
	} {
		bad := *b
		bad.Entities = map[string]SpatialEntity{}
		for id, x := range b.Entities {
			bad.Entities[id] = x
		}
		x := bad.Entities[clerk]
		damage(&x)
		bad.Entities[clerk] = x
		if restores(t, &bad, c) {
			t.Fatal("restored impossible feelings", x.Embarrassed, x.EmbarrassedFade, x.Pleased, x.PleasedFade)
		}
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a pleased clerk")
	}
}
