// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Agreed play belongs to a pack that switches on the theme, on top of a
// private evening. Two grown-ups agree beforehand what they are up for and
// what is off limits. A no leaves things as they were. A safeword ends the
// evening at once, with no roll. Afterwards there is care. Who is drawn to
// which kind is seeded. The same for the player and the townsfolk. A child,
// a relative, and anyone too far gone to choose is left out.

const ThemeAgreedPlay = "agreed-play"

var playKinds = []string{"held", "led", "watched"}

func (b *Town) agreedPlay() bool { return b.allows(ThemeAgreedPlay) && b.closeCompany() }

func (b *Town) drawnToPlay(id, kind string) bool {
	if !b.drinkGrown(id) {
		return false
	}
	if play := b.closePlayOf(id); play != "" {
		return play == kind
	}
	return b.rangeFor("play/want/"+kind+"/"+id, 0, 10) >= 6
}

// sharedPlay is a kind both are drawn to and neither has ruled out.
func (b *Town) sharedPlay(a, z string) string {
	for _, kind := range playKinds {
		if !b.drawnToPlay(a, kind) || !b.drawnToPlay(z, kind) {
			continue
		}
		if b.Entities[a].Bonds[z].PlayOut == kind || b.Entities[z].Bonds[a].PlayOut == kind {
			continue
		}
		return kind
	}
	return ""
}

// playLine is a line about a kind of play, in the pack's words for that
// kind when it has them ("play-ask-held"), so what's agreed is named.
func (b *Town) playLine(id, kind, fallback string) string {
	if kind != "" && b.Content != nil && b.Content.Lines[id+"-"+kind] != "" {
		return b.closeLine(id+"-"+kind, fallback)
	}
	return b.closeLine(id, fallback)
}

// closeCheckLine is a check-in during an evening. With play agreed it's the
// traffic light when the pack has it ("Colour?", "Green.").
func (b *Town) closeCheckLine(id, a, z, fallback string) string {
	if b.playAgreed(a, z) && b.Content != nil {
		if play := "play" + strings.TrimPrefix(id, "close"); b.Content.Lines[play] != "" {
			return b.closeLine(play, fallback)
		}
	}
	return b.closeLine(id, fallback)
}

func (b *Town) playAgreed(a, z string) bool {
	kind := b.Entities[a].Bonds[z].PlayKind
	return kind != "" && kind == b.Entities[z].Bonds[a].PlayKind
}

func (b *Town) playReady(a, z string) bool {
	if !b.agreedPlay() || !b.closeAdults(a, z) || !b.canChoose(a) || !b.canChoose(z) {
		return false
	}
	if !b.closePrivate(a, z) || b.playAgreed(a, z) || b.sharedPlay(a, z) == "" {
		return false
	}
	if b.Entities[a].Bonds[z].PlayNo == townDay(b.now) || b.Entities[z].Bonds[a].PlayNo == townDay(b.now) {
		return false
	}
	return b.closeReady(a, z) || b.closeReady(z, a) || b.Entities[a].Partner == z
}

