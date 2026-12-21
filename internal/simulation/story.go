// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// What mattered (docs/plans/narration-engine.md, step 2). A character's story
// is their beats (beats.go), each weighed, with the quiet stretches between
// them folded into one moment each:
//   - Weight. Each kind of beat has a weight: a death or a hope come true
//     weighs most, a morning's pull least. A feeling kept about the same
//     event adds its strength, folded into that beat rather than told twice.
//     A beat that touches the character's life goal (goals.go) weighs three
//     more, and the first of each kind two more.
//   - Mattered. A beat that weighs 5 or more mattered: the day's recap
//     (step 3) tells it. Lighter beats stay in the story for later steps.
//   - Quiet stretches. Three hours or more of town time with no beat, while
//     the character was in the story, become one quiet moment: when it was
//     (a morning, an afternoon, an evening, a night, a day, or days) and
//     where they spent most of it. “The morning passed quietly at the
//     workplace.” is how the terminal will tell it.
//
// Weighing reads hidden things, such as how strongly something was felt, so
// it lives here; the wording belongs to the terminal.
const (
	matteredWeight = 5
	hopeWeight     = 3 // Added when a beat touches the character's hope.
	firstWeight    = 2 // Added for the first beat of its kind.
)

// Seeded: each draws its own (seeded_number.go).
var (
	quietGap = seededNumber{"quiet gap", 2 * 60, 4 * 60} // Minutes without a beat that make a quiet stretch.
)

// beatWeights is how much each kind of beat weighs before its feeling, hope and novelty.
var beatWeights = map[string]int{
	BeatDeath: 6, BeatFoundDead: 7, BeatSawFall: 7, BeatTaken: 7, BeatSawTaken: 6, BeatSawCarried: 6, BeatSawBuried: 7, BeatOffice: 7, BeatUnseated: 6, BeatStood: 3, BeatWeapon: 6, BeatConfided: 8, BeatOverheard: 8, BeatCaught: 7, BeatConfessed: 8, BeatConfront: 4, BeatCalledOut: 5, BeatGoal: 8, BeatSolved: 8, BeatEscaped: 7, BeatAccusedBy: 6, BeatAccused: 5, BeatLieFound: 5, BeatSlip: 4,
	BeatMet: 3, BeatLetIn: 3, BeatCondoled: 4, BeatCondoledBy: 4, BeatSympathyHeard: 3, BeatHelped: 4, BeatHelpedBy: 4, BeatPlace: 2, BeatRumor: 2, BeatAlibi: 2, BeatHope: 1, BeatFelt: 0,
}

// The parts of a day a quiet stretch can fill.
const (
	QuietMorning   = "morning"
	QuietAfternoon = "afternoon"
	QuietEvening   = "evening"
	QuietNight     = "night"
	QuietDay       = "day"
	QuietDays      = "days"
)

// StoryMoment is a weighed beat, or a quiet stretch.
type StoryMoment struct {
	Beat     Beat
	Weight   int
	Mattered bool
	// A quiet stretch instead of a beat: from when to when, which part of
	// the day it filled, and where the character spent most of it.
	Quiet    bool
	From, To int64
	Part     string
	Place    string
}

