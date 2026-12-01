// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Known before (owner request, 30 November 2026; docs/plans/difficulty.md).
// On easy the player already has a history in town: everyone there knows
// their face, and they know everyone's. On medium the workers know them, and
// they know the workers, but anyone else is a stranger. It is the same as an
// introduction in both directions, made before the story began, so every rule
// that depends on recognizing someone treats them alike: greetings,
// exchanging contacts, and familiar company at the table. From hard up the
// player starts as a stranger to everyone, except that on super hard the
// resident whose basement they stay in knows them.

// knewBefore reports whether listener knew speaker before the story began.
func (b *Bakery) knewBefore(listener, speaker string) bool {
	return slices.Contains(b.Entities[listener].KnownBefore, speaker)
}

// knownOnStart reports whether, on this town's level, the player starts out
// knowing this person.
func (b *Bakery) knownOnStart(id string) bool {
	prefix := url.PathEscape(b.WorldID) + "/"
	switch LevelName(b.Difficulty) {
	case Easy:
		return true
	case "":
		return id == prefix+"baker" || id == prefix+"porter"
	}
	// From hard up the player is a stranger, except to whoever puts them up.
	return b.Home != nil && b.Home.Host != "" && id == b.Home.Host
}

// startKnown gives the player a history with the people in town their level allows.
func (b *Bakery) startKnown() {
	if b.ContentVersion < relationshipContentVersion {
		return
	}
	player := url.PathEscape(b.WorldID) + "/player"
	var everyone []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != player && b.knownOnStart(id) {
			everyone = append(everyone, id)
		}
	}
	if len(everyone) == 0 {
		return
	}
	slices.Sort(everyone)
	for _, id := range everyone {
		e := b.Entities[id]
		e.KnownBefore = []string{player}
		b.Entities[id] = e
	}
	p := b.Entities[player]
	p.KnownBefore = everyone
	b.Entities[player] = p
}

func (b *Bakery) validKnownBefore(id string, e SpatialEntity) error {
	if e.KnownBefore == nil {
		return nil
	}
	player := url.PathEscape(b.WorldID) + "/player"
	if e.Kind != Actor || len(e.KnownBefore) == 0 || !slices.IsSorted(e.KnownBefore) || (id != player && !b.knownOnStart(id)) {
		return fmt.Errorf("invalid history in town for %q", id)
	}
	for i, other := range e.KnownBefore {
		if other == id || b.Entities[other].Kind != Actor || (i > 0 && e.KnownBefore[i-1] == other) ||
			(id == player && !b.knownOnStart(other)) || (id != player && other != player) {
			return fmt.Errorf("invalid history in town for %q", id)
		}
	}
	return nil
}

// introducedTo reports whether speaker introduced themselves to listener during the story.
func (b *Bakery) introducedTo(listener, speaker string) bool {
	return slices.ContainsFunc(b.Notebooks[listener], func(e NotebookEntry) bool {
		return e.Action == ActionIntroduce && e.Subject == speaker
	})
}
