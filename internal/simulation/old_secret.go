// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// An old secret (docs/plans/hidden-purposes.md, step 1): something from the
// town's past that the keeper did, the other person was hurt or passed over
// by, and a witness half saw. It ends when the keeper owns up to the other
// person, or when enough of the town knows; or it stays buried.

// oldSecret is one story. Its words are the catalog's secret-<id>-<part> lines.
type oldSecret struct {
	id   string
	shop bool // The keeper is someone who keeps a shop, and the trace is on its door.
}

var oldSecrets = []oldSecret{
	{"founder", true}, // Who really began the shop.
	{"letter", false}, // A letter that was never handed on.
	{"thanks", false}, // Who was thanked for what somebody else did.
	{"prize", false},  // Whose work won the prize.
	{"clock", false},  // Something borrowed, and why two households don't speak.
}

func knownSecret(id string) bool {
	return slices.ContainsFunc(oldSecrets, func(s oldSecret) bool { return s.id == id })
}

// drawSecret has the seed pick a story and the people in it.
func (b *Town) drawSecret(stream string, used map[string]bool) (Purpose, bool) {
	story := oldSecrets[seededSample(b.Seed, stream+"/story", 0)%uint64(len(oldSecrets))]
	people := slices.DeleteFunc(b.oldHands(), func(id string) bool { return used[id] })
	shuffle(b.Seed, stream+"/people", people)
	keeper, trace := "", ""
	for _, id := range people {
		if story.shop {
			i := slices.IndexFunc(b.Businesses, func(bz Business) bool { return bz.Worker == id && !b.notShop(&bz) && !b.isWorkplace(&bz) })
			if i < 0 {
				continue
			}
			keeper, trace = id, b.Businesses[i].Door
		} else if h := b.homeOf(id); h != nil {
			keeper, trace = id, h.Door
		}
		if keeper != "" {
			break
		}
	}
	people = slices.DeleteFunc(people, func(id string) bool { return id == keeper || b.isFamily(id, keeper) })
	if keeper == "" || len(people) < 2 {
		return Purpose{}, false
	}
	p := Purpose{Kind: purposeSecret, Story: story.id, Keeper: keeper, Other: people[0], Witness: people[1], Trace: trace}
	p.Known = map[string][]string{p.Keeper: {partKeeper}, p.Other: {partOther}, p.Witness: {partWitness}}
	return p, true
}

// secretWords tells a part of a secret, in the teller's own words.
func (b *Town) secretWords(p Purpose, part, teller string) string {
	keeper, other := b.Entities[p.Keeper].Name, b.Entities[p.Other].Name
	return b.lineAt("secret-"+p.Story+"-"+part, "", map[string]string{"keeper": keeper, "other": other},
		wordMoment{person: teller, key: p.Story, tick: 0})
}

// oldDaysPhraseIDs are the lines both files use.
var oldDaysPhraseIDs = func() []string {
	ids := []string{"old-days-ask", "old-days-press", "old-days-caught", "old-days-closed", "old-days-not-here", "old-days-heard",
		"old-days-forgiven", "old-days-hurt", "old-days-ordinary", "old-days-last", "old-days-years",
		"old-days-" + pastMoved, "old-days-" + pastMarried, "old-days-" + pastCourted, "old-days-" + pastHelped}
	for _, s := range oldSecrets {
		for _, part := range []string{partWitness, partOther, partKeeper, "owned", partTruth, partTrace} {
			ids = append(ids, "secret-"+s.id+"-"+part)
		}
	}
	return ids
}()
