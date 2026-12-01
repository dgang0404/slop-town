// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Experience moves the level a step at a time, each step further from the
// middle costing more, and stops at either end of the scale.
func TestGrowthMovesAlongTheScale(t *testing.T) {
	const player = "bakery/player"
	c := feelingsTown(t, 42)
	b := c.bakery
	if b.ContentVersion != latestTableVersion || stepCost(5, 1) != 12 || stepCost(6, 1) != 18 || stepCost(5, -1) != 12 || stepCost(4, -1) != 18 {
		t.Fatal(b.ContentVersion, stepCost(5, 1), stepCost(6, 1))
	}
	level := func() (int, int, int) { e := b.Entities[player]; return e.Confidence, e.Leaning, e.Grown }
	b.lean(player, 11)
	if c, l, g := level(); c != 5 || l != 11 || g != 0 {
		t.Fatal(c, l, g)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected experience short of a step")
	}
	b.lean(player, 3)
	if c, l, g := level(); c != 6 || l != 2 || g != 1 {
		t.Fatal(c, l, g)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a grown player")
	}
	// Experience the other way first cancels what was gained, then moves back.
	// Back toward the middle is the cheaper step: 6 to 5 costs 6.
	b.lean(player, -2-12)
	if c, l, g := level(); c != 5 || l != -6 || g != 0 {
		t.Fatal(c, l, g)
	}
	b.lean(player, -12)
	if c, _, g := level(); c != 4 || g != -1 {
		t.Fatal(c, g)
	}
	// At the ends of the scale, experience toward them stops adding up.
	b.lean(player, -1000)
	if c, l, _ := level(); c != 1 || l != 0 {
		t.Fatal(c, l)
	}
	b.lean(player, 2000)
	if c, l, _ := level(); c != maxConfidence || l != 0 {
		t.Fatal(c, l)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a fully outgoing player")
	}
	// Saves check the level against the start and the experience against the step.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Grown-- },
		func(e *SpatialEntity) { e.Leaning = 1 },
		func(e *SpatialEntity) { e.Confidence, e.Grown, e.Leaning = 5, 0, 12 },
		func(e *SpatialEntity) { e.Confidence, e.Grown, e.Leaning = 5, 0, -12 },
	} {
		bad := *b
		bad.Entities = map[string]SpatialEntity{}
		for id, x := range b.Entities {
			bad.Entities[id] = x
		}
		x := bad.Entities[player]
		damage(&x)
		bad.Entities[player] = x
		if restores(t, &bad, c) {
			t.Fatal("restored impossible growth", x.Confidence, x.Leaning, x.Grown)
		}
	}
	older := *b
	older.ContentVersion = cutInVersion
	if restores(t, &older, c) {
		t.Fatal("an older town kept growth")
	}
	// Since workerOutgoingVersion the workers have a level, and it moves like anyone's.
	b.lean("bakery/baker", 50)
	if e := b.Entities["bakery/baker"]; e.Confidence == 0 || (e.Leaning == 0 && e.Grown == 0) {
		t.Fatal(e.Leaning, e.Confidence, e.Grown)
	}
	// Before it, a worker had no level, so nothing moved.
	before := *b
	before.ContentVersion = emotionalEnduranceVersion
	before.Entities = map[string]SpatialEntity{}
	for id, x := range b.Entities {
		before.Entities[id] = x
	}
	baker := before.Entities["bakery/baker"]
	baker.Confidence, baker.Leaning, baker.Grown = 0, 0, 0
	before.Entities["bakery/baker"] = baker
	before.lean("bakery/baker", 50)
	if e := before.Entities["bakery/baker"]; e.Leaning != 0 || e.Confidence != 0 {
		t.Fatal(e.Leaning, e.Confidence)
	}
}

