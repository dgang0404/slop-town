// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var playerChatPhraseIDs = []string{"chat-hello", "chat-introduce", "chat-news"}

// chatListener offers a quiet moment to the same draw as any other listener.
// A walk or a timed wait is one command spread over many turns. Passers-by
// can still stop it normally. A single step or a plain wait leaves room to talk.
func (b *Town) chatListener(actor string, p Proposal, tick int64) string {
	if actor != b.playerID() {
		return ""
	}
	switch p.Action {
	case ActionWait:
		if p.Args.Until != "" || p.Args.Minutes != 0 {
			return ""
		}
	case ActionMove, ActionListen, ActionExamine, ActionSearch, ActionEmerge,
		ActionTake, ActionDrop, ActionPut, ActionOpen, ActionClose, ActionEat:
	default:
		return ""
	}
	e := b.Entities[actor]
	if !e.aware() || e.HeldUntil != 0 || b.residentBusy(actor, tick) {
		return ""
	}
	for _, last := range e.SmallTalked {
		if tick-last < b.minutes(talkPause) {
			return "" // Give the listener a chance to answer before anyone else starts.
		}
	}
	return actor
}

// A speaker must still be able to find the player on each step. Both must
// see each other for an opening to lead to the usual dialogue choices.
func (b *Town) chatWithinReach(scope Scope, id, other, listener string, tick int64) bool {
	if other != listener && !b.smallTalkFree(other, tick) {
		return false
	}
	me, them := b.Entities[id], b.Entities[other]
	if !b.talkSpot(id, other) || !b.soundReaches(me.Placement.Cell, them.Placement.Cell, smallTalkReach) {
		return false
	}
	if other != listener {
		return true
	}
	if last, ok := me.SmallTalked[other]; ok && tick-last < b.smallTalkGap(id, other, tick) {
		return false
	}
	speaker, err := b.sightOf(scope, id)
	if err != nil || !speaker.hasTarget(other) {
		return false
	}
	hearer, err := b.sightOf(scope, other)
	return err == nil && hearer.hasTarget(id)
}

// Use a seeker's opening for a familiar face, leaving the player's half
// unsaid. A first introduction also needs the normal recognition event.
func (b *Town) openPlayerChat(scope Scope, id, other string, tick int64) spatialEffect {
	me, them := b.Entities[id], b.Entities[other]
	vars := map[string]string{"name": capitalize(b.called(id))}
	effect := spatialEffect{kind: CameToSee, entityID: id, entity: me, payload: EventPayload{Target: other}}
	if !b.knowsForTalk(id, other) {
		intro, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionIntroduce, Args: ActionArgs{Target: other}})
		if failure != nil {
			return spatialEffect{}
		}
		effect = intro
		effect.payload.Body = b.fillPhrase("chat-introduce", "{name} comes over. “Hello, I’m {name}.”", vars)
	} else if kind := b.hobbySeen(id, other); kind != "" && !me.Share.Open && !b.hobbySettled(id, other, kind) {
		effect = b.hobbyRemark(id, other, kind, false)
		vars["words"] = effect.payload.Dialogue.Words
	} else if b.hasNewsFor(scope, id, other) {
		effect.payload.Verdict = seekForNews
		effect.payload.Body = b.fillPhrase("chat-news", "{name} comes over. “Have you heard what happened?”", vars)
	} else if b.warm(id) || b.checksInAfterLoss(id, other, tick) {
		// Leave the question open so respondLine offers the player's answer.
		effect.kind = "actors_conversed"
		effect.payload.Dialogue = Exchange{Words: b.checkInWords(), Question: checkInQuestion, Open: true}
		vars["words"] = effect.payload.Dialogue.Words
	} else {
		vars["words"] = b.lossGreeting(id, other, b.greetWords())
	}
	if effect.payload.Body == "" {
		effect.payload.Verdict = seekForChat
		effect.payload.Body = b.fillPhrase("chat-hello", "{name} comes over. “{words}”", vars)
	}
	effect.message = effect.payload.Body
	effect.entity.SmallTalked = setDay(me.SmallTalked, other, tick)
	them.SmallTalked = setDay(them.SmallTalked, id, tick)
	b.Entities[other] = them
	effect.entity.PausedUntil = tick + b.minutes(talkPause)
	if me.DrawnTo[other] > 0 {
		effect.entity.PausedUntil += b.minutes(talkPause)
	}
	return effect
}
