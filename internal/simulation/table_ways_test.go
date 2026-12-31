// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func intents(choices []DialogueChoice) map[string]int {
	got := map[string]int{}
	for _, c := range choices {
		got[c.Line.Intent]++
	}
	return got
}

func mustObserve(t *testing.T, b *Town, id string) Observation {
	t.Helper()
	view, err := b.Observe(Scope{"town", "main"}, id)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// quietTable waits until nobody at the table spoke on the last turn, so no
// cut-in is on offer (cut_in.go).
func quietTable(t *testing.T, c *Coordinator) {
	t.Helper()
	for range 30 {
		choices, err := c.TableChoices("town/player")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(choices, func(x DialogueChoice) bool { return x.Line.Intent == cutInIntent }) {
			return
		}
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	t.Fatal("the table never fell quiet")
}

func TestGroupFiveOptions(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id := b.playerID()
	members := []string{b.TownsfolkID(1), b.TownsfolkID(2)}
	e := b.Entities[id]
	e.Outgoing = 1
	e.KnownBefore = members[:1]
	e.Affection = nil
	e.Trust = nil
	b.Entities[id] = e
	low := intents(b.tableWays(id, members))
	if low["listen_circle"] == 0 || low["wait_gap"] == 0 || low[askQuietlyIntent] == 0 || low[drawInIntent] != 0 {
		t.Fatal(low)
	}
	e.Outgoing = maxOutgoing
	b.Entities[id] = e
	high := intents(b.tableWays(id, members))
	if high["listen_circle"] != 0 || high["wait_gap"] != 0 || high[drawInIntent] == 0 {
		t.Fatal(high)
	}
}

func TestGroupFiveListenAndGapUseActualCircle(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id := b.playerID()
	b.now = 9
	spot, ok := b.tableSpot()
	if !ok {
		t.Fatal("no street table")
	}
	moveTo(b, id, tableSide(t, b))
	withTraits(b, id, func(e *SpatialEntity) {
		e.Outgoing = 1
		e.Pleased = 0
		e.Affection = nil
		e.Trust = nil
		e.Asleep = false
	})
	a, z := b.TownsfolkID(1), b.TownsfolkID(2)
	for _, who := range []string{a, z} {
		moveTo(b, who, spot)
		withTraits(b, who, func(e *SpatialEntity) { e.Asleep = false; e.Seated = true })
	}
	view, err := b.Observe(c.scope, id)
	if err != nil {
		t.Fatal(err)
	}
	choices, err := b.TableChoices(c.scope, id)
	if err != nil {
		t.Fatal(err)
	}
	option := func(intent string) spatialEffect {
		for _, c := range choices {
			if c.Line.Intent != intent {
				continue
			}
			effect, fail := b.askTable(view, c.Line)
			if fail != nil {
				t.Fatal(fail)
			}
			return effect
		}
		t.Fatal(intent, intents(choices))
		return spatialEffect{}
	}
	first := option("wait_gap")
	if x := first.payload.Dialogue; x.Words == "" || x.Lost || x.TalkedOverBy != "" {
		t.Fatal("lost the gap", x)
	}
	effect := option("listen_circle")
	if effect.kind != "actor_listened" || strings.Contains(effect.message, "at the table") {
		t.Fatal(effect.kind)
	}
	b.Entities[id] = effect.entity
	event := Event{Scope: c.scope, ActorID: a, Tick: b.now, Sequence: 10, Payload: EventPayload{Target: z, Dialogue: Exchange{Statement: SpeechLine{Intent: "aside"}, Reply: "Yes."}}}
	b.recordAside(event)
	notes := b.Notebooks[id]
	if len(notes) == 0 || notes[len(notes)-1].Missed {
		t.Fatal("lost a nearby exchange")
	}
	event.Tick = effect.entity.ListeningThrough + 1
	event.Sequence++
	b.recordAside(event)
	notes = b.Notebooks[id]
	if !notes[len(notes)-1].Missed {
		t.Fatal("attention never expired")
	}
}

// The player starts in the middle of the scale, where the table offers its
// ordinary questions. Older towns keep a player without a level.
// In a full town the player's outgoing level starts where the seed put it
// (role nudges included), and a save that moved it is refused.
func TestThePlayerStartsWhereTheSeedPutThem(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullFeelingsTown(t, 42)
	b := c.town
	upAndAbout(t, b)
	me := b.Entities[player]
	if me.OutgoingStart == 0 || me.Outgoing != me.OutgoingStart+me.Grown {
		t.Fatal(me.Outgoing, me.OutgoingStart, me.Grown)
	}
	walkToTable(t, c)
	choices, err := c.TableChoices(player)
	if err != nil || intents(choices)["ask"] != len(tableQuestions) {
		t.Fatal(choices, err)
	}
	b = c.town // Each turn commits a new state.
	// Among two strangers at the table, the player is a step less ready than their level.
	me = b.Entities[player]
	if got := b.readinessIn(player, append(b.tableMembers(mustObserve(t, b, player)), player)); got != min(max(me.Outgoing-1, 1), maxOutgoing) {
		t.Fatal(got, me.Outgoing)
	}
	me.Outgoing = me.Outgoing%maxOutgoing + 1
	b.Entities[player] = me
	if restores(t, b, c) {
		t.Fatal("restored a player whose starting level moved")
	}
}

func TestStandingGroupAtHome(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	me, a, z := b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)
	at := b.Entities[me].Placement
	for _, who := range []string{me, a, z} {
		moveTo(b, who, at)
		withTraits(b, who, func(e *SpatialEntity) { e.Asleep = false; e.Seated = false })
	}
	for _, who := range []string{me, a, z} {
		if choices, err := b.TableChoices(c.scope, who); err != nil || len(choices) == 0 {
			t.Fatal(who, err, choices)
		}
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Asleep = true })
	if got := b.tableMembers(mustObserve(t, b, me)); len(got) != 1 || got[0] != a {
		t.Fatal(got)
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Asleep = false; e.Placement.Cell.X++; e.Placement.Cell.Y++ })
	if !b.besideSpeaker(me, z) {
		t.Fatal("missed diagonal neighbour")
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Placement.Cell.X++ })
	if b.besideSpeaker(me, z) {
		t.Fatal("reached two squares away")
	}
}
