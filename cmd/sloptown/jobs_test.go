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
