// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Introverted and outgoing moments offer different ways to talk at a table,
// not more or fewer (group-talk-feelings.md §5, owner decisions 3 and 7).
// Which one a moment is depends on the asker's readiness in the circle.
const (
	askQuietlyIntent = "ask_quietly" // Introverted: one person answers just you.
	drawInIntent     = "draw_in"     // Outgoing: bring the quietest person at the table into the talk.
)

// tableWays lists the lines this actor can say at the table now.
//   - In the middle of the scale: the questions to the whole table.
//   - Introverted (readiness 3 or less): a quiet question to each person, in
//     place of asking the whole table when most of them are strangers.
//   - Outgoing (readiness 7 or more): the whole-table questions, and drawing
//     the quietest person in by name.
func (b *Bakery) tableWays(actor string, members []string) []DialogueChoice {
	if b.ContentVersion < tableWaysVersion || b.Entities[actor].Confidence == 0 {
		return slices.Clone(tableQuestions)
	}
	circle := append(slices.Clone(members), actor)
	readiness := b.readinessIn(actor, circle)
	var ways []DialogueChoice
	familiar := 0
	for _, id := range members {
		if b.familiar(actor, id) {
			familiar++
		}
	}
	if readiness > introvertedLevel || familiar*2 > len(members) {
		ways = slices.Clone(tableQuestions)
	}
	// Someone who isn't introverted in the moment can cut in on the table's talk.
	if speaker := b.tableSpeaker(actor, members); speaker != "" && readiness > introvertedLevel {
		ways = append(ways, b.cutInLines(speaker)...)
	}
	// Anyone can hear out someone who just complained, or complain when irritated.
	ways = append(ways, b.complaintLines(actor, members)...)
	switch {
	case readiness <= introvertedLevel:
		for _, id := range members {
			ways = append(ways, b.oneAtTable(id, askQuietlyIntent, "quiet", "Quietly ask the ")...)
		}
	case readiness >= outgoingLevel:
		quietest := ""
		for _, id := range members {
			if quietest == "" || b.readinessIn(id, circle) < b.readinessIn(quietest, circle) {
				quietest = id
			}
		}
		ways = append(ways, b.oneAtTable(quietest, drawInIntent, "warm", "Draw in the ")...)
	}
	return ways
}

func (b *Bakery) oneAtTable(id, intent, tone, label string) []DialogueChoice {
	var lines []DialogueChoice
	for _, q := range tableQuestions {
		line := q.Line
		line.Intent, line.Tone, line.To = intent, tone, id
		lines = append(lines, DialogueChoice{Line: line, Words: label + b.Entities[id].Name + ": “" + q.Words + "”"})
	}
	return lines
}

// askOneAtTable puts a table question to one person. They answer for
// themselves: nobody else at the table answers first, and an introverted
// person still says when nothing comes to mind, so the asker never meets
// silence. Someone drawn in by name is pleased to be included.
func (b *Bakery) askOneAtTable(view Observation, line SpeechLine) (spatialEffect, *actionFailure) {
	var question DialogueChoice
	for _, q := range tableQuestions {
		if q.Line.Topic == line.Topic {
			question = q
		}
	}
	listening, err := b.Observe(view.Scope, line.To)
	if err != nil {
		return spatialEffect{}, targetUnavailable()
	}
	x := b.answer(view.ObserverID, listening, question)
	x.Statement = SpeechLine{Topic: tableTopic, Intent: line.Intent}
	if line.Intent == drawInIntent {
		// Answering in front of the table counts as speaking up. A quiet word doesn't.
		members := b.tableMembers(view)
		x.SpokeUp = b.spokeUp(line.To, append(members, view.ObserverID), x.Reply != b.noMemoryReply(question.Line.Topic))
	}
	name := b.Entities[line.To].Name
	message := "You quietly ask the " + name + ", “" + x.Words + "”\nThe " + name + " answers quietly, “" + x.Reply + "”"
	if line.Intent == drawInIntent {
		message = "You turn to the " + name + ". “" + capitalized(name) + ", " + lowerFirst(x.Words) + "”\nThe " + name + " replies, “" + x.Reply + "”"
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: line.To, Dialogue: x},
		message: message, entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

func capitalized(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
