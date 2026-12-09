// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From residentFramingVersion the book frames the player the way the opening
// does. A player who starts known in town (“You've lived here a while”) reads
// “A neighbour's days” and a first chapter called “A familiar town”. A
// newcomer keeps “A stranger's days” and “A stranger in town”. Older towns
// keep the stranger wording.
const residentFramingVersion = 195

var residentFramingPhraseIDs = []string{"book-lead-stranger", "book-lead-resident"}

// startsAsResident is the opening's rule: the player starts known in town.
func (b *Town) startsAsResident() bool {
	return b.knownOnStart(b.TownsfolkID(1))
}

func (b *Town) residentFraming() bool {
	return b.ContentVersion >= residentFramingVersion && b.startsAsResident()
}

// bookLead opens the book's subtitle: “A stranger's days” or “A neighbour's days”.
func (b *Town) bookLead() string {
	if b.residentFraming() {
		return b.phrase("book-lead-resident", "A neighbour's days")
	}
	return b.phrase("book-lead-stranger", "A stranger's days")
}

func playStageResidentTitleID(playID string, index int) string {
	return playStageTitleID(playID, index) + "-resident"
}

func (b *Town) residentStagePhraseIDs() []string {
	var ids []string
	for _, p := range b.playList() {
		for i := range p.Stages {
			if b.residentTitle(p, i) != "" {
				ids = append(ids, playStageResidentTitleID(p.ID, i))
			}
		}
	}
	return ids
}
