// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func plain(s string) string { return s }

// A walk tells everyone noticed in one summary at its end, before the arrival,
// however often something else was told on the way. Their faces are in the
// list, and only a few troubled ones are told.
func TestAWalkIsOneSummary(t *testing.T) {
	f := &walkNotices{interactive: true}
	var out bytes.Buffer
	people := []string{"Wei Novak", "the baker", "Kenji Wong", "Mei Osei"}
	var lines []string
	noticed, names, faces := map[string]bool{}, map[string]string{}, map[string]bool{}
	for _, who := range people {
		line := "You notice " + who + " to the south."
		lines = append(lines, line)
		noticed[line], names[line] = true, who
	}
	for line, calm := range map[string]bool{"Wei Novak is smiling.": true, "The baker's jaw is set.": false, "Ana Shah is red in the face.": false, "Omar Shah frowns.": false} {
		faces[line] = calm
	}
	f.walk(&out, []string{"You walk toward the café.", lines[0], "Wei Novak is smiling.", lines[1], "The baker's jaw is set."}, noticed, names, faces, nil, true, false, plain)
	f.walk(&out, []string{lines[2], "The wind gets up.", "Ana Shah is red in the face.", "Omar Shah frowns."}, noticed, names, faces, nil, false, false, plain)
	f.walk(&out, []string{lines[3], "You reach the café."}, noticed, names, faces, nil, false, true, plain)
	want := "You walk toward the café.\nThe wind gets up.\n" +
		"On the way you notice 4 people, Wei Novak, the baker, and Kenji Wong among them. Type “noticed” for everyone you noticed.\n" +
		"The baker's jaw is set. Ana Shah is red in the face.\nYou reach the café.\n"
	if got := out.String(); got != want {
		t.Fatal(got)
	}
	out.Reset()
	if !f.open(&out, "sights 1") || out.String() != lines[0]+" Wei Novak is smiling.\n"+lines[1]+" The baker's jaw is set.\n"+lines[2]+"\n"+lines[3]+"\n" {
		t.Fatal(out.String())
	}
	// A few people are simply named, and one is told as ever.
	out.Reset()
	f.walk(&out, lines[:2], noticed, names, faces, nil, true, false, plain)
	f.walk(&out, nil, noticed, names, faces, nil, false, true, plain)
	f.walk(&out, []string{lines[1], "The baker's jaw is set."}, noticed, names, faces, nil, true, true, plain)
	want = "On the way you notice Wei Novak and the baker. Type “noticed” for everyone you noticed.\n" + lines[1] + " The baker's jaw is set.\n"
	if got := out.String(); got != want {
		t.Fatal(got)
	}
	// A walk broken off on the page is told before the next thing.
	out.Reset()
	f.walk(&out, lines[:1], noticed, names, faces, nil, true, false, plain)
	f.write(&out, []string{"Someone calls to you."}, nil, nil, nil, nil, nil, false, plain)
	if out.String() != lines[0]+"\nSomeone calls to you.\n" {
		t.Fatal(out.String())
	}
	if f.open(&out, "talk to Wei") || !f.open(&out, "sights 0") {
		t.Fatal("command handling")
	} // “noticed” alone opens the latest list, with no number to puzzle over.
	out.Reset()
	if !f.open(&out, "noticed") || out.String() != lines[0]+"\n"+lines[1]+"\n" { // The last walk's list.
		t.Fatal(out.String())
	}
}

// With no terminal to open the list in, such as a printout, it's printed.
func TestPrintedWalkNoticesKeepEveryDetail(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{}
	a, b, face := "You notice Mei to the north, a familiar face.", "You notice Luis here.", "Luis's jaw is set."
	f.walk(&out, []string{a, b, face}, map[string]bool{a: true, b: true}, map[string]string{a: "Mei", b: "Luis"}, map[string]bool{face: false}, nil, true, true, plain)
	want := "On the way you notice Mei and Luis.\n  • Mei to the north, a familiar face.\n  • Luis here. Luis's jaw is set.\n"
	if out.String() != want || len(f.lists) != 0 || f.open(&out, "sights 1") {
		t.Fatal(out.String())
	}
	out.Reset()
	f.write(&out, []string{a}, nil, nil, nil, nil, nil, false, plain)
	if strings.TrimSpace(out.String()) != a || len(f.pending) != 0 {
		t.Fatal("non-walking notice folded")
	}
}

// On a busy street a long wait says once who was noticed. Nobody's going by
// or coming back is told on its own, and only two troubled faces are.
func TestABusyWaitIsOneSummary(t *testing.T) {
	f := &walkNotices{interactive: true}
	var out bytes.Buffer
	noticed, names, faces := map[string]bool{}, map[string]string{}, map[string]bool{}
	var lines []string
	for _, who := range []string{"Ana", "Ben", "Cai", "Dev", "Eli", "Fay", "Gus", "Hal", "Ivy"} {
		line := "You notice " + who + " to the south."
		lines = append(lines, line)
		noticed[line], names[line] = true, who
	}
	back := "Ana \x1b[1mcomes back into view\x1b[0m, to the north."
	noticed[back], names[back] = true, "Ana"
	for line, calm := range map[string]bool{"Ana is smiling.": true, "Familiar face: Ben (the cobbler).": true, "Cai's jaw is set.": false, "Dev frowns.": false, "Eli frowns.": false} {
		faces[line] = calm
	}
	wait := func(lines ...string) { f.write(&out, lines, noticed, nil, names, faces, nil, true, plain) }
	wait(append(lines, "Ana is smiling.")...)
	wait(back, "\x1b[1mBen passes close by.\x1b[0m", "Cai goes by within arm’s reach.", "Familiar face: Ben (the cobbler).")
	wait("Cai's jaw is set.", "Dev frowns.", "Eli frowns.", "The kettle boils over.")
	f.flush()
	want := "While you wait, you notice 9 people, Ana, Ben, and Cai among them. Type “noticed” for everyone you noticed.\n" +
		"Cai's jaw is set. Dev frowns.\nThe kettle boils over.\n"
	if got := out.String(); got != want {
		t.Fatal(got)
	}
}

