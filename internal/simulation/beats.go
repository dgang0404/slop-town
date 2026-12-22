// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Story beats (docs/plans/narration-engine.md, step 1). The moments a story
// could be about, found in what one character knew: their own events, their
// notebook and their kept memories. Nothing else. Each beat keeps the events
// it stands for, so it can always be traced:
//   - firsts: meeting someone, going somewhere for the first time, being let
//     into someone's home;
//   - turning points: a feeling strong enough to keep (memories.go), a rumor
//     heard, a lie found out, a liar's face slipping, a death in town, a
//     life goal coming true, an accusation made or suffered;
//   - hopes: the mornings the player felt their life goal's pull, which come
//     from the day rather than an event.
//
// Beats read what's already recorded, so they need no new content version
// and older towns have them too, as far as their rules recorded things.
// Weighing which beats mattered is step 2; wording them, later steps.
const (
	BeatCrossed    = "crossed"
	BeatTownPast   = "town-past"
	BeatOwnDeed    = "own-deed"
	BeatMet        = "met"         // Introduced to someone, or they to us.
	BeatPlace      = "place"       // Went somewhere for the first time.
	BeatLetIn      = "let-in"      // Let into someone's home.
	BeatFelt       = "felt"        // A feeling strong enough to keep.
	BeatRumor      = "rumor"       // Told something about someone, by someone who says another saw it.
	BeatLieFound   = "lie-found"   // A rumor checked with its witness turned out made up.
	BeatSlip       = "slip"        // Saw a liar's face slip (slips.go).
	BeatDeath      = "death"       // Heard of a death in town.
	BeatFoundDead  = "found-dead"  // Found someone dead, themselves (readable.go).
	BeatConfront   = "confronted"  // Told someone their story didn't hold up (confront.go).
	BeatConfessed  = "confession"  // Someone confessed to them.
	BeatCalledOut  = "called-out"  // Was told their own story didn't hold up.
	BeatGoal       = "goal"        // Their life goal came true.
	BeatAccused    = "accused"     // Accused someone, wrongly.
	BeatSolved     = "solved"      // Named the culprit, place and weapon: the truth.
	BeatEscaped    = "escaped"     // The last wrong guess let the culprit get away.
	BeatAccusedBy  = "accused-by"  // Was accused.
	BeatHope       = "hope"        // Felt their life goal's pull that morning.
	BeatHelped     = "helped"      // Brought someone what they'd asked for (foundation.go).
	BeatHelpedBy   = "helped-by"   // Was brought what they'd asked for.
	BeatSawFall    = "saw-fall"    // Saw the victim struck down (fear.go).
	BeatWeapon     = "weapon"      // Found the weapon, with the mark of the deed on it (fear.go).
	BeatConfided   = "confided"    // The culprit told them they did it (confide.go).
	BeatOverheard  = "overheard"   // Overheard the culprit say they did it.
	BeatCaught     = "caught"      // Caught words of a confession, not knowing who spoke.
	BeatCondoled   = "condoled"    // Offered someone sympathy (grief.go).
	BeatCondoledBy = "condoled-by" // Was offered sympathy.
	BeatTaken      = "taken"       // Was taken to the cell by an officer (arrest.go).
	BeatSawTaken   = "saw-taken"   // Saw an officer take someone away (arrest.go).
	BeatSawCarried = "saw-carried" // Saw the dead carried home (laying_out.go).
	BeatSawBuried  = "saw-buried"  // Was there when the dead were laid to rest (funeral.go).
	BeatOffice     = "office"      // Took a seat on the council from someone (council_seat.go): a rise to office.
	BeatUnseated   = "unseated"    // Lost their council seat to someone.
	BeatStood      = "stood"       // Stood for a council seat that someone else took.
)

// Beat is one moment a character's story could be about.
type Beat struct {
	Tick     int64
	Kind     string
	With     string   // Who it was with or about, if anyone.
	Place    string   // Where, for a first visit: a floor, or the workplace.
	Feeling  string   // For a felt beat: the feeling (react.go).
	Strength int      // For a felt beat: how strong, from 2 to 10.
	Events   []uint64 // The events it stands for. A hope stands for a morning instead.
}

