// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Agreeing and disagreeing about more than a person (docs/plans/rich-talk.md,
// the acts; views.go has a person's view). Anyone can ask someone they know
// what they make of the matter before the council's next meeting, or of how the
// town is doing, and is given their own view: for or against the matter by
// how they lean, or not sure; the town doing well or badly by how life is
// going for them. A rumour told is a view too. The same day, the one who
// asked or heard can agree or say otherwise, whatever they truly think, and
// is answered as for a view of a person: glad of it, or allowing it, or
// standing by it. The same for the player and the townsfolk.

const (
	opinionAskTopic = "opinion-ask/" // And what's asked about: council or town.
	viewCouncil     = "council:"     // A Bond.ViewOf for a council matter, then its kind.
	viewTown        = "town:"        // A Bond.ViewOf for how the town is doing.
	viewRumour      = "rumour"       // A Bond.ViewKind for a rumour, its ViewOf who it's about.
	viewRumourSaw   = "rumour-saw"   // And for one the teller says they saw.
)

var opinionIDs = []string{"words-opinion_ask_council", "words-opinion_ask_town",
	"words-opinion_council_for", "words-opinion_council_against", "words-opinion_council_unsure",
	"words-opinion_town_good", "words-opinion_town_bad",
	"words-agree_council_for", "words-agree_council_against", "words-agree_council_unsure", "words-disagree_council_for", "words-disagree_council_against",
	"words-agree_town_good", "words-agree_town_bad", "words-disagree_town_good", "words-disagree_town_bad",
	"words-agree_rumour", "words-disagree_rumour", "words-disagreed_firm_rumour", "words-disagreed_firm_rumour_saw"}

// councilNext is the first matter before the council's next meeting that
// can be for or against, and that meeting's day: today's, if it's still to
// come, or one within a fortnight.
func (b *Town) councilNext() (CouncilMatter, int64, bool) {
	today := townDay(b.now)
	for day := today; day < today+14; day++ {
		if !b.meetingDay(day) || day == today && b.Meeting != nil && b.Meeting.Day == day && b.Meeting.Over {
			continue
		}
		for _, x := range b.councilMattersFor(day) {
			if x.Kind != "seat" {
				return x, day, true
			}
		}
		return CouncilMatter{}, 0, false
	}
	return CouncilMatter{}, 0, false
}

// opinionAsks are the questions about a matter, not yet asked them today.
func (b *Town) opinionAsks(id, other string) []DialogueChoice {
	if !b.knowsForTalk(id, other) || b.isChild(id) || b.isChild(other) {
		return nil
	}
	r := b.Entities[id].Bonds[other]
	asked := func(what string) bool {
		return r.OpinionDay == townDay(b.now) && slices.Contains(strings.Split(r.Opinions, ","), what)
	}
	key := fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
	var out []DialogueChoice
	if x, _, ok := b.councilNext(); ok && !asked("council") && b.hasWordList("opinion_ask_council") {
		words := fillVars(b.pickWord("opinion_ask_council", key), map[string]string{"matter": b.matterWords(x)})
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: opinionAskTopic + "council", Intent: "personal", Tone: "curious"}, Words: words})
	}
	if !asked("town") && b.hasWordList("opinion_ask_town") {
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: opinionAskTopic + "town", Intent: "personal", Tone: "curious"}, Words: b.pickWord("opinion_ask_town", key)})
	}
	return out
}

func opinionAskLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, opinionAskTopic) }

// councilLeaning is how someone stands on tonight's matter: for, against or unsure.
func (b *Town) councilLeaning(id string, x CouncilMatter, day int64) string {
	switch lean := b.matterLean(id, x, day); {
	case lean >= debateLean:
		return "for"
	case lean <= -debateLean:
		return "against"
	}
	return "unsure"
}

// townView is how someone thinks the town is doing: by how life is going
// for them, and else by their nature.
func (b *Town) townView(id string) string {
	e := b.Entities[id]
	switch {
	case !b.isChild(id) && !b.hasJob(id), b.feelsLow(e), e.Mood < 0:
		return "bad"
	case e.Mood > 0, e.Warm >= traitMiddle:
		return "good"
	}
	return "bad"
}

