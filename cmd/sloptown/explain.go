// SPDX-License-Identifier: GPL-3.0-or-later
package main

// What the new game's choices about the player mean in play (owner, 20
// December 2026: "the shadow sides are not explained in a tool tip, neither
// is the moods: users should know what they are and how they affect the
// game … this should be explained in the character creation screen"). Plain
// words, no numbers: what a choice leans toward, never a promise.

var selfExplained = map[string]string{
	"age":      "How old you are when the game starts. It goes up on your birthday.",
	"month":    "The month you were born. In a short year, your birthday is the nearest day there is.",
	"birthday": "Which day of the month, or its last day if it has fewer. It's shown by the clock on the page.",
	"outgoing": "Outgoing people start conversations and get games up more readily. Introverted people are happier with quiet and keep more to themselves. Both are good. This one moves with what you do: speaking up in company slowly makes you more outgoing, and quiet time on your own, such as gardening, more introverted.",
	"curious":  "Curious people notice more and go looking: they catch talk from farther off, want fresh air and wander. Set in your ways means happier with what you know. It stays as you set it; your mood is what changes day to day.",
	"careful":  "Careful people think first: they choose their words for the listener, and play safe in games. Easygoing people act first and think after. It stays as you set it; your mood is what changes day to day.",
	"warm":     "Warm people take to others readily, and good spirits stay with them longer. Prickly people are slower to warm and lose good spirits sooner, but blunt words bother them less. It stays as you set it; your mood is what changes day to day.",
	"nerves":   "Calm people get over low spirits quickly. Focused people feel pressure more: low spirits linger, and their moods can swing further. It stays as you set it; your mood is what changes day to day.",
	"shadow":   "Everyone has seven shadow sides, from barely there to strong: needing to be admired, feeling hard done by, liking control, finding fault, all or nothing, flaring up, and denying things. They show now and then in what someone says and does, most on a bad day, and others notice and talk. They make friction, never cruelty, and never change whether a no is heard. Tick the ones you want strong in you; the seed decides the rest. What you pick is where you start: a loss or an embarrassment can make a shadow side a little stronger, and someone you trust gently calling you on it can ease it.",
	"genitals": "Your body, for grown-up evenings. With a vulva you can be a woman or a trans man, with a penis a man or a trans woman, and with both, any of them. If you're nonbinary or gender fluid you can have any body. What you leave is the seed's. Ordinary talk never names it.",
	"bed":      "What you like in bed is a want, not a score. Holding off, trying to hold, going slow, leading, being led, kissing, talk, or the lamp on: none of these is better. An evening goes better when what you like and what they like fit. What you leave is the seed's. How long you last and whether you can go again follow strength, walking, deft hands and how tired you are, which you earn in play.",
	"pace":     "How hard you like it is gentle, as it comes, or hard. It is a want, not a skill. What you leave is the seed's.",
	"play":     "Agreed play is what you want to bargain for: being held, being led, or watching. Limits, a safeword and a no still hold. What you leave is the seed's.",
}

var foldExplained = map[string]string{
	foldNature: "Your nature is how you lean, not how you feel today. Your mood moves all the time: up with good company and good news, down with slights, a bad night or too many people. With nothing new it drifts back toward even on its own, and your nature sets how fast. What you pick here is where you start, and each choice below says whether it can change. Everyone in town works the same way.",
	foldSkills: "What you're good at counts in every check that uses it: a strong point makes it go well more often, never always. Time with people is how long company stays easy before you need a rest from it. Pick what you'd like to be good at, and the rest fill themselves in to even it out: everyone in town starts with the same to go round. Each strong point has one that's not a strong point to go with it, and those are the ones you learn fastest, until they're about average.",
	foldSongs:  "If music is one of your hobbies you have an instrument, and the music of a few pieces you can play on it. Pick which, or leave it to the seed. You also start with three pieces to listen to, and something from the town's time to play them on: a gramophone, a record player, a CD player. A song plays at its own speed while you get on with things.",
	foldLife:   "On easy and medium, start with whatever you like. On hard and up you can have one of these, not two: plenty of money, a house, or everyone in town knowing you.",
}
