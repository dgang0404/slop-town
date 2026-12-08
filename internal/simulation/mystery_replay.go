// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Fixes found replaying the mystery printout with the seed's current cast.
//
// “What did you see last night?” is answered from the night of the crime
// only. Before lastNightEndVersion the answer could be anything seen since
// the evening of the crime, up to now, so a witness asked in the morning told
// what they'd seen that morning, “At 7:00, I saw the porter walk along the
// street.”, as if it were last night. From this version the night ends at
// 6:00 the next morning.
const lastNightEndVersion = 224

const nightEndMinute = 6 * 60

// nightEnd is the first tick after the night of the crime.
func (b *Town) nightEnd() int64 {
	return b.nightStart() + minutesPerDay - crimeEarliest + nightEndMinute
}

// From indoorFloorVersion, something lying indoors is “on the floor”, not
// “on the ground” (found replaying the mystery: a bookend in a living room).
const indoorFloorVersion = 225

var indoorFloorPhraseIDs = []string{"examine-item-on-floor"}

// From alibiBeatVersion, a culprit's alibi is a beat of its own in the
// hearer's story, “Caspian Osei told me where they'd been that night.”, not a
// rumor. A rumor is someone saying another saw something; an alibi is the
// teller vouching for themself, so “told me something about someone else”
// was wrong. It counts where the rumor did for Hamlet's “Questions”.
const alibiBeatVersion = 226

// BeatAlibi is being told an alibi by the one it's about.
const BeatAlibi = "alibi"

var alibiBeatPhraseIDs = []string{"recap-beat-alibi"}
