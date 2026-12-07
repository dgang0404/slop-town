// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A book prints its title, its play, a chapter for each stretch with its line,
// and each day in a few lines in its voice.
func TestWritingABook(t *testing.T) {
	quiet := simulation.RecapLine{Kind: simulation.RecapQuiet, Part: simulation.QuietDay, Where: "at the bakery"}
	book := simulation.Book{Town: "a village of 10 on Honeysuckle Row", Play: "Twelfth Night", Chapters: []simulation.BookChapter{
		{Days: []simulation.BookDay{{Date: simulation.TownDate{Day: 1, Season: "spring", Year: 1}, Recap: simulation.DayRecap{Lines: []simulation.RecapLine{quiet}}}}},
		{Title: "A stranger in town", Line: "“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1",
			Days: []simulation.BookDay{{Date: simulation.TownDate{Day: 2, Season: "spring", Year: 1}, SoFar: true,
				Recap: simulation.DayRecap{Voice: simulation.VoiceLow, Lines: []simulation.RecapLine{quiet}}}}},
	}}
	var out bytes.Buffer
	if err := writeBook(&out, book, nil); err != nil {
		t.Fatal(err)
	}
	want := `The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.

Chapter 1 — The story begins

Day 1 of spring, year 1
The day passed quietly at the bakery.

Chapter 2 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 2 of spring, year 1, so far
The day dragged by at the bakery.
`
	if out.String() != want {
		t.Fatalf("got\n%s\nwant\n%s", out.String(), want)
	}
	out.Reset()
	writeBook(&out, simulation.Book{Town: "a village of 7"}, nil)
	if !strings.Contains(out.String(), "Nothing has happened yet.") {
		t.Fatal(out.String())
	}
}

// In play, book reads the story and export book saves it; the developer tool
// prints a saved game's book.
func TestTheBookInPlay(t *testing.T) {
	t.Chdir(t.TempDir())
	save := filepath.Join(t.TempDir(), "book.sqlite")
	out := playSave(t, save, "go into the bakery\n"+strings.Repeat("wait an hour\n", 8)+"book\nexport book\n", "-second-table", "-seed", "42", "-town", "village")
	if !strings.Contains(out, "The Book of a Life") || !strings.Contains(out, "Saved your book to slop-town-book.txt.") {
		t.Fatal(out)
	}
	if data, err := os.ReadFile("slop-town-book.txt"); err != nil || !strings.HasPrefix(string(data), "The Book of a Life\n") {
		t.Fatal(string(data), err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"book", "-db", save}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "Chapter 1 — ") {
		t.Fatal(code, stdout.String(), stderr.String())
	}
}
