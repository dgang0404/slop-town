// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From toldOnceVersion a long wait or walk doesn't repeat, on its next step,
// a line it has just told: workers pottering in a doorway were placed “To
// the south” twice in a row, and a neighbour coming along the street “drew
// closer” twice (found reading a fresh ordinary day on seed 11).
const toldOnceVersion = 238

// TellsOnce reports whether a step of a long action leaves out what the step
// before it already said.
func (b *Town) TellsOnce() bool {
	return b != nil && b.ContentVersion >= toldOnceVersion
}

// From waitOpensVersion a long wait always opens with “You wait.”: when its
// first minute had news, the tidy layout began straight into the scene's
// bullets, “• To the north: the cook and the steward.”, with nothing saying
// the player had started waiting (found reading an ordinary day on seed 5).
const waitOpensVersion = 243

// OpensWaits reports whether a long wait's first step says “You wait.” even
// when it has other news.
func (b *Town) OpensWaits() bool {
	return b != nil && b.ContentVersion >= waitOpensVersion
}
