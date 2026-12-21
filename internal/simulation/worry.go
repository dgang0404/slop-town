// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"strings"
)

// A worry that gets an ending (docs/plans/follow-ups.md, part 4). In a
// heart-to-heart, someone with a real worry shares that one, not a word
// picked at random: someone close to them on the ward, or having no work.
// Whoever hears it openly keeps it. Once it ends (home from the ward, or
// gone; work found), the one who worried tells them how it ended, and they
// answer glad or sorry. The player worries, tells and hears the same way.

const (
	worryKey   = "!worry" // A loop's keep: the real worry shared, "ward|id" or "work|".
	worryTopic = "worry-end"
)

// worries are real worries others shared, by who worried.
type worries = map[string]string

var worryIDs = []string{"words-worry_ward", "words-worry_work", "words-worry_end_home", "words-worry_end_lost", "words-worry_end_work", "words-worry_end_glad", "words-worry_end_sorry"}

// realWorry is a worry someone truly has now: someone close to them on the
// ward first, then having no work.
func (b *Town) realWorry(id string) (kind, subject string) {
	for n := 1; n <= b.townsfolkCount(); n++ {
		other := b.TownsfolkID(n)
		if o := b.Entities[other]; other != id && o.WardUntil > 0 && !o.Dead && b.closeEnough(id, other) {
			return "ward", other
		}
	}
	if !b.isChild(id) && !b.hasJob(id) && (b.isTownsfolk(id) || id == b.playerID()) {
		return "work", ""
	}
	return "", ""
}

// worryKeep sets a heart-to-heart's worry to the real one, if there is one.
func (b *Town) worryKeep(id string, keep map[string]string) {
	kind, subject := b.realWorry(id)
	if kind == "" || b.Phrases[wordListPrefix+"worry_"+kind] == "" {
		return
	}
	keep["h2h_worry"] = strings.ReplaceAll(b.wordList("worry_" + kind)[seededSample(b.Seed, "worry/"+id+"/"+subject, 0)%uint64(len(b.wordList("worry_"+kind)))], "{name}", b.shortName(subject))
	keep[worryKey] = kind + "|" + subject
}

// heardWorry is the listener keeping a real worry shared with them openly.
func (b *Town) heardWorry(id, other string, l *TalkLoop, move string) {
	if l.Kind != "heart" || move != "share" || l.Keep[worryKey] == "" {
		return
	}
	o := b.Entities[other]
	next := maps.Clone(o.HeardWorry)
	if next == nil {
		next = map[string]string{}
	}
	next[id] = l.Keep[worryKey]
	o.HeardWorry = next
	b.Entities[other] = o
}

// worryEnded is how a worry told to the listener has ended, if it has:
// "home", "lost" or "work".
func (b *Town) worryEnded(id, listener string) string {
	kind, subject, _ := strings.Cut(b.Entities[listener].HeardWorry[id], "|")
	switch {
	case kind == "ward" && b.Entities[subject].Dead:
		return "lost"
	case kind == "ward" && b.Entities[subject].WardUntil == 0:
		return "home"
	case kind == "work" && b.hasJob(id):
		return "work"
	}
	return ""
}

func (b *Town) worryEndWords(id, listener, end string) string {
	_, subject, _ := strings.Cut(b.Entities[listener].HeardWorry[id], "|")
	return strings.ReplaceAll(b.pickWord("worry_end_"+end, fmt.Sprintf("worry/%s/%s", id, listener)), "{name}", b.shortName(subject))
}

// worryEndChoice is telling someone how the worry ended.
func (b *Town) worryEndChoice(id, other string) (DialogueChoice, bool) {
	end := b.worryEnded(id, other)
	if end == "" {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: worryTopic, Intent: "personal", Tone: "plain"}, Words: b.worryEndWords(id, other, end)}, true
}

// worryEnd tells it; the listener answers glad or sorry (the player in
// their own words) and lets the worry go.
func (b *Town) worryEnd(id, other string, c DialogueChoice) spatialEffect {
	end := b.worryEnded(id, other)
	if end == "" {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	x := Exchange{Statement: c.Line, Words: b.worryEndWords(id, other, end)}
	if other != b.playerID() {
		reply := "worry_end_glad"
		if end == "lost" {
			reply = "worry_end_sorry"
		}
		x.Reply = b.pickWord(reply, fmt.Sprintf("worry/%s/%s", other, id))
	}
	o := b.Entities[other]
	o.HeardWorry = maps.Clone(o.HeardWorry)
	delete(o.HeardWorry, id)
	b.Entities[other] = o
	return b.socialEffect(id, other, x)
}

// validHeardWorry checks the worries kept: someone else's, of a known kind.
func validHeardWorry(b *Town, id string, heard map[string]string) error {
	for who, w := range heard {
		kind, subject, _ := strings.Cut(w, "|")
		_, there := b.Entities[who]
		_, subjectThere := b.Entities[subject]
		if !there || who == id || !(kind == "work" && subject == "" || kind == "ward" && subjectThere) {
			return fmt.Errorf("invalid worry kept by %q", id)
		}
	}
	return nil
}
