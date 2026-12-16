// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestHomeEnterExitLinesUseCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Home == nil {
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

// A basement that isn't under the workplace is named for whoever hosts the
// player, staff or not, and the journal remembers it (step 3, part 3).
func TestAHostedBasementIsNamedForItsHost(t *testing.T) {
	t.Parallel()
	b := fullTownOn(t, SuperHard, true).town
	if b.Home == nil || b.Home.Kind != basementHome || !b.hostedIn(b.Home) {
		t.Fatal("no hosted basement", b.Home)
	}
	host := b.theWho(b.Entities[b.Home.Host].Name)
	in := b.homeEnterLine(b.Home)
	if in != "You go down to "+host+"'s basement." {
		t.Fatal(in)
	}
	if got := JournalRemembered(b, in); got != "I went down to "+host+"'s basement." {
		t.Fatal(got)
	}
	t.Log(in)
}
