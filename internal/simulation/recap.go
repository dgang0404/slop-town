// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// The day in a few lines (docs/plans/narration-engine.md, step 3). A
// character's day, told short: the beats that mattered (story.go), the most
// weighty four if there were more, and the quiet stretches between, in order.
// The simulation picks the lines and names who and where; the terminal words
// them from its phrase file, in the first person:
//   - in the journal, at the end of each day that has ended;
//   - when the player goes to sleep, for the day they're leaving;
//   - with the `story` command, for the day so far.
//
// Only in a town with a narrator and a minute clock, so older journals read
// as they did. Nothing in a recap is a number: weights stay hidden.
const recapBeats = 4 // The most beats a day's recap tells.

// RecapLine is one line of a day's recap, for the terminal to word.
type RecapLine struct {
	Kind    string // A beat's kind (beats.go), or "quiet".
	Who     string // Who it was with or about, as the character would name them.
	Where   string // For a first visit: the place. For a quiet stretch: where they spent it, “at the bakery”, “on the street”, “at home”.
	Feeling string // The feeling kept about it, if any.
	Part    string // For a quiet stretch: the part of the day.
}

// RecapQuiet is the kind of a quiet stretch's line.
const RecapQuiet = "quiet"

func (b *Bakery) recaps() bool { return b.ContentVersion >= narratorVersion && b.MinuteClock }

// dayRecap is the recap of one town day from a character's story.
func (b *Bakery) dayRecap(actor string, story []StoryMoment, day int64) []RecapLine {
	var today []StoryMoment
	for _, m := range story {
		tick := m.Beat.Tick
		if m.Quiet {
			tick = m.From
		}
		if townDay(tick) == day && (m.Quiet || m.Mattered) {
			today = append(today, m)
		}
	}
	// The weightiest beats, if there were too many, kept in order.
	var weights []int
	for _, m := range today {
		if !m.Quiet {
			weights = append(weights, m.Weight)
		}
	}
	slices.Sort(weights)
	cut := 0
	if len(weights) > recapBeats {
		cut = weights[len(weights)-recapBeats]
	}
	var lines []RecapLine
	kept := 0
	for _, m := range today {
		switch {
		case m.Quiet:
			lines = append(lines, RecapLine{Kind: RecapQuiet, Where: b.whereWords(actor, m.Place), Part: m.Part})
		case m.Weight >= cut && kept < recapBeats:
			kept++
			line := RecapLine{Kind: m.Beat.Kind, Feeling: m.Beat.Feeling}
			if m.Beat.With != "" {
				line.Who = b.called(m.Beat.With)
			}
			if m.Beat.Place != "" {
				line.Where = b.beatPlaceName(m.Beat.Place)
			}
			lines = append(lines, line)
		}
	}
	return lines
}

// whereWords says where someone spent a stretch: “at home”, “on the street”,
// “at the bakery”.
func (b *Bakery) whereWords(actor, place string) string {
	switch {
	case place == "":
		return ""
	case place == b.StreetID:
		return "on the street"
	case b.homeOf(actor) != nil && b.homeOf(actor).FloorID == place:
		return "at home"
	}
	return "at " + b.beatPlaceName(place)
}

// Recap is the recap of the town day a tick falls in, from a character's
// story, in the voice they're in now (voice.go).
func (b *Bakery) Recap(actor string, tick int64, visit func(func(Event) error) error) (DayRecap, error) {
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
	return c.bakery.Recap(actor, c.clock.Tick(), func(record func(Event) error) error {
		for _, e := range c.events {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	})
}
