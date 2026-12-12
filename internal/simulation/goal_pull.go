// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Goal stages pull toward people's own goals (story pulls; the owner's
// decision of 12 December 2026). A stage reached only by someone's goal
// coming true, such as As You Like It's “A place among them”, pulled
// nobody, and in three weeks of one town no goal came true, so the story
// never finished. Now such a stage gives each person still hoping a want
// toward an ordinary action that serves their own goal:
//   - Being well liked: go and see someone who doesn't like them yet,
//     someone they like themselves first.
//   - Being trusted by the whole street: go and see a townsperson who
//     doesn't trust them yet.
//
// Finding someone to love and becoming learned have no pull: nothing in the
// game makes two people a couple after the town is made, and townsfolk
// don't go and read, so neither could follow from a visit. Both wait for
// the owner's say.
const pullGoal = "goal" // Go and see someone, for the sake of one's own goal.

// goalPullTargets are the people this person's own goal would take them to
// see, sorted, or none.
func (b *Town) goalPullTargets(id string) []string {
	g, ok := b.hoping(id)
	if !ok {
		return nil
	}
	var out []string
	switch g.ID {
	case goalLiked:
		var fond []string
		for _, other := range b.sortedActors() {
			if other == id || b.Entities[other].Dead || b.isChild(other) || b.likes(other, id) {
				continue
			}
			out = append(out, other)
			if b.likes(id, other) {
				fond = append(fond, other)
			}
		}
		if len(fond) > 0 {
			out = fond // Someone they like themselves first.
		}
	case goalTrusted:
		for n := 1; n <= b.townsfolkCount(); n++ {
			other := b.TownsfolkID(n)
			if other != id && !b.Entities[other].Dead && !b.trusts(other, id) {
				out = append(out, other)
			}
		}
	}
	slices.Sort(out)
	return out
}
