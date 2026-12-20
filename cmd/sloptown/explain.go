// SPDX-License-Identifier: GPL-3.0-or-later
package main

// What the new game's choices about the player mean in play (owner, 20
// December 2026: "the shadow sides are not explained in a tool tip, neither
// is the moods: users should know what they are and how they affect the
// game … this should be explained in the character creation screen"). Plain
// words, no numbers: what a choice leans toward, never a promise.

var selfExplained = map[string]string{
	"outgoing": "Outgoing people start conversations and get games up more readily. Introverted people are happier with quiet and keep more to themselves. Both are good.",
	"curious":  "Curious people notice more and go looking: they catch talk from farther off, want fresh air and wander. Set in your ways means happier with what you know.",
	"careful":  "Careful people think first: they choose their words for the listener, and play safe in games. Easygoing people act first and think after.",
	"warm":     "Warm people take to others readily, and good spirits stay with them longer. Prickly people are slower to warm and lose good spirits sooner, but blunt words bother them less.",
	"nerves":   "Calm people get over low spirits quickly. Focused people feel pressure more: low spirits linger, and their moods can swing further.",
	"shadow":   "Everyone has seven shadow sides, from barely there to strong: needing to be admired, feeling hard done by, liking control, finding fault, all or nothing, flaring up, and denying things. They show now and then in what someone says and does, most on a bad day, and others notice and talk. They make friction, never cruelty, and never change whether a no is heard. Tick the ones you want strong in you; the seed decides the rest.",
}

var foldExplained = map[string]string{
	foldNature: "Your nature is how you lean, not how you feel today. Your mood moves all the time: up with good company and good news, down with slights, a bad night or too many people. With nothing new it drifts back toward even on its own, and your nature sets how fast. Everyone in town works the same way, and a nature can shift a little over a long time.",
	foldSkills: "What you're good at counts in every check that uses it: a strong point makes it go well more often, never always. Time with people is how long company stays easy before you need a rest from it.",
}
