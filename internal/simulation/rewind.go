// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
)

// Turning back time in the cell (version 266, docs/plans/law-and-combat.md,
// step 4, and the start of the master design's rewind, section 37).
//
//   - The deed. At the player's first blow in a fight, the town keeps a copy
//     of itself and its clock as they were the moment before.
//   - The offer. Taken to the cell for it, the player finds the station's
//     keepsake on the shelf by the bars: a different one each time, from a
//     list a pack can replace. It offers to take them back to just before
//     they struck.
//   - Turn back time. The town and clock go back to the copy, and everything
//     since is undone, as if loading an earlier save: nobody remembers, and
//     whatever the player learned since is lost. What carries over is the
//     player's own experience (their stats) and a folded note in their pocket
//     that says what they did and counts how many times time has been turned
//     back.
//   - Refuse, and they serve their time.
//
// Only the player is offered it. If they're never taken away, the copy is
// let go half an hour after the deed.
const (
	rewindVersion = 266

	ActionTurnBack ActionKind = "turn_back_time"
	ActionRefuse   ActionKind = "refuse"
)

// Deed is the town as it was just before the player's first blow.
type Deed struct {
	Sequence uint64          // The last event before it.
	Tick     int64           // When it was done.
	What     string          // In the player's own words, “I attacked Lina Rossi.”
	Town     json.RawMessage // The town's snapshot.
	Clock    json.RawMessage // The clock's.
}

// RewindNote is the note the player keeps through every turning back.
type RewindNote struct {
	Count int      // Times time has been turned back.
	Deeds []string // What was undone, oldest first.
}

// stationKeepsakes are the base game's: odd old things that turn up on the station
// shelf, a different one each time.
var stationKeepsakes = []string{"a brass hourglass", "a cracked pocket watch", "a snow globe of the town", "a music box with no key",
	"a tarnished compass", "a clock face with no hands"}

func (b *Town) rewindNoteID() string { return b.WorldID + "/rewind-note" }

// rememberDeed keeps the town as it was before the player's first blow.
func (b *Town) rememberDeed(before *Town, clock *Timeline, sequence uint64, actorID string, p Proposal, event Event) {
	if b.ContentVersion < rewindVersion || actorID != b.playerID() || p.Action != ActionAttack || b.Deed != nil || b.Entities[actorID].HeldUntil > 0 {
		return
	}
	town, err := before.Snapshot()
	if err != nil {
		return
	}
	saved, err := clock.Snapshot()
	if err != nil {
		return
	}
	b.Deed = &Deed{Sequence: sequence, Tick: event.Tick, What: b.fillPhrase("rewind-deed", "I attacked "+b.theName(event.Payload.Target)+".",
		map[string]string{"name": b.theName(event.Payload.Target)}), Town: town, Clock: saved}
}

// letDeedGo forgets the copy once nobody is coming for the player.
func (b *Town) letDeedGo(tick int64) {
	if b.Deed == nil || b.Entities[b.playerID()].HeldUntil > 0 || tick-b.Deed.Tick <= answerFor ||
		slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Offender == b.playerID() }) {
		return
	}
	b.Deed, b.Keepsake = nil, ""
}

// offerKeepsake puts the keepsake on the shelf when the player is taken away
// for their deed.
func (b *Town) offerKeepsake(offender string) {
	if b.ContentVersion < rewindVersion || offender != b.playerID() || b.Deed == nil {
		return
	}
	count := 0
	if b.Note != nil {
		count = b.Note.Count
	}
	start := int(seededSample(b.Seed, "keepsake", 0) % uint64(len(stationKeepsakes)))
	b.Keepsake = stationKeepsakes[(start+count)%len(stationKeepsakes)]
}

// offerLine is the keepsake's offer, told as the cell door shuts.
func (b *Town) offerLine() string {
	return b.fillPhrase("rewind-offer", "On the shelf by the bars sits "+b.Keepsake+", the station's keepsake. Looking at it, you know it could take you back to just before you struck, and nobody would remember. (Type turn back time, or refuse.)",
		map[string]string{"keepsake": b.Keepsake})
}

