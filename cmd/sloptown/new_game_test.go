// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// TestMain makes the default new game a village in these tests, which is
// quicker to make; TestNewGamesAreLargeTowns checks the real default.
func TestMain(m *testing.M) {
	newGameTown = simulation.TownVillage
	// Tests never read this computer's own settings (braces round slotted
	// words, a font, the clock): each starts from a settings folder of its own.
	config, err := os.MkdirTemp("", "sloptown-test-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", config)
	code := m.Run()
	os.RemoveAll(config)
	os.Exit(code)
}

// TestNewGamesAreLargeTowns checks the owner's decision of 13 December 2026:
// a new game played with no size is a large town. The practice games are
// gone, so -town workplace, the practice options and the 24-turn day are refused.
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
	for _, args := range [][]string{{"-town", "workplace"}, {"-practice"}, {"-second-table"}, {"-minute-clock=false"}} { // The practice games' options are gone.
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-seed", "42"}, args...), strings.NewReader("\n"), &out, &diag); code != 2 || out.Len() != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, diag.String())
		}
		t.Log(args, strings.SplitN(diag.String(), "\n", 2)[0])
	}
}
