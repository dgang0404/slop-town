// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestHelpIntentFromCatalog(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	if got := c.bakery.helpIntentWords(); got != helpWords {
		t.Fatal(got)
	}
}