// refuse turns the offer down: the player serves their time.
func (b *Town) refuse(view Observation, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.ContentVersion < rewindVersion || b.Keepsake == "" {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-nothing-to-refuse", "There's nothing to refuse.")
	}
	return spatialEffect{kind: "keepsake_refused", payload: EventPayload{Body: b.Keepsake}, entityID: view.ObserverID, entity: actor,
		message: b.fillPhrase("rewind-refused", "You turn away from "+b.Keepsake+". It goes quiet. You'll serve your time.", map[string]string{"keepsake": b.Keepsake})}, nil
}

// refused lets the copy go.
func (b *Town) refused(event Event) {
	if event.Kind == "keepsake_refused" || event.Kind == "actor_released" && event.ActorID == b.playerID() {
		b.Deed, b.Keepsake = nil, ""
	}
}

// turnBack is the whole turn of turning back time: the town and clock as they
// were before the deed, a minute on, with the note and the player's
// experience carried over.
func (s State) turnBack(scope Scope, lastSequence uint64, actorID string, p Proposal, result Result) (Result, *Transition) {
	town := s.Town
	reject := func(code, message string) (Result, *Transition) {
		result.Status, result.Code, result.Message = "rejected", code, message
		return result, nil
	}
	if p.ByName || p.Args != (ActionArgs{}) {
		return reject("invalid_request", "Turn back time takes no arguments.")
	}
	if town.ContentVersion < rewindVersion || town.Keepsake == "" || town.Deed == nil || actorID != town.playerID() {
		return reject("action_unavailable", town.phrase("fail-nothing-to-turn-back", "There's nothing here to turn back time with."))
	}
	deed, keepsake := *town.Deed, town.Keepsake
	clock, err := RestoreTimeline(deed.Clock)
	if err != nil {
		return reject("resolution_failed", "Time won't turn back.")
	}
	back, err := RestoreTown(deed.Town, scope.WorldID, clock)
	if err != nil {
		return reject("resolution_failed", "Time won't turn back.")
	}
	next := *clock
	next.draws = maps.Clone(clock.draws)
	if err := next.Advance(1); err != nil {
		return reject("resolution_failed", "Time won't turn back.")
	}
	// What carries over: the note, and what the player has made of themselves.
	note := RewindNote{}
	if town.Note != nil {
		note = RewindNote{Count: town.Note.Count, Deeds: slices.Clone(town.Note.Deeds)}
	}
	note.Count++
	note.Deeds = append(note.Deeds, deed.What)
	back.Note, back.Deed, back.Keepsake = &note, nil, ""
	back.Entities = maps.Clone(back.Entities)
	me, now := back.Entities[actorID], town.Entities[actorID]
	keep := func(level *int, practice *int, tick *int64, l, pr int, t int64) {
		*level, *practice, *tick = l, pr, min(t, next.Tick())
	}
	keep(&me.Strength, &me.StrengthPractice, &me.StrengthTick, now.Strength, now.StrengthPractice, now.StrengthTick)
	keep(&me.Intellect, &me.IntellectPractice, &me.IntellectTick, now.Intellect, now.IntellectPractice, now.IntellectTick)
	keep(&me.Charm, &me.CharmPractice, &me.CharmTick, now.Charm, now.CharmPractice, now.CharmTick)
	keep(&me.Coordination, &me.CoordinationPractice, &me.CoordinationTick, now.Coordination, now.CoordinationPractice, now.CoordinationTick)
	keep(&me.Perception, &me.PerceptionPractice, &me.PerceptionTick, now.Perception, now.PerceptionPractice, now.PerceptionTick)
	keep(&me.Fighting, &me.FightingPractice, &me.FightingTick, now.Fighting, now.FightingPractice, now.FightingTick) // master.go
	back.Entities[actorID] = me
	back.Entities[back.rewindNoteID()] = SpatialEntity{Name: "folded note", Kind: Item, Portable: true, ReadingLevel: 1,
		Placement: Placement{HolderID: actorID}}
	advanced := Event{Scope: scope, ID: eventID(scope, lastSequence+1), Sequence: lastSequence + 1,
		Tick: next.Tick(), Version: contractVersion, RequestID: p.RequestID, ActorID: actorID,
		Engine: "spatial", Kind: "tick_advanced", PayloadVersion: 1, Payload: EventPayload{Delta: 1}}
	events := []Event{advanced, advanced.child(advanced.Sequence+1, actorID, "spatial", "time_turned_back",
		EventPayload{Body: keepsake, Value: uint64(note.Count), Delta: int64(deed.Sequence)})} // Delta: the last event kept.
	scene, err := (State{Clock: &next, Town: back}).Scene(scope, actorID)
	if err != nil {
		return reject("resolution_failed", "Time won't turn back.")
	}
	if err := back.Validate(); err != nil {
		return reject("resolution_failed", "Time won't turn back.")
	}
	result.Status = "accepted"
	result.Observation = scene.Observation
	result.Message = back.fillPhrase("rewind-turned", "You take "+keepsake+" from the shelf. It grows warm in your hand, the cell, the street and the morning run backwards around you, and you're standing where you were just before you struck. Nobody remembers. In your pocket is a folded note.",
		map[string]string{"keepsake": keepsake})
	return result, &Transition{State: State{Clock: &next, Town: back}, Scene: scene, Events: events}
}

