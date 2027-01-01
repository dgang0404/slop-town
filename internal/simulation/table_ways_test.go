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
	quiet := b.tableWays(id, members)
	low := intents(quiet)
	if !slices.ContainsFunc(quiet, func(c DialogueChoice) bool {
		return c.Line.Topic == HelpLine.Topic && c.Line.Intent == "wait_gap" && c.Label != c.Words
	}) {
		t.Fatal("missing help in a pause", quiet)
	}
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

func TestHearBothSidesOfTheCounter(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	observer := b.playerID()
	// Find a clear stretch with space on either side of the listener.
	mid := tableSide(t, b)
	left, right := mid, mid
	left.Cell.X--
	right.Cell.X++
	if !b.isFloorCell(left.Cell) || !b.isFloorCell(right.Cell) {
		t.Fatal("no room either side")
	}
	moveTo(b, observer, mid)
	withTraits(b, observer, func(e *SpatialEntity) {
		e.Asleep = false
		e.Outgoing = maxOutgoing
		e.ListeningThrough = 11
	})
	a, z, d, f := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3), b.TownsfolkID(4)
	for id, at := range map[string]Placement{a: left, z: left, d: right, f: right} {
		moveTo(b, id, at)
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.Seated = false, false })
	}
	b.now = 10
	hear := func(speaker, target, intent string, seq uint64) {
		b.recordWitnesses(Event{Kind: "actors_conversed", Scope: c.scope, ActorID: speaker, Tick: b.now, Sequence: seq,
			Payload: EventPayload{Target: target, Dialogue: Exchange{Statement: SpeechLine{Topic: tableTopic, Intent: intent}, Words: tableQuestions[0].Words}}})
	}
	scene := Scene{Observation: mustObserve(t, b, observer), tick: b.now}
	hear(a, z, askTableIntent, 1)
	if !scene.HeardGroup(b) {
		t.Fatal("no invitation after hearing the group")
	}
	scene.tick++
	if scene.HeardGroup(b) {
		t.Fatal("invitation lasted after the next turn")
	}
	scene.tick--
	withTraits(b, z, func(e *SpatialEntity) { e.Asleep = true })
	if !scene.HeardGroup(b) {
		t.Fatal("the speaker still has a group")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Asleep = true })
	if scene.HeardGroup(b) {
		t.Fatal("a different pair kept the invitation open")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Asleep = false })
	withTraits(b, z, func(e *SpatialEntity) { e.Asleep = false })
	hear(d, f, askTableIntent, 2)
	hear(f, d, askQuietlyIntent, 3)
	b.now++
	view := mustObserve(t, b, observer)
	members := b.tableMembers(view)
	if speakers := b.groupSpeakers(observer, members); !slices.Equal(speakers, []string{d, a}) {
		t.Fatal("expected both public voices only", speakers, members)
	}
	for _, who := range []string{a, d} {
		at := slices.IndexFunc(b.tableWays(observer, members), func(q DialogueChoice) bool { return q.Line.Intent == cutInIntent && q.Line.To == who })
		if at < 0 {
			t.Fatal("cannot join", who)
		}
		if _, fail := b.askTable(view, b.cutInLines(who)[0].Line); fail != nil {
			t.Fatal(fail)
		}
	}
	if err := b.validateNotebooks(b.now); err != nil {
		t.Fatal(err)
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Asleep = true })
	if got := b.groupSpeakers(observer, b.tableMembers(mustObserve(t, b, observer))); !slices.Equal(got, []string{d}) {
		t.Fatal(got)
	}
}

func TestGroupQuestionDoesNotEcho(t *testing.T) {
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	me, speaker, other := b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep = false })
	view := mustObserve(t, b, me)
	q := tableQuestions[0]
	note := NotebookEntry{Action: ActionSpeak, Subject: speaker, Target: other, Joined: true, GroupQuestion: tableQuestions[1].Words, Tick: 1, SourceSequence: 1}
	b.appendSighting(me, note)
	note.GroupQuestion, note.Tick, note.SourceSequence = q.Words, 2, 2
	b.appendSighting(me, note)
	if reply := b.answer(other, view, q).Reply; !strings.Contains(reply, tableQuestions[1].Words) || strings.Contains(reply, q.Words) {
		t.Fatal(reply)
	}
}

func TestGroupSubjectUsesSpeakersExperience(t *testing.T) {
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	a, z := b.TownsfolkID(1), b.TownsfolkID(2)
	b.appendSighting(z, NotebookEntry{Action: ActionListen, Tick: 1, SourceSequence: 1})
	b.appendSighting(a, NotebookEntry{Action: ActionSpeak, Overheard: true, Tick: 1, SourceSequence: 2})
	if b.groupSubject(a, z, "hearsay") == "hearsay" {
		t.Fatal("overhearing a voice alone does not establish a report")
	}
	if b.groupSubject(a, z, "sounds") != "conversation" || b.groupSubject(z, a, "sounds") != "sounds" {
		t.Fatal("the sound should only prompt the person who heard it")
	}
}

func TestStreetRegularCanOpenGroup(t *testing.T) {
	c := villageAt(t, Hard, 42)
	b := c.town
	a, z, third := "town/guest", "town/clerk", b.TownsfolkID(1)
	at := tableSide(t, b)
	for _, id := range []string{a, z, third} {
		moveTo(b, id, at)
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.Seated = false, false
			e.Careful, e.Outgoing = 10, middleOutgoing
		})
	}
	for tick := int64(1); tick < minutesPerDay; tick++ {
		b.now = tick
		talk := b.regularGroup(c.scope, a, tick)
		if talk.kind == "" {
			continue
		}
		if !publicQuestion(talk.payload.Dialogue) {
			t.Fatal("private word", talk.kind)
		}
		withTraits(b, third, func(e *SpatialEntity) { e.Asleep = true })
		if b.regularGroup(c.scope, a, tick).kind != "" {
			t.Fatal("counted a sleeping neighbour")
		}
		withTraits(b, third, func(e *SpatialEntity) { e.Asleep = false })
		b.Entities[a] = talk.entity
		if b.regularGroup(c.scope, a, tick).kind != "" {
			t.Fatal("ignored the group pause")
		}
		return
	}
	t.Fatal("no group opening")
}

func TestGroupEverydayTalk(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	ids := []string{b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)}
	for _, id := range ids {
		moveTo(b, id, b.Entities[ids[0]].Placement)
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false; e.Outgoing = maxOutgoing; e.Intellect = thoughtfulLevel })
	}
	for _, id := range ids {
		v := mustObserve(t, b, id)
		ways := b.tableWays(id, b.tableMembers(v))
		for _, line := range []SpeechLine{HelpLine, MindLine} {
			if !slices.ContainsFunc(ways, func(c DialogueChoice) bool { return c.Line == line }) {
				t.Fatal(id, line, ways)
			}
			x, fail := b.askTable(v, line)
			if fail != nil || x.payload.Dialogue.Words == "" || x.payload.Target == id {
				t.Fatal(id, line, fail, x.message)
			}
		}
	}
}
