// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The day in a few lines (docs/plans/narration-engine.md, step 3). A
// character's day, told short: the beats that mattered (story.go), the most
// weighty six if there were more, and the quiet stretches between, in order.
// The simulation picks the lines and names who and where; the terminal words
// them from its phrase file, in the first person:
//   - in the journal, at the end of each day that has ended;
//   - when the player goes to sleep, for the day they're leaving;
//   - with the `story` command, for the day so far.
//
// Only in a town with a narrator and a minute clock, so older journals read
// as they did. Nothing in a recap is a number: weights stay hidden.
const recapBeats = 6 // The most beats a day's recap tells: enough for a busy day, as an investigation is.

// RecapLine is one line of a day's recap, for the terminal to word.
type RecapLine struct {
	Kind       string // A beat's kind (beats.go), or "quiet".
	Who        string // Who it was with or about, as the character would name them.
	Subject    string // That person's subject pronoun. Empty keeps they.
	Possessive string // That person's possessive. Empty keeps their.
	Where      string // For a first visit: the place. For a quiet stretch: where they spent it, “at the workplace”, “on the street”, “at home”.
	Feeling    string // The feeling kept about it, if any.
	Part       string // For a quiet stretch: the part of the day.
	Pick       uint64 // Seeded for the person, the day and the line: which of a phrase's variants words it (variant.go).
}

// RecapQuiet is the kind of a quiet stretch's line.
const RecapQuiet = "quiet"

func (b *Town) recaps() bool { return b.MinuteClock }

// dayRecap is the recap of one town day from a character's story.
func (b *Town) dayRecap(actor string, story []StoryMoment, day int64) []RecapLine {
	var today []StoryMoment
	active := map[string]bool{}
	for _, m := range story {
		tick := m.Beat.Tick
		if m.Quiet {
			tick = m.From
		}
		if townDay(tick) == day && (m.Quiet || m.Mattered) && !b.knownPlaceBeat(actor, m) {
			today = append(today, m)
			if !m.Quiet && b.bigTown() {
				active[b.partOfDay(tick)] = true
			}
		}
	}
	// The weightiest beats, if there were too many, told in order: the
	// earlier of equal weights first.
	var beats []int
	for i, m := range today {
		if !m.Quiet {
			beats = append(beats, i)
		}
	}
	slices.SortStableFunc(beats, func(x, y int) int { return today[y].Weight - today[x].Weight })
	keep := map[int]bool{}
	slots, metSlot := 0, false
	for _, i := range beats {
		if today[i].Beat.Kind == BeatMet {
			// The day's meetings are told together, “I met the porter, the
			// clerk, and the guest.”, so they share one place (stacking.go).
			if !metSlot && slots == recapBeats {
				continue
			}
			if !metSlot {
				slots, metSlot = slots+1, true
			}
			keep[i] = true
			continue
		}
		if slots < recapBeats {
			slots++
			keep[i] = true
		}
	}
	var lines []RecapLine
	for i, m := range today {
		switch {
		case m.Quiet && active[m.Part]:
			continue // A gap within a busy morning does not describe the whole morning.
		case m.Quiet:
			lines = append(lines, RecapLine{Kind: RecapQuiet, Where: b.whereWords(actor, m.Place), Part: m.Part})
		case keep[i]:
			line := RecapLine{Kind: m.Beat.Kind, Feeling: m.Beat.Feeling}
			if m.Beat.With != "" {
				line.Who = b.called(m.Beat.With)

				line.Subject = b.pronounSubject(m.Beat.With)
				line.Possessive = b.pronounPossessive(m.Beat.With)
			}
			if m.Beat.Place != "" {
				line.Where = b.beatPlaceName(m.Beat.Place)
			}
			lines = append(lines, line)
		}
	}
	for i := range lines {
		lines[i].Pick = seededSample(b.Seed, fmt.Sprintf("recap/pick/%s/%d", actor, day), uint64(i))
	}
	return lines
}

// whereWords says where someone spent a stretch: “at home”, “on the street”,
// “on Back Lane”, “at the workplace”.
func (b *Town) whereWords(actor, place string) string {
	switch {
	case place == "":
		return ""
	case place == b.StreetID:
		return "on the street"
	case b.sideStreetOn(place) != nil:
		return "on " + b.streetNameOnFloor(place)
	case b.homeOf(actor) != nil && b.homeOf(actor).FloorID == place:
		return "at home"
	}
	return "at " + b.beatPlaceName(place)
}

// Recap is the recap of the town day a tick falls in, from a character's
// story, in the voice they're in now (voice.go).
func (b *Town) Recap(actor string, tick int64, visit func(func(Event) error) error) (DayRecap, error) {
	if !b.recaps() {
		return DayRecap{}, nil
	}
	story, err := b.Story(actor, visit)
	if err != nil {
		return DayRecap{}, err
	}
	return DayRecap{Lines: b.dayRecap(actor, story, townDay(tick)), Voice: b.voiceOf(actor)}, nil
}

// Recap is the recap of a character's day so far.
func (c *Coordinator) Recap(actor string) (DayRecap, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Recap(actor, c.clock.Tick(), func(record func(Event) error) error {
		for _, e := range c.kept() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	})
}
