// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

// In a sized town, someone in grief doesn't answer small talk in a
// bright voice or with a cheerful gesture. Replaying the seed-28 printout, a
// widow said “Sorry doesn't bring them back.” and then, offered help, waved it
// off: “Not right now, thanks. Ask me again another time!” A mourner (mourns,
// manners.go) answers in the plain words, or briefly if that's their way, and
// without a smile or a wave. Being short with someone still shows.
// mutedByGrief reports whether a reply voice is too bright for a mourner.
func (b *Town) mutedByGrief(speaker, voice string) bool {
	return b.sized() && (voice == "warm" || voice == "chatty") && (b.mourns(speaker) != "" || b.Entities[speaker].Loss.Kind == closedOff)
}

// griefStillsGesture reports whether a mourner's reply goes without a gesture.
func (b *Town) griefStillsGesture(speaker, voice string) bool {
	return b.sized() && voice != "curt" && (b.mourns(speaker) != "" || b.Entities[speaker].Loss.Kind == closedOff)
}

func (b *Town) checksInAfterLoss(speaker, listener string, tick int64) bool {
	level := b.Entities[speaker].Loss.level(softened)
	return level > 0 && int(seededSample(b.Seed, "loss/check/"+speaker+"/"+listener, uint64(tick))%100) < 20*level
}

var lossPhraseIDs = []string{
	"loss-hardened-0", "loss-hardened-1", "loss-hardened-2",
	"loss-softened-0", "loss-softened-1", "loss-softened-2",
	"loss-closed-0", "loss-closed-1", "loss-closed-2",
	"profile-loss-hardened", "profile-loss-softened", "profile-loss-closed",
}

// A plain hello may give something away. Leave news and offers intact.
func (b *Town) lossGreeting(speaker, listener, usual string) string {
	e := b.Entities[speaker]
	if e.Loss.Strength == 0 || e.Irritated > 0 {
		return usual
	}
	// The menu and the turn it offers use different clocks. The countdown
	// stays put until the turn is committed, so both pick the same words.
	draw := seededSample(b.Seed, "loss/hello/"+speaker+"/"+listener, uint64(e.Loss.Left))
	if int(draw%100) >= 25*e.Loss.Strength {
		return usual
	}
	return b.phrase("loss-"+e.Loss.Kind+"-"+strconv.Itoa(int(draw/100%3)), usual)
}
