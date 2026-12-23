// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A plaque remembers one thing that happened at one door.
func TestNoTwoDoorsShareAPlaque(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	starts := map[string]bool{}
	for _, id := range plaques {
		if strings.TrimSpace(b.Phrases[id]) == "" {
			t.Fatal(id)
		}
	}
	places, lines := map[int]bool{}, 0
	for _, bz := range b.Businesses {
		if b.isGraveyard(&bz) || bz.Door == "" {
			continue
		}
		place, line := b.doorPlace(bz.Door), b.doorText(bz.Door)
		if places[place] || line == "" || strings.Contains(line, "{") {
			t.Fatal(bz.Kind, place, line)
		}
		places[place] = true
		starts[line] = true
		lines++
	}
	if len(starts) < lines*3/4 {
		t.Errorf("%d doors share %d lines", lines, len(starts))
	}
}

func TestHomesDiffer(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	seen := map[string]bool{}
	for _, key := range strings.Fields("a b c d e f g h i j k l m n o p") {
		seen[b.lineAt("room-corner", "", nil, wordMoment{stable: true, place: PlaceHome, key: key})] = true
	}
	if len(seen) < 8 {
		t.Errorf("16 homes have only %d keepsakes", len(seen))
	}
}

func TestRepliesAnswerTheRemark(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	say := func(topic string, warm int) Exchange {
		withTraits(b, other, func(e *SpatialEntity) { e.Warm = warm })
		return b.sayAside(id, other, aside{DialogueChoice: DialogueChoice{Line: SpeechLine{Intent: "remark", Topic: topic, Source: 1}, Words: "x"}}).payload.Dialogue
	}
	for _, topic := range toTheirFace {
		if warm, cool := say(topic, maxOutgoing), say(topic, 1); warm.Delivery != "owned" || cool.Delivery != "denied" {
			t.Error(topic, warm, cool)
		}
	}
	holds := func(list, words string) bool {
		for _, w := range b.Words["{phrase:"+list+"}"] {
			if w.Word == words {
				return true
			}
		}
		return false
	}
	for topic, list := range map[string]string{"credit": "brag", "burden": "lean", "order": "boss", "faint": "quibble", "dismiss": "swing"} {
		for _, reply := range []string{"enough", "limit", "repair"} {
			if words := b.answerRemark(other, id, reply, topic); !holds(reply+"-"+list, words) {
				t.Error(reply, topic, words)
			}
		}
	}
	// Asked for a hand, whoever takes over or hears it out answers that ask,
	// not with a line that promises more and stops (a playtest note).
	for _, reply := range []string{"rescue", "hear-out"} {
		if words := b.answerRemark(other, id, reply, "burden"); !holds(reply+"-lean", words) {
			t.Error(reply, words)
		}
	}
	if words := b.answerRemark(other, id, "enough", "scene"); !holds("enough", words) {
		t.Error(words) // A scene is what the general replies were written for.
	}
}

// A save from before these lines has neither the phrases nor an empty pick.
func TestAnOlderSaveDrawsOnlyItsOwnLines(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for id := range b.Phrases {
		if strings.HasPrefix(id, "book-") && !strings.HasPrefix(id, "book-tree") || strings.HasPrefix(id, "room-") && id != "room-clock" {
			delete(b.Phrases, id)
		}
	}
	for _, key := range strings.Fields("a b c d e f") {
		if line := b.fragment(roomLines, wordMoment{stable: true, key: key}, nil); !strings.Contains(line, "clock") {
			t.Error(key, line)
		}
	}
	reader := b.Entities[b.playerID()]
	if line := b.nextPassage(&reader, "volume"); line != "" {
		t.Error(line)
	}
}
