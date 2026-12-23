// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"
)

// Every job is listed with what it says, and each little game played through.
func TestJobsAreListedWithTheirGames(t *testing.T) {
	var out, diag bytes.Buffer
	if code := runJobs([]string{"-place", "fishmonger", "-games"}, &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	got := out.String()
	for _, want := range []string{"FISHMONGER", "fillet the fish", "its own moments", "The knife’s dragging.", "talking to a customer", "Well:", "Badly:", "> work "} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.ContainsAny(got, "{}") {
		t.Errorf("an unfilled slot:\n%s", got)
	}
	out.Reset()
	if code := runJobs([]string{"-place", "nowhere"}, &out, &diag); code == 0 {
		t.Error("work at a place there isn't")
	}
}

// Every task at every place has someone to do it, as their own work or by the
// door as a second duty (roadmap step 6's leftovers, 23 December 2026).
func TestEveryTaskHasSomeoneToDoIt(t *testing.T) {
	var out, diag bytes.Buffer
	if code := runJobs(nil, &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	if got := out.String(); strings.Contains(got, "nobody yet") || !strings.Contains(got, "porter (by the door): watch the door") {
		t.Fatal(got)
	}
}