// At a quiet table of introverts, the readiest of them sometimes speaks up to
// say nothing comes to mind, which counts toward outgoing.
func TestBreakingASilence(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := feelingsTown(t, 1)
	b := c.bakery
	me := b.Entities[player]
	me.Placement = b.Entities[guest].Placement
	b.Entities[player] = me
	view := mustObserve(t, b, player)
	members := b.tableMembers(view)
	sounds := tableQuestions[3].Line
	breakTick := int64(0)
	silent, broken := 0, 0
	for tick := int64(2); tick <= 200; tick++ {
		b.now = tick
		effect, failure := b.askWholeTable(view, sounds, members)
		if failure != nil {
			t.Fatal(failure)
		}
		x := effect.payload.Dialogue
		switch x.Reply {
		case "":
			silent++
			if x.SpokeUp != 0 {
				t.Fatal("silence earned experience")
			}
		case "Nothing comes to mind.":
			broken++
			if x.SpokeUp != admittedUp || !strings.HasSuffix(effect.message, "replies, “Nothing comes to mind.”") {
				t.Fatal(x, effect.message)
			}
			if breakTick == 0 {
				breakTick = tick
			}
		default:
			t.Fatal(x.Reply)
		}
	}
	b.now = 0
	if silent == 0 || broken == 0 || broken > silent {
		t.Fatal(silent, broken)
	}
	// Play up to the first tick that breaks the silence and ask.
	waitUntilTick(t, c, breakTick-1)
	r := c.Submit(player, spatialProposal(c, "ask", ActionAskTable, ActionArgs{Speech: sounds}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "replies, “Nothing comes to mind.”") || strings.Contains(r.Message, "face") {
		t.Fatal(r)
	}
	if g, k := c.bakery.Entities[guest], c.bakery.Entities[clerk]; g.Leaning+k.Leaning != admittedUp {
		t.Fatal(g.Leaning, k.Leaning)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
}

// Drawn in by name, an introverted person speaks up in front of the table,
// which counts toward outgoing. A quiet word doesn't.
func TestBeingDrawnInCountsAsSpeakingUp(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c := feelingsTown(t, 1)
	walkTo(t, c, South, South)
	me := c.bakery.Entities[player]
	me.Pleased, me.PleasedFade = 3, 60
	c.bakery.Entities[player] = me
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	var draw DialogueChoice
	for _, x := range choices {
		if x.Line.Intent == drawInIntent && x.Line.Topic == "sounds" {
			draw = x
		}
	}
	if draw.Line.To != guest {
		t.Fatal(choices)
	}
	if r := c.Submit(player, spatialProposal(c, "draw", ActionAskTable, ActionArgs{Speech: draw.Line})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if g := c.bakery.Entities[guest]; g.Leaning != admittedUp {
		t.Fatal(g.Leaning)
	}
	// A quiet question to the same guest earns nothing.
	quiet := draw.Line
	quiet.Intent, quiet.Tone = askQuietlyIntent, "quiet"
	b := c.bakery
	b.now = c.clock.Tick() + 1
	effect, failure := b.askOneAtTable(mustObserve(t, b, player), quiet)
	b.now = 0
	if failure != nil || effect.payload.Dialogue.SpokeUp != 0 {
		t.Fatal(effect, failure)
	}
}

// Gardening with nobody else in view counts toward introverted.
func TestGardeningAloneCountsTowardIntroverted(t *testing.T) {
	const player = "bakery/player"
	c := feelingsTown(t, 42)
	b := c.bakery
	water := []Event{{Scope: c.scope, Kind: "plant_watered", ActorID: player, Payload: EventPayload{Target: "bakery/mint"}}}
	// At the start the workers and the table are in view.
	if b.aloneAt(c.scope, player) {
		t.Fatal("alone with people in view")
	}
	b.advanceGrowth(water)
	if b.Entities[player].Leaning != 0 {
		t.Fatal(b.Entities[player].Leaning)
	}
	// Send everyone else out of sight, far inside behind the closed door.
	inside := b.Entities["bakery/door"].Placement.Cell
	inside.X += 3
	for _, id := range []string{"bakery/baker", "bakery/porter", "bakery/guest", "bakery/clerk"} {
		e := b.Entities[id]
		e.Placement = Placement{Cell: inside}
		b.Entities[id] = e
	}
	if !b.aloneAt(c.scope, player) {
		t.Fatal("not alone with everyone out of sight")
	}
	b.advanceGrowth(water)
	if b.Entities[player].Leaning != aloneInGarden {
		t.Fatal(b.Entities[player].Leaning)
	}
	harvest := water
	harvest[0].Kind = "plant_harvested"
	for range 5 {
		b.advanceGrowth(harvest)
	}
	if e := b.Entities[player]; e.Confidence != middleConfidence-1 || e.Grown != -1 {
		t.Fatal(e.Confidence, e.Leaning, e.Grown)
	}
}
