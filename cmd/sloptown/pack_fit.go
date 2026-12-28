// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
)

// How the packs on the new-game screen fit together (docs/plans/roadmap.md,
// step 13a; owner, 27 December 2026). Ticking a pack ticks what it needs, and
// says so. Unticking one takes with it whatever can't do without it. A pack can
// say what it's good with, what it doesn't suit, and what there is only when
// two are on together. None of that stops anybody: it's only said.
//
// What an adult pack holds is still never told to somebody who hasn't said
// they're an adult.

func packName(id string) string { return strings.ReplaceAll(id, "-", " ") }

// packList reads packs as “a”, “a and b” or “a, b and c”.
func packList(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = packName(id)
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// packNeeds are the packs this one can't do without that aren't ticked yet,
// theirs too, each before whatever needs it. One that isn't installed is left
// for the loader to say so.
func packNeeds(id string, ticked []string) []string {
	var out []string
	seen := map[string]bool{id: true}
	var visit func(string)
	visit = func(at string) {
		dir, err := content.Find(at)
		if err != nil {
			return
		}
		m, err := content.ReadManifest(dir)
		if err != nil {
			return
		}
		for _, need := range m.Dependencies {
			if seen[need] {
				continue
			}
			seen[need] = true
			visit(need)
			if _, err := content.Find(need); err == nil && !slices.Contains(ticked, need) {
				out = append(out, need)
			}
		}
	}
	visit(id)
	return out
}

func withWhatItNeeds(added []string) string {
	switch len(added) {
	case 0:
		return ""
	case 1:
		return ", and so is " + packList(added) + ", which it needs"
	}
	return ", and so are " + packList(added) + ", which it needs"
}

// dropWithout unticks every pack that needs one just unticked, and says which.
func (p *newGamePicks) dropWithout(id string) string {
	var gone, kept []string
	for _, other := range p.packs {
		if slices.Contains(packNeeds(other, nil), id) {
			gone = append(gone, other)
		} else {
			kept = append(kept, other)
		}
	}
	p.packs = kept
	switch len(gone) {
	case 0:
		return ""
	case 1:
		return ", and neither is " + packList(gone) + ", which needs it"
	}
	return ", and neither are " + packList(gone) + ", which need it"
}

// packNote reports whether the last tick did no more than the box shows: one
// pack on or off, with nothing to say about it.
func (p *newGamePicks) packNote(had int) bool {
	n := len(p.packs) - had
	return (n == 1 || n == -1) && strings.Count(p.note, ".") <= 1
}

// packTells reports whether anything about this pack may be told.
func packTells(m content.Manifest) bool { return !m.Adult || adultRemembered() }

// packClashes are the ticked packs this one doesn't suit, whichever of the two
// says so.
func packClashes(m content.Manifest, offered []content.Manifest, ticked []string) []string {
	var out []string
	for _, o := range offered {
		if o.ID != m.ID && slices.Contains(ticked, o.ID) && (slices.Contains(m.ClashesWith, o.ID) || slices.Contains(o.ClashesWith, m.ID)) {
			out = append(out, o.ID)
		}
	}
	return out
}

// packFits is what the list says beside a pack: what it needs, what it doesn't
// suit, and what it would bring with the packs that are here.
func packFits(m content.Manifest, offered []content.Manifest, ticked []string) string {
	var said []string
	if needs := packNeeds(m.ID, ticked); len(needs) > 0 && !slices.Contains(ticked, m.ID) {
		said = append(said, "needs "+packList(needs))
	}
	if clash := packClashes(m, offered, ticked); len(clash) > 0 {
		said = append(said, "doesn't suit "+packList(clash))
	}
	if !packTells(m) {
		return strings.Join(said, "; ")
	}
	here := func(id string) bool {
		return slices.ContainsFunc(offered, func(o content.Manifest) bool { return o.ID == id && packTells(o) })
	}
	var good []string
	for _, id := range m.GoesWith {
		if here(id) && !slices.Contains(ticked, id) {
			good = append(good, id)
		}
	}
	if len(good) > 0 {
		said = append(said, "goes well with "+packList(good))
	}
	for _, o := range m.Opens {
		if slices.ContainsFunc(o.With, func(id string) bool { return !here(id) }) || len(packLeft(o.With, ticked)) == 0 && slices.Contains(ticked, m.ID) {
			continue
		}
		said = append(said, "with "+packList(o.With)+", "+o.Gives)
	}
	return strings.Join(said, "; ")
}

// packLeft are those of some packs that aren't ticked.
func packLeft(ids, ticked []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(ticked, id) })
}

// packNews is what ticking a pack has just brought about: a warning, or
// something that needed all of them.
func packNews(id string, offered []content.Manifest, ticked []string) string {
	news := ""
	for _, m := range offered {
		if m.ID == id {
			if clash := packClashes(m, offered, ticked); len(clash) > 0 {
				news += " It doesn't suit " + packList(clash) + ", so the town may be an odd one. You can still have both."
			}
		}
		if !slices.Contains(ticked, m.ID) || !packTells(m) {
			continue
		}
		for _, o := range m.Opens {
			if (m.ID == id || slices.Contains(o.With, id)) && len(packLeft(o.With, ticked)) == 0 {
				news += " Together with " + packList(packLeft(append([]string{m.ID}, o.With...), []string{id})) + ", that brings " + o.Gives + "."
			}
		}
	}
	return news
}
