// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// In a sized town, the book frames the player the way the opening
// does. A player who starts known in town (“You've lived here a while”) reads
// “A neighbour's days” and a first chapter called “A familiar town”. A
// newcomer keeps “A stranger's days” and “A stranger in town”. Older towns
// keep the stranger wording.

// startsAsResident is the opening's rule: the player starts known in town.
func (b *Town) startsAsResident() bool {
	return b.knownOnStart(b.TownsfolkID(1))
}

func (b *Town) residentFraming() bool {
	return b.startsAsResident()
}

func playStageResidentTitleID(playID string, index int) string {
	return playStageTitleID(playID, index) + "-resident"
}
