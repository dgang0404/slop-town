// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestHomeEnterExitLinesUseCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < homeStyleWordingVersion || b.Home == nil {
		t.Fatal("missing sized town home", b.ContentVersion)
	}
	style := b.styleOf(b.Home)
	enterID := homeEnterPhraseID(b, b.Home, style)
	if got := b.homeEnterLine(b.Home); got != b.phrase(enterID, homeSpatialFallback(enterID)) {
		t.Fatal("home enter", got)
	}
	exitID := homeExitPhraseID(b, b.Home, style)
	if got := b.homeExitLine(b.Home); got != b.phrase(exitID, homeSpatialFallback(exitID)) {
		t.Fatal("home exit", got)
	}
}
