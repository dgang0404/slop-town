// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A familiar greeting is ordinary conversation, not another introduction
// (owner decision, docs/plans/depth.md). It does not grant recognition in
// the reverse direction. Strangers still introduce themselves as before.

const ActionGreet ActionKind = "greet"

var greetingLine = SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}

func (b *Town) familiarGreeting(speaker, listener string) bool {
	return b.knowsGreeting(speaker, listener) || b.knowsGreeting(listener, speaker)
}

func (b *Town) greet(view Observation, listener string) (spatialEffect, *actionFailure) {
	if b.greetedNow(view.ObserverID, listener) {
		return spatialEffect{}, &actionFailure{code: "greeted", message: b.phrase("greeted-already", "You’ve already said hello.")}
	}
	if !b.canTalk(view, listener) {
		return spatialEffect{}, b.walkOverFirst(view, listener)
	}
	if b.familiarGreeting(view.ObserverID, listener) {
		return b.speak(view, listener, greetingLine)
	}
	return b.planSpatial(view, Proposal{Scope: view.Scope, Action: ActionIntroduce, Args: ActionArgs{Target: listener}})
}

// Family and a friendship actually made in play count even without an
// introduction. A warm impression of a stranger by itself does not.
func (b *Town) knowsGreeting(listener, speaker string) bool {
	return b.familiar(listener, speaker) || b.isFamily(listener, speaker) || b.Entities[listener].Bonds[speaker].Rank > 0 || b.regulars(listener, speaker)
}
