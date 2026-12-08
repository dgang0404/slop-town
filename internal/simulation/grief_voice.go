// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From griefVoiceVersion someone in grief doesn't answer small talk in a
// bright voice or with a cheerful gesture. Replaying the seed-28 printout, a
// widow said “Sorry doesn't bring them back.” and then, offered help, waved it
// off: “Not right now, thanks. Ask me again another time!” A mourner (mourns,
// manners.go) answers in the plain words, or briefly if that's their way, and
// without a smile or a wave. Being short with someone still shows.
const griefVoiceVersion = 228

// mutedByGrief reports whether a reply voice is too bright for a mourner.
func (b *Town) mutedByGrief(speaker, voice string) bool {
	return b.ContentVersion >= griefVoiceVersion && (voice == "warm" || voice == "chatty") && b.mourns(speaker) != ""
}

// griefStillsGesture reports whether a mourner's reply goes without a gesture.
func (b *Town) griefStillsGesture(speaker, voice string) bool {
	return b.ContentVersion >= griefVoiceVersion && voice != "curt" && b.mourns(speaker) != ""
}
