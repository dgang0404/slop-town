// SPDX-License-Identifier: GPL-3.0-or-later
package bootstrap_test

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestBundledLexiconWired(t *testing.T) {
	if simulation.ApplyBundledLexicon == nil {
		t.Fatal("ApplyBundledLexicon unset")
	}
	setup := simulation.TownSetup{}
	simulation.ApplyBundledLexicon(&setup)
	if setup.Workplace == nil || setup.Furnishings == nil || setup.StreetBusinesses == nil {
		t.Fatal("catalog callbacks missing")
	}
	c, err := simulation.NewTownCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.Town().InteriorID != "town/workplace-1" {
		t.Fatal(c.Town().InteriorID)
	}
}
