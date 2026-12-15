// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// feelingsTown is a second-table town where the player starts as a stranger
// to everyone, as on hard, so the seeded days these tests follow stay the same.
func feelingsTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := townCatalog(TownSetup{PreviousPracticeStaff: true, Difficulty: Hard, Practice: true, SecondTable: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func walkTo(t *testing.T, c *Coordinator, dirs ...Direction) {
	t.Helper()
	for i, d := range dirs {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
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
	_, err = RestoreTown(data, "town", c.clock)
	return err == nil
}

// Being thanked for what you said pleases you. The feeling announces itself,
// fades a step at a time, grows when it happens again, and goes in the journal.
func TestBeingThankedPleases(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	// The README walkthrough on the 24-turn day: tell the clerk the porter sat down.
	c := secondTableTown(t, true)
	if c.town.ContentVersion != latestTableVersion {
		t.Fatal(c.town.ContentVersion)
	}
	tellClerk(t, c)
	me := c.town.Entities[player]
	if me.Pleased != 1 || me.PleasedFade != 1 {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	last := pages[len(pages)-1]
	if last.Conversation.Reply != c.town.reportThanks() || last.Felt != "I felt a small glow of pleasure." {
		t.Fatal(last)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected a pleased player")
	}
	// The next turn says nothing more, and on this day the step lasts one turn.
	if r := c.Submit(player, spatialProposal(c, "after", ActionWait, ActionArgs{})); strings.Contains(r.Message, "pleasure") {
		t.Fatal(r.Message)
	}
	if me := c.town.Entities[player]; me.Pleased != 0 {
		t.Fatal(me.Pleased)
	}

	// On town time each step lasts an hour, and being thanked again adds one.
	town := feelingsTown(t, 42)
	b := town.town
	thanked := func() FeltChange {
		events := []Event{{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Dialogue: Exchange{Reply: b.reportThanks()}}}}
		b.advanceGroupFeelings(events)
		return events[0].Payload.Felt
	}
	if got := thanked(); got != FeltPleased || got.Line() != "You feel a small glow of pleasure." {
		t.Fatal(got)
	}
	if got := thanked(); got != FeltMorePleased || b.Entities[player].Pleased != 2 || b.Entities[player].PleasedFade != 60 {
		t.Fatal(got, b.Entities[player])
	}
	for range 59 {
		b.advanceGroupFeelings(nil)
	}
	if me := b.Entities[player]; me.Pleased != 2 || me.PleasedFade != 1 {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	b.advanceGroupFeelings(nil)
	if me := b.Entities[player]; me.Pleased != 1 || me.PleasedFade != 60 {
		t.Fatal(me.Pleased, me.PleasedFade)
	}
	for range 60 {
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
	c := feelingsTown(t, 18)
	if g, k := c.town.Entities[guest].Outgoing, c.town.Entities[clerk].Outgoing; g > introvertedLevel || k > introvertedLevel {
		t.Fatal(g, k)
	}
	walkTo(t, c, South, South)
	sounds := tableQuestions[3].Line
	r := c.Submit(player, spatialProposal(c, "ask", ActionAskTable, ActionArgs{Speech: sounds}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "Nobody at the table answers.") || !strings.HasSuffix(r.Message, "Your face feels warm.") {
		t.Fatal(r)
	}
	me := c.town.Entities[player]
	if me.Embarrassed != 1 || me.EmbarrassedFade != 30 {
		t.Fatal(me.Embarrassed, me.EmbarrassedFade)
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
	// Each step fades after half an hour.
	waitUntilTick(t, c, c.clock.Tick()+30)
	if me := c.town.Entities[player]; me.Embarrassed != 1 {
		t.Fatal(me.Embarrassed)
	}

	// A table with someone ready to speak says it doesn't know instead.
	outgoing := feelingsTown(t, 42)
	walkTo(t, outgoing, South, South)
	if r := outgoing.Submit(player, spatialProposal(outgoing, "ask", ActionAskTable, ActionArgs{Speech: sounds})); strings.Contains(r.Message, "Nobody") || strings.Contains(r.Message, "face") {
		t.Fatal(r)
	}
}

// The two feelings cancel step for step, and both move readiness.
func TestEmbarrassedAndPleasedCancelAndMoveReadiness(t *testing.T) {
	t.Parallel()
	const clerk = "town/clerk"
	c := feelingsTown(t, 42)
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
	// Saves are checked: no feeling over 3, no fade longer than a step, never
	// both at once, and none in an older town.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Pleased = 4 },
		func(e *SpatialEntity) { e.PleasedFade = 61 },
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
	older := *b
	older.ContentVersion = readinessVersion
	if restores(t, &older, c) {
		t.Fatal("an older town kept feelings")
	}
}

// A version 39 town has no feelings from being thanked.
func TestOlderTownsFeelNothingFromThanks(t *testing.T) {
	t.Parallel()
	c := feelingsTown(t, 42)
	b := c.town
	b.ContentVersion = readinessVersion
	events := []Event{{Kind: "actors_conversed", ActorID: "town/player", Payload: EventPayload{Dialogue: Exchange{Reply: b.reportThanks()}}}}
	b.advanceGroupFeelings(events)
	if events[0].Payload.Felt != "" || b.Entities["town/player"].Pleased != 0 {
		t.Fatal(events[0].Payload.Felt)
	}
}
