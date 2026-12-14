// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestWalkNoticesOpenInOrder(t *testing.T) {
	f := &walkNotices{interactive: true}
	dim := func(s string) string { return s }
	var out bytes.Buffer
	one := "You notice Wei to the south."
	two := "You notice the baker to the north, a familiar face."
	three := "You notice Kenji to the east."
	first := map[string]bool{one: true, two: true, three: true}
	f.write(&out, []string{"You walk toward the café.", one}, first, nil, nil, false, dim)
	f.write(&out, []string{two, "The porter smiles.", three}, first, nil, nil, false, dim)
	f.flush()
	want := "You walk toward the café.\nOn the way you notice 2 people. Type “sights 1” for the full list.\nThe porter smiles.\n" + three + "\n"
	if got := out.String(); got != want {
		t.Fatal(got)
	}
	f.write(&out, []string{two, three}, first, nil, nil, false, dim)
	f.flush()
	out.Reset()
	if !f.open(&out, "sights 1") || out.String() != one+"\n"+two+"\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	if !f.open(&out, "sights 2") || out.String() != two+"\n"+three+"\n" {
		t.Fatal(out.String())
	}
	if f.open(&out, "talk to Wei") || !f.open(&out, "sights 0") {
		t.Fatal("command handling")
	}
}

func TestPrintedWalkNoticesKeepEveryDetail(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{}
	dim := func(s string) string { return s }
	a := "You notice Mei to the north, a familiar face."
	b := "You notice Luis here."
	f.write(&out, []string{a, b}, map[string]bool{a: true, b: true}, nil, nil, false, dim)
	f.write(&out, []string{"Someone calls to you."}, nil, nil, nil, false, dim)
	want := "On the way you notice 2 people.\n  • Mei to the north, a familiar face.\n  • Luis here.\nSomeone calls to you.\n"
	if out.String() != want || len(f.lists) != 0 || f.open(&out, "sights 1") {
		t.Fatal(out.String())
	}
	out.Reset()
	f.write(&out, []string{a}, nil, nil, nil, false, dim)
	if strings.TrimSpace(out.String()) != a || len(f.pending) != 0 {
		t.Fatal("non-walking notice folded")
	}
}
