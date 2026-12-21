// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Why the player is in town is told with the words they picked, the same in
// what they know and what they say, and the seed's words otherwise.
func TestTheWordsOfWhyYoureInTown(t *testing.T) {
	setup := TownSetup{Town: TownCustom, Population: 30, Reason: "family", PlayerReasons: lexicon.PlayerReasons}
	plain, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if a := plain.town.Arrival; a == nil || strings.ContainsAny(a.Line+a.Told, "{}") || !strings.Contains(a.Line, "grew up here") {
		t.Fatal(a)
	}
	kin := "great-uncle" // One the seed didn't pick.
	if strings.Contains(plain.town.Arrival.Line, kin) {
		kin = "father"
	}
	setup.Self = &Self{ReasonWords: map[string]string{"reason_kin": kin}}
	c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if a := c.town.Arrival; !strings.Contains(a.Line, "your "+kin) && !strings.Contains(a.Line, "Your "+kin) || !strings.Contains(a.Told, "your "+kin) {
		t.Fatal(a)
	}
	setup.Self = &Self{ReasonWords: map[string]string{"reason_kin": "landlord"}}
	if bad, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11); err == nil {
		t.Fatal("took a word that isn't on the list", bad.town.Arrival)
	}
}
