// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A town whose starting workplace isn't a bakery calls it by its own kind,
// from the town's opening lines to the phone inside, and takes its name in
// commands. Seed 28 starts with a confectionery, whose staff are a chef and a
// salesperson, not a second clerk beside the table's.
func TestWorkplaceGoesByItsName(t *testing.T) {
	input := "look\ngo into the confectionery\nlook\nwhat can I do here?\ngo out to the street\nenter the confectionery\ntravel to the confectionery\nquit\n"
	out := playSave(t, filepath.Join(t.TempDir(), "town.sqlite"), input, "-pretty", "-echo", "-difficulty", "easy", "-town", "village", "-seed", "28")
	if strings.Contains(strings.ToLower(out), "bakery") {
		i := strings.Index(strings.ToLower(out), "bakery")
		t.Fatal("the confectionery was called a bakery:\n", out[max(0, i-300):min(len(out), i+100)])
	}
	names := castNames(t, "-difficulty", "easy", "-town", "village", "-seed", "28")
	if !strings.Contains(out, "the confectionery phone") && !strings.Contains(out, "the confectionery telephone") { // A seeded word (room_contents.sql).
		t.Fatal("the phone isn't the confectionery's\n", out)
	}
	for _, want := range []string{"with the confectionery,", "You enter the confectionery.", names["chef"], names["salesperson"]} {
		if !strings.Contains(out, want) {
			t.Fatal("missing ", want, "\n", out)
		}
	}
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Count(line, "the clerk") > 1 {
			t.Fatal("two clerks:", line)
		}
	}
	for _, refused := range []string{"Use enter the bakery.", "Use travel to PLACE"} {
		if strings.Contains(out, refused) {
			t.Fatal("the workplace's own name wasn't taken:", refused, "\n", out)
		}
	}
}

// From version 231 the confectionery's chef is asked about the day's cake,
// not its bread (TestWorkplaceGoodsIsVersioned keeps bread the default).
func TestTalkOfWhatTheWorkplaceBakes(t *testing.T) {
	input := withCastNames("go into the confectionery\nwalk to the chef\ntalk to the chef\ncancel\nquit\n", castNames(t, "-echo", "-difficulty", "easy", "-town", "village", "-seed", "28"))
	out := playSave(t, filepath.Join(t.TempDir(), "town.sqlite"), input, "-echo", "-difficulty", "easy", "-town", "village", "-seed", "28")
	if !strings.Contains(out, "How's the cake today?") || strings.Contains(out, "bread today") {
		t.Fatal("the confectionery's chef wasn't asked about cake:\n", out)
	}
}
