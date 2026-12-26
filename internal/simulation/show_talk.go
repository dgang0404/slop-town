// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Talk of tonight's show (stage_show.go). Two people still on the floor
// where a show was put on tonight may talk it over: one asks what the
// other made of it, and the answer follows how the night went. Then, in
// turn, what the best of it was (or where it went wrong), and whether
// they'd come again; and the verdict can be agreed with or not
// (opinions.go). Neither may be the one who took the stage, and a pair
// talk a show over once, each question asked once. The player asks and is
// asked the same way.

const showTalkTopic = "show-talk"

var showTalkIDs = []string{"words-show_talk_ask", "words-show_talk_well", "words-show_talk_badly",
	"words-show_talk_best_ask", "words-show_talk_best_well", "words-show_talk_best_badly",
	"words-show_talk_again_ask", "words-show_talk_again_well", "words-show_talk_again_badly",
	"words-agree_show_well", "words-agree_show_badly", "words-disagree_show_well", "words-disagree_show_badly"}

// showTalkSteps are the questions about a show, in order: what they made of
// it, the best of it, and whether they'd come again.
var showTalkSteps = []string{"show_talk", "show_talk_best", "show_talk_again"}

// viewShow is a Bond.ViewOf for tonight's show (opinions.go).
const viewShow = "show:"

// showTalkChoice is asking about tonight's show, where both saw it.
func (b *Town) showTalkChoice(id, other string) (DialogueChoice, bool) {
	step := b.showTalkStep(id, other)
	if !b.showToTalkOf(id, other) || step >= len(showTalkSteps) || !b.hasWordList(showTalkSteps[step]+"_ask") {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: showTalkTopic, Intent: "personal", Tone: "plain"}, Words: b.showTalkWords(showTalkSteps[step]+"_ask", id, other)}, true
}

// showTalkStep is how far the two have talked tonight's show over: the
// question to ask next.
func (b *Town) showTalkStep(id, other string) int {
	r := b.Entities[id].Bonds[other]
	if r.ShowTalked != b.StageDay {
		return 0
	}
	return max(1, r.ShowTalkStep)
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
	step := b.showTalkStep(a, z) + 1
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) {
			if r.ShowTalked != b.StageDay {
				r.ShowTalkStep = 0
			}
			r.ShowTalked, r.ShowTalkStep = b.StageDay, max(r.ShowTalkStep, step)
		})
	}
	if step == 1 && event.Payload.Dialogue.Reply != "" {
		kind := "show-badly"
		if b.StageWell {
			kind = "show-well"
		}
		b.changeBond(a, z, func(r *Bond) { r.ViewOf, r.ViewKind, r.ViewDay = viewShow, kind, townDay(event.Tick) }) // A verdict to agree with or not.
	}
}

// showTalk is the answer: glad of a good night, rueful of a bad one.
func (b *Town) showTalk(id, other string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	if step := b.showTalkStep(id, other); b.showToTalkOf(id, other) && step < len(showTalkSteps) {
		list := showTalkSteps[step] + "_badly"
		if b.StageWell {
			list = showTalkSteps[step] + "_well"
		}
		if b.hasWordList(list + "_pack") {
			list += "_pack" // A pack's own act, talked of in its own words (the burlesque pack's best bits).
		}
		x.Reply = b.showTalkWords(list, other, id)
	}
	return b.socialEffect(id, other, x)
}
