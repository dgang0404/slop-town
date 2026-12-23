// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Slang, by era and person (owner, 21 December 2026; docs/plans/richer-words.md,
// "Slang and emojis"). A slang word sits in a slot beside plain words, tagged
// "register": "slang" and by era or setting, so the twenties, the fifties, the
// present day and each future town have their own. Whether a speaker reaches
// for it is their own seeded habit, shaded by nature and by whom they're
// talking to: slangier with friends, plainer with strangers and near the boss.
// Children are slangier than grown-ups. The player's own lines stay their own,
// so the player is never given slang. Which of the two someone picks, and
// with whom, is itself something the listener hears (relationships.md).
const registerSlang = "slang"

// slangHabit is how readily someone reaches for slang, from 0 to 10.
func (b *Town) slangHabit(id string) int {
	n := b.rangeFor("slang/habit/"+id, 0, 10)
	e := b.Entities[id]
	if e.Outgoing >= outgoingLevel {
		n++
	}
	if e.Careful >= focusedLevel {
		n--
	}
	if b.isChild(id) {
		n += 2
	}
	return min(10, max(0, n))
}

// slangChance is how often, out of 100, the speaker uses slang with this listener now.
func (b *Town) slangChance(id, listener string) int {
	if id == "" || id == b.playerID() || b.Entities[id].Kind != Actor {
		return 0
	}
	chance := b.slangHabit(id) * 8
	if listener != "" && b.Entities[listener].Kind == Actor {
		switch e := b.Entities[id]; {
		case e.Affection[listener] >= fondLevel:
			chance += 20
		case !b.knowsForTalk(id, listener):
			chance /= 2
		}
		if b.bossNear(id, listener) {
			chance /= 3
		}
	}
	return min(90, max(0, chance))
}

// slangNow is whether a slot in this moment's line is filled with slang.
func (b *Town) slangNow(m wordMoment, slot string) bool {
	chance := b.slangChance(m.person, m.key)
	return chance > 0 && b.chance("slang/"+m.person+"/"+m.key+"/"+slot, uint64(max(m.tick, 1)), 100, int64(chance))
}
