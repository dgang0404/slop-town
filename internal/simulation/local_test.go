// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func localSetup(level, background, reason string) TownSetup {
	return fullTown(TownSetup{Town: TownCustom, Population: 30, Difficulty: level, Background: background, Reason: reason,
		PlayerProfile: lexicon.PlayerProfile, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons, PlayerRoleAbilities: lexicon.PlayerRoleAbilities})
}

// A local lives in town already (owner, 20 December 2026): born here, or
// back home after years away. Their reasons are theirs only, they haven't
// just arrived, and people lean toward knowing them.
func TestALocal(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"", "born-here", "back-home"} {
		c, err := localSetup("", LocalRole, reason).NewCoordinator(Scope{"town", "main"}, 11)
		if err != nil {
			t.Fatal(reason, err)
		}
		b := c.town
		if a := b.Arrival; a == nil || a.ID != "born-here" && a.ID != "back-home" || strings.ContainsAny(a.Line+a.Told, "{}") {
			t.Fatal("a local with a newcomer's reason", a)
		}
		if reason != "" && b.Arrival.ID != reason {
			t.Fatal("not the reason picked", b.Arrival.ID)
		}
		preview := strings.Join(b.preview(), " ")
		if strings.Contains(preview, "just arrived") || !strings.Contains(preview, "a local") {
			t.Fatal(preview)
		}
		if !b.startsAsResident() { // On medium a local is known to everyone.
			t.Fatal("a local on medium is a stranger")
		}
	}
	// A local's reason makes a local of a seeded background; anyone else's
	// makes one of the others.
	c, err := localSetup("", "", "back-home").NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil || !c.town.playerLocal() {
		t.Fatal("a local's reason, and not a local", err)
	}
	c, err = localSetup("", "", "quiet").NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil || c.town.playerLocal() {
		t.Fatal("came for the quiet, and a local", err)
	}
	for _, bad := range [][2]string{{LocalRole, "quiet"}, {"newcomer", "born-here"}} {
		if _, err := localSetup("", bad[0], bad[1]).NewCoordinator(Scope{"town", "main"}, 11); err == nil {
			t.Error("took", bad)
		}
	}
	// On hard a local is known at work, where a newcomer is a stranger;
	// picked otherwise, it's as picked.
	hard, err := localSetup(Hard, LocalRole, "").NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	b := hard.town
	known := 0
	for _, id := range b.Residents() {
		if b.knownOnStart(id) {
			known++
			if !b.isStaffMember(id) && (b.Home == nil || id != b.Home.Host) {
				t.Fatal("known on hard, and not from work", id)
			}
		}
	}
	if known == 0 || !b.knownAtWorkOnly() {
		t.Fatal("a local on hard is known by nobody")
	}
	setup := localSetup(Easy, LocalRole, "")
	setup.Self = &Self{Known: KnownByNone}
	alone, err := setup.NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if alone.town.startsAsResident() || !strings.Contains(strings.Join(alone.town.preview(), " "), "nobody here really knows you") {
		t.Fatal(alone.town.preview())
	}
}