// Beats finds the moments of one character's story, in order, from the
// events they knew of.
func (b *Town) Beats(actor string, visit func(func(Event) error) error) ([]Beat, error) {
	var beats []Beat
	met, places, felt := map[string]bool{}, map[string]bool{}, map[uint64]bool{}
	knewDead := map[string]bool{} // Whose death they already knew of.
	foundWeapon := false
	var lastTick int64 = -1
	err := visit(func(e Event) error {
		lastTick = max(lastTick, e.Tick)
		p := e.Payload
		add := func(kind, with string) {
			beats = append(beats, Beat{Tick: e.Tick, Kind: kind, With: with, Events: []uint64{e.Sequence}})
		}
		if kind := exchangeBeat(e); kind != "" {
			switch actor {
			case e.ActorID:
				add(kind, p.Target)
			case p.Target:
				add(kind, e.ActorID)
			}
		}
		switch e.Kind {
		case "actor_introduced":
			other := ""
			switch actor {
			case e.ActorID:
				other = p.Target
			case p.Target:
				other = e.ActorID
			}
			if other != "" && !met[other] {
				met[other] = true
				add(BeatMet, other)
			}
		case "target_examined":
			// Finding the weapon, the deed's mark on it (fear.go).
			if m := b.Mystery; e.ActorID == actor && m != nil && m.Done && p.Target == m.Weapon && e.Tick >= m.CrimeTick && !foundWeapon {
				foundWeapon = true
				add(BeatWeapon, p.Target)
			}
			// Finding the body yourself, before word spreads (readable.go).
			if m := b.Mystery; e.ActorID == actor && m != nil && m.Done && p.Target == m.Victim && e.Tick >= m.CrimeTick && !knewDead[p.Target] {
				knewDead[p.Target] = true
				add(BeatFoundDead, p.Target)
			}
		case "actors_conversed":
			if p.Dialogue.Statement.Intent == condoleIntent && b.hasGrief() {
				switch actor {
				case e.ActorID:
					add(BeatCondoled, p.Target)
				case p.Target:
					add(BeatCondoledBy, e.ActorID)
				default:
					if b.heardSympathy(actor, e.Sequence) {
						add(BeatSympathyHeard, e.ActorID) // heard_sympathy.go
					}
				}
			}
			if p.Dialogue.Statement.Intent == confideIntent && actor != e.ActorID {
				i := slices.IndexFunc(b.Notebooks[actor], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence && n.Confessed != "" })
				switch {
				case actor == p.Target:
					add(BeatConfided, e.ActorID)
				case i >= 0 && b.Notebooks[actor][i].Fragment:
					add(BeatCaught, "")
				case i >= 0:
					add(BeatOverheard, e.ActorID)
				}
			}
		case "crime_committed":
			if actor == e.ActorID {
				add(BeatOwnDeed, p.Target)
			}
			// Seeing the victim fall (fear.go). Not yet knowing they're dead.
			if slices.ContainsFunc(b.Notebooks[actor], func(n NotebookEntry) bool {
				return n.Action == SightFall && n.SourceSequence == e.Sequence
			}) {
				add(BeatSawFall, p.Target)
			}
		case "actor_arrested":
			// Taken to the cell, or seeing someone taken (arrest.go).
			switch {
			case false:
			case actor == p.Target:
				add(BeatTaken, e.ActorID)
			case slices.ContainsFunc(b.Notebooks[actor], func(n NotebookEntry) bool {
				return n.Action == SightArrest && n.SourceSequence == e.Sequence
			}):
				add(BeatSawTaken, p.Target)
			}
		case BodyComeAcross: // Coming across them (body_found.go).
			if e.ActorID == actor && !knewDead[p.Target] {
				knewDead[p.Target] = true
				add(BeatFoundDead, p.Target)
			}
		case BodyBuried:
			if slices.ContainsFunc(b.Notebooks[actor], func(n NotebookEntry) bool {
				return n.Action == SightBurial && n.SourceSequence == e.Sequence
			}) {
				add(BeatSawBuried, p.Target)
			}
		case BodyCarried:
			if slices.ContainsFunc(b.Notebooks[actor], func(n NotebookEntry) bool {
				return n.Action == SightCarried && n.SourceSequence == e.Sequence
			}) {
				add(BeatSawCarried, p.Target)
			}
		case "body_found":
			if b.Entities[actor].Kind == Actor && e.ActorID != actor && !knewDead[e.ActorID] {
				knewDead[e.ActorID] = true
				add(BeatDeath, e.ActorID) // Word spreads to everyone (react.go).
			}
		case "item_given":
			if p.Reward != "" || p.Errand != "" {
				switch actor {
				case e.ActorID:
					add(BeatHelped, p.HolderID)
				case p.HolderID:
					add(BeatHelpedBy, e.ActorID)
				}
			}
		case goalReached:
			if e.ActorID == actor {
				add(BeatGoal, "")
			}
		case "council_met":
			seatBeats(actor, p.Seat, add) // council_seat.go
		case "mystery_accused":
			switch actor {
			case e.ActorID:
				switch {
				case p.Verdict == verdictSolved:
					add(BeatSolved, p.Target) // The truth named.
				case p.Verdict == verdictEscaped && b.Mystery != nil:
					add(BeatAccused, p.Target)
					add(BeatEscaped, b.Mystery.Culprit) // And the culprit, now named, got away.
				default:
					add(BeatAccused, p.Target)
				}
			case p.Target:
				add(BeatAccusedBy, e.ActorID)
			}
		}
		if e.ActorID != actor {
			return nil
		}
		// Their own moves: the first time somewhere, and being let in.
		if place := b.beatPlace(e); place != "" && !places[place] {
			places[place] = true
			beats = append(beats, Beat{Tick: e.Tick, Kind: BeatPlace, Place: place, Events: []uint64{e.Sequence}})
			if e.Kind == "door_knocked" {
				beats = append(beats, Beat{Tick: e.Tick, Kind: BeatLetIn, With: b.hostOf(place, actor), Place: place, Events: []uint64{e.Sequence}})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// From their notebook: strong feelings, rumors, lies found out and slips.
	notes := b.Notebooks[actor]
	for _, n := range notes {
		switch {
		case n.Strength >= keptFrom:
			felt[n.SourceSequence] = true
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatFelt, With: n.Subject, Feeling: n.Feeling, Strength: n.Strength, Events: []uint64{n.SourceSequence}})
		}
		switch {
		case n.Confronted != 0 && n.Response == confessed:
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatConfessed, With: n.Subject, Events: []uint64{n.SourceSequence}})
		case n.Confronted != 0:
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatConfront, With: n.Subject, Events: []uint64{n.SourceSequence}})
		case n.ConfrontedBy:
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatCalledOut, With: n.Subject, Events: []uint64{n.SourceSequence}})
		case n.Witness != "" && n.Checked == 0 && n.Alibi: // mystery_replay.go
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatAlibi, With: n.Subject, Events: []uint64{n.SourceSequence}})
		case n.Witness != "" && n.Checked == 0:
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatRumor, With: n.Subject, Events: []uint64{n.SourceSequence}})
		case n.Checked != 0 && n.Denied:
			teller := ""
			if i := slices.IndexFunc(notes, func(x NotebookEntry) bool { return x.SourceSequence == n.Checked }); i >= 0 {
				teller = notes[i].Subject
			}
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatLieFound, With: teller, Events: []uint64{n.Checked, n.SourceSequence}})
		case n.Action == SightExpression && n.Expression == glancedAway:
			beats = append(beats, Beat{Tick: n.Tick, Kind: BeatSlip, With: n.Subject, Events: []uint64{n.SourceSequence}})
		}
	}
	// Kept memories of things with no notebook entry, such as hearing of a
	// death. Memories from before the story belong to the town's past.
	for _, k := range b.Entities[actor].Kept {
		if k.Sequence != 0 && k.Tick >= 0 && !felt[k.Sequence] {
			beats = append(beats, Beat{Tick: k.Tick, Kind: BeatFelt, With: k.About, Feeling: k.Feeling, Strength: k.Strength, Events: []uint64{k.Sequence}})
		}
	}
	// The mornings they felt their hope's pull, up to the last event.
	for morning := int64(0); lastTick >= 0 && morning <= lastTick; morning += minutesPerDay {
		if b.DayPull(actor, morning) != "" {
			beats = append(beats, Beat{Tick: morning, Kind: BeatHope})
		}
	}
	slices.SortStableFunc(beats, func(x, y Beat) int {
		switch {
		case x.Tick < y.Tick:
			return -1
		case x.Tick > y.Tick:
			return 1
		}
		return 0
	})
	return beats, nil
}

