// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Solving a mystery makes a book: the days before the play begins, then
// Hamlet's stages as chapters, each day told in a few lines, the last day so
// far; the same game makes the same book.
func TestTheBookOfAMystery(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		if !b.Entities[m.Culprit].aware() {
			continue
		}
		ask(t, c, m.Culprit, "alibi", LastNightLine)
		c.Submit(player, spatialProposal(c, "accuse", ActionAccuse, ActionArgs{Target: m.Culprit, Place: m.Place, Weapon: c.town.Entities[m.Weapon].Name}))
		book, err := c.BookOf(player)
		if err != nil {
			t.Fatal(err)
		}
		if book.Play != "Hamlet" || !strings.HasPrefix(book.Town, "a town of ") || len(book.Chapters) < 2 {
			t.Fatal(seed, book.Play, book.Town, len(book.Chapters))
		}
		last := book.Chapters[len(book.Chapters)-1]
		if !strings.HasPrefix(last.Title, "A death") || last.Line != "" { // No quoted lines (narrator.go).
			t.Fatal(seed, "the last chapter:", last.Title, last.Line)
		}
		days := 0
		for i, ch := range book.Chapters {
			for j, d := range ch.Days {
				days++
				if len(d.Recap.Lines) == 0 || d.SoFar != (i == len(book.Chapters)-1 && j == len(ch.Days)-1) {
					t.Fatal(seed, "a day without lines, or so far in the wrong place", d)
				}
			}
		}
		if days < 2 {
			t.Fatal(seed, "days:", days)
		}
		again, _ := c.BookOf(player)
		if len(again.Chapters) != len(book.Chapters) || again.Chapters[0].Title != book.Chapters[0].Title {
			t.Fatal(seed, "the same game made another book")
		}
		return
	}
	t.Fatal("no mystery in 12 towns")
}

// A town without the narrator has no book.
func TestNoBookWithoutTheNarrator(t *testing.T) {
	t.Parallel()
	old := feelingsTown(t, 42)
	if book, err := old.BookOf(player); err != nil || len(book.Chapters) != 0 {
		t.Fatal(book, err)
	}
}
