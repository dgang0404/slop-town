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
// (1 December 2026). The residents' routines don't yet carry on without one of
// them, so until they do, nobody who lives in town, player included, can be
// dead; teaching the routines is the next step.
const ThemeDeath = "death"

// knownThemes are the mod-only themes a pack can switch on.
var knownThemes = []string{ThemeDeath}

// aware reports whether an entity is someone who can act and perceive.
func (e SpatialEntity) aware() bool { return e.Kind == Actor && !e.Dead }

// allows reports whether the packs that made this town switched on a theme.
func (b *Bakery) allows(theme string) bool {
	return b.Content != nil && slices.Contains(b.Content.Themes, theme)
}

// isTownsperson reports whether an ID is the player or one of the residents.
func (b *Bakery) isTownsperson(id string) bool {
	prefix := url.PathEscape(b.WorldID) + "/"
	switch id {
	case prefix + "player", prefix + "baker", prefix + "porter", prefix + "guest", prefix + "clerk":
		return true
	}
	return b.isTownsfolk(id)
}

func (b *Bakery) validDeath(id string, e SpatialEntity) error {
	if e.Dead && (e.Kind != Actor || !b.allows(ThemeDeath) || b.isTownsperson(id) || e.Seated || e.HiddenBehind != "" || e.BusyWith != "") {
		return fmt.Errorf("invalid death for %q", id)
	}
	return nil
}
