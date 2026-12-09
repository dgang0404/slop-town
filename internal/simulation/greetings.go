// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A familiar greeting is ordinary conversation, not another introduction
// (owner decision, docs/plans/depth.md). It does not grant recognition in
// the reverse direction. Strangers still introduce themselves as before.
const greetingsVersion = 114

const ActionGreet ActionKind = "greet"

var greetingLine = SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}

func (b *Town) familiarGreeting(speaker, listener string) bool {
	return b.familiar(speaker, listener) || b.familiar(listener, speaker)
}

func (b *Town) greet(view Observation, listener string) (spatialEffect, *actionFailure) {
	if b.ContentVersion < greetingsVersion {
		return spatialEffect{}, b.actionUnavailable("fail-greetings-unavailable", "Quick greetings are unavailable here.")
	}
	if !b.canTalk(view, listener) {
		return spatialEffect{}, b.walkOverFirst(view, listener)
	}
	if b.familiarGreeting(view.ObserverID, listener) {
		return b.speak(view, listener, greetingLine)
	}
	return b.planSpatial(view, Proposal{Scope: view.Scope, Action: ActionIntroduce, Args: ActionArgs{Target: listener}})
}
