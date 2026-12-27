// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The gang's commands and the pickpocket's reach the game, and joining the law still does.
func TestGangCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	out := playSave(t, filepath.Join(t.TempDir(), "w.sqlite"), "yes\nleave the gang\njoin up with\njoin up with nobody\npickpocket\npickpocket nobody\nbreak into\nturn the place over\nsell\nsell a clock to nobody\njoin the law\nleave\n",
		"-seed", "42", "-town", "village", "-mod", "../../adult/brawler")
	for _, want := range []string{"run with anybody.", "Use join up with NAME.", "Use pickpocket NAME.", "Use break into DOOR, beside it.", "Use sell ITEM to NAME.", "have to have broken in somewhere"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Unknown") {
		t.Error(out)
	}
}
