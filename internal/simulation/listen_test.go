// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestListenIsOnTheMenu(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	menu, err := c.AvailableActions(player)
	if err != nil || !slices.Contains(menu, ActionOption{Action: ActionListen}) {
		t.Fatal(menu, err)
	}
}
