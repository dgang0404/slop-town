// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// In a sized town, naming something that isn't in view is answered
// “You can't see that from here.”, not “You can't reach that target.”: the
// player on the street by the bookshop who typed “walk to the mint planter”
// was told about a “target” (found reading a fresh ordinary day on seed 11).

var notInSightPhraseIDs = []string{"fail-not-in-sight"}

// notInSight is the failure for a command naming nothing the actor can see.
func (b *Town) notInSight() *actionFailure {
	if !b.sized() {
		return b.targetUnavailable()
	}
	return b.actionFail("target_unavailable", "fail-not-in-sight", "You can't see that from here.")
}

// NotInSightMessage is what the terminal says when a typed name matches
// nothing in view.
func (b *Town) NotInSightMessage() string {
	return b.notInSight().message
}