// Indoors, the few people there are told once each, not at every change of
// face, and a room with more coming and going is gathered.
func TestAWaitIndoorsTellsEachFaceOnce(t *testing.T) {
	var out bytes.Buffer
	low, jaw, slump, smile := "Ana looks down.", "Ana's jaw is set.", "Ben's shoulders slump.", "Ben is smiling."
	f := &walkNotices{interactive: true, looks: map[string]string{low: "a", jaw: "a", slump: "b", smile: "b"}}
	faces := map[string]bool{low: false, jaw: false, slump: false, smile: true, "Familiar face: Ben.": true}
	wait := func(lines ...string) { f.write(&out, lines, nil, nil, nil, faces, nil, true, plain) }
	wait(low, "Familiar face: Ben.")
	wait(jaw, "Cai passes close by.")
	wait(slump, smile)
	wait("It is noon now.")
	f.flush()
	if want := "Familiar face: Ben.\nCai passes close by.\nAna looks down. Ben's shoulders slump.\nIt is noon now.\n"; out.String() != want {
		t.Fatal(out.String())
	}
	out.Reset()
	for _, who := range []string{"Cai", "Dev", "Eli", "Fay", "Cai"} {
		wait("\x1b[1m" + who + " passes close by.\x1b[0m")
	}
	wait("It is one now.")
	f.flush()
	if want := "While you wait, you notice 4 people, Cai, Dev, and Eli among them. Type “noticed” for everyone you noticed.\nIt is one now.\n"; out.String() != want {
		t.Fatal(out.String())
	}
}

// A ball game seen on a wait is its ending, or who is playing, told before
// how the wait ended. One only heard gives way to one seen.
func TestABallGameOnAWaitIsToldOnce(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{interactive: true}
	turn := func(line string, games ...simulation.WatchedGame) {
		f.incoming = games
		f.write(&out, []string{line}, nil, nil, nil, nil, nil, true, plain)
	}
	play := simulation.WatchedGame{Game: "cricket", Brief: "Ana and Ben are playing cricket.", Seen: true}
	turn("A bell rings.", simulation.WatchedGame{Game: "cricket", Brief: "You hear a bat and a ball."})
	turn("A door bangs.", play, play)
	turn("A dog barks.", simulation.WatchedGame{Game: "cricket", Brief: "A game of cricket ends with Ana ahead, five to four.", Seen: true, Over: true})
	turn("It is noon now.", simulation.WatchedGame{Game: "football", Brief: "Cai and Dev are playing football.", Seen: true})
	f.flush()
	want := "A bell rings.\nA door bangs.\nA dog barks.\nA game of cricket ends with Ana ahead, five to four. Cai and Dev are playing football.\nIt is noon now.\n"
	if out.String() != want {
		t.Fatal(out.String())
	}
}

// A sound that goes on is told once on a wait or a walk, and again on the next.
func TestASoundThatGoesOnIsToldOnce(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{interactive: true}
	music := "\x1b[1mYou hear music.\x1b[0m"
	for _, want := range []string{"You hear music.\nYou hear a bell.\nIt is noon now.\n", "You hear music.\nYou hear a bell.\nIt is noon now.\n"} {
		out.Reset()
		for _, line := range []string{music, music, "You hear a bell.", music, "It is noon now."} {
			f.write(&out, []string{line}, nil, nil, nil, nil, nil, true, plain)
		}
		f.flush()
		if got := ansi.ReplaceAllString(out.String(), ""); got != want {
			t.Fatal(got)
		}
	}
	out.Reset()
	f.walk(&out, []string{music}, nil, nil, nil, nil, true, false, plain)
	f.walk(&out, []string{music, "You arrive."}, nil, nil, nil, nil, false, true, plain)
	if got := ansi.ReplaceAllString(out.String(), ""); got != "You hear music.\nYou arrive.\n" {
		t.Fatal(got)
	}
}

// A bare number typed straight after a walk that offered “noticed” opens
// that list; typed later, after something else, it's left for the commands
// (owner, 23 December 2026: typed 1 and got "I don't understand").
func TestABareNumberOpensTheSightsJustOffered(t *testing.T) {
	f := &walkNotices{interactive: true}
	var out bytes.Buffer
	noticed, names := map[string]bool{}, map[string]string{}
	var lines []string
	for _, who := range []string{"Wei Novak", "the baker", "Kenji Wong", "Mei Osei"} {
		line := "You notice " + who + " to the south."
		lines = append(lines, line)
		noticed[line], names[line] = true, who
	}
	f.walk(&out, lines, noticed, names, nil, nil, true, true, plain)
	if !strings.Contains(out.String(), "“noticed”") {
		t.Fatal(out.String())
	}
	out.Reset()
	if !f.open(&out, "1") || !strings.Contains(out.String(), lines[2]) {
		t.Fatal("a bare 1 doesn't open the sights:", out.String())
	}
	if f.open(&out, "1") {
		t.Fatal("a bare number is taken for sights when nothing was just offered")
	}
	f.walk(&out, lines, noticed, names, nil, nil, true, true, plain)
	if f.open(&out, "look") || f.open(&out, "2") {
		t.Fatal("a bare number after another command is taken for sights")
	}
}
