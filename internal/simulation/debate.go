// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
	"strings"
)

// Talking over a council matter (docs/plans/follow-ups.md, part 4: a council
// debate). On a meeting day, someone who feels strongly about a matter coming
// up can argue it with someone they know, in a loop (loops.go): a point, a
// point granted, pressing it. Swayed twice, the listener leans that way on
// the matter that evening, which counts in their vote like their own lean.

const (
	debateLean  = 2 // How strongly someone must lean to argue a matter.
	debateSway  = 2 // How far being swayed moves a lean.
	debateMost  = 4 // The most a lean is moved by being swayed, either way.
	debateMatch = "!matter"
)

// debateMatter is the matter coming up today that someone leans on hard
// enough to argue: its index, and whether they're for it.
func (b *Town) debateMatter(id string) (CouncilMatter, bool, bool) {
	day := townDay(b.now)
	if !b.meetingDay(day) || b.Meeting != nil && b.Meeting.Day == day && b.Meeting.Over {
		return CouncilMatter{}, false, false
	}
	for _, x := range b.councilMattersFor(day) {
		if x.Kind == "seat" {
			continue // A seat is a choice between people, not for or against.
		}
		if lean := b.matterLean(id, x, day); lean >= debateLean || lean <= -debateLean {
			return x, lean > 0, true
		}
	}
	return CouncilMatter{}, false, false
}

func swayKey(x CouncilMatter, day int64) string { return fmt.Sprintf("%s/%d", x.Kind, day) }

// debateKeep holds the matter and the side for the whole talk.
func (b *Town) debateKeep(id string, keep map[string]string) {
	x, isFor, _ := b.debateMatter(id)
	keep["debate_matter"] = b.matterWords(x)
	keep[debateMatch] = swayKey(x, townDay(b.now))
	side := "debate_against"
	if isFor {
		side = "debate_for"
		keep["!for"] = "yes"
	}
	keep["debate_side"] = b.pickWord(side, "debate/"+id)
}

// swayed moves the listener's lean toward the speaker's side for the day.
func (b *Town) swayed(listener string, l *TalkLoop) {
	if listener == b.playerID() {
		return // The player votes as they choose.
	}
	step := -debateSway
	if l.Keep["!for"] == "yes" {
		step = debateSway
	}
	e := b.Entities[listener]
	next := map[string]int{}
	for k, v := range e.Swayed {
		if strings.HasSuffix(k, "/"+strconv.FormatInt(townDay(b.now), 10)) { // Only today's matters are kept.
			next[k] = v
		}
	}
	key := l.Keep[debateMatch]
	next[key] = max(-debateMost, min(debateMost, next[key]+step))
	e.Swayed = next
	b.Entities[listener] = e
}

// validSwayed checks the leans moved: a matter's kind and day, within reach.
func validSwayed(id string, swayed map[string]int) error {
	for k, v := range swayed {
		kind, day, ok := strings.Cut(k, "/")
		d, err := strconv.ParseInt(day, 10, 64)
		if !ok || err != nil || d < 1 || kind != "wages" && kind != "taxes" && kind != "help" && kind != "carrier" || v < -debateMost || v > debateMost || v == 0 {
			return fmt.Errorf("invalid sway for %q", id)
		}
	}
	return nil
}