// KeptHistory wraps a visit to a timeline's events so that it passes over
// those undone by turning back time. The history itself keeps them, so a
// timeline can still be replayed from any point; nothing that tells the
// story sees them.
func KeptHistory(visit func(func(Event) error) error) func(func(Event) error) error {
	return func(record func(Event) error) error {
		var all []Event
		if err := visit(func(e Event) error { all = append(all, e); return nil }); err != nil {
			return err
		}
		for _, e := range keptEvents(all) {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	}
}

// keptEvents drops events undone by turning back time: those after the last
// one kept and before the turn that turned it back.
func keptEvents(all []Event) []Event {
	type span struct{ from, to uint64 }
	var undone []span
	for _, e := range all {
		if e.Kind == "time_turned_back" {
			undone = append(undone, span{uint64(e.Payload.Delta), e.Sequence - 1})
		}
	}
	if len(undone) == 0 {
		return all
	}
	kept := make([]Event, 0, len(all))
	for _, e := range all {
		if !slices.ContainsFunc(undone, func(s span) bool { return e.Sequence > s.from && e.Sequence < s.to }) {
			kept = append(kept, e)
		}
	}
	return kept
}

// kept is the coordinator's history as the story tells it.
func (c *Coordinator) kept() []Event { return keptEvents(c.events) }

// noteText is what the folded note says.
func (b *Town) noteText() string {
	if b.Note == nil {
		return ""
	}
	times := "once"
	switch b.Note.Count {
	case 1:
	case 2:
		times = "twice"
	default:
		times = numberWord(b.Note.Count) + " times"
	}
	text := "Time turned back " + times + "."
	for _, d := range b.Note.Deeds {
		text += " " + d
	}
	return b.fillPhrase("rewind-note", "The note reads: “"+text+"”", map[string]string{"text": text})
}

func (b *Town) validRewind() error {
	if b.ContentVersion < rewindVersion && (b.Deed != nil || b.Note != nil || b.Keepsake != "") {
		return fmt.Errorf("a rewind before version %d", rewindVersion)
	}
	if b.Keepsake != "" && b.Deed == nil {
		return fmt.Errorf("a keepsake with no deed")
	}
	if b.Note != nil && (b.Note.Count < 1 || len(b.Note.Deeds) != b.Note.Count) {
		return fmt.Errorf("invalid rewind note")
	}
	if d := b.Deed; d != nil && (len(d.Town) == 0 || len(d.Clock) == 0 || d.Tick < 0 || d.What == "") {
		return fmt.Errorf("invalid deed")
	}
	if note, ok := b.Entities[b.rewindNoteID()]; ok && (note.Kind != Item || b.Note == nil) {
		return fmt.Errorf("invalid rewind note item")
	}
	return nil
}

var (
	turnedBack = regexp.MustCompile(`^You take (.+) from the shelf\. It grows warm in your hand`)
	turnedAway = regexp.MustCompile(`^You turn away from (.+)\. It goes quiet\.`)
)

// journalRewindLine puts turning back time, or refusing to, in the player's words.
func journalRewindLine(b *Town, sentence string) (string, bool) {
	if m := turnedBack.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-rewind-turned", "I took "+m[1]+" from the shelf, and time ran back to just before I struck.", map[string]string{"keepsake": m[1]}), true
	}
	if m := turnedAway.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-rewind-refused", "I turned away from "+m[1]+", and chose to serve my time.", map[string]string{"keepsake": m[1]}), true
	}
	return "", false
}
