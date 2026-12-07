// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From verbAgreementVersion, a remembered check-in state agrees with who says
// it: “she was having a hard time”, “they were having a hard time”. Older
// towns keep “were” for every speaker so their transcripts replay unchanged.
const verbAgreementVersion = 194

var verbAgreementPhraseIDs = []string{"check-in-state-shaken-singular"}

// checkInStateOf is the remembered state worded for this grammatical subject.
func (b *Town) checkInStateOf(c workCondition, subject string) string {
	if c == shaken && b.ContentVersion >= verbAgreementVersion && !pluralVerbSubject(subject) {
		return b.phrase("check-in-state-shaken-singular", "was having a hard time")
	}
	return b.checkInStatePhrase(c)
}

// pluralVerbSubject reports whether a subject takes “were” rather than “was”.
func pluralVerbSubject(subject string) bool {
	switch subject {
	case "you", "they", "we":
		return true
	}
	return false
}
