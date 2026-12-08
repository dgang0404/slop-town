// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Names in reports (version 207). When people tell of someone they saw, they
// name them as they'd name anyone: townsfolk by name, without “the” (“I saw
// Lina Rossi sit down.”, not “the Lina Rossi”), the player by their own name
// (“I saw Oskar Novak take the spatula.”, not “the player”), and anyone else
// by what they do (“the porter”). This covers reported sightings, the
// introductions people mention, and sightings in the journal. Older towns
// keep their wording.
const reportNamesVersion = 207

var reportNamePhraseIDs = []string{"sighting-intro-named", "sighting-intro-named-confirm", "journal-saw-intro-named"}

// namesInReports reports whether this town names people properly in reports.
func (b *Town) namesInReports() bool { return b.ContentVersion >= reportNamesVersion }

// introducedWords is “Lina Rossi introduced herself to me.”, or the confirm
// form “So Lina Rossi introduced herself to you?”.
func (b *Town) introducedWords(id, self string, confirm, journal bool) string {
	who := b.theName(id)
	vars := map[string]string{"who": who, "Who": capitalize(who), "self": self}
	switch {
	case journal:
		return b.fillPhrase("journal-saw-intro-named", capitalize(who)+" introduced "+self+" to me.", vars)
	case confirm:
		return b.fillPhrase("sighting-intro-named-confirm", "So "+who+" introduced "+self+" to you?", vars)
	}
	return b.fillPhrase("sighting-intro-named", capitalize(who)+" introduced "+self+" to me.", vars)
}