// beatPlace is where one of a character's own events took them, if it's
// somewhere to go into: the workplace, a business or a home. The street isn't.
func (b *Town) beatPlace(e Event) string {
	d := e.Payload.Destination
	switch e.Kind {
	case "actor_went_in":
		return e.Payload.Target
	case "door_knocked":
		if d.FloorID != "" && b.homeOn(d.FloorID) != nil {
			return d.FloorID
		}
	case "actor_moved": // Walking in, entering included.
		if d.FloorID != "" && b.inPlace(d, b.InteriorID) {
			return b.InteriorID
		}
	}
	return ""
}

// hostOf is who lives in the home on this floor, for a let-in beat: its first
// resident other than the visitor.
func (b *Town) hostOf(floor, visitor string) string {
	if h := b.homeOn(floor); h != nil {
		for _, id := range h.household() {
			if id != visitor && !(b.Entities[id].Dead && b.hasManners()) { // Not the dead (manners.go).
				return id
			}
		}
	}
	return ""
}

// StoryBeats finds a character's beats from this coordinator's history.
func (c *Coordinator) StoryBeats(actor string) ([]Beat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Beats(actor, func(record func(Event) error) error {
		for _, e := range c.kept() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	})
}

// BeatLine describes a beat plainly, with when it happened and the events it
// stands for, for developer tools: “Day 2 of spring, 19:05  slip: Tansy
// Mossgrove [events 412]”. A felt beat shows its hidden strength.
func (b *Town) BeatLine(beat Beat) string {
	d := b.dateAt(beat.Tick)
	minute := b.ClockMinute(beat.Tick)
	line := fmt.Sprintf("Day %d of %s, %d:%02d  %s", d.Day, d.Season, minute/60, minute%60, beat.Kind)
	if beat.With != "" {
		line += ": " + b.called(beat.With)
	}
	if beat.Place != "" {
		line += " at " + b.beatPlaceName(beat.Place)
	}
	if beat.Kind == BeatFelt {
		line += fmt.Sprintf(", %s %d", beat.Feeling, beat.Strength)
	}
	if len(beat.Events) > 0 {
		line += fmt.Sprintf(" [events %s]", strings.Trim(fmt.Sprint(beat.Events), "[]"))
	}
	return line
}