// opinionAsked is the question and their view.
func (b *Town) opinionAsked(id, other string, c DialogueChoice) spatialEffect {
	what := strings.TrimPrefix(c.Line.Topic, opinionAskTopic)
	key := fmt.Sprintf("%s/%s/%d", other, id, townDay(b.now))
	x := Exchange{Statement: c.Line, Words: c.Words}
	switch what {
	case "council":
		if m, day, ok := b.councilNext(); ok {
			x.Delivery = b.councilLeaning(other, m, day)
			x.Reply = fillVars(b.pickWord("opinion_council_"+x.Delivery, key), map[string]string{"matter": b.matterWords(m)})
			x.Statement.Topic = opinionAskTopic + "council/" + m.Kind
		}
	case "town":
		x.Delivery = b.townView(other)
		x.Reply = b.pickWord("opinion_town_"+x.Delivery, key)
	}
	return b.socialEffect(id, other, x)
}

// noteOpinion keeps, on the asker, the view given, to agree with or not;
// and on a rumour heard, the rumour.
func (b *Town) noteOpinion(event Event) {
	x := event.Payload.Dialogue
	id, other := event.ActorID, event.Payload.Target
	day := townDay(event.Tick)
	switch {
	case opinionAskLine(x.Statement) && x.Delivery != "":
		what, kind, _ := strings.Cut(strings.TrimPrefix(x.Statement.Topic, opinionAskTopic), "/")
		of := viewTown
		if what == "council" {
			of = viewCouncil + kind
		}
		b.changeBond(id, other, func(r *Bond) {
			if r.OpinionDay != day {
				r.Opinions, r.OpinionDay = "", day
			}
			r.Opinions = strings.TrimPrefix(r.Opinions+","+what, ",")
			r.ViewOf, r.ViewKind, r.ViewDay = of, what+"-"+x.Delivery, day
		})
	case x.Statement.Intent == rumorIntent || x.Statement.Intent == passRumorIntent:
		saw, about, _ := rumorFields(event)
		kind := viewRumour
		if saw == id {
			kind = viewRumourSaw // Their own eyes, they say.
		}
		if about != "" && about != other && b.Entities[about].Kind == Actor {
			b.changeBond(other, id, func(r *Bond) { r.ViewOf, r.ViewKind, r.ViewDay = about, kind, day })
		}
	}
}

// opinionLines are Agree… and Disagree… with a view of a matter or a rumour.
func (b *Town) opinionLines(speaker, listener string, r Bond) []DialogueChoice {
	vars := map[string]string{"key": speaker + "/" + listener}
	if r.ViewOf == viewShow && b.StageBy != "" {
		vars["name"] = b.shortName(b.StageBy) // Tonight's act (show_talk.go).
	}
	if rumourView(r) {
		vars["who"], vars["them"] = b.theName(r.ViewOf), b.pronounObject(r.ViewOf)
	}
	say := func(list string) string {
		if !b.hasWordList(list) {
			return ""
		}
		return capitalize(fillVars(b.pickWord(list, vars["key"]+"/"+r.ViewKind), vars))
	}
	agree := SpeechLine{Topic: r.ViewOf, Intent: agreeViewIntent, Tone: "warm"}
	disagree := SpeechLine{Topic: r.ViewOf, Intent: disagreeViewIntent, Tone: "plain"}
	kind := strings.ReplaceAll(r.ViewKind, "-", "_") // council_for, town_bad, rumour.
	if rumourView(r) {
		kind = viewRumour
	}
	var out []DialogueChoice
	if w := say("agree_" + kind); w != "" {
		out = append(out, DialogueChoice{Line: agree, Words: w})
	}
	if w := say("disagree_" + kind); w != "" {
		out = append(out, DialogueChoice{Line: disagree, Words: w})
	}
	return out
}

// opinionView reports whether a view is of a matter or a rumour, not a person.
func opinionView(r Bond) bool {
	return rumourView(r) || r.ViewOf == viewShow || strings.HasPrefix(r.ViewOf, viewCouncil) || r.ViewOf == viewTown
}

func rumourView(r Bond) bool { return r.ViewKind == viewRumour || r.ViewKind == viewRumourSaw }