func (b *Town) playLines(speaker, listener string) []DialogueChoice {
	if !b.agreedPlay() {
		return nil
	}
	if r := b.Entities[speaker].Bonds[listener]; r.Offer == "play-ask" && townDay(r.OfferTick) == townDay(b.now) {
		return []DialogueChoice{
			{Line: SpeechLine{Topic: "play-yes", Intent: closeIntent, Tone: "yes"}, Words: b.playLine("play-yes", b.sharedPlay(listener, speaker), "Yes. That, and not the rest.")},
			{Line: SpeechLine{Topic: "play-no", Intent: closeIntent, Tone: "no"}, Words: b.playLine("play-no", b.sharedPlay(listener, speaker), "No. Not that.")},
		}
	}
	if b.inClose(speaker, listener) {
		return []DialogueChoice{{
			Line: SpeechLine{Topic: "safeword", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("play-safeword", "Safeword."),
		}}
	}
	if !b.playReady(speaker, listener) {
		return nil
	}
	return []DialogueChoice{{
		Line: SpeechLine{Topic: "play-ask", Intent: closeIntent, Tone: "plain"}, Words: b.playLine("play-ask", b.sharedPlay(speaker, listener), "Could we agree what we're up for?"),
	}}
}

func (b *Town) playSpeak(speaker, listener string, choice DialogueChoice) spatialEffect {
	x := Exchange{Statement: choice.Line, Words: choice.Words}
	switch choice.Line.Topic {
	case "play-ask":
		if listener == b.playerID() {
			x.Delivery = "pending"
			return b.socialEffect(speaker, listener, x)
		}
		if b.playAgrees(listener, speaker) {
			x.Delivery, x.Reply = "yes", b.playLine("play-yes", b.sharedPlay(speaker, listener), "Yes. That, and not the rest.")
		} else {
			x.Delivery, x.Reply = "no", b.playLine("play-no", b.sharedPlay(speaker, listener), "No. Not that.")
		}
	case "play-yes", "play-no":
		x.Delivery = choice.Line.Tone
		x.Reply = choice.Words
	case "safeword":
		x.Delivery, x.Reply = "stop", b.closeLine("close-stopped", "They stop. That's the end of it.")
	}
	return b.socialEffect(speaker, listener, x)
}

func (b *Town) playAgrees(asked, asker string) bool {
	if !b.playReady(asker, asked) && !b.playReady(asked, asker) {
		return false
	}
	e := b.Entities[asked]
	return b.check("play/agree/"+asked+"/"+asker, uint64(max(b.now, 1)), b.rangeFor("play/target/"+asked, 11, 15),
		e.Trust[asker]/2, e.Affection[asker]/2, e.Mood, modifier(e.Warm))
}

func (b *Town) applyPlay(e Event) {
	x := e.Payload.Dialogue
	if x.Statement.Intent != closeIntent {
		return
	}
	a, z := e.ActorID, e.Payload.Target
	switch x.Statement.Topic {
	case "play-ask":
		if x.Delivery == "pending" {
			b.changeBond(z, a, func(r *Bond) { r.Offer = "play-ask"; r.OfferTick = e.Tick })
			return
		}
		b.finishPlayAsk(a, z, x.Delivery == "yes")
	case "play-yes", "play-no":
		b.changeBond(a, z, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
		b.finishPlayAsk(z, a, x.Statement.Topic == "play-yes")
	case "safeword":
		b.endClose(a, z, "stopped")
	}
}

func (b *Town) finishPlayAsk(asker, asked string, yes bool) {
	if !yes {
		day := townDay(b.now)
		b.changeBond(asked, asker, func(r *Bond) { r.PlayNo = day; r.Offer = ""; r.OfferTick = 0 })
		b.changeBond(asker, asked, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
		return
	}
	kind := b.sharedPlay(asker, asked)
	if kind == "" || !b.closeAdults(asker, asked) || !b.canChoose(asker) || !b.canChoose(asked) {
		return
	}
	for _, p := range [][2]string{{asker, asked}, {asked, asker}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.PlayKind = kind; r.Offer = ""; r.OfferTick = 0 })
	}
}

// playCare is the check afterwards, when they had agreed what they were up for.
func (b *Town) playCare(a, z string) {
	if !b.agreedPlay() || !b.playAgreed(a, z) {
		return
	}
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		b.gladden(id, &e)
		b.Entities[id] = e
	}
}

func (b *Town) playResident(speaker, listener string) (spatialEffect, bool) {
	if !b.agreedPlay() || speaker == b.playerID() || listener == b.playerID() {
		return spatialEffect{}, false
	}
	if b.inClose(speaker, listener) && b.closeWantsStop(speaker, listener) {
		choice := DialogueChoice{Line: SpeechLine{Topic: "safeword", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("play-safeword", "Safeword.")}
		return b.playSpeak(speaker, listener, choice), true
	}
	if r := b.Entities[listener].Bonds[speaker]; r.Offer == "play-ask" {
		answer := DialogueChoice{Line: SpeechLine{Topic: "play-no", Intent: closeIntent, Tone: "no"}, Words: b.closeLine("play-no", "No. Not that.")}
		if b.playAgrees(listener, speaker) {
			answer = DialogueChoice{Line: SpeechLine{Topic: "play-yes", Intent: closeIntent, Tone: "yes"}, Words: b.closeLine("play-yes", "Yes. That, and not the rest.")}
		}
		return b.playSpeak(listener, speaker, answer), true
	}
	if !b.playReady(speaker, listener) {
		return spatialEffect{}, false
	}
	choice := DialogueChoice{Line: SpeechLine{Topic: "play-ask", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("play-ask", "Could we agree what we're up for?")}
	return b.playSpeak(speaker, listener, choice), true
}

func playTopic(topic string) bool {
	return slices.Contains([]string{"play-ask", "play-yes", "play-no", "safeword"}, topic)
}
