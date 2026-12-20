// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestTimesOnEitherClock(t *testing.T) {
	twelve, full := &clockSetting{twelve: true}, &clockSetting{}
	for text, want := range map[string]string{
		"At 19:05, I saw Ana.":                      "At 7:05 pm, I saw Ana.",
		"Your shift is 09:00–17:30.":                "Your shift is 9:00 am–5:30 pm.",
		"0:00 and 12:00 and 24:00":                  "12:00 am and 12:00 pm and 12:00 am",
		"Day 2, 8:10: they ate. Day 2, 13:45: home": "Day 2, 8:10 am: they ate. Day 2, 1:45 pm: home",
		"It's 7:05 pm.":                             "It's 7:05 pm.",
		"No time here: 100:20, 5:7, 1:22:33":        "No time here: 100:20, 5:7, 1:22:33",
		"":                                          "",
	} {
		if got := twelve.words(text); got != want {
			t.Errorf("%q, not %q", got, want)
		}
		if full.words(text) != text || (*clockSetting)(nil).words(text) != text {
			t.Error("changed on the 24-hour clock:", text)
		}
	}
	var out bytes.Buffer
	line := "> wait until 19:00\nIt is 19:00 now.\n"
	if n, err := withClock(&out, twelve).Write([]byte(line)); err != nil || n != len(line) || out.String() != "> wait until 19:00\nIt is 7:00 pm now.\n" {
		t.Fatal(n, err, out.String())
	}
	menu := []menuChoice{{label: "At 18:30", value: "say 18:30", items: []menuChoice{{label: "9:15", value: "9:15"}}}}
	twelve.labels(menu)
	if menu[0].label != "At 6:30 pm" || menu[0].value != "say 18:30" || menu[0].items[0].label != "9:15 am" || menu[0].items[0].value != "9:15" {
		t.Fatal(menu)
	}
}

func TestTypingEitherClock(t *testing.T) {
	for typed, want := range map[string]string{
		"7pm": "19:00", "7 pm": "19:00", "7:30 pm": "19:30", "7:30 p.m.": "19:30", "12am": "0:00", "12 pm": "12:00", "19:00": "19:00", "07:05": "7:05", "7 o'clock": "7:00", "midnight": "0:00", "at 7pm": "19:00",
	} {
		action, args, err := parseTownAction(strings.Fields("wait until " + typed))
		if err != nil || action != simulation.ActionWait || args.Until != want {
			t.Error(typed, args, err)
		}
	}
	for _, bad := range []string{"25:00", "7:75", "13pm", "0 am", "soon", "7:5"} {
		if _, args, err := parseTownAction(strings.Fields("wait until " + bad)); err == nil {
			t.Error("took", bad, args)
		}
	}
	twelve := &clockSetting{twelve: true}
	for line, asks := range map[string]bool{"wait until 7": true, "wait until 7:30": true, "wait until 12:15": true, "wait until 7pm": false, "wait until 19:00": false, "wait until 07:30": false, "wait until noon": false, "wait 30": false} {
		if got := twelve.whichHalf(line); (got != "") != asks {
			t.Errorf("%q: %q", line, got)
		}
		if (&clockSetting{}).whichHalf(line) != "" {
			t.Error("asked on the 24-hour clock:", line)
		}
	}
	w := &waitLeft{args: simulation.ActionArgs{Until: "7:30"}, ok: true}
	if line, ok := w.resume(); !ok || line != "wait until 7:30 am" || twelve.whichHalf(line) != "" {
		t.Error(line, ok)
	}
}

// The choice is kept for next time, beside the other settings.
func TestTheClockIsKept(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	s := townSession{clock: &clockSetting{}}
	if clockWanted() {
		t.Fatal("12-hour to begin with")
	}
	for _, line := range []string{"regular time", "clock 12", "use the 12-hour clock"} {
		value, ok := clockCommand(line)
		if said := s.setClock(value); !ok || !s.clock.twelve || !clockWanted() || !strings.Contains(said, "7:05 pm") {
			t.Fatal(line, value, said)
		}
	}
	if value, ok := clockCommand("military time"); !ok || !strings.Contains(s.setClock(value), "19:05") || clockWanted() {
		t.Fatal("wouldn't go back")
	}
	if _, ok := clockCommand("time"); ok {
		t.Fatal("took time")
	}
}
