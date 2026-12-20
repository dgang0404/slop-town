// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// The sorting game says which tray is which, how far along it is, and whether
// the last one went where it should.
func TestSortingExplainsItself(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	e := b.Entities[player]
	d := catalog.Duty{Kind: "making", Action: "make"}
	_, prompt, _ := b.taskChoice(player, &e, d, "sort")
	for step := 1; prompt != ""; step++ {
		if !strings.Contains(prompt, fmt.Sprintf("(%d of %d)", step, e.Choice.Total)) || strings.ContainsAny(prompt, "{}") {
			t.Fatal(prompt)
		}
		var said string
		wrong := map[string]string{"left": "right", "right": "left"}[e.Choice.Answer]
		q := e.Choice
		if good, bad := b.choiceTold(player, q, true), b.choiceTold(player, q, false); good == bad || good == "" || bad == "" {
			t.Fatal(good, bad)
		} else if _, prompt, said = b.taskChoice(player, &e, d, wrong); !strings.HasPrefix(said+prompt, bad) {
			t.Fatal("it didn't say they were wrong:", prompt, said)
		}
	}
}
