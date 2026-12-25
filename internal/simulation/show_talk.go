// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Talk of tonight's show (stage_show.go). Two people still on the floor
// where a show was put on tonight may talk it over: one asks what the
// other made of it, and the answer follows how the night went. Neither may
// be the one who took the stage, and a pair talk a show over once. The
// player asks and is asked the same way.

const showTalkTopic = "show-talk"

var showTalkIDs = []string{"words-show_talk_ask", "words-show_talk_well", "words-show_talk_badly"}

// showTalkChoice is asking about tonight's show, where both saw it.
func (b *Town) showTalkChoice(id, other string) (DialogueChoice, bool) {
	if !b.showToTalkOf(id, other) || !b.hasWordList("show_talk_ask") || b.Entities[id].Bonds[other].ShowTalked == b.StageDay {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: showTalkTopic, Intent: "personal", Tone: "plain"}, Words: b.showTalkWords("show_talk_ask", id, other)}, true
}

// showToTalkOf is whether a show was put on tonight where both are now, by
// someone else.
func (b *Town) showToTalkOf(id, other string) bool {
	bz := b.stagePlace()
	if bz == nil || b.StageDay != townDay(b.now) || b.StageBy == "" || b.StageBy == id || b.StageBy == other {
		return false
	}
	for _, who := range []string{id, other} {
		if !b.drinkGrown(who) || b.Entities[who].Placement.Cell.FloorID != bz.FloorID {
			return false
		}
	}
	return true
}

func (b *Town) showTalkWords(list, id, other string) string {
	said := b.pickWord(list, fmt.Sprintf("show-talk/%s/%s/%d", id, other, b.StageDay))
	return fillVars(said, map[string]string{"name": b.shortName(b.StageBy)})
}

// noteShowTalk keeps, for both, that tonight's show was talked over.
func (b *Town) noteShowTalk(event Event) {
	if event.Payload.Dialogue.Statement.Topic != showTalkTopic || b.StageDay == 0 {
		return
	}
	a, z := event.ActorID, event.Payload.Target
	if b.Entities[a].Kind != Actor || b.Entities[z].Kind != Actor {
		return
	}
	b.changeBond(a, z, func(r *Bond) { r.ShowTalked = b.StageDay })
	b.changeBond(z, a, func(r *Bond) { r.ShowTalked = b.StageDay })
}

// showTalk is the answer: glad of a good night, rueful of a bad one.
func (b *Town) showTalk(id, other string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	if b.showToTalkOf(id, other) {
		list := "show_talk_badly"
		if b.StageWell {
			list = "show_talk_well"
		}
		x.Reply = b.showTalkWords(list, other, id)
	}
	return b.socialEffect(id, other, x)
}
