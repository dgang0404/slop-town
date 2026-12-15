// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// The book of a life (docs/plans/narration-engine.md, step 7). The player's
// whole story as a book: not every turn, as the journal keeps, but each day
// told in a few lines (recap.go), in the voice it ended in (voice.go), and
// gathered into chapters by the stages of the play the story resembles
// (plays.go), each opening with that stage's line. It is built from what the
// player knew, like everything they see, and it's where printouts of a played
// game come from. Only in a town with the narrator.

// Book is a character's story as a book.
type Book struct {
	Lead     string // Who the days belong to: “A stranger's days” or “A neighbour's days”.
	Town     string // The town, as the title page names it: “a village of 10 on Honeysuckle Row”.
	Play     string // The play the story resembles, if any.
	Chapters []BookChapter
}

// BookChapter is a stretch of the story: before the play's first stage, or
// one stage of it.
type BookChapter struct {
	Title string // A stage's plain title, or "" for the story's beginning.
	Line  string // The stage's line from its play, with its source.
	Days  []BookDay
}

// BookDay is one day of the book, told in a few lines.
type BookDay struct {
	Date  TownDate
	Recap DayRecap
	SoFar bool // The day isn't over yet.
}

// Book builds a character's story as a book, from the events they knew of.
func (b *Town) Book(actor string, now int64, visit func(func(Event) error) error) (Book, error) {
	if !b.recaps() {
		return Book{}, nil
	}
	story, err := b.Story(actor, visit)
	if err != nil {
		return Book{}, err
	}
	beats, err := b.Beats(actor, visit)
	if err != nil {
		return Book{}, err
	}
	book := Book{Lead: b.bookLead(), Town: b.townTitle()}
	play, hasPlay := b.playOf(actor, beats)
	if hasPlay {
		book.Play = play.Play.Name
	}
	// The stage each day falls in, if any: a stage opens its chapter on the
	// day it was reached.
	stageOf := func(day int64) int {
		stage := -1
		for i, tick := range play.Reached {
			if townDay(tick) <= day {
				stage = i
			}
		}
		return stage
	}
	today := townDay(now)
	current := -2
	for day := int64(1); day <= today; day++ {
		stage := -1
		if hasPlay {
			stage = stageOf(day)
		}
		if stage != current {
			// Every stage reached that day names the chapter; the last gives its line.
			chapter := BookChapter{}
			var titles []string
			for i := max(current+1, 0); i <= stage; i++ {
				titles = append(titles, b.playStageTitle(play.Play, i))
			}
			if stage >= 0 {
				chapter.Title = strings.Join(titles, " · ")
				if lines := play.Play.Stages[stage].Lines; quoteShakespeare && len(lines) > 0 {
					chapter.Line = b.playStageLineQuoted(lines[0])
				}
			}
			current = stage
			book.Chapters = append(book.Chapters, chapter)
		}
		recap := DayRecap{Lines: b.dayRecap(actor, story, day), Voice: b.Entities[actor].DayVoices[day]}
		if day == today {
			recap.Voice = b.voiceOf(actor)
		}
		if len(recap.Lines) == 0 {
			continue
		}
		ch := &book.Chapters[len(book.Chapters)-1]
		ch.Days = append(ch.Days, BookDay{Date: calendarDayOf(day), Recap: recap, SoFar: day == today})
	}
	return book, nil
}

// calendarDayOf names a town day, counted from 1.
func calendarDayOf(day int64) TownDate { return calendarDay(day - 1) }

// townTitle names the town for a book's title page.
func (b *Town) townTitle() string {
	size := map[string]string{TownVillage: "village", TownTown: "town", TownLarge: "large town", TownCity: "city"}[b.Town]
	if size == "" {
		size = "town"
	}
	title := fmt.Sprintf("a %s of %d", size, b.Population)
	if street := b.StreetName(); street != "" {
		title += " on " + street
	}
	return title
}

// BookOf is a character's book from this coordinator's history.
func (c *Coordinator) BookOf(actor string) (Book, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Book(actor, c.clock.Tick(), func(record func(Event) error) error {
		for _, e := range c.kept() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	})
}