// Story weighs a character's beats and folds the quiet stretches between them.
func (b *Town) Story(actor string, visit func(func(Event) error) error) ([]StoryMoment, error) {
	beats, err := b.Beats(actor, visit)
	if err != nil {
		return nil, err
	}
	type stay struct {
		tick  int64
		place string
	}
	var stays []stay
	var talks []int64 // When they spoke with someone, which isn't quiet (talk_breaks.go).
	// Everyday moments rank behind weightier beats. Count each occurrence
	// against quiet time, but tell each kind (and conversation partner) once a day.
	var everyday []StoryMoment
	type occurrence struct {
		day       int64
		kind, who string
	}
	told := map[occurrence]bool{}
	note := func(t int64, kind, who string) {
		talks = append(talks, t)
		key := occurrence{townDay(t), kind, who}
		if !told[key] {
			told[key] = true
			weight := 2
			if kind == "noticed" || kind == "plant_watered" {
				weight = 1
			}
			everyday = append(everyday, StoryMoment{Beat: Beat{Tick: t, Kind: kind, With: who}, Weight: weight, Mattered: true})
		}
	}
	busy := b.bigTown()
	if busy {
		for _, n := range b.Notebooks[actor] {
			if n.Subject != actor && n.Reported == 0 && n.isObservation() && n.Action != ActionMove && b.IsSomeone(n.Subject) {
				note(n.Tick, "noticed", n.Subject)
			}
		}
	}
	first, last := int64(-1), int64(-1)
	err = visit(func(e Event) error {
		if busy && e.Kind == "actors_conversed" && b.endsQuiet(actor, e) {
			other := e.ActorID
			if other == actor {
				other = e.Payload.Target
			}
			note(e.Tick, "talked", other)
		} else if b.endsQuiet(actor, e) {
			talks = append(talks, e.Tick)
		}
		if e.ActorID != actor {
			return nil
		}
		if first < 0 {
			first = e.Tick
		}
		last = e.Tick
		if busy {
			switch e.Kind {
			case "plant_watered", "plant_harvested", "item_eaten":
				note(e.Tick, e.Kind, "")
			case "item_given":
				if e.Payload.Errand == "" && e.Payload.Reward == "" {
					note(e.Tick, e.Kind, e.Payload.HolderID)
				}
			}
		}
		if place := b.cellPlace(e.Payload.Destination); place != "" {
			stays = append(stays, stay{e.Tick, place})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Fold a kept feeling into the beat it was about.
	feelings := map[uint64]Beat{}
	for _, beat := range beats {
		if beat.Kind == BeatFelt {
			feelings[beat.Events[0]] = beat
		}
	}
	var moments []StoryMoment
	seen := map[string]bool{}
	hope, hoping := b.hoping(actor)
	for _, beat := range beats {
		weight := beatWeights[beat.Kind]
		if beat.Kind == BeatFelt {
			if slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind != BeatFelt && slices.Contains(x.Events, beat.Events[0]) }) {
				continue // Told with the beat it was about.
			}
			weight = beat.Strength
		} else if len(beat.Events) > 0 {
			for _, seq := range beat.Events {
				if f, ok := feelings[seq]; ok {
					weight += f.Strength
					beat.Feeling, beat.Strength = f.Feeling, f.Strength
					break
				}
			}
		}
		if hoping && slices.Contains(hope.Touches, beat.Kind) {
			weight += hopeWeight
		}
		if !seen[beat.Kind] {
			seen[beat.Kind] = true
			weight += firstWeight
		}
		moments = append(moments, StoryMoment{Beat: beat, Weight: weight, Mattered: weight >= matteredWeight})
	}
	// The quiet stretches: gaps between beats, while the character was in the story.
	if first < 0 {
		return moments, nil
	}
	// Where they were at a moment: where their last move took them, or, if
	// they never moved, where they are now.
	placeAtTick := func(t int64) string {
		if len(stays) == 0 {
			return b.cellPlace(b.Entities[actor].Placement.Cell)
		}
		p := ""
		for _, s := range stays {
			if s.tick > t {
				break
			}
			p = s.place
		}
		return p
	}
	// Where they spent most of a stretch.
	placeAt := func(from, to int64) string {
		cuts := []int64{from}
		for _, s := range stays {
			if s.tick > from && s.tick < to {
				cuts = append(cuts, s.tick)
			}
		}
		cuts = append(cuts, to)
		spent := map[string]int64{}
		for i := 0; i+1 < len(cuts); i++ {
			if p := placeAtTick(cuts[i]); p != "" {
				spent[p] += cuts[i+1] - cuts[i]
			}
		}
		best, most := "", int64(-1)
		for _, place := range slices.Sorted(maps.Keys(spent)) {
			if spent[place] > most {
				best, most = place, spent[place]
			}
		}
		return best
	}
	var out []StoryMoment
	at := first
	for _, m := range withTalks(append(moments, everyday...), talks, last) {
		if m.Beat.Tick-at >= b.minutes(quietGap) {
			out = append(out, b.quietMoments(at, m.Beat.Tick, at > first, placeAt)...)
		}
		at = max(at, m.Beat.Tick)
		if m.Weight > 0 || m.Beat.Kind != "" {
			out = append(out, m)
		}
	}
	return out, nil
}

// cellPlace is the place a cell is in: a home, a business, the workplace, or the street.
func (b *Town) cellPlace(c CellPosition) string {
	switch {
	case c.FloorID == "":
		return ""
	case b.homeOn(c.FloorID) != nil || b.businessOn(c.FloorID) != nil:
		return c.FloorID
	case b.inPlace(c, b.InteriorID):
		return b.InteriorID
	case b.outdoors(c):
		return b.StreetID
	}
	return c.FloorID
}

// dayPart is which part of the day a stretch filled: a morning, afternoon,
// evening or night if it stays within one, otherwise a day, or days.
func (b *Town) dayPart(from, to int64) string {
	switch {
	case to-from >= 2*minutesPerDay:
		return QuietDays
	case to-from > 9*60:
		if p := b.longStretchPart(from, to, b.partOfDay); p != "" {
			return p // Mostly one part of the day, a night at home say (long_quiet.go).
		}
		return QuietDay
	}
	part := b.partOfDay
	if p := part(from); p == part(to-1) {
		return p
	}

	return b.mostlyPart(from, to, part) // heard_sympathy.go
}

// partOfDay is the part of the day a tick falls in.
func (b *Town) partOfDay(tick int64) string {
	switch m := b.ClockMinute(tick); {
	case m >= 5*60 && m < 12*60:
		return QuietMorning
	case m >= 12*60 && m < 17*60:
		return QuietAfternoon
	case m >= 17*60 && m < 22*60:
		return QuietEvening
	}
	return QuietNight
}

// StoryLine describes a moment plainly, for developer tools.
func (b *Town) StoryLine(m StoryMoment) string {
	if !m.Quiet {
		mark := ""
		if m.Mattered {
			mark = ", mattered"
		}
		return fmt.Sprintf("%s (weight %d%s)", b.BeatLine(m.Beat), m.Weight, mark)
	}
	d := b.dateAt(m.From)
	minute, end := b.ClockMinute(m.From), b.ClockMinute(m.To)
	where := "somewhere unknown"
	if m.Place != "" {
		where = b.beatPlaceName(m.Place)
	}
	until := fmt.Sprintf("%d:%02d", end/60, end%60)
	if e := b.dateAt(m.To); e != d {
		until = fmt.Sprintf("day %d of %s, %s", e.Day, e.Season, until)
	}
	return fmt.Sprintf("Day %d of %s, %d:%02d  quiet %s until %s, mostly at %s", d.Day, d.Season, minute/60, minute%60, m.Part, until, where)
}

// StoryOf is a character's weighed story from this coordinator's history.
func (c *Coordinator) StoryOf(actor string) ([]StoryMoment, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Story(actor, func(record func(Event) error) error {
		for _, e := range c.kept() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	})
}

// A refused invitation weighs like a rebuff, a reminiscence like meeting
// someone, and doing the deed like the moment of admitting it.
func init() {
	beatWeights[BeatCrossed] = beatWeights[BeatCalledOut]
	beatWeights[BeatTownPast] = beatWeights[BeatMet]
	beatWeights[BeatOwnDeed] = beatWeights[BeatConfessed]
}
