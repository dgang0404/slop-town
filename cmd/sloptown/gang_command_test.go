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
	out := playSave(t, filepath.Join(t.TempDir(), "w.sqlite"), "yes\nleave the gang\njoin up with\njoin up with nobody\npickpocket\npickpocket nobody\nbreak into\npick the lock\npick the lock of nobody\nbuy lockpicks from\nbuy lockpicks from nobody\nlean on\nlean on nobody\npay up\nsmash the place up\nturn the place over\nforce the chest\npick the chest\nsell\nsell a clock to nobody\nput my name down\ngive in\nbet 2\nbet 2 on nobody\nready\nready a clock\nput away a clock\ntail\ntail nobody\nconfront nobody\nbuy on the quiet\ngo in with\nfetch the packets\nhand the packets\ninform\ncarry on as\ncarry on as nobody\njoin the law\nleave\n",
		"-seed", "42", "-town", "village", "-mod", "../../adult/brawler")
	for _, want := range []string{"run with anybody.", "Use join up with NAME.", "Use pickpocket NAME.", "Use break into DOOR, beside it.", "Use pick the lock of DOOR, beside it.", "Use buy lockpicks from NAME.", "Use sell ITEM to NAME.", "no fights to put your name down for", "not in a bout", "Use bet 2 on NAME.", "Use lean on NAME.", "Use buy on the quiet from NAME.", "Use go in with NAME.", "Use fetch the packets from NAME.", "Use hand the packets to NAME.", "Use inform on NAME, beside one of the law.", "asking you for money", "no call for that here", "have to have broken in somewhere", "found a chest here", "Use carry on as NAME.", "goes by that name"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Unknown") {
		t.Error(out)
	}
}