// beatPlaceName names a place for developer tools: as a trip names it, or a home by its address.
func (b *Town) beatPlaceName(place string) string {
	if name := b.placeName(place); name != "" {
		return name
	}
	if h := b.homeOn(place); h != nil {
		for _, id := range h.household() {
			if a := b.Address(id); a != "" {
				return a
			}
		}
	}
	return place
}

// Both participants know an invitation went unanswered or was turned
// down. A yes has its own walked_out event. Neither learns anyone else's
// private attachments. Only a memory from before play brings up the past.
func exchangeBeat(e Event) string {
	x := e.Payload.Dialogue
	if e.Kind != "actors_conversed" || x.Lost || x.TalkedOverBy != "" || x.Open || x.Reply == "" {
		return ""
	}
	switch {
	case x.Statement.Intent == walkOutIntent:
		return BeatCrossed
	case x.RecalledAt < 0:
		return BeatTownPast
	}
	return ""
}

// knew reports whether a character knew of an event: they took part in it,
// it's in their notebook or memories, or it was news to the whole town.
func (b *Town) knew(actor string, e Event) bool {
	if e.ActorID == actor || e.Payload.Target == actor || e.Kind == "body_found" {
		return true
	}
	if slices.ContainsFunc(b.Notebooks[actor], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence }) {
		return true
	}
	return slices.ContainsFunc(b.Entities[actor].Kept, func(k KeptMemory) bool { return k.Sequence == e.Sequence })
}
