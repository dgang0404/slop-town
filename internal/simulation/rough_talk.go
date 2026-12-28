// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Rough talk belongs to a pack that switches on the theme. The base game
// keeps mild words. The same rules hold for the player and the townsfolk.
// A child never uses it, and nobody uses it while a child is within reach.
const ThemeRoughTalk = "rough-talk"

const roughTalkIntent = "rough_talk"

func (b *Town) roughTalk() bool { return b.allows(ThemeRoughTalk) }

// roughHabit is how readily someone reaches for rough words, from 0 to 10.
// The seed sets it. Nature shades it. Nobody is fixed at one end.
func (b *Town) roughHabit(id string) int {
	n := b.rangeFor("rough/habit/"+id, 0, 10)
	if kept := b.Entities[id].RoughHabit; kept > 0 {
		n = kept // Kept for them, as a talk printout stages it (talk_stage.go).
	}
	out := b.outgoingNow(id)
	if out >= outgoingLevel {
		n++
	}
	if out <= introvertedLevel {
		n--
	}
	return min(10, max(0, n))
}

func (b *Town) childNear(id string) bool {
	here := b.Entities[id].Placement.Cell
	for other, e := range b.Entities {
		if other != id && e.Kind == Actor && !e.Dead && b.isChild(other) && inReach(here, e.Placement.Cell) {
			return true
		}
	}
	return false
}

// bossNear reports whether the listener is the speaker's boss, or the boss
// is within reach.
func (b *Town) bossNear(id, listener string) bool {
	here := b.Entities[id].Placement.Cell
	for _, bz := range b.Businesses {
		if bz.Worker == "" || bz.Worker == id {
			continue
		}
		if here.FloorID != bz.FloorID {
			continue
		}
		if listener == bz.Worker || inReach(here, b.Entities[bz.Worker].Placement.Cell) {
			return true
		}
	}
	return false
}

// roughChance is how often rough words come up now, out of 100.
func (b *Town) roughChance(id, listener string) int {
	if !b.roughTalk() || b.isChild(id) || b.childNear(id) {
		return 0
	}
	chance := b.roughHabit(id) * 6
	switch b.moodState(id) {
	case "frustrated", "sad", "anxious", "weary":
		chance += 15
	case "cheerful", "content", "at-ease":
		chance -= 8
	}
	if b.Entities[id].LooseUntil > b.now {
		chance += 10
	}
	if b.Entities[id].Hurt > 0 {
		chance += 15
	}
	if listener != "" && b.bossNear(id, listener) {
		chance /= 3
	}
	return min(80, max(0, chance))
}

// roughNarrow reports whether this person keeps to one oath. The seed decides.
func (b *Town) roughNarrow(id string) bool {
	return b.rangeFor("rough/variety/"+id, 0, 10) <= 3
}

func (b *Town) roughWords(id, listener string) string {
	m := wordMoment{person: id, key: listener, tick: b.now}
	if b.roughNarrow(id) {
		m.key, m.stable, m.tick = "rough", true, 0
	}
	frames := [][2]string{
		{"rough-line", "{exclamation:rough}! That's {adjective:rough}."},
		{"rough-verb", "Don't {verb:rough} it."},
		{"rough-doing", "This is {verb-ing:rough} my day."},
		{"rough-done", "My day's {verb-past:rough}."},
		{"rough-noun", "What a {noun:rough}."},
		{"rough-week", "I've had a {adjective:rough} week."},
		{"rough-sick", "{exclamation:rough}. I'm sick of the lot of it."},
	}
	pick := frames[0]
	if !b.roughNarrow(id) {
		pick = frames[seededSample(b.Seed, "rough/frame/"+id+"/"+m.key, uint64(max(b.now, 1)))%uint64(len(frames))]
	}
	return b.lineAt(pick[0], pick[1], nil, m)
}

