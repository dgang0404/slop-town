// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Stopping to talk (after reading a played game, 2 December 2026). A
// townsperson out and about whom someone greets or speaks to stops where
// they are for a few minutes, so a conversation can be had, then goes on
// with their day. Each new word renews it. The mystery's evening isn't held
// up by it. Someone who opens their door to a stranger steps out onto the
// doorstep to see who it is, and stays as long (visit.go). And once the
// mystery's culprit has put the weapon away, they go back to their ordinary
// days instead of keeping to the house for good (crime.go). The workplace's own
// people chatting among themselves no longer stop a long wait, though the
// journal keeps what was heard (long_wait.go). Asked what they've seen,
// people don't tell the asker what the asker did themselves (dialogue.go).
// Seeded: each draws its own (seeded_number.go).
var (
	talkPause = seededNumber{"talk pause", 4, 7} // Minutes a townsperson stays put after being spoken to.
)

// stopToTalk keeps a townsperson spoken to or greeted this turn where they are.
func (b *Town) stopToTalk(primary Event, tick int64) {
	if primary.Kind != "actor_introduced" && primary.Kind != "actors_conversed" {
		return
	}
	id := primary.Payload.Target
	if !b.isTownsfolk(id) || !b.Entities[id].aware() {
		return
	}
	e := b.Entities[id]
	e.PausedUntil = max(e.PausedUntil, tick+b.minutes(talkPause))
	if e.WalkWith != nil {
		e.PausedUntil = tick + 1 // They talk as they go (walk_together.go).
	}
	b.Entities[id] = e
}
