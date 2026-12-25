// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Swearing habits (owner, 24 December 2026: "explitives need weight some
// words need to be ues by some townfolk more than some other ones and u can
// pick up saying swer words from others"). With the expletives pack on:
//   - Everyone has favourites. Of the words that fit them (their era, where
//     they grew up, their mood), each person reaches for a seeded few far
//     more often than the rest, by how set in their ways they are.
//   - Words are picked up. Hearing a rough word from someone they like, live
//     with or see often, a listener who doesn't mind the language may take
//     one of the speaker's favourites as their own, and say it from then on.
// The same for the player as for anyone.

const (
	roughFavourites = 2 // A person's own favourite words for each slot.
	roughPickedMost = 4 // Words picked up from others, for each slot, kept.
)

// roughFavouriteWords are the words someone reaches for first in a rough
// slot: their own seeded favourites among those that fit, then those they
// picked up from others.
func (b *Town) roughFavouriteWords(id, slot string, choices []string) []string {
	if len(choices) == 0 {
		return nil
	}
	ranked := slices.Clone(choices)
	slices.SortFunc(ranked, func(x, y string) int {
		a, c := seededSample(b.Seed, "rough/favourite/"+id+"/"+slot+"/"+x, 0), seededSample(b.Seed, "rough/favourite/"+id+"/"+slot+"/"+y, 0)
		switch {
		case a < c:
			return -1
		case a > c:
			return 1
		}
		return strings.Compare(x, y)
	})
	out := ranked[:min(roughFavourites, len(ranked))]
	for _, w := range b.Entities[id].RoughPicked[slot] {
		if slices.Contains(choices, w) && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// roughWeighted narrows a rough slot's choices to the speaker's favourites,
// most of the time: how often is the speaker's own, from half the time to
// nearly always.
func (b *Town) roughWeighted(slot string, choices []string, m wordMoment, n uint64) []string {
	if m.person == "" || !strings.HasSuffix(slot, ":"+roughList+"}") {
		return choices
	}
	fav := b.roughFavouriteWords(m.person, slot, choices)
	if len(fav) == 0 || !b.chance(fmt.Sprintf("rough/habit/%s/%s/%d", m.person, slot, n), uint64(max(m.tick, 1)), 100, int64(b.rangeFor("rough/set/"+m.person, 50, 90))) {
		return choices
	}
	return fav
}

// roughFits are the words of a rough slot that fit someone now.
func (b *Town) roughFits(id, slot string) []string {
	var out []string
	m := wordMoment{person: id, tick: b.now}
	for _, w := range b.Words[slot] {
		if w.List == roughList && b.fitsWord(w, m) && !slices.Contains(out, w.Word) {
			out = append(out, w.Word)
		}
	}
	return out
}

// pickUpRough lets a listener who took a rough line well take one of the
// speaker's favourite words as their own, now and then: only from someone
// they like, live with or see often, and only a word that fits them too.
func (b *Town) pickUpRough(speaker, listener string) {
	if !b.roughTalk() || b.isChild(listener) || !(b.likes(listener, speaker) || b.isFamily(listener, speaker) || b.regulars(listener, speaker)) {
		return
	}
	if !b.chance("rough/pickup/"+speaker+"/"+listener, uint64(max(b.now, 1)), 100, int64(b.rangeFor("rough/catching/"+listener, 10, 35))) {
		return
	}
	slots := []string{"{exclamation:rough}", "{adjective:rough}", "{noun:rough}", "{verb:rough}", "{verb-ing:rough}", "{verb-past:rough}"}
	slot := slots[seededSample(b.Seed, "rough/pickup-slot/"+speaker+"/"+listener, uint64(max(b.now, 1)))%uint64(len(slots))]
	theirs := b.roughFits(listener, slot)
	for _, w := range b.roughFavouriteWords(speaker, slot, b.roughFits(speaker, slot)) {
		e := b.Entities[listener]
		if !slices.Contains(theirs, w) || slices.Contains(e.RoughPicked[slot], w) {
			continue
		}
		picked := map[string][]string{}
		for k, v := range e.RoughPicked {
			picked[k] = v
		}
		list := append(slices.Clone(picked[slot]), w)
		if len(list) > roughPickedMost {
			list = list[len(list)-roughPickedMost:] // The oldest habit fades first.
		}
		picked[slot] = list
		e.RoughPicked = picked
		b.Entities[listener] = e
		return
	}
}