// roughHeard moves liking and trust after a rough line, the same for the
// player and the townsfolk. A cold reply thinks less of the speaker.
func (b *Town) roughHeard(speaker, listener, reply string) {
	if !b.roughTalk() || speaker == "" || listener == "" || speaker == listener || reply == "" {
		return
	}
	switch { // Their words vary by slot, so they're read by template.
	case b.roughColdSaid(reply):
		b.coolTo(listener, speaker)
		b.trustLess(listener, speaker, 1)
		them := b.Entities[listener]
		b.irritate(&them, listener, 1)
		b.Entities[listener] = them
	case b.roughFunnySaid(reply):
		b.pickUpRough(speaker, listener) // rough_habits.go
	default:
		b.warmTo(listener, speaker)
		b.pickUpRough(speaker, listener)
	}
}

func (b *Town) roughChoice(speaker, listener string) (SpeechLine, string) {
	chance := b.roughChance(speaker, listener)
	if chance == 0 || !b.chance("rough/offer/"+speaker+"/"+listener, uint64(max(b.now, 1)), 100, int64(chance)) {
		return SpeechLine{}, ""
	}
	return SpeechLine{Topic: "rough", Intent: roughTalkIntent, Tone: "blunt"}, b.roughWords(speaker, listener)
}

// roughBackLevel is the habit at which someone swears back, and never scolds.
const roughBackLevel = 4

// roughFoulLevel is the habit at which someone always swears back, in any
// mood: rough words are how they talk.
const roughFoulLevel = 7

// roughened is an answer with an oath in front, now and then, from someone
// who swears: "Shit. Not so good, to be honest." By the same chance as a
// rough line, so the same for the player and the townsfolk.
func (b *Town) roughened(id, listener, line string) string {
	if line == "" || b.roughHabit(id) < roughBackLevel {
		return line
	}
	chance := b.roughChance(id, listener)
	if chance == 0 || !b.chance("rough/weave/"+id+"/"+listener, uint64(max(b.now, 1)), 100, int64(chance)) {
		return line
	}
	return b.lineAt("rough-weave", "{exclamation:rough}.", nil, wordMoment{person: id, key: listener, tick: b.now}) + " " + line
}

func (b *Town) roughReply(speaker, listener string) string {
	warm := modifier(b.Entities[listener].Warm)
	ok := b.check("rough/hear/"+listener+"/"+speaker, uint64(max(b.now, 1)), 12, warm, modifier(b.Entities[listener].Outgoing))
	switch {
	case (ok || b.roughHabit(listener) >= roughFoulLevel) && b.roughHabit(listener) >= roughBackLevel && !b.childNear(listener):
		return b.roughWords(listener, speaker)
	case ok || b.roughHabit(listener) >= roughBackLevel: // Someone who swears a lot doesn't scold another for it.
		return b.roughFunnyLine(listener, speaker)
	default:
		return b.roughColdLine(listener, speaker)
	}
}

func (b *Town) roughFunnyLine(listener, speaker string) string {
	if b.hasWordList("rough_funny") {
		return b.pickWord("rough_funny", fmt.Sprintf("rough/funny/%s/%s/%d", listener, speaker, b.now))
	}
	return b.phrase("rough-funny", "Ha. Fair enough.")
}

func (b *Town) roughColdLine(listener, speaker string) string {
	if b.hasWordList("rough_cold") {
		return b.pickWord("rough_cold", fmt.Sprintf("rough/cold/%s/%s/%d", listener, speaker, b.now))
	}
	return b.phrase("rough-cold", "I'd rather you didn't talk like that.")
}

func (b *Town) roughFunnySaid(reply string) bool {
	return b.saidAs("rough-funny", reply) || reply == "Ha. Fair enough." || b.roughListSaid("rough_funny", reply)
}

func (b *Town) roughColdSaid(reply string) bool {
	return b.saidAs("rough-cold", reply) || reply == "I'd rather you didn't talk like that." || b.roughListSaid("rough_cold", reply)
}

func (b *Town) roughListSaid(list, reply string) bool {
	if !b.hasWordList(list) {
		return false
	}
	for _, w := range b.wordList(list) {
		if w == reply {
			return true
		}
	}
	return false
}

// roughSpeakers lists grown-ups whose seeded habit is not never.
func (b *Town) roughSpeakers() []string {
	var ids []string
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if b.Entities[id].Kind == Actor && !b.isChild(id) && b.roughHabit(id) > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}
