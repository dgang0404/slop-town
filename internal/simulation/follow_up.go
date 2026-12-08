// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Following the thread (docs/plans/depth.md, later play notes: give a reply
// its own follow-up choices; a first step). From followUpVersion, when
// someone tells you a memory about another person, “I keep thinking of the
// day Oskar Novak brought me the carrot I'd asked for”, you can ask them
// about that person the same day: “What's Oskar Novak like?” They answer
// from their own view of them, in words: fond of them, trusting them, wary
// of them, or not knowing them well. It is their view, so two people can
// answer differently, and nothing is shown as a number. Asking once closes
// the thread. The same rules hold for anyone who asks.
const followUpVersion = 211

const likeIntent = "ask_like"

var followUpPhraseIDs = []string{"follow-up-like", "like-fond", "like-trust", "like-wary", "like-unsure"}

// mentionedIn is who a memory told in this exchange was about, if anyone else.
func (b *Town) mentionedIn(event Event) string {
	x := event.Payload.Dialogue
	if b.ContentVersion < followUpVersion || x.Statement.Intent != mindIntent && x.Recalled == 0 && x.RecalledAt == 0 {
		return ""
	}
	teller := event.Payload.Target
	m, ok := b.recalled(teller, x.Recalled, x.RecalledAt)
	if !ok || m.About == "" || m.About == teller || m.About == event.ActorID || b.Entities[m.About].Kind != Actor {
		return ""
	}
	return m.About
}

// noteMention remembers, on the asker, who they were just told about.
func (b *Town) noteMention(event Event) {
	if b.ContentVersion < followUpVersion {
		return
	}
	e := b.Entities[event.ActorID]
	x := event.Payload.Dialogue
	switch {
	case x.Statement.Intent == likeIntent && b.ContentVersion >= followUpThingVersion:
		e.HeardOf = "" // Asked about the person; what happened may still be asked (follow_up_thing.go).
	case x.Statement.Intent == likeIntent:
		e.HeardOf, e.HeardFrom, e.HeardDay = "", "", 0 // Asked: the thread is followed.
	case x.Statement.Intent == thingIntent:
		return // askedThing closes it.
	default:
		about := b.mentionedIn(event)
		if about == "" {
			return
		}
		e.HeardOf, e.HeardFrom, e.HeardDay = about, event.Payload.Target, townDay(event.Tick)
		if b.ContentVersion >= followUpThingVersion {
			e.HeardSeq, e.HeardAt, e.HeardAsked = x.Recalled, x.RecalledAt, false
		}
	}
	b.Entities[event.ActorID] = e
}

// followUpLine is the question to ask this listener, if they just told of someone.
func (b *Town) followUpLine(speaker, listener string) (SpeechLine, string) {
	e := b.Entities[speaker]
	if b.ContentVersion < followUpVersion || e.HeardOf == "" || e.HeardFrom != listener || e.HeardDay != townDay(b.now) || b.Entities[e.HeardOf].Kind != Actor {
		return SpeechLine{}, ""
	}
	who := b.theName(e.HeardOf)
	return SpeechLine{Topic: e.HeardOf, Intent: likeIntent, Tone: "curious"}, b.likeQuestion(who, e.HeardOf) // In the past for the dead (follow_up_more.go).
}

// likeReply is the listener's own view of someone.
func (b *Town) likeReply(listener, about string) string {
	if b.pastTense(about) {
		return b.pastLikeReply(listener, about) // follow_up_more.go
	}
	them := b.objectFrom(narrationPronounVersion, about)
	vars := map[string]string{"them": them}
	switch {
	case b.distrusts(listener, about):
		return b.fillPhrase("like-wary", "I'm wary of "+them+", to be honest.", vars)
	case b.likes(listener, about):
		return b.fillPhrase("like-fond", "I'm fond of "+them+". Kind, when it counts.", vars)
	case b.trusts(listener, about):
		return b.fillPhrase("like-trust", "Someone I'd trust, I think.", vars)
	}
	return b.fillPhrase("like-unsure", "I don't know "+them+" all that well, really.", vars)
}

func (b *Town) validHeard(id string, e SpatialEntity) error {
	if e.HeardOf == "" && e.HeardFrom == "" && e.HeardDay == 0 {
		return nil
	}
	if e.HeardSeq != 0 || e.HeardAt != 0 || e.HeardAsked {
		if b.ContentVersion < followUpThingVersion { // follow_up_thing.go
			return fmt.Errorf("invalid follow-up for %q", id)
		}
	}
	personOK := b.Entities[e.HeardOf].Kind == Actor || e.HeardOf == "" && b.ContentVersion >= followUpThingVersion
	if b.ContentVersion < followUpVersion || e.Kind != Actor || !personOK || b.Entities[e.HeardFrom].Kind != Actor ||
		e.HeardDay < 1 || e.HeardOf == id || e.HeardFrom == id || e.HeardOf == e.HeardFrom {
		return fmt.Errorf("invalid follow-up for %q", id)
	}
	return nil
}
