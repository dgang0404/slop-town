// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Known before (owner request, 30 November 2026; docs/plans/difficulty.md).
// On easy the player already has a history in town: everyone there knows
// their face, and they know everyone's. It is the same as an introduction in
// both directions, made before the story began, so every rule that depends on
// recognizing someone treats them alike: greetings, exchanging contacts, and
// familiar company at the table. On the other levels the player starts as a
// stranger, as before.

// knewBefore reports whether listener knew speaker before the story began.
func (b *Bakery) knewBefore(listener, speaker string) bool {
	return slices.Contains(b.Entities[listener].KnownBefore, speaker)
}

// startKnown gives the player on easy a history with everyone in town.
func (b *Bakery) startKnown() {
	if b.Difficulty != Easy || b.ContentVersion < relationshipContentVersion {
		return
	}
	player := url.PathEscape(b.WorldID) + "/player"
	var everyone []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != player {
			everyone = append(everyone, id)
		}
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
	if b.Difficulty != Easy || e.Kind != Actor || len(e.KnownBefore) == 0 || !slices.IsSorted(e.KnownBefore) {
		return fmt.Errorf("invalid history in town for %q", id)
	}
	for i, other := range e.KnownBefore {
		if other == id || b.Entities[other].Kind != Actor || (i > 0 && e.KnownBefore[i-1] == other) {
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
