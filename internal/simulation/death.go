// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Death (docs/plans/murder-mystery.md, step 1). Character death is mod-only
// content (docs/plans/phase-6.md): a town can only have a dead character if a
// content pack that made it switched on the "death" theme. A base town never
// does, and a save that says otherwise is rejected.
//
// A dead character is still there to be found. Anyone who can see them sees
// them lying still, and examining them finds they aren't breathing. They take
// no actions, see and hear nothing, remember nothing new, and can't be talked
// to, introduced to or handed anything.
//
// The owner wants the mystery's victim to be one of the town's own residents
// (1 December 2026). The townsfolk's routines carry on without them (step 2 of
// docs/plans/murder-mystery.md): nobody acts for the dead, a shop whose worker
// has died stays shut, and a request they had out is dropped. The baker, the
// porter, the guest and the clerk have routines of their own that aren't
// ready for that yet, so they, and the player, can't be dead.
const ThemeDeath = "death"

// knownThemes are the mod-only themes a pack can switch on.
var knownThemes = []string{ThemeDeath, ThemeMystery, ThemeRoughTalk, ThemeCloseCompany, ThemeAgreedPlay, ThemeStageShow, ThemeNightPlaces, ThemeBrawl, ThemeMagic, ThemeSexToys, ThemeOpenCompany, ThemeBuilding}

// aware reports whether an entity is someone who can act and perceive.
func (e SpatialEntity) aware() bool { return e.Kind == Actor && !e.Dead && !e.Asleep && !e.down() } // Not while down (fight.go). // Asleep, too, in a sized town (night.go).

// allows reports whether the packs that made this town switched on a theme.
func (b *Town) allows(theme string) bool {
	return b.Content != nil && slices.Contains(b.Content.Themes, theme)
}

// isTownsperson reports whether an ID is the player or one of the four
// residents, whose routines can't yet carry on without them.
func (b *Town) isTownsperson(id string) bool {
	prefix := url.PathEscape(b.WorldID) + "/"
	switch id {
	case prefix + "player", prefix + "guest", prefix + "clerk":
		return true
	}
	return b.isStaffMember(id)
}

func (b *Town) validDeath(id string, e SpatialEntity) error {
	if e.Dead && (e.Kind != Actor || !b.allows(ThemeDeath) || b.isTownsperson(id) && !slices.ContainsFunc(b.Deaths, func(p Passing) bool { return p.Victim == id }) || e.Seated || e.HiddenBehind != "" || e.BusyWith != "") {
		return fmt.Errorf("invalid death for %q", id)
	}
	return nil
}
