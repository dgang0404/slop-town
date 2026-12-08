// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From heardSympathyVersion two things make a quiet stretch tell the truth
// (found reading the seed-15 printout, where the story ended “Nothing
// happened all day at 5 Willowbank Street.” after Ingrid Castillo came in
// and told the widower she was sorry, in the player's hearing):
//
//   - Sympathy someone overheard is a beat of their story (BeatSympathyHeard),
//     so it ends a quiet stretch and can be told: “I heard Ingrid Castillo
//     offer sympathy.”
//   - A stretch under a day that runs from one part of the day into the next
//     is named for the part it mostly fills, not “all day”.
const heardSympathyVersion = 232

// BeatSympathyHeard is sympathy overheard, offered by one person to another.
const BeatSympathyHeard = "sympathy-heard"

var heardSympathyPhraseIDs = []string{"recap-beat-sympathy-heard"}

// heardSympathy reports whether actor overheard the sympathy offered in the
// event with this sequence (grief.go records it as an aside).
func (b *Town) heardSympathy(actor string, sequence uint64) bool {
	for _, n := range b.Notebooks[actor] {
		if n.SourceSequence == sequence && n.Aside && n.Sympathy != "" {
			return true
		}
	}
	return false
}

// mostlyPart is the part of the day a stretch from one tick to another
// mostly filled.
func (b *Town) mostlyPart(from, to int64, part func(int64) string) string {
	spent := map[string]int64{}
	best, most := "", int64(-1)
	for t := from; t < to; t++ {
		p := part(t)
		spent[p]++
		if spent[p] > most {
			best, most = p, spent[p]
		}
	}
	return best
}
