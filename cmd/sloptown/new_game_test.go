// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestMain keeps the practice bakery as the default new game in these tests,
// which were written around it; TestNewGamesAreLargeTowns checks the real
// default.
func TestMain(m *testing.M) {
	newGameTown = ""
	os.Exit(m.Run())
}

// TestNewGamesAreLargeTowns checks the owner's decision of 13 December 2026:
// a new game played with no size and none of the practice options is a large
// town, and -town bakery still gives the practice bakery.
func TestNewGamesAreLargeTowns(t *testing.T) {
	defer func(old string) { newGameTown = old }(newGameTown)
	newGameTown = "large"
	play := func(args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-seed", "42"}, args...), strings.NewReader("\n"), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, diag.String())
		}
		return out.String()
	}
	large := play()
	m := regexp.MustCompile(`(\d+) (?:people|residents|townsfolk)`).FindStringSubmatch(large)
	if !strings.Contains(large, "A look at your town") || m == nil {
		t.Fatalf("a new game didn't open on a big town's preview:\n%.600s", large)
	}
	if n, _ := strconv.Atoi(m[1]); n < 150 {
		t.Fatalf("a new game has %d people, want 150 or more:\n%.600s", n, large)
	}
	if bakery := play("-town", "bakery"); strings.Contains(bakery, "A look at your town") {
		t.Fatalf("-town bakery showed a town preview:\n%.600s", bakery)
	}
	if practice := play("-practice"); strings.Contains(practice, "A look at your town") {
		t.Fatalf("-practice showed a town preview:\n%.600s", practice)
	}
}
