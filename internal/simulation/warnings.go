// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Warnings (docs/plans/rich-talk.md, step 3's leftovers: warnings as
// follow-ups). Under Warn… › About someone…, anyone can warn someone they
// know about a person they themselves distrust, have fallen out with, or
// can't warm to: "Watch yourself around Kai Tanaka." The listener takes it,
// trusting that person a step less, unless they distrust the one warning; then
// they'd rather make up their own mind. Taken, it's kept in mind at the
// listener's own pace (followUpDays). On a later day, beside the one who
// warned them, a townsperson says how it turned out, by their own trust in
// that person since: fallen two steps more, "You were right about Kai
// Tanaka.", and they trust the one who warned them more; risen two steps,
// "You were wrong about Kai Tanaka.", and they trust them less. Otherwise it
// fades.

// Warning is a warning someone took, about a person.
type Warning struct {
	By, About string
	Tick      int64
	Trust     int // Their trust in About once warned.
}

const (
	WarnIntent    = "warn"
	warnBackTopic = "warn-back/"
	warningsMost  = 3 // Warnings someone keeps in mind at once.
	warnedMost    = 4 // People one can warn about, offered at once.
	warnTurned    = 2 // Steps of trust that show a warning right or wrong.
)

var warnIDs = []string{"words-warn_about", "words-warn_taken", "words-warn_shrug", "words-warn_right", "words-warn_wrong"}

// warnable are the people someone could warn this listener about.
func (b *Town) warnable(id, listener string) []string {
	e := b.Entities[id]
	var out []string
	for _, other := range b.sortedActors() {
		if other == id || other == listener || len(out) >= warnedMost {
			continue
		}
		_, row := e.Rows[other]
		if e.Trust[other] < 0 || row || e.Affection[other] > 0 && e.Affection[other] <= 2 {
			out = append(out, other)
		}
	}
	return out
}

func (b *Town) warnWords(list, key, fallback, name string) string {
	said := fallback
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", key)
	}
	return strings.ReplaceAll(said, "{name}", name)
}

// warnLines are the warnings someone could give this listener.
func (b *Town) warnLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || !b.Entities[listener].aware() || !b.knowsForTalk(speaker, listener) {
		return nil
	}
	group := b.phrase("talk-ask-about-group", "About someone…")
	var out []DialogueChoice
	for _, about := range b.warnable(speaker, listener) {
		words := b.warnWords("warn_about", "warn/words/"+speaker+"/"+about+"/"+strconv.FormatInt(townDay(b.now), 10), "Watch yourself around {name}.", b.Entities[about].Name)
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: WarnIntent, Topic: about, Tone: "plain"}, Words: words, Group: group, About: about})
	}
	return out
}

// takesWarning reports whether the listener takes a warning from this speaker.
func (b *Town) takesWarning(listener, speaker string) bool { return !b.distrusts(listener, speaker) }

func (b *Town) warnReply(listener string, taken bool) string {
	key := "warn/reply/" + listener + "/" + strconv.FormatInt(b.now, 10)
	if taken {
		return b.warnWords("warn_taken", key, "Thanks. I'll bear it in mind.", "")
	}
	return b.warnWords("warn_shrug", key, "I'll make up my own mind, thanks.", "")
}

// noteWarning is a warning given: taken, the listener trusts that person less
// and keeps it in mind; and a warning come back to is settled.
func (b *Town) noteWarning(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	if about, ok := strings.CutPrefix(x.Statement.Topic, warnBackTopic); ok {
		b.dropWarning(speaker, listener, about)
		return
	}
	if x.Statement.Intent != WarnIntent || x.Delivery != "taken" || b.Entities[x.Statement.Topic].Kind != Actor {
		return
	}
	about := x.Statement.Topic
	e := b.Entities[listener]
	if !slices.ContainsFunc(e.Warnings, func(w Warning) bool { return w.About == about }) {
		b.trustLess(listener, about, 1) // Warned again, they trust them no less than before.
		e = b.Entities[listener]
	}
	e.Warnings = append(slices.DeleteFunc(slices.Clone(e.Warnings), func(w Warning) bool { return w.About == about }),
		Warning{By: speaker, About: about, Tick: event.Tick, Trust: e.Trust[about]})
	if len(e.Warnings) > warningsMost {
		e.Warnings = e.Warnings[len(e.Warnings)-warningsMost:]
	}
	b.Entities[listener] = e
}

func (b *Town) dropWarning(id, by, about string) {
	e := b.Entities[id]
	e.Warnings = slices.DeleteFunc(slices.Clone(e.Warnings), func(w Warning) bool { return w.By == by && w.About == about })
	b.Entities[id] = e
}

// warnBackTurn is a townsperson beside someone who warned them, saying how
// it turned out, if it has, on a later day within their pace.
func (b *Town) warnBackTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) || len(b.Entities[id].Warnings) == 0 {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) {
		return planned
	}
	for _, w := range e.Warnings {
		by := b.Entities[w.By]
		if townDay(tick) <= townDay(w.Tick) || townDay(tick)-townDay(w.Tick) > int64(b.numberOf(id, followUpDays)) ||
			!by.aware() || by.HeldUntil > 0 || !inReach(e.Placement.Cell, by.Placement.Cell) {
			continue
		}
		now := e.Trust[w.About]
		list, fallback, right := "warn_right", "You were right about {name}.", true
		switch {
		case now <= w.Trust-warnTurned:
		case now >= w.Trust+warnTurned:
			list, fallback, right = "warn_wrong", "You were wrong about {name}. They've been nothing but kind.", false
		default:
			continue
		}
		if right {
			b.trustMore(id, w.By)
			b.warmTo(id, w.By)
		} else {
			b.trustLess(id, w.By, 1)
		}
		words := b.warnWords(list, "warn/back/"+id+"/"+strconv.FormatInt(tick, 10), fallback, b.Entities[w.About].Name)
		return b.socialEffect(id, w.By, Exchange{Statement: SpeechLine{Intent: "personal", Topic: warnBackTopic + w.About, Tone: "plain"}, Words: words})
	}
	return planned
}

func validWarnings(b *Town, id string, list []Warning) error {
	if len(list) > warningsMost {
		return fmt.Errorf("too many warnings kept by %q", id)
	}
	for _, w := range list {
		if b.Entities[w.By].Kind != Actor || b.Entities[w.About].Kind != Actor || w.By == id || w.Tick < 0 {
			return fmt.Errorf("invalid warning kept by %q", id)
		}
	}
	return nil
}
