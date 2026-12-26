// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Agree… and Disagree… with someone's view of a person (docs/plans/rich-talk.md,
// the acts). Asked “What's Oskar Novak like?”, they give their own view:
// wary of him, fond of him, trusting him, or not knowing him well. The same
// day, the one who asked can agree, “I'd be careful of him too.”, or say
// otherwise, “Really? He's always been decent to me.”, whatever they truly
// think: the words are theirs to choose. Being agreed with warms the one who
// spoke. Contradicted, someone who trusts the speaker allows it may be so;
// anyone else keeps to their view. Either closes the matter for the day. The
// same rules hold for anyone who speaks.

const (
	agreeViewIntent    = "agree_view"
	disagreeViewIntent = "disagree_view"
)

var viewPhraseIDs = []string{
	"view-agree-wary", "view-agree-fond", "view-agree-unsure",
	"view-disagree-wary", "view-disagree-fond",
	"view-agreed-back", "view-disagreed-soft", "view-disagreed-firm",
}

// likeKind is how a listener's view of someone reads: wary, fond, trust or unsure.
func (b *Town) likeKind(listener, about string) string {
	switch {
	case b.distrusts(listener, about):
		return "wary"
	case b.likes(listener, about):
		return "fond"
	case b.trusts(listener, about):
		return "trust"
	}
	return "unsure"
}

// noteView keeps, on the asker, the view they were just given.
func (b *Town) noteView(event Event) {
	x := event.Payload.Dialogue
	asker, teller := event.ActorID, event.Payload.Target
	switch x.Statement.Intent {
	case likeIntent:
		if x.Delivery == "" || b.pastTense(x.Statement.Topic) {
			return // The dead are remembered, not argued over.
		}
		b.changeBond(asker, teller, func(r *Bond) {
			r.ViewOf, r.ViewKind, r.ViewDay = x.Statement.Topic, x.Delivery, townDay(event.Tick)
		})
	case agreeViewIntent, disagreeViewIntent:
		b.changeBond(asker, teller, func(r *Bond) { r.ViewOf, r.ViewKind, r.ViewDay = "", "", 0 })
		if x.Statement.Intent == agreeViewIntent {
			b.warmTo(teller, asker) // Of one mind.
		}
	}
}

// viewLines are Agree… and Disagree…, when the listener gave a view today.
func (b *Town) viewLines(speaker, listener string) []DialogueChoice {
	r := b.Entities[speaker].Bonds[listener]
	if opinionView(r) {
		if r.ViewDay != townDay(b.now) || rumourView(r) && (b.Entities[r.ViewOf].Kind != Actor || b.pastTense(r.ViewOf)) {
			return nil
		}
		return b.opinionLines(speaker, listener, r) // A matter, or a rumour (opinions.go).
	}
	if r.ViewOf == "" || r.ViewDay != townDay(b.now) || b.Entities[r.ViewOf].Kind != Actor || b.pastTense(r.ViewOf) {
		return nil
	}
	vars := map[string]string{"who": b.theName(r.ViewOf), "them": b.pronounObject(r.ViewOf), "they": b.pronounSubject(r.ViewOf)}
	vars["key"] = speaker + "/" + listener // So the words vary by who's talking, not only by the hour.
	say := func(id, fallback string) string { return capitalize(b.fillPhrase(id, fallback, vars)) }
	agree := SpeechLine{Topic: r.ViewOf, Intent: agreeViewIntent, Tone: "warm"}
	disagree := SpeechLine{Topic: r.ViewOf, Intent: disagreeViewIntent, Tone: "plain"}
	switch r.ViewKind {
	case "wary":
		return []DialogueChoice{
			{Line: agree, Words: say("view-agree-wary", "I'd be careful of "+vars["them"]+" too.")},
			{Line: disagree, Words: say("view-disagree-wary", "Really? "+vars["who"]+" has always been decent to me.")},
		}
	case "fond", "trust":
		return []DialogueChoice{
			{Line: agree, Words: say("view-agree-fond", "I think the world of "+vars["them"]+" too.")},
			{Line: disagree, Words: say("view-disagree-fond", "Really? I'd not trust "+vars["them"]+" an inch.")},
		}
	}
	return []DialogueChoice{{Line: agree, Words: say("view-agree-unsure", "Nor do I, really.")}}
}

// viewReply is the one agreed with, or contradicted, answering.
func (b *Town) viewReply(listener, speaker string, line SpeechLine) string {
	key := map[string]string{"key": listener + "/" + speaker + "/" + line.Topic}
	switch {
	case line.Intent == agreeViewIntent:
		return b.fillPhrase("view-agreed-back", "Glad it's not just me.", key)
	case b.trusts(listener, speaker):
		return b.fillPhrase("view-disagreed-soft", "Maybe you're right. I hadn't seen it like that.", key)
	case rumourView(b.Entities[speaker].Bonds[listener]):
		list := "disagreed_" + strings.ReplaceAll("firm_"+b.Entities[speaker].Bonds[listener].ViewKind, "-", "_")
		if b.hasWordList(list) {
			return b.pickWord(list, key["key"]) // A rumour stood by: what they heard, or saw.
		}
	}
	return b.fillPhrase("view-disagreed-firm", "Well, that's how I see it.", key)
}
