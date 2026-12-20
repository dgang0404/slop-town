// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"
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
	f.walk(&out, []string{"You walk toward the café.", lines[0], "Wei Novak is smiling.", lines[1], "The baker's jaw is set."}, noticed, names, faces, true, false, plain)
	f.walk(&out, []string{lines[2], "The wind gets up.", "Ana Shah is red in the face.", "Omar Shah frowns."}, noticed, names, faces, false, false, plain)
	f.walk(&out, []string{lines[3], "You reach the café."}, noticed, names, faces, false, true, plain)
	want := "You walk toward the café.\nThe wind gets up.\n" +
		"On the way you notice 4 people, Wei Novak, the baker, and Kenji Wong among them. Type “sights 1” for the full list.\n" +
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
	f.walk(&out, lines[:2], noticed, names, faces, true, false, plain)
	f.walk(&out, nil, noticed, names, faces, false, true, plain)
	f.walk(&out, []string{lines[1], "The baker's jaw is set."}, noticed, names, faces, true, true, plain)
	want = "On the way you notice Wei Novak and the baker. Type “sights 2” for the full list.\n" + lines[1] + " The baker's jaw is set.\n"
	if got := out.String(); got != want {
		t.Fatal(got)
	}
	// A walk broken off on the page is told before the next thing.
	out.Reset()
	f.walk(&out, lines[:1], noticed, names, faces, true, false, plain)
	f.write(&out, []string{"Someone calls to you."}, nil, nil, nil, nil, false, plain)
	if out.String() != lines[0]+"\nSomeone calls to you.\n" {
		t.Fatal(out.String())
	}
	if f.open(&out, "talk to Wei") || !f.open(&out, "sights 0") {
		t.Fatal("command handling")
	}
}

// With no terminal to open the list in, such as a printout, it's printed.
func TestPrintedWalkNoticesKeepEveryDetail(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{}
	a, b, face := "You notice Mei to the north, a familiar face.", "You notice Luis here.", "Luis's jaw is set."
	f.walk(&out, []string{a, b, face}, map[string]bool{a: true, b: true}, map[string]string{a: "Mei", b: "Luis"}, map[string]bool{face: false}, true, true, plain)
	want := "On the way you notice Mei and Luis.\n  • Mei to the north, a familiar face.\n  • Luis here. Luis's jaw is set.\n"
	if out.String() != want || len(f.lists) != 0 || f.open(&out, "sights 1") {
		t.Fatal(out.String())
	}
	out.Reset()
	f.write(&out, []string{a}, nil, nil, nil, nil, false, plain)
	if strings.TrimSpace(out.String()) != a || len(f.pending) != 0 {
		t.Fatal("non-walking notice folded")
	}
}
