// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// The witness reacts (owner request, 30 November 2026). Someone whose name was
// used in a made-up rumor thinks less of whoever used it. Before this, only a
// witness who overheard the rumor being told trusted the teller less. Now a
// witness also finds out when someone asks them about it and they saw no such
// thing, and either way they like the teller a step less as well as trusting
// them less.
//
// A witness asked about a telling they already overheard has reacted to it
// already, so it doesn't count twice. Asked by someone else about another
// telling, they react again: more people have heard their name used.

// coolTo makes id like toward a step less, never below nothing.
func (b *Town) coolTo(id, toward string) {
	e := b.Entities[id]
	if b.ContentVersion < witnessReactsVersion || e.Affection[toward] == 0 {
		return
	}
	next := maps.Clone(e.Affection)
	next[toward]--
	if next[toward] == 0 {
		delete(next, toward)
	}
	if len(next) == 0 {
		next = nil
	}
	e.Affection = next
	e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, toward, b.affectionStepOf(id))
	b.Entities[id] = e
}

// witnessFindsOut is the named witness learning, by being asked, that the
// rumor at this asker's sequence used their name for something they didn't see.
func (b *Town) witnessFindsOut(witness string, rumor NotebookEntry) {
	if b.ContentVersion < witnessReactsVersion || rumor.Witness != witness {
		return
	}
	if heard, ok := b.entryAt(witness, rumor.SourceSequence); ok && heard.Witness == witness {
		return // They overheard this telling and reacted then.
	}
	teller := rumorTeller(rumor)
	b.trustLess(witness, teller, b.lieCost(witness, rumor.From))
	b.coolTo(witness, teller)
}
