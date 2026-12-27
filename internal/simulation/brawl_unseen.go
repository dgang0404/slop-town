// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A blow from hiding (docs/plans/mods.md, "A blow from hiding"; owner, 27
// December 2026). Someone crouched behind cover who strikes may not have been
// noticed: whoever they go for rolls their eyes against the striker's deft
// hands, the way being followed is noticed (brawl_tails.go). Missed, they're
// caught out: the blow is easier to land, as from a flank and counted once
// with it, no shield or sword is up in time, and what lands does half as much
// again. It's the same for fists, arms, arrows, blasters and spells, and for
// townsfolk. Striking gives the hiding place away, so it's the first blow
// only, and nobody is caught out by somebody they're already fighting.

const (
	unseenHarder = 3  // Halves of a blow's harm when it comes from nowhere: 3 is half as much again.
	hiderHard    = 12 // For whoever's struck to notice in time, before how deft the striker is.
)

// unseenBy reports whether someone hidden goes unnoticed by whoever they're
// striking.
func (b *Town) unseenBy(id, target string) bool {
	e, them := b.Entities[id], b.Entities[target]
	if e.HiddenBehind == "" || them.Kind != Actor || b.inBout(id) {
		return false
	}
	for _, f := range b.Fights {
		if f.Tick <= b.now && b.now-f.Tick <= 3 && (f.Attacker == id && f.Victim == target || f.Attacker == target && f.Victim == id) {
			return false
		}
	}
	return them.Asleep || !b.check("unseen/"+target+"/"+id, uint64(b.now), hiderHard+modifier(e.Coordination), b.eye(target))
}

// caughtOut is what a blow's harm comes to.
func caughtOut(harm int, blow Blow) int {
	if !blow.Unseen {
		return harm
	}
	return harm * unseenHarder / 2
}

func (b *Town) unseenTold(blow Blow, who, whom string) string {
	switch {
	case !blow.Unseen || blow.How == blowMiss:
		return ""
	case who == "you":
		return b.packLine("brawl-unseen", "They never see you coming.") + " "
	case whom == "you":
		return b.packLine("brawl-unseen-you", "You never see it coming.") + " "
	}
	return ""
}
